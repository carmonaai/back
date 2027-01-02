package main

// The plain mode's engine door: on a machine of one's own the engine is published on loopback only and the agent serves its
// port with the list of TLS mode in front, without TLS. The fake engine listens where the real one does, 127.0.0.1:8000.

import (
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlainModePublishesTheEngineOnLoopbackAndServesItsPort(t *testing.T) {
	for _, c := range []struct{ bind, door, publish string }{
		{"192.0.2.10", "192.0.2.10:8000", "127.0.0.1"},
		{"2001:db8::1", "[2001:db8::1]:8000", "127.0.0.1"},
		{"127.0.0.1", "", "127.0.0.1"}, // the network does not reach it already: nothing to put in front
		{"::1", "", "::1"},
	} {
		got, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_ENGINE_BIND": c.bind}))
		if err != nil || got.door != c.door || got.bind != c.publish {
			t.Errorf("bind %s: door %q publish %q %v, want %q %q", c.bind, got.door, got.bind, err, c.door, c.publish)
		}
	}
	if got, err := loadConfig(tlsEnv(t, nil)); err != nil || got.door != "" { // TLS mode has its own door
		t.Errorf("TLS mode: door %q %v", got.door, err)
	}
}

// On the host's network no -p keeps the API to one address: AGENT_LISTEN has to do it.
func TestPlainDoorRefusesAnAPIOnEveryInterface(t *testing.T) {
	refused(t, "AGENT_LISTEN", cfgEnv(t, map[string]string{"AGENT_LISTEN": "0.0.0.0:7870"}))
	if _, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_LISTEN": "0.0.0.0:7870", "AGENT_ENGINE_BIND": "127.0.0.1"})); err != nil {
		t.Errorf("without a door the listen address is as before: %v", err)
	}
}

// fakeEngine listens where the door looks for the engine. The tests run in a build stage with a network of its own, so the port is free.
func fakeEngine(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:"+enginePort)
	if err != nil {
		t.Fatal(err)
	}
	serveOn(t, ln, h)
}

func serveOn(t *testing.T, ln net.Listener, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	s := &httptest.Server{Listener: ln, Config: &http.Server{Handler: h}}
	s.Start()
	t.Cleanup(s.Close)
	return s
}

// plainAgent runs the plain mode with its door on door and returns the address of its API; the end of the test stops it.
func plainAgent(t *testing.T, door string) string {
	t.Helper()
	c := config{listen: freeAddr(t), bind: "127.0.0.1", door: door}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runPlain(ctx, c, newTestAgent(newFake()), log.New(io.Discard, "", 0)) }()
	t.Cleanup(func() {
		stop()
		if err := <-done; err != nil {
			t.Errorf("the plain mode ended with %v", err)
		}
	})
	eventually(t, "the API", func() bool {
		x, err := net.Dial("tcp", c.listen)
		if err == nil {
			x.Close()
		}
		return err == nil
	})
	return c.listen
}

// ask is one request on a connection of its own; status 0 is no answer.
func ask(method, url, bearer string) (int, string) {
	req, err := http.NewRequest(method, url, strings.NewReader("{}"))
	if err != nil {
		return 0, err.Error()
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestPlainDoorClosesTheEnginesControlRoutes(t *testing.T) {
	var hits atomic.Int32
	fakeEngine(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, "engine says "+r.URL.Path)
	})
	door := freeAddr(t)
	plainAgent(t, door)
	for _, c := range []struct{ method, path string }{{"POST", "/v1/chat/completions"}, {"POST", "/v1/images/generations"}, {"POST", "/v1/audio/transcriptions"}, {"GET", "/v1/models"}, {"GET", "/health"}, {"GET", "/metrics"}} {
		if code, body := ask(c.method, "http://"+door+c.path, ""); code != 200 || body != "engine says "+c.path {
			t.Errorf("%s %s: %d %q, want the engine's answer", c.method, c.path, code, body)
		}
	}
	passed := hits.Load()
	for _, c := range []struct{ method, path string }{
		{"POST", "/pause"}, {"POST", "/abort_requests"}, {"POST", "/resume"}, {"POST", "/update_weights"}, {"POST", "/invocations"}, {"GET", "/no-such-route"},
		{"POST", "/v1/images/edits"}, {"POST", "/v1/run"}, {"GET", "/v1/images/generations"},
	} {
		if code, body := ask(c.method, "http://"+door+c.path, ""); code != 404 || body != "" {
			t.Errorf("%s %s: %d %q, want the agent's 404", c.method, c.path, code, body)
		}
	}
	if hits.Load() != passed {
		t.Errorf("%d refused requests reached the engine", hits.Load()-passed)
	}
}

func TestPlainDoorStreamsAndAHangUpStopsTheEngine(t *testing.T) {
	gone := make(chan struct{})
	fakeEngine(t, func(w http.ResponseWriter, r *http.Request) {
		io.ReadAll(r.Body)                      // Go's server watches for the hang-up only once the body is read
		w.Header().Set("Content-Length", "100") // a known length: only a flush at once passes the first chunk on
		io.WriteString(w, "chunk-one\n")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			close(gone)
		case <-time.After(10 * time.Second):
		}
	})
	door := freeAddr(t)
	plainAgent(t, door)
	ctx, hangUp := context.WithTimeout(context.Background(), 5*time.Second)
	defer hangUp()
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://"+door+"/v1/chat/completions", strings.NewReader("{}"))
	res, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	first := make([]byte, 10)
	if _, err := io.ReadFull(res.Body, first); err != nil || string(first) != "chunk-one\n" {
		t.Fatalf("the first chunk did not come while the engine still streams: %q %v", first, err)
	}
	hangUp()
	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Error("the engine still works for a client that hung up")
	}
}

// An engine that an older agent started was published on the door's own address: it serves on until it is stopped, and the agent runs.
func TestPlainDoorWaitsForThePortOfAnOlderEngine(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	door := ln.Addr().String()
	old := serveOn(t, ln, func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "old engine") })
	api := plainAgent(t, door)
	if code, body := ask("GET", "http://"+api+"/v1/status", agentKey); code != 200 {
		t.Errorf("the API while the port is taken: %d %s", code, body)
	}
	if code, body := ask("POST", "http://"+door+"/pause", ""); code != 200 || body != "old engine" {
		t.Errorf("the older engine must still serve: %d %q", code, body)
	}
	old.Close()
	eventually(t, "the door on the freed port", func() bool {
		code, _ := ask("POST", "http://"+door+"/pause", "")
		return code == 404
	})
}

// Without --network host the machine's address is no address of the agent's: no engine could be reached, so the agent does not start.
func TestPlainDoorOnAnAddressThatIsNotTheMachinesStopsTheAgent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c := config{listen: freeAddr(t), bind: "127.0.0.1", door: "192.0.2.1:8000"}
	err := runPlain(ctx, c, newTestAgent(newFake()), log.New(io.Discard, "", 0))
	if err == nil || !strings.Contains(err.Error(), "AGENT_ENGINE_BIND") || !strings.Contains(err.Error(), "--network host") {
		t.Errorf("runPlain: %v", err)
	}
}
