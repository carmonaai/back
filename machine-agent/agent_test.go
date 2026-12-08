package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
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
	for _, c := range []struct{ args []string; flag string }{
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
