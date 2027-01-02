package main

// TLS mode (MS-42, WIRE-S4 section 1): with AGENT_TLS=1 the agent ends TLS for itself (the API) and for the engine (a reverse
// proxy to the engine's port on loopback) with ONE certificate made in memory at start, and proves who it is on
// GET /v1/identity with an HMAC only the holder of the agent key can make. Nothing is written to disk. The agent logs the
// first 12 hex of the fingerprint and never the key, a nonce, a proof, a bearer or a Go network error text.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"time"
)

// identity is the certificate of this start and the sha256 of its DER, which is what the backend pins.
type identity struct {
	cert        tls.Certificate
	fingerprint string
}

// newIdentity makes the ECDSA P-256 key and a self-signed leaf with no SAN: the backend pins the fingerprint, never a name.
// The 7 days are longer than any rental on purpose: no clock trouble, no renewal.
func newIdentity(now time.Time) (*identity, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, err
	}
	tpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "carmona-agent"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(7 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key) // its own parent: self-signed
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(der)
	return &identity{cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, fingerprint: hex.EncodeToString(sum[:])}, nil
}

// identityProof is the hex HMAC-SHA256 of "carmona-agent-identity-v1\n"+nonce+"\n"+fingerprint under the agent key's UTF-8 bytes.
func identityProof(key, nonce, fingerprint string) string {
	m := hmac.New(sha256.New, []byte(key))
	io.WriteString(m, "carmona-agent-identity-v1\n"+nonce+"\n"+fingerprint)
	return hex.EncodeToString(m.Sum(nil))
}

var nonceRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

// serveIdentity answers GET /v1/identity?nonce=: no bearer (the key never crosses an unpinned link), 400 for a bad nonce.
func (a *Agent) serveIdentity(w http.ResponseWriter, r *http.Request) {
	n := r.URL.Query()["nonce"]
	if len(n) != 1 || !nonceRe.MatchString(n[0]) {
		reply(w, 400, refusal{code: "invalid_request"})
		return
	}
	reply(w, 200, struct {
		Fingerprint string `json:"fingerprint"`
		Proof       string `json:"proof"`
	}{a.ident.fingerprint, identityProof(a.key, n[0], a.ident.fingerprint)})
}

// newTLSServer is one of the two doors: TLS 1.3 only, HTTP/1.1 only (the Java clients speak 1.1), no write timeout (a stream is
// long), and no error log: the server's own text holds a client address and a Go network error.
func newTLSServer(addr string, h http.Handler, id *identity) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          log.New(io.Discard, "", 0),
		TLSNextProto:      map[string]func(*http.Server, *tls.Conn, http.Handler){}, // non-nil and empty: Go adds no h2
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{id.cert},
			MinVersion:   tls.VersionTLS13,
			NextProtos:   []string{"http/1.1"},
		},
	}
}

// engineDoor passes eight paths of the engine and nothing else (WIRE-S4 section 1): health, metrics and the model list, the chat call, the call that
// makes a picture, the two calls of a pooling engine, embeddings and rerank, and the call that writes down a sound file. Both modes use it.
var engineDoor = map[string]bool{"GET /health": true, "GET /metrics": true, "GET /v1/models": true, "POST /v1/chat/completions": true, "POST /v1/images/generations": true,
	"POST /v1/embeddings": true, "POST /v1/rerank": true, "POST /v1/audio/transcriptions": true}

// newEngineProxy is the engine's door, behind TLS or plain (runPlain). The Authorization header passes untouched (the engine checks its own key); no
// X-Forwarded-* is added, so the engine never sees a client address; the stream is flushed at once; an upstream error is a 502
// with no text (Go's would hold a network error).
func newEngineProxy(upstream string) http.Handler {
	target := &url.URL{Scheme: "http", Host: upstream}
	p := &httputil.ReverseProxy{
		Rewrite:       func(r *httputil.ProxyRequest) { r.SetURL(target) },
		FlushInterval: -1,
		ErrorLog:      log.New(io.Discard, "", 0), // a cut stream after the first byte would log a Go network error
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !engineDoor[r.Method+" "+r.URL.Path] {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		p.ServeHTTP(w, r)
	})
}

// runTLS runs both doors until ctx ends, then stops them as the plain agent stops (SIGTERM, five seconds). An error of either
// door ends both.
func runTLS(ctx context.Context, c config, a *Agent, l *log.Logger) error {
	id, err := newIdentity(time.Now())
	if err != nil {
		return err
	}
	a.ident = id
	l.Printf("identity ready fingerprint=%s", id.fingerprint[:12])
	servers := []*http.Server{
		newTLSServer(c.listen, a, id),
		newTLSServer(c.engineTLS, newEngineProxy(net.JoinHostPort(c.bind, enginePort)), id),
	}
	errs := make(chan error, len(servers))
	for _, s := range servers {
		l.Printf("listening on %s (TLS)", s.Addr)
		go func() { errs <- s.ListenAndServeTLS("", "") }()
	}
	var first error
	select {
	case <-ctx.Done():
	case first = <-errs:
	}
	down, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, s := range servers {
		s.Shutdown(down)
	}
	if errors.Is(first, http.ErrServerClosed) {
		return nil
	}
	return first
}
