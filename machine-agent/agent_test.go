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

// goodArgs is a valid argument list; the rule tables change one thing at a time.
func goodArgs() []string {
	return []string{"org/model", "--revision", strings.Repeat("a", 40), "--served-model-name", "org-1/example",
		"--host", "0.0.0.0", "--port", "8000"}
}

func goodWith(extra ...string) []string { return append(goodArgs(), extra...) }

// without removes the flag and its value (n = 2) or the flag alone (n = 1).
func goodWithout(flag string, n int) []string {
	a := goodArgs()
	for i, s := range a {
		if s == flag {
			return append(a[:i:i], a[i+n:]...)
		}
	}
	return a
}

func goodSet(flag, value string) []string {
	a := goodArgs()
	for i, s := range a {
		if s == flag {
			a[i+1] = value
		}
	}
	return a
}

func goodValidate(args []string) *refusal {
	return validate([]string{testImage}, request{Image: testImage, Args: args, Env: map[string]string{"VLLM_API_KEY": testKey}})
}

func TestValidateEveryFlagRule(t *testing.T) {
	long := strings.Repeat("a", 128)
	rows := []struct {
		name string
		args []string
		flag string // "" = accepted
	}{
		{"the minimum", goodArgs(), ""},
		{"max-model-len low", goodWith("--max-model-len", "256"), ""},
		{"max-model-len high", goodWith("--max-model-len", "1048576"), ""},
		{"max-model-len below", goodWith("--max-model-len", "255"), "--max-model-len"},
		{"max-model-len above", goodWith("--max-model-len", "1048577"), "--max-model-len"},
		{"max-model-len leading zero", goodWith("--max-model-len", "0256"), "--max-model-len"},
		{"max-model-len not a number", goodWith("--max-model-len", "4k"), "--max-model-len"},
		{"max-model-len empty", goodWith("--max-model-len", ""), "--max-model-len"},
		{"max-num-seqs low", goodWith("--max-num-seqs", "1"), ""},
		{"max-num-seqs high", goodWith("--max-num-seqs", "64"), ""},
		{"max-num-seqs zero", goodWith("--max-num-seqs", "0"), "--max-num-seqs"},
		{"max-num-seqs above", goodWith("--max-num-seqs", "65"), "--max-num-seqs"},
		{"max-num-queued-reqs low", goodWith("--max-num-queued-reqs", "1"), ""},
		{"max-num-queued-reqs high", goodWith("--max-num-queued-reqs", "64"), ""},
		{"max-num-queued-reqs zero", goodWith("--max-num-queued-reqs", "0"), "--max-num-queued-reqs"},
		{"max-num-queued-reqs above", goodWith("--max-num-queued-reqs", "65"), "--max-num-queued-reqs"},
		{"shutdown-timeout", goodWith("--shutdown-timeout", "600"), ""},
		{"shutdown-timeout other", goodWith("--shutdown-timeout", "599"), "--shutdown-timeout"},
		{"kv auto", goodWith("--kv-cache-dtype", "auto"), ""},
		{"kv fp8", goodWith("--kv-cache-dtype", "fp8"), ""},
		{"kv other", goodWith("--kv-cache-dtype", "fp16"), "--kv-cache-dtype"},
		{"memory 0.1", goodWith("--gpu-memory-utilization", "0.1"), ""},
		{"memory 0.10", goodWith("--gpu-memory-utilization", "0.10"), ""},
		{"memory 0.98", goodWith("--gpu-memory-utilization", "0.98"), ""},
		{"memory 0.78", goodWith("--gpu-memory-utilization", "0.78"), ""},
		{"memory 0.09", goodWith("--gpu-memory-utilization", "0.09"), "--gpu-memory-utilization"},
		{"memory 0.0", goodWith("--gpu-memory-utilization", "0.0"), "--gpu-memory-utilization"},
		{"memory 0.99", goodWith("--gpu-memory-utilization", "0.99"), "--gpu-memory-utilization"},
		{"memory 1", goodWith("--gpu-memory-utilization", "1"), "--gpu-memory-utilization"},
		{"memory 0.123", goodWith("--gpu-memory-utilization", "0.123"), "--gpu-memory-utilization"},
		{"memory .5", goodWith("--gpu-memory-utilization", ".5"), "--gpu-memory-utilization"},
		{"scheduling priority", goodWith("--scheduling-policy", "priority"), ""},
		{"scheduling other", goodWith("--scheduling-policy", "fcfs"), "--scheduling-policy"},
		{"parser hermes", goodWith("--tool-call-parser", "hermes"), ""},
		{"parser other", goodWith("--tool-call-parser", "pythonic"), "--tool-call-parser"},
		{"tensor 2", goodWith("--tensor-parallel-size", "2"), ""},
		{"tensor 8", goodWith("--tensor-parallel-size", "8"), ""},
		{"tensor 1", goodWith("--tensor-parallel-size", "1"), "--tensor-parallel-size"},
		{"tensor 9", goodWith("--tensor-parallel-size", "9"), "--tensor-parallel-size"},
		{"the three switches", goodWith("--enable-prompt-tokens-details", "--enable-per-request-metrics", "--enable-auto-tool-choice"), ""},
		{"a switch with a value", goodWith("--enable-auto-tool-choice", "true"), "--enable-auto-tool-choice"},
		{"revision uppercase", goodSet("--revision", strings.Repeat("A", 40)), "--revision"},
		{"revision 39", goodSet("--revision", strings.Repeat("a", 39)), "--revision"},
		{"revision a branch", goodSet("--revision", "main"), "--revision"},
		{"served name 128", goodSet("--served-model-name", long), ""},
		{"served name 129", goodSet("--served-model-name", long+"a"), "--served-model-name"},
		{"served name with a space", goodSet("--served-model-name", "a b"), "--served-model-name"},
		{"served name with a semicolon", goodSet("--served-model-name", "a;b"), "--served-model-name"},
		{"host loopback", goodSet("--host", "127.0.0.1"), "--host"},
		{"host name", goodSet("--host", "localhost"), "--host"},
		{"port 8001", goodSet("--port", "8001"), "--port"},
		{"a repeated flag", goodWith("--max-num-seqs", "4", "--max-num-seqs", "4"), "--max-num-seqs"},
		{"a repeated required flag", goodWith("--host", "0.0.0.0"), "--host"},
		{"a value that starts with a dash", goodSet("--served-model-name", "-x"), "--served-model-name"},
		{"a flag taken as a value", goodSet("--served-model-name", "--host"), "--served-model-name"},
		{"a flag without its value", goodWith("--max-num-seqs"), "--max-num-seqs"},
		{"missing revision", goodWithout("--revision", 2), "--revision"},
		{"missing served name", goodWithout("--served-model-name", 2), "--served-model-name"},
		{"missing host", goodWithout("--host", 2), "--host"},
		{"missing port", goodWithout("--port", 2), "--port"},
		{"a stray value is not echoed", goodWith("--enable-auto-tool-choice", "stray"), "--enable-auto-tool-choice"},
		{"repository without a slash", append([]string{"model"}, goodArgs()[1:]...), "repository"},
		{"repository with two slashes", append([]string{"a/b/c"}, goodArgs()[1:]...), "repository"},
		{"repository that climbs", append([]string{"../x"}, goodArgs()[1:]...), "repository"},
		{"repository that starts with a dash", append([]string{"-a/b"}, goodArgs()[1:]...), "repository"},
		{"repository of 201 characters", append([]string{"a/" + strings.Repeat("b", 199)}, goodArgs()[1:]...), "repository"},
		{"repository of 200 characters", append([]string{"a/" + strings.Repeat("b", 198)}, goodArgs()[1:]...), ""},
		{"no arguments", nil, "repository"},
	}
	for _, r := range rows {
		got := goodValidate(r.args)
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
		{goodWith("--trust-remote-code"), "--trust-remote-code"},
		{goodWith("--chat-template", "/etc/hostname"), "--chat-template"},
		{goodWith("--chat-template=x"), "--chat-template"}, // a --flag=value token is named by the flag alone
		{goodWith("--api-key=SECRETVALUE"), "--api-key"},
		{goodWith("/etc/passwd"), "--port"}, // a path: named by the flag it follows, never echoed
		{goodWith("-v", "/:/host"), "-v"},
		{goodWith("--device", "/dev/sda"), "--device"},
		{goodWith("--network", "host"), "--network"},
		{goodWith("--privileged"), "--privileged"},
		{goodWith("--api-key", "x"), "--api-key"},
		{goodWith(strings.Repeat("-", 3) + strings.Repeat("a", 60)), strings.Repeat("-", 3) + strings.Repeat("a", 37)},
	} {
		got := goodValidate(c.args)
		if got == nil || got.code != "argument_not_allowed" || got.flag != c.flag {
			t.Errorf("%v: got %+v, want argument_not_allowed %q", c.args[len(goodArgs()):], got, c.flag)
		}
	}
}

func TestEnvAcceptsOnlyTheKeyName(t *testing.T) {
	check := func(env map[string]string, flag string) {
		t.Helper()
		got := validate([]string{testImage}, request{Image: testImage, Args: goodArgs(), Env: env})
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
	check(map[string]string{"VLLM_API_KEY": testKey, "HF_TOKEN=SECRETVALUE": "x"}, "HF_TOKEN")
	check(map[string]string{"VLLM_API_KEY": testKey, "B": "x", "A": "x"}, "A") // the first by name, so the answer is the same every time
	long := strings.Repeat("N", 50) + "/ ?"
	got := validate([]string{testImage}, request{Image: testImage, Args: goodArgs(), Env: map[string]string{"VLLM_API_KEY": testKey, long: "x"}})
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
		got := validate(allowed, request{Image: c.image, Args: goodArgs(), Env: env})
		if c.ok && got != nil {
			t.Errorf("%q refused: %+v", c.image, *got)
		}
		if !c.ok && (got == nil || got.status != 422 || got.code != "image_not_allowed" || got.flag != "") {
			t.Errorf("%q: got %+v, want 422 image_not_allowed", c.image, got)
		}
	}
	if got := validate(nil, request{Image: testImage, Args: goodArgs(), Env: env}); got == nil || got.code != "image_not_allowed" {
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
	lastGrace                               int // the grace of the last Stop
	lastLogN                                int // the n of the last Logs call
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
	f.lastLogN = n
	return slices.Clone(f.logs), nil
}

func (f *fakeDocker) Stop(ctx context.Context, name string, graceSeconds int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	f.lastGrace = graceSeconds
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

func callAgent(a *Agent, method, path, body, key string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		r.Header.Set("Authorization", "Bearer "+key)
	}
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w.Code, strings.TrimSpace(w.Body.String())
}

func putEngine(a *Agent, id string, args []string) (int, string) {
	return callAgent(a, "PUT", "/v1/engine/"+id, putBody(args, testKey), agentKey)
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
		_, body := callAgent(a, "GET", "/v1/engine/"+id, "", agentKey)
		return strings.Contains(body, `"phase":"`+phase+`"`)
	})
}

func waitGone(t *testing.T, a *Agent, id string) {
	t.Helper()
	eventually(t, id+" to be gone", func() bool {
		code, _ := callAgent(a, "GET", "/v1/engine/"+id, "", agentKey)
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
			r := httptest.NewRequest(c[0], c[1], strings.NewReader(putBody(goodArgs(), testKey)))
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
	if code, _ := callAgent(a, "GET", "/v1/status", "", agentKey); code != 200 {
		t.Errorf("the right key: got %d", code)
	}
}

func TestStatusListsImagesAndEngine(t *testing.T) {
	f := newFake()
	f.gate = make(chan struct{})
	a := newTestAgent(f)
	code, body := callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "no engine", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":null}`)
	putEngine(a, "e1", goodArgs())
	code, body = callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "pulling", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":{"id":"e1","phase":"PULLING"}}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "running", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":{"id":"e1","phase":"RUNNING"}}`)
}

func TestStatusAnswersImagesFromTheAllowList(t *testing.T) {
	two := []string{"registry.example/a@sha256:" + strings.Repeat("1", 64), "registry.example/b@sha256:" + strings.Repeat("2", 64)}
	_, body := callAgent(newAgent(agentKey, two, newFake(), log.New(io.Discard, "", 0)), "GET", "/v1/status", "", agentKey)
	if want := `{"version":"1","images":["` + two[0] + `","` + two[1] + `"],"engine":null}`; body != want {
		t.Errorf("got %s, want %s", body, want)
	}
	_, body = callAgent(newAgent(agentKey, nil, newFake(), log.New(io.Discard, "", 0)), "GET", "/v1/status", "", agentKey)
	if want := `{"version":"1","images":[],"engine":null}`; body != want {
		t.Errorf("an empty list is [], got %s", body)
	}
}

func TestPutNewIs202(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	code, body := putEngine(a, "e1", goodWith("--max-num-seqs", "4"))
	wantCall(t, "new engine", code, body, 202, `{"id":"e1","phase":"PULLING"}`)
	waitPhase(t, a, "e1", "RUNNING")
	s := f.spec
	if s.Name != "carmona-engine-e1" || s.ID != "e1" || s.Image != testImage || !slices.Equal(s.Args, goodWith("--max-num-seqs", "4")) ||
		!maps.Equal(s.Env, map[string]string{keyEnv: testKey}) || len(s.Body) != 64 || f.starts != 1 {
		t.Errorf("the container was asked for wrongly: %+v (starts %d)", s, f.starts)
	}
}

func TestPutIdenticalRepeatIs200(t *testing.T) {
	f := newFake()
	f.gate = make(chan struct{})
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	code, body := putEngine(a, "e1", goodArgs())
	wantCall(t, "repeat while pulling", code, body, 200, `{"id":"e1","phase":"PULLING"}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = putEngine(a, "e1", goodArgs())
	wantCall(t, "repeat when running", code, body, 200, `{"id":"e1","phase":"RUNNING"}`)
	if f.ensured != 1 || f.creates != 1 || f.starts != 1 {
		t.Errorf("a repeat started the engine again: pulls %d, creates %d, starts %d", f.ensured, f.creates, f.starts)
	}
	// After an agent restart the container is the truth: the label of the body tells a repeat from a conflict.
	b := newTestAgent(f)
	code, body = putEngine(b, "e1", goodArgs())
	wantCall(t, "repeat after a restart", code, body, 200, `{"id":"e1","phase":"RUNNING"}`)
	code, body = putEngine(b, "e1", goodWith("--max-num-seqs", "8"))
	wantCall(t, "conflict after a restart", code, body, 409, `{"code":"engine_conflict"}`)
}

func TestPutSameIdOtherBodyIs409EngineConflict(t *testing.T) {
	f := newFake()
	f.gate = make(chan struct{})
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	code, body := putEngine(a, "e1", goodWith("--max-num-seqs", "8"))
	wantCall(t, "while pulling", code, body, 409, `{"code":"engine_conflict"}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = putEngine(a, "e1", goodWith("--max-num-seqs", "8"))
	wantCall(t, "when running", code, body, 409, `{"code":"engine_conflict"}`)
	code, body = callAgent(a, "PUT", "/v1/engine/e1", putBody(goodArgs(), strings.Repeat("z", 30)), agentKey) // only the key differs
	wantCall(t, "another key", code, body, 409, `{"code":"engine_conflict"}`)
}

func TestPutOtherIdIs409MachineBusy(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "RUNNING")
	for _, state := range []string{"running", "exited", "created", "removing"} {
		f.setState(state, 0)
		code, body := putEngine(a, "e2", goodArgs())
		wantCall(t, "the first engine is "+state, code, body, 409, `{"code":"machine_busy"}`)
	}
	if code, _ := callAgent(a, "GET", "/v1/engine/e2", "", agentKey); code != 404 {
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
				codes[i], _ = putEngine(a, "e"+strconv.Itoa(i+1), goodArgs())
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
		putEngine(a, "e1", goodArgs())
		<-f.entered
		code, body := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
		wantCall(t, "delete", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
		if ignore { // the pull is still running: the slot stays taken until its goroutine has returned
			code, body = callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
			wantCall(t, "stopping", code, body, 200, `{"id":"e1","phase":"STOPPING","exitCode":null,"error":null,"log":[]}`)
			code, body = putEngine(a, "e1", goodArgs())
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
	f.onCreate = func() { callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey) }
	putEngine(a, "e1", goodArgs())
	waitGone(t, a, "e1")
	if f.count(&f.starts) != 0 || f.container() != nil || f.count(&f.rmed) != 1 {
		t.Errorf("the container was started or kept: starts %d, removed %d", f.starts, f.rmed)
	}
}

func TestDeleteStopsWithTheGraceOfTheQuery(t *testing.T) {
	for _, c := range []struct {
		query string
		grace int
	}{{"", 660}, {"?graceSeconds=10", 10}, {"?graceSeconds=1", 1}, {"?graceSeconds=660", 660}} {
		f := newFake()
		a := newTestAgent(f)
		putEngine(a, "e1", goodArgs())
		waitPhase(t, a, "e1", "RUNNING")
		code, body := callAgent(a, "DELETE", "/v1/engine/e1"+c.query, "", agentKey)
		wantCall(t, "delete"+c.query, code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
		waitGone(t, a, "e1")
		if f.count(&f.stops) != 1 || f.count(&f.lastGrace) != c.grace {
			t.Errorf("delete%s: stops %d with grace %d, want 1 with %d", c.query, f.stops, f.lastGrace, c.grace)
		}
	}
}

func TestDeleteWithABadGraceIs400AndStopsNothing(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "RUNNING")
	for _, q := range []string{"?graceSeconds=", "?graceSeconds", "?graceSeconds=0", "?graceSeconds=661", "?graceSeconds=-1", "?graceSeconds=abc", "?graceSeconds=10.5"} {
		for _, id := range []string{"e1", "e2"} { // the check comes before the lookup, so an unknown engine is 400 too
			code, body := callAgent(a, "DELETE", "/v1/engine/"+id+q, "", agentKey)
			wantCall(t, "delete "+id+q, code, body, 400, `{"code":"invalid_request"}`)
		}
	}
	waitPhase(t, a, "e1", "RUNNING")
	if f.count(&f.stops) != 0 || f.container() == nil {
		t.Errorf("a refused delete stopped the engine: stops %d", f.stops)
	}
}

func TestPutAfterDeleteIsANewEngine(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "RUNNING")
	code, body := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
	waitGone(t, a, "e1")
	if f.count(&f.stops) != 1 || f.count(&f.rmed) != 1 {
		t.Errorf("stop %d, remove %d: the engine must be stopped, then removed", f.stops, f.rmed)
	}
	code, body = putEngine(a, "e1", goodArgs())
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
	code, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	wantCall(t, "get", code, body, 200, `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":[]}`)
	code, body = callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "status", code, body, 200, `{"version":"1","images":["`+testImage+`"],"engine":{"id":"e1","phase":"FAILED"}}`)
	callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	if f.container() != nil {
		t.Error("the container was not removed")
	}
}

func TestEnginePhasesFollowTheContainer(t *testing.T) {
	f := newFake()
	f.logs = make([]string, 250)
	for i := range f.logs {
		f.logs[i] = "line " + strconv.Itoa(i)
	}
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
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
		_, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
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
		if len(got.Log) != 200 || got.Log[0] != "line 50" || got.Log[199] != "line 249" {
			t.Errorf("%s: the log must be the last 200 lines, got %d from %q", c.state, len(got.Log), got.Log[:1])
		}
	}
	f.mu.Lock()
	asked := f.lastLogN
	f.mu.Unlock()
	if asked != 200 {
		t.Errorf("the agent asked Docker for %d lines, want 200", asked)
	}
}

func TestPullAndStartFailuresAreFailed(t *testing.T) {
	f := newFake()
	f.ensureErr = errors.New("registry unreachable")
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "FAILED")
	_, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	if want := `{"id":"e1","phase":"FAILED","exitCode":null,"error":"image_pull_failed","log":[]}`; body != want {
		t.Errorf("pull failure: got %s", body)
	}
	code, body := putEngine(a, "e1", goodArgs())
	wantCall(t, "a repeat of a failed engine", code, body, 200, `{"id":"e1","phase":"FAILED"}`)
	if f.count(&f.ensured) != 1 {
		t.Error("a repeat of a failed engine pulled again")
	}
	callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")

	f.ensureErr, f.startErr = nil, errors.New("no such device")
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "FAILED")
	_, body = callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	if want := `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":[]}`; body != want {
		t.Errorf("start failure: got %s", body)
	}
	callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	if f.container() != nil {
		t.Error("the container of a failed start was kept")
	}
}

func TestGetUnknownIs404(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	code, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	wantCall(t, "get", code, body, 404, `{"code":"unknown_engine"}`)
	code, body = callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, body, 200, `{}`)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "RUNNING")
	code, body = callAgent(a, "GET", "/v1/engine/e2", "", agentKey)
	wantCall(t, "another id", code, body, 404, `{"code":"unknown_engine"}`)
	code, body = callAgent(a, "DELETE", "/v1/engine/e2", "", agentKey)
	wantCall(t, "delete of another id", code, body, 200, `{}`)
	if f.count(&f.stops) != 0 {
		t.Error("the delete of another id stopped the engine")
	}
}

func TestBodyOver64KiBIs400(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	body := putBody(goodArgs(), testKey)
	code, out := callAgent(a, "PUT", "/v1/engine/e1", body+strings.Repeat(" ", 64<<10-len(body)), agentKey)
	wantCall(t, "exactly 64 KiB", code, out, 202, `{"id":"e1","phase":"PULLING"}`)
	code, out = callAgent(a, "PUT", "/v1/engine/e2", body+strings.Repeat(" ", 64<<10-len(body)+1), agentKey)
	wantCall(t, "one byte more", code, out, 400, `{"code":"invalid_request"}`)
	code, out = callAgent(a, "PUT", "/v1/engine/e2", `{"image":"`+strings.Repeat("a", 1<<20)+`"}`, agentKey)
	wantCall(t, "1 MiB", code, out, 400, `{"code":"invalid_request"}`)
}

func TestBadRequestsAre400And422BeforeDockerIsAsked(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	for name, c := range map[string][2]string{
		"not json":         {"/v1/engine/e1", "{"},
		"empty":            {"/v1/engine/e1", ""},
		"unknown field":    {"/v1/engine/e1", `{"image":"x","args":[],"env":{},"network":"host"}`},
		"trailing data":    {"/v1/engine/e1", putBody(goodArgs(), testKey) + "{}"},
		"a bad id":         {"/v1/engine/E1", putBody(goodArgs(), testKey)},
		"a path in the id": {"/v1/engine/a/b", putBody(goodArgs(), testKey)},
	} {
		code, body := callAgent(a, "PUT", c[0], c[1], agentKey)
		wantCall(t, name, code, body, 400, `{"code":"invalid_request"}`)
	}
	for _, id := range []string{"E1", "-a", "a_b"} {
		code, _ := callAgent(a, "GET", "/v1/engine/"+id, "", agentKey)
		wantCall(t, "get "+id, code, "", 400, "")
	}
	code, body := putEngine(a, "e1", goodWith("--trust-remote-code"))
	wantCall(t, "an argument", code, body, 422, `{"code":"argument_not_allowed","flag":"--trust-remote-code"}`)
	code, body = putEngine(a, "e1", goodWith("--api-key=SECRETVALUE"))
	wantCall(t, "a flag with a value", code, body, 422, `{"code":"argument_not_allowed","flag":"--api-key"}`)
	if strings.Contains(body, "SECRETVALUE") {
		t.Errorf("the value of a flag is in the answer: %s", body)
	}
	code, body = callAgent(a, "PUT", "/v1/engine/e1", `{"image":"other","args":[],"env":{}}`, agentKey)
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
		code, body := callAgent(a, c[0], c[1], putBody(goodArgs(), testKey), agentKey)
		wantCall(t, c[0]+" "+c[1], code, body, 503, `{"code":"docker_unavailable"}`)
	}
}

func TestNoBodyOrKeyIsLogged(t *testing.T) {
	canary, bearer := "CANARY-engine-key-9f3a7c1d5b2e", "CANARY-bearer-4d8e1b7a6c3f"
	var out syncBuf
	f := newFake()
	f.ensureErr = fmt.Errorf("pull failed with %s and %s", canary, agentKey) // a daemon that echoes what it was given
	a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
	args := append([]string{"org/canary-model"}, goodArgs()[1:]...)
	callAgent(a, "PUT", "/v1/engine/e1", putBody(args, canary), agentKey)
	waitPhase(t, a, "e1", "FAILED")
	callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	callAgent(a, "PUT", "/v1/engine/e1", `{"image":"`+canary+`"`, agentKey)
	callAgent(a, "PUT", "/v1/engine/e1", putBody(goodWith("--canary-flag", canary), canary), agentKey)
	callAgent(a, "GET", "/v1/status", "", bearer)
	callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	f.findErr = fmt.Errorf("daemon said %s", agentKey)
	callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	got := out.String()
	if !strings.Contains(got, "***") {
		t.Errorf("the keys must be replaced by *** in the log: %q", got)
	}
	for _, secret := range []string{canary, bearer, agentKey, "canary-model", "canary-flag"} {
		if strings.Contains(got, secret) {
			t.Errorf("the log holds %q: %s", secret, got)
		}
	}
}
