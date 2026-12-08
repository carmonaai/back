package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The tests of the allow list (PLAN 3.6, 3.7). All values are placeholders: examples use the documentation range.

const testImage = "vllm/vllm-openai:v0.30.0@sha256:8a69ffad015f138d7170c4ddc429e230a3bc1c1719f67e14324749df200a4b90"
const testKey = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG" // 43 characters, like a derived engine key

type golden struct {
	Image     string
	EngineKey string
	Recipes   []struct {
		Name string
		Args []string
	}
	Refusals []struct {
		Name   string
		Image  string
		Args   []string
		Env    map[string]string
		Status int
		Code   string
		Flag   string
	}
}

func loadGolden(t *testing.T) golden {
	t.Helper()
	b, err := os.ReadFile("testdata/agent-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGoldenRecipesAreAccepted(t *testing.T) {
	g := loadGolden(t)
	if len(g.Recipes) < 3 {
		t.Fatalf("the golden file must hold recipes A, R and T, it holds %d", len(g.Recipes))
	}
	for _, r := range g.Recipes {
		got := validate([]string{g.Image}, request{Image: g.Image, Args: r.Args, Env: map[string]string{"VLLM_API_KEY": g.EngineKey}})
		if got != nil {
			t.Errorf("recipe %s refused: %+v", r.Name, *got)
		}
	}
}

func TestGoldenRefusalsAreRefusedWithTheirCode(t *testing.T) {
	g := loadGolden(t)
	if len(g.Refusals) < 9 {
		t.Fatalf("the golden file must hold the nine refusals of PLAN 3.7, it holds %d", len(g.Refusals))
	}
	for _, r := range g.Refusals {
		got := validate([]string{g.Image}, request{Image: r.Image, Args: r.Args, Env: r.Env})
		if got == nil {
			t.Errorf("%s: accepted", r.Name)
			continue
		}
		if got.status != r.Status || got.code != r.Code || got.flag != r.Flag {
			t.Errorf("%s: got %d %s %q, want %d %s %q", r.Name, got.status, got.code, got.flag, r.Status, r.Code, r.Flag)
		}
	}
}

// good is a valid argument list; the rule tables change one thing at a time.
func good() []string {
	return []string{"org/model", "--revision", strings.Repeat("a", 40), "--served-model-name", "org-1/example",
		"--host", "0.0.0.0", "--port", "8000"}
}

func with(extra ...string) []string { return append(good(), extra...) }

// without removes the flag and its value (n = 2) or the flag alone (n = 1).
func without(flag string, n int) []string {
	a := good()
	for i, s := range a {
		if s == flag {
			return append(a[:i:i], a[i+n:]...)
		}
	}
	return a
}

func replace(flag, value string) []string {
	a := good()
	for i, s := range a {
		if s == flag {
			a[i+1] = value
		}
	}
	return a
}

func accepts(args []string) *refusal {
	return validate([]string{testImage}, request{Image: testImage, Args: args, Env: map[string]string{"VLLM_API_KEY": testKey}})
}

func TestValidateEveryFlagRule(t *testing.T) {
	long := strings.Repeat("a", 128)
	rows := []struct {
		name string
		args []string
		flag string // "" = accepted
	}{
		{"the minimum", good(), ""},
		{"max-model-len low", with("--max-model-len", "256"), ""},
		{"max-model-len high", with("--max-model-len", "1048576"), ""},
		{"max-model-len below", with("--max-model-len", "255"), "--max-model-len"},
		{"max-model-len above", with("--max-model-len", "1048577"), "--max-model-len"},
		{"max-model-len leading zero", with("--max-model-len", "0256"), "--max-model-len"},
		{"max-model-len not a number", with("--max-model-len", "4k"), "--max-model-len"},
		{"max-model-len empty", with("--max-model-len", ""), "--max-model-len"},
		{"max-num-seqs low", with("--max-num-seqs", "1"), ""},
		{"max-num-seqs high", with("--max-num-seqs", "64"), ""},
		{"max-num-seqs zero", with("--max-num-seqs", "0"), "--max-num-seqs"},
		{"max-num-seqs above", with("--max-num-seqs", "65"), "--max-num-seqs"},
		{"max-num-queued-reqs low", with("--max-num-queued-reqs", "1"), ""},
		{"max-num-queued-reqs high", with("--max-num-queued-reqs", "64"), ""},
		{"max-num-queued-reqs zero", with("--max-num-queued-reqs", "0"), "--max-num-queued-reqs"},
		{"max-num-queued-reqs above", with("--max-num-queued-reqs", "65"), "--max-num-queued-reqs"},
		{"shutdown-timeout", with("--shutdown-timeout", "600"), ""},
		{"shutdown-timeout other", with("--shutdown-timeout", "599"), "--shutdown-timeout"},
		{"kv auto", with("--kv-cache-dtype", "auto"), ""},
		{"kv fp8", with("--kv-cache-dtype", "fp8"), ""},
		{"kv other", with("--kv-cache-dtype", "fp16"), "--kv-cache-dtype"},
		{"memory 0.1", with("--gpu-memory-utilization", "0.1"), ""},
		{"memory 0.10", with("--gpu-memory-utilization", "0.10"), ""},
		{"memory 0.98", with("--gpu-memory-utilization", "0.98"), ""},
		{"memory 0.78", with("--gpu-memory-utilization", "0.78"), ""},
		{"memory 0.09", with("--gpu-memory-utilization", "0.09"), "--gpu-memory-utilization"},
		{"memory 0.0", with("--gpu-memory-utilization", "0.0"), "--gpu-memory-utilization"},
		{"memory 0.99", with("--gpu-memory-utilization", "0.99"), "--gpu-memory-utilization"},
		{"memory 1", with("--gpu-memory-utilization", "1"), "--gpu-memory-utilization"},
		{"memory 0.123", with("--gpu-memory-utilization", "0.123"), "--gpu-memory-utilization"},
		{"memory .5", with("--gpu-memory-utilization", ".5"), "--gpu-memory-utilization"},
		{"scheduling priority", with("--scheduling-policy", "priority"), ""},
		{"scheduling other", with("--scheduling-policy", "fcfs"), "--scheduling-policy"},
		{"parser hermes", with("--tool-call-parser", "hermes"), ""},
		{"parser other", with("--tool-call-parser", "pythonic"), "--tool-call-parser"},
		{"tensor 2", with("--tensor-parallel-size", "2"), ""},
		{"tensor 8", with("--tensor-parallel-size", "8"), ""},
		{"tensor 1", with("--tensor-parallel-size", "1"), "--tensor-parallel-size"},
		{"tensor 9", with("--tensor-parallel-size", "9"), "--tensor-parallel-size"},
		{"the three switches", with("--enable-prompt-tokens-details", "--enable-per-request-metrics", "--enable-auto-tool-choice"), ""},
		{"a switch with a value", with("--enable-auto-tool-choice", "true"), "--enable-auto-tool-choice"},
		{"revision uppercase", replace("--revision", strings.Repeat("A", 40)), "--revision"},
		{"revision 39", replace("--revision", strings.Repeat("a", 39)), "--revision"},
		{"revision a branch", replace("--revision", "main"), "--revision"},
		{"served name 128", replace("--served-model-name", long), ""},
		{"served name 129", replace("--served-model-name", long+"a"), "--served-model-name"},
		{"served name with a space", replace("--served-model-name", "a b"), "--served-model-name"},
		{"served name with a semicolon", replace("--served-model-name", "a;b"), "--served-model-name"},
		{"host loopback", replace("--host", "127.0.0.1"), "--host"},
		{"host name", replace("--host", "localhost"), "--host"},
		{"port 8001", replace("--port", "8001"), "--port"},
		{"a repeated flag", with("--max-num-seqs", "4", "--max-num-seqs", "4"), "--max-num-seqs"},
		{"a repeated required flag", with("--host", "0.0.0.0"), "--host"},
		{"a value that starts with a dash", replace("--served-model-name", "-x"), "--served-model-name"},
		{"a flag taken as a value", replace("--served-model-name", "--host"), "--served-model-name"},
		{"a flag without its value", with("--max-num-seqs"), "--max-num-seqs"},
		{"missing revision", without("--revision", 2), "--revision"},
		{"missing served name", without("--served-model-name", 2), "--served-model-name"},
		{"missing host", without("--host", 2), "--host"},
		{"missing port", without("--port", 2), "--port"},
		{"a stray value is not echoed", with("--enable-auto-tool-choice", "stray"), "--enable-auto-tool-choice"},
		{"repository without a slash", append([]string{"model"}, good()[1:]...), "repository"},
		{"repository with two slashes", append([]string{"a/b/c"}, good()[1:]...), "repository"},
		{"repository that climbs", append([]string{"../x"}, good()[1:]...), "repository"},
		{"repository that starts with a dash", append([]string{"-a/b"}, good()[1:]...), "repository"},
		{"repository of 201 characters", append([]string{"a/" + strings.Repeat("b", 199)}, good()[1:]...), "repository"},
		{"repository of 200 characters", append([]string{"a/" + strings.Repeat("b", 198)}, good()[1:]...), ""},
		{"no arguments", nil, "repository"},
	}
	for _, r := range rows {
		got := accepts(r.args)
		switch {
		case r.flag == "" && got != nil:
			t.Errorf("%s: refused: %+v", r.name, *got)
		case r.flag != "" && got == nil:
			t.Errorf("%s: accepted", r.name)
		case r.flag != "" && (got.status != 422 || got.code != "argument_not_allowed" || got.flag != r.flag):
			t.Errorf("%s: got %d %s %q, want 422 argument_not_allowed %q", r.name, got.status, got.code, got.flag, r.flag)
		}
	}
}

func TestNeverAcceptedFlagsAreRefused(t *testing.T) {
	for _, c := range []struct {
		args []string
		flag string
	}{
		{with("--trust-remote-code"), "--trust-remote-code"},
		{with("--chat-template", "/etc/hostname"), "--chat-template"},
		{with("--chat-template=x"), "--chat-templatex"},
		{with("/etc/passwd"), "--port"}, // a path: named by the flag it follows, never echoed
		{with("-v", "/:/host"), "-v"},
		{with("--device", "/dev/sda"), "--device"},
		{with("--network", "host"), "--network"},
		{with("--privileged"), "--privileged"},
		{with("--api-key", "x"), "--api-key"},
		{with(strings.Repeat("-", 3) + strings.Repeat("a", 60)), strings.Repeat("-", 3) + strings.Repeat("a", 37)},
	} {
		got := accepts(c.args)
		if got == nil || got.code != "argument_not_allowed" || got.flag != c.flag {
			t.Errorf("%v: got %+v, want argument_not_allowed %q", c.args[len(good()):], got, c.flag)
		}
	}
}

func TestEnvAcceptsOnlyTheKeyName(t *testing.T) {
	check := func(env map[string]string, flag string) {
		t.Helper()
		got := validate([]string{testImage}, request{Image: testImage, Args: good(), Env: env})
		switch {
		case flag == "" && got != nil:
			t.Errorf("%v: refused: %+v", env, *got)
		case flag != "" && (got == nil || got.code != "argument_not_allowed" || got.flag != flag):
			t.Errorf("%v: got %+v, want argument_not_allowed %q", env, got, flag)
		}
	}
	check(map[string]string{"VLLM_API_KEY": testKey}, "")
	check(map[string]string{"VLLM_API_KEY": strings.Repeat("k", 16)}, "")
	check(map[string]string{"VLLM_API_KEY": strings.Repeat("k", 256)}, "")
	check(map[string]string{"VLLM_API_KEY": strings.Repeat("k", 15)}, "VLLM_API_KEY")
	check(map[string]string{"VLLM_API_KEY": strings.Repeat("k", 257)}, "VLLM_API_KEY")
	check(map[string]string{"VLLM_API_KEY": strings.Repeat("k", 15) + " "}, "VLLM_API_KEY")
	check(map[string]string{"VLLM_API_KEY": strings.Repeat("k", 15) + "é"}, "VLLM_API_KEY")
	check(map[string]string{}, "VLLM_API_KEY")
	check(nil, "VLLM_API_KEY")
	check(map[string]string{"VLLM_API_KEY": testKey, "HF_TOKEN": "x"}, "HF_TOKEN")
	check(map[string]string{"VLLM_API_KEY": testKey, "B": "x", "A": "x"}, "A") // the first by name, so the answer is the same every time
	long := strings.Repeat("N", 50) + "/ ?"
	got := validate([]string{testImage}, request{Image: testImage, Args: good(), Env: map[string]string{"VLLM_API_KEY": testKey, long: "x"}})
	if got == nil || got.flag != strings.Repeat("N", 40) {
		t.Errorf("a long env name is named by its first 40 safe characters, got %+v", got)
	}
}

func TestImageMustEqualAnAllowedEntry(t *testing.T) {
	other := "registry.example/engine@sha256:" + strings.Repeat("1", 64)
	allowed := []string{testImage, other}
	env := map[string]string{"VLLM_API_KEY": testKey}
	for _, c := range []struct {
		image string
		ok    bool
	}{
		{testImage, true},
		{other, true},
		{testImage + "x", false},
		{strings.Split(testImage, "@")[0], false}, // the tag without the digest
		{strings.ToUpper(testImage), false},
		{"", false},
	} {
		got := validate(allowed, request{Image: c.image, Args: good(), Env: env})
		if c.ok && got != nil {
			t.Errorf("%q refused: %+v", c.image, *got)
		}
		if !c.ok && (got == nil || got.status != 422 || got.code != "image_not_allowed" || got.flag != "") {
			t.Errorf("%q: got %+v, want 422 image_not_allowed", c.image, got)
		}
	}
	if got := validate(nil, request{Image: testImage, Args: good(), Env: env}); got == nil || got.code != "image_not_allowed" {
		t.Errorf("an empty allow list accepts nothing, got %+v", got)
	}
}

func TestIdPattern(t *testing.T) {
	for id, ok := range map[string]bool{
		"a": true, "0": true, "a-b": true, "0abc": true, strings.Repeat("a", 63): true, "00000000-0000-4000-8000-000000000001-1": true,
		strings.Repeat("a", 64): false, "": false, "-a": false, "A": false, "a_b": false, "a.b": false, "a b": false,
		"a/b": false, "../x": false, "a\n": false, "é": false,
	} {
		if validID(id) != ok {
			t.Errorf("validID(%q) = %v, want %v", id, !ok, ok)
		}
	}
}

// ---- the handlers, over an in-memory Docker ----

const agentKey = "agent-key-0123456789-0123456789-0123456789"

type fakeDocker struct {
	mu                                      sync.Mutex
	ctr                                     *Container
	spec                                    Spec
	ensured, creates, starts, stops, rmed   int
	entered                                 chan struct{} // one send per EnsureImage call
	gate                                    chan struct{} // EnsureImage waits for it to close (nil: no wait)
	ignoreCtx                               bool          // the wait goes on after the context ends, like a pull that finishes at the wrong moment
	ensureErr, createErr, startErr, findErr error
	findDelay                               time.Duration
	onCreate                                func()
	logs                                    []string
}

func newFake() *fakeDocker { return &fakeDocker{entered: make(chan struct{}, 32)} }

func (f *fakeDocker) EnsureImage(ctx context.Context, image string) error {
	f.mu.Lock()
	f.ensured++
	gate, ignore, err := f.gate, f.ignoreCtx, f.ensureErr
	f.mu.Unlock()
	f.entered <- struct{}{}
	if gate != nil {
		if ignore {
			<-gate
		} else {
			select {
			case <-gate:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	return err
}

func (f *fakeDocker) Create(ctx context.Context, s Spec) error {
	f.mu.Lock()
	f.creates++
	hook, err := f.onCreate, f.createErr
	if err == nil && f.ctr != nil {
		err = errors.New("name in use")
	}
	if err == nil {
		f.ctr, f.spec = &Container{ID: s.ID, Body: s.Body, State: "created"}, s
	}
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	return err
}

func (f *fakeDocker) Start(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.starts++
	if f.startErr != nil {
		return f.startErr
	}
	f.ctr.State = "running"
	return nil
}

func (f *fakeDocker) Find(ctx context.Context) (*Container, error) {
	f.mu.Lock()
	d, err, c := f.findDelay, f.findErr, f.ctr
	f.mu.Unlock()
	time.Sleep(d)
	if err != nil || c == nil {
		return nil, err
	}
	cp := *c
	return &cp, nil
}

func (f *fakeDocker) Logs(ctx context.Context, name string, n int) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.logs), nil
}

func (f *fakeDocker) Stop(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	if f.ctr != nil {
		f.ctr.State = "exited"
	}
	return nil
}

func (f *fakeDocker) Remove(ctx context.Context, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rmed++
	f.ctr = nil
	return nil
}

func (f *fakeDocker) container() *Container {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ctr
}

func (f *fakeDocker) count(p *int) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return *p
}

func (f *fakeDocker) setState(state string, exit int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ctr.State, f.ctr.ExitCode = state, exit
}

type syncBuf struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func newTestAgent(f *fakeDocker) *Agent {
	return newAgent(agentKey, []string{testImage}, f, log.New(io.Discard, "", 0))
}

func call(a *Agent, method, path, body, key string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		r.Header.Set("Authorization", "Bearer "+key)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w.Code, strings.TrimSpace(w.Body.String())
}

func put(a *Agent, id string, args []string) (int, string) {
	return call(a, "PUT", "/v1/engine/"+id, putBody(args, testKey), agentKey)
}

func putBody(args []string, key string) string {
	b, _ := json.Marshal(request{Image: testImage, Args: args, Env: map[string]string{keyEnv: key}})
	return string(b)
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func waitPhase(t *testing.T, a *Agent, id, phase string) {
	t.Helper()
	eventually(t, id+" to be "+phase, func() bool {
		_, body := call(a, "GET", "/v1/engine/"+id, "", agentKey)
		return strings.Contains(body, `"phase":"`+phase+`"`)
	})
}

func waitGone(t *testing.T, a *Agent, id string) {
	t.Helper()
	eventually(t, id+" to be gone", func() bool {
		code, _ := call(a, "GET", "/v1/engine/"+id, "", agentKey)
		return code == 404
	})
}

func wantCall(t *testing.T, what string, code int, body string, wantCode int, wantBody string) {
	t.Helper()
	if code != wantCode || body != wantBody {
		t.Errorf("%s: got %d %s, want %d %s", what, code, body, wantCode, wantBody)
	}
}

func TestAuthMissingWrongShortKeyIs401EmptyBody(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	for _, header := range []string{"", "Bearer ", "Bearer " + agentKey[:len(agentKey)-1], "Bearer " + agentKey + "x",
		"Bearer " + strings.Repeat("x", len(agentKey)), "Basic " + agentKey, agentKey} {
		for _, c := range [][2]string{{"GET", "/v1/status"}, {"PUT", "/v1/engine/e1"}, {"GET", "/v1/engine/e1"}, {"DELETE", "/v1/engine/e1"}, {"GET", "/nowhere"}} {
			r := httptest.NewRequest(c[0], c[1], strings.NewReader(putBody(good(), testKey)))
			if header != "" {
				r.Header.Set("Authorization", header)
			}
			w := httptest.NewRecorder()
			a.ServeHTTP(w, r)
			if w.Code != 401 || w.Body.Len() != 0 {
				t.Errorf("%s %s with %q: got %d %q, want 401 and an empty body", c[0], c[1], header, w.Code, w.Body.String())
			}
		}
	}
	if f.count(&f.ensured) != 0 || f.container() != nil {
		t.Error("a refused request reached Docker")
	}
	if code, _ := call(a, "GET", "/v1/status", "", agentKey); code != 200 {
		t.Errorf("the right key: got %d", code)
	}
}

func TestStatusListsImagesAndEngine(t *testing.T) {
	f := newFake()
	f.gate = make(chan struct{})
	a := newTestAgent(f)
	code, body := call(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "no engine", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":null}`)
	put(a, "e1", good())
	code, body = call(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "pulling", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":{"id":"e1","phase":"PULLING"}}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = call(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "running", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":{"id":"e1","phase":"RUNNING"}}`)
}

func TestStatusAnswersImagesFromTheAllowList(t *testing.T) {
	two := []string{"registry.example/a@sha256:" + strings.Repeat("1", 64), "registry.example/b@sha256:" + strings.Repeat("2", 64)}
	_, body := call(newAgent(agentKey, two, newFake(), log.New(io.Discard, "", 0)), "GET", "/v1/status", "", agentKey)
	if want := `{"version":"1","images":["` + two[0] + `","` + two[1] + `"],"engine":null}`; body != want {
		t.Errorf("got %s, want %s", body, want)
	}
	_, body = call(newAgent(agentKey, nil, newFake(), log.New(io.Discard, "", 0)), "GET", "/v1/status", "", agentKey)
	if want := `{"version":"1","images":[],"engine":null}`; body != want {
		t.Errorf("an empty list is [], got %s", body)
	}
}

func TestPutNewIs202(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	code, body := put(a, "e1", with("--max-num-seqs", "4"))
	wantCall(t, "new engine", code, body, 202, `{"id":"e1","phase":"PULLING"}`)
	waitPhase(t, a, "e1", "RUNNING")
	s := f.spec
	if s.Name != "carmona-engine-e1" || s.ID != "e1" || s.Image != testImage || !slices.Equal(s.Args, with("--max-num-seqs", "4")) ||
		!maps.Equal(s.Env, map[string]string{keyEnv: testKey}) || len(s.Body) != 64 || f.starts != 1 {
		t.Errorf("the container was asked for wrongly: %+v (starts %d)", s, f.starts)
	}
}

func TestPutIdenticalRepeatIs200(t *testing.T) {
	f := newFake()
	f.gate = make(chan struct{})
	a := newTestAgent(f)
	put(a, "e1", good())
	code, body := put(a, "e1", good())
	wantCall(t, "repeat while pulling", code, body, 200, `{"id":"e1","phase":"PULLING"}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = put(a, "e1", good())
	wantCall(t, "repeat when running", code, body, 200, `{"id":"e1","phase":"RUNNING"}`)
	if f.ensured != 1 || f.creates != 1 || f.starts != 1 {
		t.Errorf("a repeat started the engine again: pulls %d, creates %d, starts %d", f.ensured, f.creates, f.starts)
	}
	// After an agent restart the container is the truth: the label of the body tells a repeat from a conflict.
	b := newTestAgent(f)
	code, body = put(b, "e1", good())
	wantCall(t, "repeat after a restart", code, body, 200, `{"id":"e1","phase":"RUNNING"}`)
	code, body = put(b, "e1", with("--max-num-seqs", "8"))
	wantCall(t, "conflict after a restart", code, body, 409, `{"code":"engine_conflict"}`)
}

func TestPutSameIdOtherBodyIs409EngineConflict(t *testing.T) {
	f := newFake()
	f.gate = make(chan struct{})
	a := newTestAgent(f)
	put(a, "e1", good())
	code, body := put(a, "e1", with("--max-num-seqs", "8"))
	wantCall(t, "while pulling", code, body, 409, `{"code":"engine_conflict"}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = put(a, "e1", with("--max-num-seqs", "8"))
	wantCall(t, "when running", code, body, 409, `{"code":"engine_conflict"}`)
	code, body = call(a, "PUT", "/v1/engine/e1", putBody(good(), strings.Repeat("z", 30)), agentKey) // only the key differs
	wantCall(t, "another key", code, body, 409, `{"code":"engine_conflict"}`)
}

func TestPutOtherIdIs409MachineBusy(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	put(a, "e1", good())
	waitPhase(t, a, "e1", "RUNNING")
	for _, state := range []string{"running", "exited", "created", "removing"} {
		f.setState(state, 0)
		code, body := put(a, "e2", good())
		wantCall(t, "the first engine is "+state, code, body, 409, `{"code":"machine_busy"}`)
	}
	if code, _ := call(a, "GET", "/v1/engine/e2", "", agentKey); code != 404 {
		t.Errorf("the refused engine exists: %d", code)
	}
}

func TestTwoConcurrentPutsGiveOne202AndOne409(t *testing.T) {
	for n := 0; n < 30; n++ {
		f := newFake()
		f.gate = make(chan struct{})
		f.findDelay = time.Millisecond // the window between "no engine" and "reserved" must not exist
		a := newTestAgent(f)
		codes := make([]int, 2)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range codes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				codes[i], _ = put(a, "e"+strconv.Itoa(i+1), good())
			}()
		}
		close(start)
		wg.Wait()
		sort.Ints(codes)
		if codes[0] != 202 || codes[1] != 409 {
			t.Fatalf("round %d: got %v, want one 202 and one 409", n, codes)
		}
		close(f.gate)
	}
}

func TestDeleteDuringAPullCancelsItAndLeavesNoContainer(t *testing.T) {
	for _, ignore := range []bool{false, true} { // a pull that stops with its context, and one that ends as if nothing happened
		f := newFake()
		f.gate, f.ignoreCtx = make(chan struct{}), ignore
		a := newTestAgent(f)
		put(a, "e1", good())
		<-f.entered
		code, body := call(a, "DELETE", "/v1/engine/e1", "", agentKey)
		wantCall(t, "delete", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
		if ignore { // the pull is still running: the slot stays taken until its goroutine has returned
			code, body = call(a, "GET", "/v1/engine/e1", "", agentKey)
			wantCall(t, "stopping", code, body, 200, `{"id":"e1","phase":"STOPPING","exitCode":null,"error":null,"log":[]}`)
			code, body = put(a, "e1", good())
			wantCall(t, "the same engine while it stops", code, body, 409, `{"code":"machine_busy"}`)
		}
		close(f.gate)
		waitGone(t, a, "e1")
		if f.count(&f.creates) != 0 || f.container() != nil {
			t.Errorf("ignore=%v: a cancelled pull left a container (creates %d)", ignore, f.creates)
		}
	}
}

func TestDeleteBetweenCreateAndStartLeavesNoContainer(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	f.onCreate = func() { call(a, "DELETE", "/v1/engine/e1", "", agentKey) }
	put(a, "e1", good())
	waitGone(t, a, "e1")
	if f.count(&f.starts) != 0 || f.container() != nil || f.count(&f.rmed) != 1 {
		t.Errorf("the container was started or kept: starts %d, removed %d", f.starts, f.rmed)
	}
}

func TestPutAfterDeleteIsANewEngine(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	put(a, "e1", good())
	waitPhase(t, a, "e1", "RUNNING")
	code, body := call(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
	waitGone(t, a, "e1")
	if f.count(&f.stops) != 1 || f.count(&f.rmed) != 1 {
		t.Errorf("stop %d, remove %d: the engine must be stopped, then removed", f.stops, f.rmed)
	}
	code, body = put(a, "e1", good())
	wantCall(t, "the same id again", code, body, 202, `{"id":"e1","phase":"PULLING"}`)
	waitPhase(t, a, "e1", "RUNNING")
	if f.count(&f.creates) != 2 {
		t.Errorf("creates %d, want 2: the second PUT is a new engine", f.creates)
	}
}

func TestCreatedContainerNoOneDrivesIsFailedEngineStartFailed(t *testing.T) {
	f := newFake()
	f.ctr = &Container{ID: "e1", Body: "x", State: "created"} // the agent restarted between create and start
	a := newTestAgent(f)
	code, body := call(a, "GET", "/v1/engine/e1", "", agentKey)
	wantCall(t, "get", code, body, 200, `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":[]}`)
	code, body = call(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "status", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":{"id":"e1","phase":"FAILED"}}`)
	call(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	if f.container() != nil {
		t.Error("the container was not removed")
	}
}

func TestEnginePhasesFollowTheContainer(t *testing.T) {
	f := newFake()
	f.logs = make([]string, 50)
	for i := range f.logs {
		f.logs[i] = "line " + strconv.Itoa(i)
	}
	a := newTestAgent(f)
	put(a, "e1", good())
	waitPhase(t, a, "e1", "RUNNING")
	for _, c := range []struct {
		state, phase string
		exit         int
		exitJSON     string
	}{
		{"running", "RUNNING", 0, "null"}, {"paused", "RUNNING", 0, "null"}, {"removing", "STOPPING", 0, "null"},
		{"exited", "EXITED", 137, "137"}, {"dead", "EXITED", 1, "1"}, {"created", "FAILED", 0, "null"},
	} {
		f.setState(c.state, c.exit)
		_, body := call(a, "GET", "/v1/engine/e1", "", agentKey)
		var got struct {
			ID, Phase string
			ExitCode  *int
			Error     *string
			Log       []string
		}
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatal(err, body)
		}
		wantExit := c.exitJSON != "null"
		if got.ID != "e1" || got.Phase != c.phase || (got.ExitCode != nil) != wantExit || (wantExit && *got.ExitCode != c.exit) {
			t.Errorf("%s: got %s", c.state, body)
		}
		if len(got.Log) != 40 || got.Log[0] != "line 10" || got.Log[39] != "line 49" {
			t.Errorf("%s: the log must be the last 40 lines, got %d from %q", c.state, len(got.Log), got.Log[:1])
		}
	}
}

func TestPullAndStartFailuresAreFailed(t *testing.T) {
	f := newFake()
	f.ensureErr = errors.New("registry unreachable")
	a := newTestAgent(f)
	put(a, "e1", good())
	waitPhase(t, a, "e1", "FAILED")
	_, body := call(a, "GET", "/v1/engine/e1", "", agentKey)
	if want := `{"id":"e1","phase":"FAILED","exitCode":null,"error":"image_pull_failed","log":[]}`; body != want {
		t.Errorf("pull failure: got %s", body)
	}
	code, body := put(a, "e1", good())
	wantCall(t, "a repeat of a failed engine", code, body, 200, `{"id":"e1","phase":"FAILED"}`)
	if f.count(&f.ensured) != 1 {
		t.Error("a repeat of a failed engine pulled again")
	}
	call(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")

	f.ensureErr, f.startErr = nil, errors.New("no such device")
	put(a, "e1", good())
	waitPhase(t, a, "e1", "FAILED")
	_, body = call(a, "GET", "/v1/engine/e1", "", agentKey)
	if want := `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":[]}`; body != want {
		t.Errorf("start failure: got %s", body)
	}
	call(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	if f.container() != nil {
		t.Error("the container of a failed start was kept")
	}
}

func TestGetUnknownIs404(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	code, body := call(a, "GET", "/v1/engine/e1", "", agentKey)
	wantCall(t, "get", code, body, 404, `{"code":"unknown_engine"}`)
	code, body = call(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, body, 200, `{}`)
	put(a, "e1", good())
	waitPhase(t, a, "e1", "RUNNING")
	code, body = call(a, "GET", "/v1/engine/e2", "", agentKey)
	wantCall(t, "another id", code, body, 404, `{"code":"unknown_engine"}`)
	code, body = call(a, "DELETE", "/v1/engine/e2", "", agentKey)
	wantCall(t, "delete of another id", code, body, 200, `{}`)
	if f.count(&f.stops) != 0 {
		t.Error("the delete of another id stopped the engine")
	}
}

func TestBodyOver64KiBIs400(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	body := putBody(good(), testKey)
	code, out := call(a, "PUT", "/v1/engine/e1", body+strings.Repeat(" ", 64<<10-len(body)), agentKey)
	wantCall(t, "exactly 64 KiB", code, out, 202, `{"id":"e1","phase":"PULLING"}`)
	code, out = call(a, "PUT", "/v1/engine/e2", body+strings.Repeat(" ", 64<<10-len(body)+1), agentKey)
	wantCall(t, "one byte more", code, out, 400, `{"code":"invalid_request"}`)
	code, out = call(a, "PUT", "/v1/engine/e2", `{"image":"`+strings.Repeat("a", 1<<20)+`"}`, agentKey)
	wantCall(t, "1 MiB", code, out, 400, `{"code":"invalid_request"}`)
}

func TestBadRequestsAre400And422BeforeDockerIsAsked(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	for name, c := range map[string][2]string{
		"not json":         {"/v1/engine/e1", "{"},
		"empty":            {"/v1/engine/e1", ""},
		"unknown field":    {"/v1/engine/e1", `{"image":"x","args":[],"env":{},"network":"host"}`},
		"trailing data":    {"/v1/engine/e1", putBody(good(), testKey) + "{}"},
		"a bad id":         {"/v1/engine/E1", putBody(good(), testKey)},
		"a path in the id": {"/v1/engine/a/b", putBody(good(), testKey)},
	} {
		code, body := call(a, "PUT", c[0], c[1], agentKey)
		wantCall(t, name, code, body, 400, `{"code":"invalid_request"}`)
	}
	for _, id := range []string{"E1", "-a", "a_b"} {
		code, _ := call(a, "GET", "/v1/engine/"+id, "", agentKey)
		wantCall(t, "get "+id, code, "", 400, "")
	}
	code, body := put(a, "e1", with("--trust-remote-code"))
	wantCall(t, "an argument", code, body, 422, `{"code":"argument_not_allowed","flag":"--trust-remote-code"}`)
	code, body = call(a, "PUT", "/v1/engine/e1", `{"image":"other","args":[],"env":{}}`, agentKey)
	wantCall(t, "an image", code, body, 422, `{"code":"image_not_allowed"}`)
	if f.count(&f.ensured) != 0 || f.container() != nil {
		t.Error("a refused request reached Docker")
	}
}

func TestDockerErrorIs503DockerUnavailable(t *testing.T) {
	f := newFake()
	f.findErr = errors.New("daemon down")
	a := newTestAgent(f)
	for _, c := range [][2]string{{"GET", "/v1/status"}, {"GET", "/v1/engine/e1"}, {"PUT", "/v1/engine/e1"}, {"DELETE", "/v1/engine/e1"}} {
		code, body := call(a, c[0], c[1], putBody(good(), testKey), agentKey)
		wantCall(t, c[0]+" "+c[1], code, body, 503, `{"code":"docker_unavailable"}`)
	}
}

func TestNoBodyOrKeyIsLogged(t *testing.T) {
	canary, bearer := "CANARY-engine-key-9f3a7c1d5b2e", "CANARY-bearer-4d8e1b7a6c3f"
	var out syncBuf
	f := newFake()
	f.ensureErr = fmt.Errorf("pull failed with %s and %s", canary, agentKey) // a daemon that echoes what it was given
	a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
	args := append([]string{"org/canary-model"}, good()[1:]...)
	call(a, "PUT", "/v1/engine/e1", putBody(args, canary), agentKey)
	waitPhase(t, a, "e1", "FAILED")
	call(a, "GET", "/v1/engine/e1", "", agentKey)
	call(a, "PUT", "/v1/engine/e1", `{"image":"`+canary+`"`, agentKey)
	call(a, "PUT", "/v1/engine/e1", putBody(with("--canary-flag", canary), canary), agentKey)
	call(a, "GET", "/v1/status", "", bearer)
	call(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	f.findErr = fmt.Errorf("daemon said %s", agentKey)
	call(a, "GET", "/v1/engine/e1", "", agentKey)
	got := out.String()
	if !strings.Contains(got, "***") {
		t.Fatalf("the test saw no log line at all: %q", got)
	}
	for _, secret := range []string{canary, bearer, agentKey, "canary-model", "canary-flag"} {
		if strings.Contains(got, secret) {
			t.Errorf("the log holds %q: %s", secret, got)
		}
	}
}
