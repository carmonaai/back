package main

// The tests of TLS mode (MS-42): the configuration, the identity, the certificate, the engine door. Every key, nonce and
// address is a placeholder; the golden vector in testdata/agent-identity.json was made with openssl, not with this code.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ---- the configuration ----

func tlsEnv(t *testing.T, over map[string]string) func(string) string {
	t.Helper()
	m := map[string]string{"AGENT_TLS": "1", "AGENT_ENGINE_TLS_LISTEN": "0.0.0.0:7871", "AGENT_ENGINE_BIND": "127.0.0.1"}
	for k, v := range over {
		m[k] = v
	}
	return cfgEnv(t, m)
}

func TestKeyFromEnvAndFileWins(t *testing.T) {
	envKey, fileKey := strings.Repeat("e", 43), strings.Repeat("k", 43) // cfgEnv writes a file with 43 "k"
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_KEY_FILE": unset, "AGENT_KEY": envKey}))
	if err != nil || c.key != envKey {
		t.Errorf("env key alone: %q %v", c.key, err)
	}
	c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_KEY": envKey}))
	if err != nil || c.key != fileKey {
		t.Errorf("the file must win over the env: %q %v", c.key, err)
	}
	// both bad shapes are refused naming only their own variable, never the value
	_, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_KEY_FILE": unset, "AGENT_KEY": "CANARY-too-short"}))
	if err == nil || !strings.HasPrefix(err.Error(), "AGENT_KEY ") || strings.Contains(err.Error(), "CANARY") {
		t.Errorf("a bad AGENT_KEY: %v", err)
	}
	_, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_KEY_FILE": "/CANARY/none", "AGENT_KEY": envKey}))
	if err == nil || !strings.HasPrefix(err.Error(), "AGENT_KEY_FILE ") || strings.Contains(err.Error(), "CANARY") {
		t.Errorf("a bad file with a good env key must still be refused: %v", err)
	}
	bad := filepath.Join(t.TempDir(), "k")
	os.WriteFile(bad, []byte("CANARY-short\n"), 0o600)
	_, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_KEY_FILE": bad, "AGENT_KEY": envKey}))
	if err == nil || !strings.HasPrefix(err.Error(), "AGENT_KEY_FILE ") || strings.Contains(err.Error(), "CANARY") {
		t.Errorf("a short file with a good env key must still be refused: %v", err)
	}
}

func TestTLSHalfSetIsRefused(t *testing.T) {
	for _, c := range []struct{ name, variable, value string }{
		{"TLS without the engine listen", "AGENT_ENGINE_TLS_LISTEN", unset},
		{"engine listen shape", "AGENT_ENGINE_TLS_LISTEN", "CANARY"},
		{"engine listen without a host", "AGENT_ENGINE_TLS_LISTEN", ":7871"},
		{"engine listen on the agent's port", "AGENT_ENGINE_TLS_LISTEN", "0.0.0.0:7870"},
		{"engine listen port 0", "AGENT_ENGINE_TLS_LISTEN", "0.0.0.0:0"},
		{"TLS word", "AGENT_TLS", "true"},
		{"TLS word 0", "AGENT_TLS", "0"},
	} {
		t.Run(c.name, func(t *testing.T) { refused(t, c.variable, tlsEnv(t, map[string]string{c.variable: c.value})) })
	}
	// the engine door without TLS is a mistake, not a mode
	refused(t, "AGENT_ENGINE_TLS_LISTEN", cfgEnv(t, map[string]string{"AGENT_ENGINE_TLS_LISTEN": "0.0.0.0:7871"}))
	refused(t, "AGENT_ENGINE_TLS_LISTEN", cfgEnv(t, map[string]string{"AGENT_TLS": "", "AGENT_ENGINE_TLS_LISTEN": "0.0.0.0:7871"}))

	c, err := loadConfig(tlsEnv(t, nil))
	if err != nil || !c.tls || c.engineTLS != "0.0.0.0:7871" {
		t.Errorf("a good TLS environment: %+v %v", c, err)
	}
	if c, err = loadConfig(cfgEnv(t, nil)); err != nil || c.tls || c.engineTLS != "" {
		t.Errorf("the desktop environment must stay plain: %+v %v", c, err)
	}
}

func TestEnginePortIsLoopbackOnly(t *testing.T) {
	for _, bind := range []string{"0.0.0.0", "::", "192.0.2.10", "10.0.0.5", "2001:db8::1", "CANARY"} {
		t.Run(bind, func(t *testing.T) {
			refused(t, "AGENT_ENGINE_BIND", tlsEnv(t, map[string]string{"AGENT_ENGINE_BIND": bind}))
		})
	}
	for _, bind := range []string{"127.0.0.1", "::1"} {
		if _, err := loadConfig(tlsEnv(t, map[string]string{"AGENT_ENGINE_BIND": bind})); err != nil {
			t.Errorf("loopback %s refused: %v", bind, err)
		}
	}
	if _, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_ENGINE_BIND": "192.0.2.10"})); err != nil { // the desktop path is untouched
		t.Errorf("the plain mode must still accept a LAN address: %v", err)
	}
}

// ---- the identity ----

type identityVector struct{ Key, Nonce, Fingerprint, Proof string }

func loadVector(t *testing.T) identityVector {
	t.Helper()
	b, err := os.ReadFile("testdata/agent-identity.json")
	if err != nil {
		t.Fatal(err)
	}
	var v identityVector
	if err := json.Unmarshal(b, &v); err != nil || v.Key == "" || v.Nonce == "" || v.Fingerprint == "" || v.Proof == "" {
		t.Fatalf("the golden vector is incomplete: %+v %v", v, err)
	}
	return v
}

// idAgent is an agent in TLS mode whose identity says the given fingerprint (no certificate: these tests do not handshake).
func idAgent(key, fingerprint string) *Agent {
	a := newAgent(key, []string{testImage}, newFake(), log.New(io.Discard, "", 0))
	a.ident = &identity{fingerprint: fingerprint}
	return a
}

func TestIdentityGoldenVector(t *testing.T) {
	v := loadVector(t)
	if got := identityProof(v.Key, v.Nonce, v.Fingerprint); got != v.Proof {
		t.Errorf("identityProof = %s, want the openssl value %s", got, v.Proof)
	}
	code, body := callAgent(idAgent(v.Key, v.Fingerprint), "GET", "/v1/identity?nonce="+v.Nonce, "", "") // no Authorization header
	want := `{"fingerprint":"` + v.Fingerprint + `","proof":"` + v.Proof + `"}`
	if code != 200 || body != want {
		t.Errorf("GET /v1/identity: %d %s, want 200 %s", code, body, want)
	}
}

func TestIdentityRefusesBadNonce(t *testing.T) {
	v := loadVector(t)
	a := idAgent(v.Key, v.Fingerprint)
	for name, q := range map[string]string{
		"63 characters": "nonce=" + v.Nonce[:63], "65 characters": "nonce=" + v.Nonce + "0", "upper case": "nonce=" + strings.ToUpper(v.Nonce),
		"missing": "", "empty": "nonce=", "not hex": "nonce=" + strings.Repeat("g", 64), "twice": "nonce=" + v.Nonce + "&nonce=" + v.Nonce,
		"a space at the end": "nonce=" + v.Nonce + "%20",
	} {
		code, body := callAgent(a, "GET", "/v1/identity?"+q, "", "")
		if code != 400 || body != `{"code":"invalid_request"}` {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}
}

func TestIdentityNeedsNoBearerAndIsA404InPlainMode(t *testing.T) {
	v := loadVector(t)
	plain := newTestAgent(newFake()) // no identity: the desktop path
	if code, _ := callAgent(plain, "GET", "/v1/identity?nonce="+v.Nonce, "", ""); code != 401 {
		t.Errorf("plain mode without a bearer: %d, want 401 like any route", code)
	}
	if code, body := callAgent(plain, "GET", "/v1/identity?nonce="+v.Nonce, "", agentKey); code != 404 || body != `{"code":"not_found"}` {
		t.Errorf("plain mode with the bearer: %d %s, want the 404 of an unknown path", code, body)
	}
	tlsAgent := idAgent(agentKey, v.Fingerprint)
	if code, _ := callAgent(tlsAgent, "GET", "/v1/identity?nonce="+v.Nonce, "", ""); code != 200 {
		t.Errorf("TLS mode without a bearer: %d, want 200", code)
	}
	if code, _ := callAgent(tlsAgent, "POST", "/v1/identity?nonce="+v.Nonce, "", ""); code != 401 {
		t.Errorf("POST on the identity path is not the identity call: %d, want 401", code)
	}
}

// ---- the certificate, through a real handshake ----

// serveTLS runs h behind the agent's TLS server on 127.0.0.1:0 and returns the address.
func serveTLS(t *testing.T, h http.Handler, id *identity) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := newTLSServer(ln.Addr().String(), h, id)
	go srv.ServeTLS(ln, "", "")
	t.Cleanup(func() { srv.Close() })
	return ln.Addr().String()
}

func insecureClient() *http.Client { // test code: it takes any certificate, like the backend's capture-only call
	return &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, ForceAttemptHTTP2: true}} // it offers h2: the door must still answer 1.1
}

func TestCertIsP256ThroughTLS13NoSAN(t *testing.T) {
	id, err := newIdentity(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	a := newTestAgent(newFake())
	a.ident = id
	addr := serveTLS(t, a, id)

	conn, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	st := conn.ConnectionState()
	leaf := st.PeerCertificates[0]
	if st.Version != tls.VersionTLS13 {
		t.Errorf("version %x, want TLS 1.3", st.Version)
	}
	if pk, ok := leaf.PublicKey.(*ecdsa.PublicKey); !ok || pk.Curve != elliptic.P256() {
		t.Errorf("the leaf key is %T, want ECDSA P-256", leaf.PublicKey)
	}
	if len(leaf.DNSNames)+len(leaf.IPAddresses)+len(leaf.EmailAddresses)+len(leaf.URIs) != 0 {
		t.Errorf("the leaf has a SAN: %v %v %v %v", leaf.DNSNames, leaf.IPAddresses, leaf.EmailAddresses, leaf.URIs)
	}
	sum := sha256.Sum256(leaf.Raw)
	if got := hex.EncodeToString(sum[:]); got != id.fingerprint {
		t.Errorf("fingerprint %s, the leaf hashes to %s", id.fingerprint, got)
	}
	// the same fingerprint over HTTP, and the proof of the agent key
	nonce := strings.Repeat("ab", 32)
	res, err := insecureClient().Get("https://" + addr + "/v1/identity?nonce=" + nonce)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var got struct{ Fingerprint, Proof string }
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil || got.Fingerprint != id.fingerprint || got.Proof != identityProof(agentKey, nonce, id.fingerprint) {
		t.Errorf("identity answer %+v %v", got, err)
	}
	if res.ProtoMajor != 1 {
		t.Errorf("the door speaks %s, want HTTP/1.1 (the Java clients speak 1.1)", res.Proto)
	}

	// the certificate's own facts
	now := time.Now()
	if leaf.Subject.CommonName != "carmona-agent" || leaf.KeyUsage != x509.KeyUsageDigitalSignature || len(leaf.ExtKeyUsage) != 1 || leaf.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Errorf("subject %q key usage %v ext %v", leaf.Subject.CommonName, leaf.KeyUsage, leaf.ExtKeyUsage)
	}
	if d := now.Sub(leaf.NotBefore); d < 59*time.Minute || d > 61*time.Minute {
		t.Errorf("NotBefore is %v before now, want 1 h", d)
	}
	if d := leaf.NotAfter.Sub(now); d < 7*24*time.Hour-time.Minute || d > 7*24*time.Hour+time.Minute {
		t.Errorf("NotAfter is %v after now, want 7 days", d)
	}

	// a client that offers only TLS 1.2 gets a handshake failure, never an answer
	if c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true, MaxVersion: tls.VersionTLS12}); err == nil {
		c.Close()
		t.Error("a TLS 1.2 client was served")
	}
}

func TestPlainHTTPOnTheTLSPortGetsNoRoute(t *testing.T) {
	id, _ := newIdentity(time.Now())
	hit := false
	addr := serveTLS(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }), id)
	res, err := http.Get("http://" + addr + "/v1/identity?nonce=" + strings.Repeat("ab", 32))
	if err == nil {
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 400 || strings.Contains(string(body), "fingerprint") { // Go's server answers a fixed 400 line to http on a TLS port
			t.Errorf("plain http: %d %s", res.StatusCode, body)
		}
	}
	if hit {
		t.Error("the handler was reached over plain http")
	}
}

func TestTwoStartsMakeTwoCerts(t *testing.T) {
	now := time.Now()
	a, err1 := newIdentity(now)
	b, err2 := newIdentity(now)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	if a.fingerprint == b.fingerprint || len(a.fingerprint) != 64 {
		t.Errorf("two starts, fingerprints %s and %s", a.fingerprint, b.fingerprint)
	}
	ca, _ := x509.ParseCertificate(a.cert.Certificate[0])
	cb, _ := x509.ParseCertificate(b.cert.Certificate[0])
	if ca.SerialNumber.Cmp(cb.SerialNumber) == 0 || ca.SerialNumber.BitLen() < 100 {
		t.Errorf("serials %v and %v", ca.SerialNumber, cb.SerialNumber)
	}
}

func TestOtherRoutesStillNeedTheBearerOverTLS(t *testing.T) {
	id, _ := newIdentity(time.Now())
	a := newTestAgent(newFake())
	a.ident = id
	addr := serveTLS(t, a, id)
	for _, c := range []struct {
		name, bearer string
		want         int
	}{{"no bearer", "", 401}, {"a wrong bearer", "Bearer " + strings.Repeat("x", len(agentKey)), 401}, {"the bearer", "Bearer " + agentKey, 200}} {
		req, _ := http.NewRequest("GET", "https://"+addr+"/v1/status", nil)
		if c.bearer != "" {
			req.Header.Set("Authorization", c.bearer)
		}
		res, err := insecureClient().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: %d, want %d", c.name, res.StatusCode, c.want)
		}
	}
}

// ---- the engine door ----

// upstream is a fake engine; it records "METHOD path" and the headers of each request it gets.
type upstream struct {
	*httptest.Server
	hits    atomic.Int32
	headers atomic.Value // http.Header of the last request
}

func newUpstream(t *testing.T, h http.HandlerFunc) *upstream {
	t.Helper()
	u := &upstream{}
	u.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.hits.Add(1)
		u.headers.Store(r.Header.Clone())
		if h != nil {
			h(w, r)
		}
	}))
	t.Cleanup(u.Close)
	return u
}

func (u *upstream) proxy(t *testing.T) *httptest.Server {
	t.Helper()
	p := httptest.NewServer(newEngineProxy(u.Listener.Addr().String()))
	t.Cleanup(p.Close)
	return p
}

func TestProxyStreamsBeforeTheUpstreamEnds(t *testing.T) {
	var late atomic.Bool
	release := make(chan struct{})
	u := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "20") // a known length: only FlushInterval makes the proxy pass the first chunk at once
		io.WriteString(w, "chunk-one\n")
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-time.After(2 * time.Second):
			late.Store(true)
		}
		io.WriteString(w, "chunk-two\n")
	})
	res, err := http.Post(u.proxy(t).URL+"/v1/chat/completions", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	first := make([]byte, 10)
	if _, err := io.ReadFull(res.Body, first); err != nil || string(first) != "chunk-one\n" {
		t.Fatalf("first chunk %q %v", first, err)
	}
	close(release)
	rest, _ := io.ReadAll(res.Body)
	if late.Load() {
		t.Error("the first chunk reached the client only after the upstream gave up waiting: the proxy buffers")
	}
	if string(rest) != "chunk-two\n" {
		t.Errorf("rest %q", rest)
	}
}

func TestProxyAllowList(t *testing.T) {
	u := newUpstream(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "engine says "+r.URL.Path) })
	p := u.proxy(t)
	do := func(method, path string) (int, string) {
		req, _ := http.NewRequest(method, p.URL+path, strings.NewReader("{}"))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	for _, c := range []struct{ method, path string }{{"GET", "/health"}, {"GET", "/metrics"}, {"GET", "/v1/models"}, {"POST", "/v1/chat/completions"}, {"POST", "/v1/images/generations"}, {"POST", "/v1/audio/transcriptions"}, {"GET", "/metrics?x=1"}} {
		if code, body := do(c.method, c.path); code != 200 || !strings.HasPrefix(body, "engine says /") {
			t.Errorf("%s %s: %d %q, want the engine's answer", c.method, c.path, code, body)
		}
	}
	passed := u.hits.Load()
	for _, c := range []struct{ method, path string }{
		{"POST", "/v1/completions"}, {"GET", "/props"}, {"DELETE", "/v1/models"}, {"POST", "/v1/models"}, {"POST", "/health"},
		{"GET", "/v1/chat/completions"}, {"GET", "/v1/models/"}, {"GET", "/"}, {"GET", "/health/../props"}, {"POST", "/v1/engine/x"}, {"GET", "/v1/status"},
		{"POST", "/v1/images/edits"}, {"POST", "/v1/run"}, {"GET", "/v1/images/generations"},
	} {
		if code, body := do(c.method, c.path); code != 404 || body != "" {
			t.Errorf("%s %s: %d %q, want 404 with no body", c.method, c.path, code, body)
		}
	}
	if u.hits.Load() != passed {
		t.Errorf("%d refused requests reached the engine", u.hits.Load()-passed)
	}
}

func TestProxyKeepsAuthorizationAndAddsNoClientAddress(t *testing.T) {
	u := newUpstream(t, nil)
	req, _ := http.NewRequest("POST", u.proxy(t).URL+"/v1/chat/completions", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer engine-key-placeholder")
	req.Header.Set("X-Forwarded-For", "203.0.113.9") // a client may claim anything; the engine must never see it
	req.Header.Set("Forwarded", "for=203.0.113.9")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	h := u.headers.Load().(http.Header)
	if h.Get("Authorization") != "Bearer engine-key-placeholder" {
		t.Errorf("Authorization at the engine: %q", h.Get("Authorization"))
	}
	for _, name := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "Forwarded"} {
		if h.Get(name) != "" {
			t.Errorf("%s reached the engine: %q", name, h.Get(name))
		}
	}
}

func TestProxyUpstreamErrorIs502WithNoText(t *testing.T) {
	var std syncBuf // Go's proxy logs the network error to the standard logger unless it is told not to
	log.SetOutput(&std)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	u := newUpstream(t, nil)
	p := u.proxy(t)
	u.Close() // the engine is gone
	res, err := http.Get(p.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if b, _ := io.ReadAll(res.Body); res.StatusCode != 502 || len(b) != 0 {
		t.Errorf("%d %q, want 502 and no body", res.StatusCode, b)
	}
	if std.String() != "" {
		t.Errorf("the proxy logged %q", std.String())
	}
}

func TestProxyStreamCutMidBodyLogsNothing(t *testing.T) {
	var std syncBuf // after the first byte the ErrorHandler is not called: Go's proxy writes "read error during body copy" to the ErrorLog
	log.SetOutput(&std)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	// 4 of 100 bytes: Go's server reads the request, answers, and closes the connection because the handler returned short.
	// Not a reset from a hijacked connection: the proxy writes the request body after its headers, and a reset that lands
	// first fails that write, so the proxy answers 502 and nothing is cut.
	u := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "abcd")
	})
	res, err := http.Post(u.proxy(t).URL+"/v1/chat/completions", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if b, err := io.ReadAll(res.Body); res.StatusCode != 200 || string(b) != "abcd" || err == nil {
		t.Fatalf("the stream was not cut mid body: %d %q %v", res.StatusCode, b, err)
	}
	if std.String() != "" {
		t.Errorf("the proxy logged %q", std.String())
	}
}

// ---- the log ----

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func TestLogsHoldNoSecret(t *testing.T) {
	var buf, std syncBuf // std: the standard logger, where an http.Server without its own ErrorLog writes handshake errors
	log.SetOutput(&std)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	l := log.New(&buf, "", 0)
	c := config{listen: freeAddr(t), engineTLS: freeAddr(t), bind: "127.0.0.1", key: agentKey, tls: true}
	a := newAgent(c.key, []string{testImage}, newFake(), l)
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runTLS(ctx, c, a, l) }()
	eventually(t, "the doors", func() bool {
		x, err := net.Dial("tcp", c.engineTLS)
		if err == nil {
			x.Close()
		}
		return err == nil
	})

	nonce := strings.Repeat("cd", 32)
	var id struct{ Fingerprint, Proof string }
	res, err := insecureClient().Get("https://" + c.listen + "/v1/identity?nonce=" + nonce)
	if err != nil {
		t.Fatal(err)
	}
	json.NewDecoder(res.Body).Decode(&id)
	res.Body.Close()
	if id.Fingerprint == "" || id.Proof == "" {
		t.Fatalf("no identity answer: %+v", id)
	}
	// every way a request can go wrong or right: bad nonce, wrong bearer, the bearer, the engine door with the engine down, plain http, TLS 1.2
	for _, req := range []struct{ url, auth string }{
		{c.listen + "/v1/identity?nonce=CANARY-bad-nonce", ""}, {c.listen + "/v1/status", "Bearer CANARY-wrong-bearer"}, {c.listen + "/v1/status", "Bearer " + agentKey},
		{c.engineTLS + "/v1/chat/completions", "Bearer CANARY-engine-key"}, {c.engineTLS + "/health", ""},
	} {
		r, _ := http.NewRequest("GET", "https://"+req.url, nil)
		if req.auth != "" {
			r.Header.Set("Authorization", req.auth)
		}
		if res, err := insecureClient().Do(r); err == nil {
			res.Body.Close()
		}
	}
	if res, err := http.Get("http://" + c.listen + "/v1/status"); err == nil {
		res.Body.Close()
	}
	if x, err := tls.Dial("tcp", c.listen, &tls.Config{InsecureSkipVerify: true, MaxVersion: tls.VersionTLS12}); err == nil {
		x.Close()
	}

	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("runTLS ended with %v after a clean stop", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the doors did not stop")
	}
	if std.String() != "" {
		t.Errorf("the standard logger holds %q", std.String())
	}
	out := buf.String()
	if !strings.Contains(out, "identity ready fingerprint="+id.Fingerprint[:12]+"\n") {
		t.Errorf("the log lacks the identity line:\n%s", out)
	}
	for name, secret := range map[string]string{"agent key": agentKey, "nonce": nonce, "proof": id.Proof, "full fingerprint": id.Fingerprint, "a bearer": "Bearer", "a canary": "CANARY", "tls error": "handshake"} {
		if strings.Contains(out, secret) {
			t.Errorf("the log holds %s (%q):\n%s", name, secret, out)
		}
	}
}

func TestDoorSpeaksHTTP11Only(t *testing.T) {
	id, err := newIdentity(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	addr := serveTLS(t, newTestAgent(newFake()), id)
	if c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true, NextProtos: []string{"h2"}}); err == nil {
		c.Close()
		t.Error("a client that offers only h2 got a handshake")
	}
	c, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true, NextProtos: []string{"h2", "http/1.1"}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if p := c.ConnectionState().NegotiatedProtocol; p != "http/1.1" {
		t.Errorf("negotiated %q, want http/1.1", p)
	}
}
