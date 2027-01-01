package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http/httptest"
	"os"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// The tests of the allow list (PLAN 3.6, 3.7). All values are placeholders: examples use the documentation range.

const testImage = "vllm/vllm-openai:v0.35.0@sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56"
const testKey = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG" // 43 characters, like a derived engine key

type goldenRefusal struct {
	Name   string
	Image  string
	Args   []string
	Env    map[string]string
	Status int
	Code   string
	Flag   string
}

type golden struct {
	Image     string
	EngineKey string
	Recipes   []struct {
		Name string
		Args []string
	}
	Refusals []goldenRefusal
	Kinds    []struct {
		Kind    string
		Image   string
		KeyEnv  string
		Recipes []struct {
			Name string
			Args []string
			Cmd  []string
		}
		Refusals []goldenRefusal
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
	if len(g.Recipes) < 5 {
		t.Fatalf("the golden file must hold recipes A, R, T, V and Q, it holds %d", len(g.Recipes))
	}
	for _, r := range g.Recipes {
		got := validate([]string{g.Image}, request{Image: g.Image, Args: r.Args, Env: map[string]string{"VLLM_API_KEY": g.EngineKey}})
		if got != nil {
			t.Errorf("recipe %s refused: %+v", r.Name, *got)
		}
	}
}

func checkRefusals(t *testing.T, allowed []string, rows []goldenRefusal) {
	t.Helper()
	for _, r := range rows {
		got := validate(allowed, request{Image: r.Image, Args: r.Args, Env: r.Env})
		if got == nil {
			t.Errorf("%s: accepted", r.Name)
			continue
		}
		if got.status != r.Status || got.code != r.Code || got.flag != r.Flag {
			t.Errorf("%s: got %d %s %q, want %d %s %q", r.Name, got.status, got.code, got.flag, r.Status, r.Code, r.Flag)
		}
	}
}

func TestGoldenRefusalsAreRefusedWithTheirCode(t *testing.T) {
	g := loadGolden(t)
	if len(g.Refusals) < 9 {
		t.Fatalf("the golden file must hold the nine refusals of PLAN 3.7, it holds %d", len(g.Refusals))
	}
	checkRefusals(t, []string{g.Image}, g.Refusals)
}

// The kinds block: a recipe of a kind is accepted on that kind's image and becomes the command the file lists; a refusal
// is refused with its code, with the vllm image and the kind's image both on the allow list.
func TestGoldenKindsAreAcceptedAndRefused(t *testing.T) {
	g := loadGolden(t)
	// each kind: its name, the key it carries, the recipes and refusals it must hold at least
	for i, want := range []struct {
		kind, key         string
		recipes, refusals int
	}{{"basalt", "VLLM_API_KEY", 2, 9}, {"llamacpp", "LLAMA_API_KEY", 3, 12}, {"omni", "VLLM_API_KEY", 1, 9}} {
		if i >= len(g.Kinds) || g.Kinds[i].Kind != want.kind || g.Kinds[i].KeyEnv != want.key || len(g.Kinds[i].Recipes) != want.recipes || len(g.Kinds[i].Refusals) < want.refusals {
			t.Fatalf("the golden file must hold the kind %s with key %s, %d recipes and %d refusals, it holds %+v", want.kind, want.key, want.recipes, want.refusals, g.Kinds)
		}
	}
	if len(g.Kinds) != 3 {
		t.Fatalf("the golden file holds basalt, llamacpp and omni, it holds %d kinds", len(g.Kinds))
	}
	for _, k := range g.Kinds {
		allowed := []string{g.Image, k.Kind + "=" + k.Image}
		for _, r := range k.Recipes {
			if got := validate(allowed, request{Image: k.Image, Args: r.Args, Env: map[string]string{k.KeyEnv: g.EngineKey}}); got != nil {
				t.Errorf("%s: refused: %+v", r.Name, *got)
			}
			if got := engineCmd(k.Kind, r.Args); !slices.Equal(got, r.Cmd) {
				t.Errorf("%s: the command is %q, want %q", r.Name, got, r.Cmd)
			}
		}
		checkRefusals(t, allowed, k.Refusals)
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
		{"a width of the picture engine", goodWith("--dtype", "float16"), "--dtype"},
		{"a loader of the picture engine", goodWith("--diffusion-load-format", "diffusers"), "--diffusion-load-format"},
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
		{"batch budget low", goodWith("--max-num-batched-tokens", "2048"), ""},
		{"batch budget high", goodWith("--max-num-batched-tokens", "65536"), ""},
		{"batch budget below", goodWith("--max-num-batched-tokens", "2047"), "--max-num-batched-tokens"},
		{"batch budget above", goodWith("--max-num-batched-tokens", "65537"), "--max-num-batched-tokens"},
		{"batch budget twice", goodWith("--max-num-batched-tokens", "4096", "--max-num-batched-tokens", "4096"), "--max-num-batched-tokens"},
		{"batch budget without a value", goodWith("--max-num-batched-tokens"), "--max-num-batched-tokens"},
		{"offloading low", goodWith("--kv-offloading-size", "1"), ""},
		{"offloading high", goodWith("--kv-offloading-size", "1024"), ""},
		{"offloading below", goodWith("--kv-offloading-size", "0"), "--kv-offloading-size"},
		{"offloading above", goodWith("--kv-offloading-size", "1025"), "--kv-offloading-size"},
		{"offloading a fraction", goodWith("--kv-offloading-size", "1.5"), "--kv-offloading-size"},
		{"offloading twice", goodWith("--kv-offloading-size", "8", "--kv-offloading-size", "8"), "--kv-offloading-size"},
		{"offloading without a value", goodWith("--kv-offloading-size"), "--kv-offloading-size"},
		{"drafting 1", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":1}`), ""},
		{"drafting 4", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":4}`), ""},
		{"drafting 0", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":0}`), "--speculative-config"},
		{"drafting 5", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":5}`), "--speculative-config"},
		{"drafting with a model after", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":1,"model":"org/other"}`), "--speculative-config"},
		{"drafting with a model before", goodWith("--speculative-config", `{"model":"org/other","method":"mtp","num_speculative_tokens":1}`), "--speculative-config"},
		{"drafting with text before", goodWith("--speculative-config", `x{"method":"mtp","num_speculative_tokens":1}`), "--speculative-config"},
		{"drafting another method", goodWith("--speculative-config", `{"method":"ngram","num_speculative_tokens":1}`), "--speculative-config"},
		{"drafting with a space", goodWith("--speculative-config", `{"method":"mtp", "num_speculative_tokens":1}`), "--speculative-config"},
		{"drafting with a further member", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":1,"draft_tensor_parallel_size":1}`), "--speculative-config"},
		{"drafting with a line break after", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":1}`+"\n"), "--speculative-config"},
		{"drafting twice", goodWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":1}`, "--speculative-config", `{"method":"mtp","num_speculative_tokens":1}`), "--speculative-config"},
		{"drafting without a value", goodWith("--speculative-config"), "--speculative-config"},
		{"the threads of llama.cpp", goodWith("-t", "4"), "-t"},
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

// --language-model-only is a switch like --enable-auto-tool-choice: no value after it, or the value is a stray one.
// The three flags of a run with pictures take the one text the recipe sends and no other.
func TestPictureFlagsTakeOnlyTheirOwnValue(t *testing.T) {
	const limit = `{"image":4,"video":0,"audio":0}`
	if got := goodValidate(goodWith("--limit-mm-per-prompt", limit, "--mm-processor-cache-gb", "0", "--allowed-media-domains", "none.invalid")); got != nil {
		t.Errorf("refused: %+v", *got)
	}
	for flag, values := range map[string][]string{
		"--limit-mm-per-prompt":   {`{"image":5,"video":0,"audio":0}`, `{"image":4}`, "4"},
		"--mm-processor-cache-gb": {"1", "4"},
		"--allowed-media-domains": {"example.com", "none.invalid.example.com", "*"},
	} {
		for _, value := range values {
			if got := goodValidate(goodWith(flag, value)); got == nil || got.flag != flag {
				t.Errorf("%s %q: got %+v, want a refusal of the flag", flag, value, got)
			}
		}
	}
}

func TestLanguageModelOnlyIsAllowedWithoutAValue(t *testing.T) {
	if got := goodValidate(goodWith("--language-model-only")); got != nil {
		t.Errorf("refused: %+v", *got)
	}
	if got := goodValidate(goodWith("--enable-auto-tool-choice", "--tool-call-parser", "hermes", "--language-model-only")); got != nil {
		t.Errorf("refused beside the tool flags: %+v", *got)
	}
}

func TestLanguageModelOnlyWithAValueIsRefused(t *testing.T) {
	for _, value := range []string{"true", "1"} {
		got := goodValidate(goodWith("--language-model-only", value))
		if got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != "--language-model-only" {
			t.Errorf("value %q: got %+v, want 422 argument_not_allowed --language-model-only", value, got)
		}
	}
	if got := goodValidate(goodWith("--language-model-only", "--language-model-only")); got == nil || got.flag != "--language-model-only" {
		t.Errorf("a repeated flag: got %+v", got)
	}
}

// --no-enable-extensible-kv-cache is a switch of the vllm table only: it takes no value, and the status says it for that kind alone.
func TestOldKVCacheSizingIsAVllmSwitch(t *testing.T) {
	const flag = "--no-enable-extensible-kv-cache"
	if got := goodValidate(goodWith(flag)); got != nil {
		t.Errorf("refused: %+v", *got)
	}
	for name, got := range map[string]*refusal{
		"with a value":  goodValidate(goodWith(flag, "true")),
		"in the = form": goodValidate(goodWith(flag + "=true")),
		"twice":         goodValidate(goodWith(flag, flag)),
		"on basalt":     validateOn(testBasalt, basaltWith(flag)),
		"on llama.cpp":  validateLlama(append(llamaGood(), flag), llamaEnv()),
	} {
		if got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != flag {
			t.Errorf("%s: got %+v, want 422 argument_not_allowed %s", name, got, flag)
		}
	}
	// the other spelling is the engine's own default, and nothing sends it
	if got := goodValidate(goodWith("--enable-extensible-kv-cache")); got == nil || got.flag != "--enable-extensible-kv-cache" {
		t.Errorf("--enable-extensible-kv-cache: got %+v", got)
	}
	_, body := callAgent(newTestAgent(newFake()), "GET", "/v1/status", "", agentKey)
	var status struct{ Flags map[string][]string }
	if err := json.Unmarshal([]byte(body), &status); err != nil {
		t.Fatal(err)
	}
	for kind := range kinds {
		if slices.Contains(status.Flags[kind], flag) != (kind == "vllm") {
			t.Errorf("%s: the status says %v", kind, status.Flags[kind])
		}
	}
}

// The words the platform's recipe can send (EngineRecipe: by the chat template for tools, by the model type for reasoning), and no other.
func TestEveryParserWordOfTheRecipeIsAccepted(t *testing.T) {
	for flag, words := range map[string][]string{
		"--tool-call-parser": {"hermes", "qwen3_xml", "glm47", "gemma4"},
		"--reasoning-parser": {"qwen3", "gemma4", "glm45"},
	} {
		for _, word := range words {
			if got := goodValidate(goodWith(flag, word)); got != nil {
				t.Errorf("%s %s: refused: %+v", flag, word, *got)
			}
		}
	}
	for flag, word := range map[string]string{"--tool-call-parser": "pythonic", "--reasoning-parser": "deepseek_r1"} {
		if got := goodValidate(goodWith(flag, word)); got == nil || got.code != "argument_not_allowed" || got.flag != flag {
			t.Errorf("%s %s: got %+v, want argument_not_allowed %s", flag, word, got, flag)
		}
	}
}

// --reasoning-parser takes one value, a known word.
func TestReasoningParserTakesOneKnownWord(t *testing.T) {
	if got := goodValidate(goodWith("--reasoning-parser", "qwen3")); got != nil {
		t.Errorf("refused: %+v", *got)
	}
	if got := goodValidate(goodWith("--enable-auto-tool-choice", "--tool-call-parser", "hermes", "--reasoning-parser", "qwen3", "--tensor-parallel-size", "2")); got != nil {
		t.Errorf("refused beside the tool and tensor flags: %+v", *got)
	}
	for _, args := range [][]string{
		goodWith("--reasoning-parser", "deepseek_r1"),
		goodWith("--reasoning-parser", "QWEN3"),
		goodWith("--reasoning-parser"),                                         // no value
		goodWith("--reasoning-parser", "--language-model-only"),                // the next token is a flag
		goodWith("--reasoning-parser", "qwen3", "--reasoning-parser", "qwen3"), // repeated
		goodWith("--reasoning-parser=qwen3"),                                   // the --flag=value form is named by the flag alone
	} {
		got := goodValidate(args)
		if got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != "--reasoning-parser" {
			t.Errorf("%v: got %+v, want 422 argument_not_allowed --reasoning-parser", args[len(goodArgs()):], got)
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
	lastGrace                               int           // the grace of the last Stop
	lastLogN                                int           // the n of the last Logs call
	entered                                 chan struct{} // one send per EnsureImage call
	gate                                    chan struct{} // EnsureImage waits for it to close (nil: no wait)
	ignoreCtx                               bool          // the wait goes on after the context ends, like a pull that finishes at the wrong moment
	ensureErr, createErr, startErr, findErr error
	ensureErrs                              []error // what the first calls of EnsureImage answer, one each; then ensureErr
	findDelay                               time.Duration
	onCreate                                func()
	stopGate                                chan struct{} // Stop waits for it to close (nil: no wait)
	logs                                    []string
	has                                     bool // what HasImage answers
	hasErr                                  error
	figs                                    chan pullFigures // EnsureImage reports what the test sends here while it waits for the gate

	// the exec calls of the GPU read
	execs, runningCalls int
	execName            string
	execCmd             []string
	execID              string
	execLines           []string
	execExit            int
	execErr             error
	execGate            chan struct{} // Exec waits for it to close or for its context (nil: no wait)
	execEntered         chan struct{} // one send per Exec call
	running             bool
	runningErr          error
	lastRunningID       string
}

func newFake() *fakeDocker {
	return &fakeDocker{entered: make(chan struct{}, 32), execEntered: make(chan struct{}, 32), execID: "x1"}
}

func (f *fakeDocker) Exec(ctx context.Context, name string, cmd []string) (string, []string, int, error) {
	f.mu.Lock()
	f.execs++
	f.execName, f.execCmd = name, slices.Clone(cmd)
	id, lines, exit, err, gate := f.execID, slices.Clone(f.execLines), f.execExit, f.execErr, f.execGate
	f.mu.Unlock()
	f.execEntered <- struct{}{}
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return id, nil, 0, ctx.Err()
		}
	}
	return id, lines, exit, err
}

func (f *fakeDocker) ExecRunning(ctx context.Context, id string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runningCalls++
	f.lastRunningID = id
	return f.running, f.runningErr
}

func (f *fakeDocker) HasImage(ctx context.Context, image string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.has, f.hasErr
}

func (f *fakeDocker) EnsureImage(ctx context.Context, image string, report func(pullFigures)) error {
	f.mu.Lock()
	f.ensured++
	gate, ignore, err, figs := f.gate, f.ignoreCtx, f.ensureErr, f.figs
	if len(f.ensureErrs) > 0 {
		err, f.ensureErrs = f.ensureErrs[0], f.ensureErrs[1:]
	}
	f.mu.Unlock()
	f.entered <- struct{}{}
	if gate != nil {
		if ignore {
			<-gate
		} else {
			for waiting := true; waiting; {
				select {
				case fig := <-figs: // never with a nil channel
					report(fig)
				case <-gate:
					waiting = false
				case <-ctx.Done():
					return ctx.Err()
				}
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
		f.ctr, f.spec = &Container{ID: s.ID, Body: s.Body, Repo: s.Repo, State: "created"}, s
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
	gate := f.stopGate
	f.mu.Unlock()
	if gate != nil {
		<-gate
	}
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

func (f *fakeDocker) RemoveCompiled(ctx context.Context) error { return nil }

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
	a := newAgent(agentKey, []string{testImage}, f, log.New(io.Discard, "", 0))
	a.cpuMax = func() string { return "" } // a CPU limit of the machine that runs the tests is no part of them
	return a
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

// statusHead is a status body without what it says about the disk, the machine and the cache (tested on their own).
func statusHead(body string) string {
	head, _, _ := strings.Cut(body, `,"diskFreeBytes":`)
	return head + "}"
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
	wantCall(t, "no engine", code, statusHead(body), 200, `{"version":"3","images":["`+testImage+`"],"engine":null,"download":true}`)
	putEngine(a, "e1", goodArgs())
	code, body = callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "pulling", code, statusHead(body), 200, `{"version":"3","images":["`+testImage+`"],"engine":{"id":"e1","phase":"PULLING"},"download":true}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "running", code, statusHead(body), 200, `{"version":"3","images":["`+testImage+`"],"engine":{"id":"e1","phase":"RUNNING"},"download":true}`)
}

func TestStatusAnswersImagesFromTheAllowList(t *testing.T) {
	two := []string{"registry.example/a@sha256:" + strings.Repeat("1", 64), "registry.example/b@sha256:" + strings.Repeat("2", 64)}
	_, body := callAgent(newAgent(agentKey, two, newFake(), log.New(io.Discard, "", 0)), "GET", "/v1/status", "", agentKey)
	if want := `{"version":"3","images":["` + two[0] + `","` + two[1] + `"],"engine":null,"download":true}`; statusHead(body) != want {
		t.Errorf("got %s, want %s", body, want)
	}
	_, body = callAgent(newAgent(agentKey, nil, newFake(), log.New(io.Discard, "", 0)), "GET", "/v1/status", "", agentKey)
	if want := `{"version":"3","images":[],"engine":null,"download":true}`; statusHead(body) != want {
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
			wantCall(t, "stopping", code, body, 200, `{"id":"e1","phase":"STOPPING","exitCode":null,"error":null,"log":[],"pull":null}`)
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
	wantCall(t, "get", code, body, 200, `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":[],"pull":null}`)
	code, body = callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "status", code, statusHead(body), 200, `{"version":"3","images":["`+testImage+`"],"engine":{"id":"e1","phase":"FAILED"},"download":true}`)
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
	a.pullBackoff = noBackoff
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "FAILED")
	_, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	if want := `{"id":"e1","phase":"FAILED","exitCode":null,"error":"image_pull_failed","log":["registry unreachable"],"pull":null}`; body != want {
		t.Errorf("pull failure: got %s", body)
	}
	code, body := putEngine(a, "e1", goodArgs())
	wantCall(t, "a repeat of a failed engine", code, body, 200, `{"id":"e1","phase":"FAILED"}`)
	if f.count(&f.ensured) != 5 { // the five tries of the first PUT
		t.Error("a repeat of a failed engine pulled again")
	}
	callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")

	f.ensureErr, f.startErr = nil, errors.New("no such device")
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "FAILED")
	_, body = callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	if want := `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":["no such device"],"pull":null}`; body != want {
		t.Errorf("start failure: got %s", body)
	}
	callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	waitGone(t, a, "e1")
	if f.container() != nil {
		t.Error("the container of a failed start was kept")
	}
}

// A refusal's text is the daemon's and may echo what the daemon was given: the keys and a token go before the cut, so no part of one is left, also
// where the cut of 1000 bytes would have gone through it.
func TestTheLogOfARefusedStartHidesTheSecrets(t *testing.T) {
	for name, secret := range map[string]string{"the engine key": testKey, "the agent key": agentKey, "a Hugging Face token": goodToken} {
		for where, msg := range map[string]string{
			"in a short text": "refused " + secret,
			// the last 997 bytes of the text as Docker said it begin inside the secret, 20 characters before its end
			"across the cut": strings.Repeat("x", 500) + secret + strings.Repeat("y", 977),
		} {
			var out syncBuf
			f := newFake()
			f.startErr = &apiError{500, msg}
			a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
			putEngine(a, "e1", goodArgs())
			waitPhase(t, a, "e1", "FAILED")
			_, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
			for what, got := range map[string]string{"the answer": body, "the agent's log": out.String()} {
				if !strings.Contains(got, "***") || strings.Contains(got, secret[:10]) || strings.Contains(got, secret[len(secret)-10:]) {
					t.Errorf("%s, %s, %s: %q", name, where, what, got)
				}
			}
		}
	}
}

// The text is cut into lines where the runtime joins its words, a text with nothing in it is no line, and the cut never splits a character.
func TestTheLinesOfARefusedStart(t *testing.T) {
	for name, c := range map[string]struct {
		msg  string
		want []string
	}{
		"blank parts":      {": one: : two\nthree: ", []string{"one", "two", "three"}},
		"two byte letters": {strings.Repeat("é", 800), []string{"..." + strings.Repeat("é", 498)}},
	} {
		f := newFake()
		f.startErr = &apiError{500, c.msg}
		_, lines := failedEngine(t, newTestAgent(f))
		sameLines(t, name, lines, c.want)
	}
	f := newFake()
	f.startErr = &apiError{500, ""}
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "FAILED")
	code, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	wantCall(t, "no text", code, body, 200, `{"id":"e1","phase":"FAILED","exitCode":null,"error":"engine_start_failed","log":[],"pull":null}`)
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
	a.pullBackoff = noBackoff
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

// ---- the GPU read: GET /v1/engine/{id}/gpu ----

const wantGpuCmd = "nvidia-smi --query-gpu=index,memory.used,memory.total,utilization.gpu,temperature.gpu,power.draw," +
	"driver_version,power.limit,power.max_limit,pcie.link.gen.max,pcie.link.width.current --format=csv,noheader,nounits"

// notAsked are the five newer fields of a line from a card that reports none of them, and nulls is what the answer then says.
const (
	notAsked = ", [N/A], [N/A], [N/A], [N/A], [N/A]"
	nulls    = `,"driver":null,"powerLimitWatts":null,"powerMaxWatts":null,"pcieGen":null,"pcieWidth":null`
)

const noReading = `{"code":"gpu_unavailable"}`

func gpuAgent(t *testing.T, f *fakeDocker, lines ...string) *Agent {
	t.Helper()
	f.execLines = lines
	a := newTestAgent(f)
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "RUNNING")
	return a
}

// execEntered waits until the fake's Exec has been called, so that a test that blocks it does not wait for ever when it is never called.
func execEntered(t *testing.T, f *fakeDocker) {
	t.Helper()
	select {
	case <-f.execEntered:
	case <-time.After(3 * time.Second):
		t.Fatal("Exec was never called")
	}
}

func getGPU(a *Agent) (int, string) { return callAgent(a, "GET", "/v1/engine/e1/gpu", "", agentKey) }

func TestGpuTwoCardsGiveTwoObjectsAndTheCommandIsFixed(t *testing.T) {
	f := newFake()
	a := gpuAgent(t, f, "0, 5123, 8192, 37, 61, 142.31, 580.65.06, 300.00, 350.00, 4, 16", "1, 0, 8192, 0, 40, 25.5"+notAsked)
	code, body := getGPU(a)
	wantCall(t, "two cards", code, body, 200, `{"gpus":[`+
		`{"index":0,"memoryUsedMib":5123,"memoryTotalMib":8192,"utilizationPercent":37,"temperatureC":61,"powerWatts":142.31,`+
		`"driver":"580.65.06","powerLimitWatts":300,"powerMaxWatts":350,"pcieGen":4,"pcieWidth":16},`+
		`{"index":1,"memoryUsedMib":0,"memoryTotalMib":8192,"utilizationPercent":0,"temperatureC":40,"powerWatts":25.5`+nulls+`}]}`)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.execName != "carmona-engine-e1" || strings.Join(f.execCmd, " ") != wantGpuCmd || len(f.execCmd) != 3 {
		t.Errorf("the exec was %q %q, want the fixed command in the engine's container", f.execName, f.execCmd)
	}
	if f.runningCalls != 0 {
		t.Error("a clean read asked Docker whether an exec still runs")
	}
}

func TestGpuNotAvailableFieldsAreNull(t *testing.T) {
	f := newFake()
	a := gpuAgent(t, f, "0, [N/A], [Not Supported], , 61, [N/A], [N/A], [Not Supported], , [N/A], [N/A]")
	code, body := getGPU(a)
	wantCall(t, "nulls", code, body, 200, `{"gpus":[{"index":0,"memoryUsedMib":null,"memoryTotalMib":null,"utilizationPercent":null,"temperatureC":61,"powerWatts":null`+nulls+`}]}`)
}

func TestGpuSixteenCardsAreRead(t *testing.T) {
	f := newFake()
	var lines []string
	for i := 0; i < 16; i++ {
		lines = append(lines, strconv.Itoa(i)+", 1, 2, 3, 4, 5"+notAsked)
	}
	a := gpuAgent(t, f, lines...)
	code, body := getGPU(a)
	var got struct{ Gpus []struct{ Index int } }
	if err := json.Unmarshal([]byte(body), &got); err != nil || code != 200 || len(got.Gpus) != 16 || got.Gpus[15].Index != 15 {
		t.Errorf("16 cards: got %d %s", code, body)
	}
}

func TestGpuOutputThatIsNotAReadingIs503(t *testing.T) {
	good := "0, 5123, 8192, 37, 61, 142.31"
	var seventeen []string
	for i := 0; i < 17; i++ {
		seventeen = append(seventeen, strconv.Itoa(i)+", 1, 2, 3, 4, 5")
	}
	for name, lines := range map[string][]string{
		"17 lines":             seventeen,
		"NaN":                  {"0, NaN, 8192, 37, 61, 142.31"},
		"NaN power":            {"0, 1, 8192, 37, 61, NaN"},
		"Inf":                  {"0, 1, 8192, 37, 61, Inf"},
		"+Inf":                 {"0, 1, +Inf, 37, 61, 5"},
		"1e999":                {"0, 1, 1e999, 37, 61, 5"},
		"power 1e999":          {"0, 1, 2, 37, 61, 1e999"},
		"an exponent":          {"0, 1e3, 8192, 37, 61, 5"},
		"negative":             {"0, -1, 8192, 37, 61, 5"},
		"ten digits":           {"0, 1234567890, 8192, 37, 61, 5"},
		"power 4 decimals":     {"0, 1, 2, 37, 61, 142.3456"},
		"power 7 digits":       {"0, 1, 2, 37, 61, 1234567"},
		"power hex":            {"0, 1, 2, 37, 61, 0x10"},
		"a unit left in":       {"0, 5123 MiB, 8192, 37, 61, 5"},
		"index 256":            {"256, 1, 2, 3, 4, 5"},
		"index not available":  {"[N/A], 1, 2, 3, 4, 5"},
		"index repeated":       {"0, 1, 2, 3, 4, 5", "0, 1, 2, 3, 4, 5"},
		"index descending":     {"1, 1, 2, 3, 4, 5", "0, 1, 2, 3, 4, 5"},
		"a blank line between": {good, "", "1, 1, 2, 3, 4, 5"},
	} {
		for i := range lines {
			if lines[i] != "" {
				lines[i] += notAsked
			}
		}
		f := newFake()
		a := gpuAgent(t, f, lines...)
		code, body := getGPU(a)
		wantCall(t, name, code, body, 503, noReading)
	}
	for name, lines := range map[string][]string{ // as they stand: here the count is what refuses
		"no line":       nil,
		"text":          {"No devices were found"},
		"six fields":    {good},
		"ten fields":    {good + ", 580.65.06, 300, 350, 4"},
		"twelve fields": {good + notAsked + ", 16"},
	} {
		code, body := getGPU(gpuAgent(t, newFake(), lines...))
		wantCall(t, name, code, body, 503, noReading)
	}
	f := newFake()
	f.execExit = 1
	a := gpuAgent(t, f, good+notAsked)
	code, body := getGPU(a)
	wantCall(t, "exit code 1 with a good line", code, body, 503, noReading)
}

func TestGpuAnswersByTheStateOfTheEngine(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	code, body := getGPU(a)
	wantCall(t, "no engine", code, body, 404, `{"code":"unknown_engine"}`)
	f.gate = make(chan struct{})
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "PULLING")
	code, body = getGPU(a)
	wantCall(t, "a pull", code, body, 409, `{"code":"engine_not_running"}`)
	close(f.gate)
	waitPhase(t, a, "e1", "RUNNING")
	code, body = callAgent(a, "GET", "/v1/engine/e2/gpu", "", agentKey)
	wantCall(t, "another id", code, body, 404, `{"code":"unknown_engine"}`)
	f.execLines = []string{"0, 1, 2, 3, 4, 5" + notAsked}
	code, _ = getGPU(a)
	wantCall(t, "running", code, "", 200, "")
	for _, s := range []string{"exited", "dead", "created", "removing"} {
		f.setState(s, 1)
		code, body = getGPU(a)
		wantCall(t, s, code, body, 409, `{"code":"engine_not_running"}`)
	}
	if n := f.count(&f.execs); n != 1 {
		t.Errorf("%d execs, want only the one of the running engine", n)
	}
}

func TestGpuDockerAnswersAreMappedAndLogged(t *testing.T) {
	canary := "CANARY-DAEMON-TEXT"
	for name, c := range map[string]struct {
		err  error
		code int
		body string
	}{
		"not running":          {errNotRunning, 409, `{"code":"engine_not_running"}`},
		"apiError 500":         {&apiError{500, canary}, 503, noReading},
		"apiError 404 inside":  {&apiError{404, canary}, 503, noReading},
		"another error":        {errors.New(canary), 503, noReading},
		"a stream not framed":  {errors.New("docker: the log is not a framed stream"), 503, noReading},
		"the socket is gone":   {&net.OpError{Op: "dial", Err: errors.New(canary)}, 503, `{"code":"docker_unavailable"}`},
		"still running at end": {errExecRunning, 503, noReading},
	} {
		var out syncBuf
		f := newFake()
		f.execErr = c.err
		f.execLines = []string{"0, 1, 2, 3, 4, 5"}
		a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
		putEngine(a, "e1", goodArgs())
		waitPhase(t, a, "e1", "RUNNING")
		code, body := getGPU(a)
		wantCall(t, name, code, body, c.code, c.body)
		if strings.Contains(out.String(), canary) || strings.Contains(body, canary) {
			t.Errorf("%s: Docker's text was logged or sent: %q", name, out.String())
		}
		if c.code == 503 && c.body == noReading && !strings.Contains(out.String(), "GET /v1/engine/{id}/gpu") {
			t.Errorf("%s: no log line of the route: %q", name, out.String())
		}
	}
	var out syncBuf
	f := newFake()
	f.execErr = &apiError{500, canary}
	a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
	putEngine(a, "e1", goodArgs())
	waitPhase(t, a, "e1", "RUNNING")
	getGPU(a)
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); len(lines) != 1 || !strings.Contains(lines[0], "500") {
		t.Errorf("want ONE log line with Docker's status, got %q", out.String())
	}
	f.findErr = errors.New("daemon down")
	code, body := getGPU(a)
	wantCall(t, "the lookup fails", code, body, 503, `{"code":"docker_unavailable"}`)
}

func TestGpuRoutingAndTheKey(t *testing.T) {
	f := newFake()
	a := gpuAgent(t, f, "0, 1, 2, 3, 4, 5"+notAsked)
	code, body := callAgent(a, "GET", "/v1/engine/e1/gpu", "", "")
	wantCall(t, "no bearer", code, body, 401, "")
	code, body = callAgent(a, "GET", "/v1/engine/e1/gpu", "", "wrong-key-0123456789-0123456789-0123456789")
	wantCall(t, "wrong bearer", code, body, 401, "")
	for _, m := range []string{"PUT", "DELETE", "POST", "PATCH"} {
		for _, p := range []string{"/v1/engine/e1/gpu", "/v1/engine/e1/gpu/"} {
			code, body = callAgent(a, m, p, putBody(goodArgs(), testKey), agentKey)
			wantCall(t, m+" "+p, code, body, 400, `{"code":"invalid_request"}`)
		}
	}
	for _, p := range []string{"/v1/engine/e1/gpu/", "/v1/engine//gpu", "/v1/engine/E1/gpu", "/v1/engine/e1/gpu/x", "/v1/engine/e1/GPU"} {
		code, body = callAgent(a, "GET", p, "", agentKey)
		wantCall(t, "GET "+p, code, body, 400, `{"code":"invalid_request"}`)
	}
	code, body = callAgent(a, "GET", "/v1/engine/gpu", "", agentKey)
	wantCall(t, "GET /v1/engine/gpu reaches get", code, body, 404, `{"code":"unknown_engine"}`)
	if n, s := f.count(&f.execs), f.count(&f.stops); n != 0 || s != 0 {
		t.Errorf("%d execs and %d stops for calls that are not a GPU read", n, s)
	}
}

func TestGpuReadRunsOutsideTheLockOfTheAgent(t *testing.T) {
	f := newFake()
	f.execGate = make(chan struct{})
	a := gpuAgent(t, f, "0, 1, 2, 3, 4, 5"+notAsked)
	done := make(chan int)
	go func() { code, _ := getGPU(a); done <- code }()
	execEntered(t, f)
	answered := make(chan int)
	go func() { code, _ := callAgent(a, "GET", "/v1/status", "", agentKey); answered <- code }()
	select {
	case code := <-answered:
		if code != 200 {
			t.Errorf("status answered %d during an exec", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the status read waits for the exec: the lock is held around it")
	}
	close(f.execGate)
	if code := <-done; code != 200 {
		t.Errorf("the read answered %d", code)
	}
}

func TestGpuASecondReadDuringAnExecIs503AtOnce(t *testing.T) {
	f := newFake()
	f.execGate = make(chan struct{})
	a := gpuAgent(t, f, "0, 1, 2, 3, 4, 5"+notAsked)
	done := make(chan int)
	go func() { code, _ := getGPU(a); done <- code }()
	execEntered(t, f)
	code, body := getGPU(a)
	wantCall(t, "the second read", code, body, 503, noReading)
	if n := f.count(&f.execs); n != 1 {
		t.Errorf("%d execs, want 1", n)
	}
	close(f.execGate)
	if code := <-done; code != 200 {
		t.Errorf("the first read answered %d", code)
	}
	if code, _ := getGPU(a); code != 200 || f.count(&f.execs) != 2 {
		t.Errorf("after the first read ended: %d, %d execs", code, f.count(&f.execs))
	}
}

func TestGpuAfterATimeoutNoNewExecUntilTheOldOneEnds(t *testing.T) {
	f := newFake()
	f.execGate = make(chan struct{}) // never closed: nvidia-smi hangs
	f.execID, f.running = "x9", true
	a := gpuAgent(t, f, "0, 1, 2, 3, 4, 5"+notAsked)
	a.gpuTimeout = 50 * time.Millisecond
	code, body := getGPU(a)
	wantCall(t, "the timeout", code, body, 503, noReading)
	for i := 0; i < 2; i++ {
		code, body = getGPU(a)
		wantCall(t, "while it runs", code, body, 503, noReading)
	}
	f.mu.Lock()
	execs, asked, id := f.execs, f.runningCalls, f.lastRunningID
	f.mu.Unlock()
	if execs != 1 || asked != 2 || id != "x9" {
		t.Errorf("%d execs, %d asks about %q: want 1, 2, x9", execs, asked, id)
	}
	f.mu.Lock()
	f.runningErr = errors.New("docker down")
	f.mu.Unlock()
	code, body = getGPU(a)
	wantCall(t, "the ask fails", code, body, 503, noReading)
	f.mu.Lock()
	f.runningErr, f.running, f.execGate, f.execID = nil, false, nil, "x10"
	f.mu.Unlock()
	code, _ = getGPU(a)
	if f.count(&f.execs) != 2 || code != 200 {
		t.Errorf("after the old exec ended: %d, %d execs", code, f.count(&f.execs))
	}
	getGPU(a)
	if f.count(&f.runningCalls) != 4 {
		t.Error("a clean read left the old exec id behind")
	}
}

func TestGpuReadDoesNotDelayAStop(t *testing.T) {
	f := newFake()
	f.execGate = make(chan struct{})
	a := gpuAgent(t, f, "0, 1, 2, 3, 4, 5"+notAsked)
	go getGPU(a)
	execEntered(t, f)
	code, _ := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, "", 202, "")
	waitGone(t, a, "e1")
	close(f.execGate)
}

// W2-16: a real machine prints decimals in the four whole-number fields.
func TestGpuDecimalsAreRoundedToWholeNumbers(t *testing.T) {
	f := newFake()
	a := gpuAgent(t, f, "0, 5921, 8192, 0, 51.94, 51.99"+notAsked, "1, 5921, 8192, 0, 49.47, 23.61"+notAsked)
	code, body := getGPU(a)
	wantCall(t, "measured lines", code, body, 200, `{"gpus":[`+
		`{"index":0,"memoryUsedMib":5921,"memoryTotalMib":8192,"utilizationPercent":0,"temperatureC":52,"powerWatts":51.99`+nulls+`},`+
		`{"index":1,"memoryUsedMib":5921,"memoryTotalMib":8192,"utilizationPercent":0,"temperatureC":49,"powerWatts":23.61`+nulls+`}]}`)
	// a decimal in each of the other three whole-number fields, so that putting any one of them back to optInt fails
	code, body = getGPU(gpuAgent(t, newFake(), "0, 5921.4, 8192.5, 0.6, 49.47, 23.61"+notAsked))
	wantCall(t, "decimals in memory and utilization", code, body, 200,
		`{"gpus":[{"index":0,"memoryUsedMib":5921,"memoryTotalMib":8193,"utilizationPercent":1,"temperatureC":49,"powerWatts":23.61`+nulls+`}]}`)
	for in, want := range map[string]int{"49.5": 50, "49.499": 49, "0.4": 0, "0.5": 1, "5921.0": 5921} {
		f := newFake()
		code, body := getGPU(gpuAgent(t, f, "0, 1, 2, 3, "+in+", 5"+notAsked))
		wantCall(t, "rounding "+in, code, body, 200, `{"gpus":[{"index":0,"memoryUsedMib":1,"memoryTotalMib":2,"utilizationPercent":3,"temperatureC":`+strconv.Itoa(want)+`,"powerWatts":5`+nulls+`}]}`)
	}
}

func TestGpuDecimalFormsThatStayRefused(t *testing.T) {
	for name, line := range map[string]string{
		"NaN":                "0, 1, 2, 3, NaN, 5",
		"Inf":                "0, 1, 2, 3, Inf, 5",
		"exponent":           "0, 1, 2, 3, 1e3, 5",
		"plus sign":          "0, 1, 2, 3, +5.5, 5",
		"minus sign":         "0, 1, 2, 3, -4.5, 5",
		"leading dot":        "0, .5, 2, 3, 4, 5",
		"trailing dot":       "0, 1, 2, 3, 5., 5",
		"4 decimals":         "0, 1, 2, 3, 49.4999, 5",
		"ten digits":         "0, 1234567890.5, 2, 3, 4, 5",
		"index with decimal": "0.0, 1, 2, 3, 4, 5",
		"two dots":           "0, 1, 2, 3, 4.5.6, 5",
		"letter for the dot": "0, 1, 2, 3, 49x5, 5",
		"comma decimal":      "0, 1, 2, 3, 49,5, 5",
	} {
		f := newFake()
		code, body := getGPU(gpuAgent(t, f, line+notAsked))
		wantCall(t, name, code, body, 503, noReading)
	}
}

func TestGpuANewFieldNeverCostsTheReading(t *testing.T) {
	const six = "0, 1, 2, 3, 4, 5"
	for name, c := range map[string]struct{ new, want string }{
		"nonsense":              {", 580.65 beta, NaN, 1e999, four, -1", nulls},
		"an unknown error":      {", [Unknown Error], [Unknown Error], [Unknown Error], [Unknown Error], [Unknown Error]", nulls},
		"units and decimals":    {", 580.65.06-open, 300 W, 3.4567, 4.5, x16", nulls},
		"a driver of 20":        {", 1.2.3.4.5.6.7.8.9.10, [N/A], [N/A], [N/A], [N/A]", `,"driver":"1.2.3.4.5.6.7.8.9.10","powerLimitWatts":null,"powerMaxWatts":null,"pcieGen":null,"pcieWidth":null`},
		"a driver of 21":        {", 1.2.3.4.5.6.7.8.9.100, [N/A], [N/A], [N/A], [N/A]", nulls},
		"one wrong among right": {", 580.65.06, [N/A], 350.00, Gen4, 16", `,"driver":"580.65.06","powerLimitWatts":null,"powerMaxWatts":350,"pcieGen":null,"pcieWidth":16`},
	} {
		code, body := getGPU(gpuAgent(t, newFake(), six+c.new))
		wantCall(t, name, code, body, 200, `{"gpus":[{"index":0,"memoryUsedMib":1,"memoryTotalMib":2,"utilizationPercent":3,"temperatureC":4,"powerWatts":5`+c.want+`}]}`)
	}
}

// ---- the speed settings ----

// /dev/shm is memory: the cache of --kv-offloading-size and 16 GiB beside it must fit the machine's.
func TestOffloadingNeedsItsSizeAnd16GiBMoreOfRAM(t *testing.T) {
	ram := func(gib uint64) func() (uint64, error) { return func() (uint64, error) { return gib << 30, nil } }
	unknown := func() (uint64, error) { return 0, errors.New("no reading") }
	for name, c := range map[string]struct {
		mem  func() (uint64, error)
		args []string
		ok   bool
		shm  int // GiB of /dev/shm over the 2 of every engine
	}{
		"16 on 32":                           {ram(32), goodWith("--kv-offloading-size", "16"), true, 16},
		"17 on 32":                           {ram(32), goodWith("--kv-offloading-size", "17"), false, 0},
		"1, memory not known":                {unknown, goodWith("--kv-offloading-size", "1"), false, 0},
		"without the flag on 32":             {ram(32), goodArgs(), true, 0},
		"without the flag, memory not known": {unknown, goodArgs(), true, 0},
	} {
		f := newFake()
		a := newTestAgent(f)
		a.machine = readMachine(c.mem)
		code, body := putEngine(a, "e1", c.args)
		if !c.ok {
			wantCall(t, name, code, body, 422, `{"code":"argument_not_allowed","flag":"--kv-offloading-size"}`)
			if code == 422 && (f.count(&f.ensured) != 0 || f.container() != nil) {
				t.Errorf("%s: a refused request reached Docker", name)
			}
			continue
		}
		wantCall(t, name, code, body, 202, `{"id":"e1","phase":"PULLING"}`)
		waitPhase(t, a, "e1", "RUNNING")
		if f.spec.ShmExtraGiB != c.shm {
			t.Errorf("%s: asked for %d GiB of shared memory over the base, want %d", name, f.spec.ShmExtraGiB, c.shm)
		}
	}
}

// tableFlags is what GET /v1/status must say as flags: the keys of each kind's table, sorted.
func tableFlags() map[string][]string {
	m := map[string][]string{}
	for kind, table := range kinds {
		m[kind] = slices.Sorted(maps.Keys(table.flags))
	}
	return m
}

// The list is made from the tables, so a new row needs no edit elsewhere. The backend sends a speed setting only when it stands here.
func TestStatusSaysTheFlagsOfEveryKind(t *testing.T) {
	_, body := callAgent(newTestAgent(newFake()), "GET", "/v1/status", "", agentKey)
	var got struct{ Flags map[string][]string }
	if err := json.Unmarshal([]byte(body), &got); err != nil || !maps.EqualFunc(got.Flags, tableFlags(), slices.Equal[[]string]) {
		t.Errorf("want the flags of the tables %v, got %s", tableFlags(), body)
	}
	for kind, names := range map[string][]string{"vllm": {"--kv-offloading-size", "--max-num-batched-tokens", "--speculative-config"}, "llamacpp": {"-t"}, "omni": {"--diffusion-load-format", "--dtype"}} {
		for _, name := range names {
			if !slices.Contains(got.Flags[kind], name) {
				t.Errorf("%s: the status does not say %s", kind, name)
			}
		}
	}
}

// ---- the status: what the machine is ----

func TestStatusSaysWhatTheMachineIs(t *testing.T) {
	a := newTestAgent(newFake()) // as it starts: the memory of this very machine
	_, body := callAgent(a, "GET", "/v1/status", "", agentKey)
	var got struct {
		Machine *struct {
			Cores       int
			MemoryBytes uint64
		}
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || got.Machine == nil || got.Machine.Cores != runtime.GOMAXPROCS(0) || got.Machine.MemoryBytes == 0 {
		t.Errorf("want the cores and the memory of the machine, got %s", body)
	}
}

func TestStatusAnswersWithAnUnreadableMemory(t *testing.T) {
	a := newTestAgent(newFake())
	cores := strconv.Itoa(runtime.GOMAXPROCS(0))
	for want, mem := range map[string]func() (uint64, error){
		`"machine":{"cores":` + cores + `,"memoryBytes":null},`:         func() (uint64, error) { return 0, errors.New("no reading") },
		`"machine":{"cores":` + cores + `,"memoryBytes":134217728000},`: func() (uint64, error) { return 134_217_728_000, nil },
	} {
		a.machine = readMachine(mem)
		code, body := callAgent(a, "GET", "/v1/status", "", agentKey)
		if code != 200 || !strings.Contains(body, want) {
			t.Errorf("got %d %s, want %s", code, body, want)
		}
	}
}

func TestTheContainersMemoryLimitWinsWhenItIsSmaller(t *testing.T) {
	const meminfo = "MemTotal:       32000000 kB\nMemAvailable:   16384000 kB\n"
	const total = 32_768_000_000
	for name, c := range map[string]struct {
		limit string
		want  uint64
	}{
		"a smaller limit": {"8589934592\n", 8_589_934_592},
		"a larger limit":  {"68719476736\n", total},
		"max":             {"max\n", total},
		"no file":         {"", total},
	} {
		if got, err := totalMemory(meminfo, c.limit); err != nil || got != c.want {
			t.Errorf("%s: got %d, %v, want %d", name, got, err, c.want)
		}
	}
	if got, err := totalMemory("MemAvailable: 1 kB\n", "8589934592\n"); err == nil {
		t.Errorf("with no MemTotal the memory is not known, got %d", got)
	}
}

func TestTheContainersCPUQuotaWinsWhenItIsSmaller(t *testing.T) {
	for limit, want := range map[string]int{
		"1500000 100000\n": 15,
		"150000 100000":    1,
		"50000 100000":     1,
		"6400000 100000":   32,
		"max 100000\n":     32,
		"":                 32,
		"abc":              32,
		"100000":           32,
		"100000 0":         32,
		"-100000 100000":   32,
	} {
		if got := usableCores(limit, 32); got != want {
			t.Errorf("%q: got %d cores, want %d", limit, got, want)
		}
	}
}

func TestStatusSaysTheCoresOfTheContainersQuota(t *testing.T) {
	a := newTestAgent(newFake())
	a.machine.Cores = 32 // what the Go runtime said
	a.cpuMax = func() string { return "1500000 100000\n" }
	if _, body := callAgent(a, "GET", "/v1/status", "", agentKey); !strings.Contains(body, `"machine":{"cores":15,`) {
		t.Errorf("want 15 cores, got %s", body)
	}
}

// ---- a broken pull is tried again ----

// noBackoff is the pull's wait in the tests that do not look at it.
func noBackoff(int) time.Duration { return 0 }

// resetCause is what a reset connection says (made-up addresses); resetPull is the whole error of such a pull.
const (
	resetCause = "failed to copy: read tcp 192.0.2.1:40000->192.0.2.2:443: read: connection reset by peer"
	resetPull  = "docker: pull failed: " + resetCause
)

func TestAPullThatNoNewTryCanHelpFailsAtOnce(t *testing.T) {
	for name, err := range map[string]error{
		"manifest unknown":        errors.New("docker: pull failed: manifest unknown"),
		"not found":               errors.New("docker: pull failed: manifest for registry.example/engine not found"),
		"denied":                  errors.New("docker: pull failed: pull access denied for registry.example/engine"),
		"unauthorized":            errors.New("docker: pull failed: unexpected status from HEAD request: 401 Unauthorized"),
		"no matching manifest":    errors.New("docker: pull failed: no matching manifest for linux/arm64 in the manifest list entries"),
		"no space left on device": errors.New("docker: pull failed: write /var/lib/docker/tmp: no space left on device"),
		"a 404 of Docker":         &apiError{404, "gone"},
		"a 403 of Docker":         &apiError{403, "no"},
	} {
		t.Run(name, func(t *testing.T) {
			var out syncBuf
			f := newFake()
			f.ensureErr = err
			a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
			a.pullBackoff = noBackoff
			code, _ := failedEngine(t, a)
			if n := f.count(&f.ensured); code != "image_pull_failed" || n != 1 || strings.Contains(out.String(), "broke") {
				t.Errorf("%s after %d tries, want image_pull_failed after one; log %q", code, n, out.String())
			}
		})
	}
}

func TestATimeoutAndARateLimitOfDockerAreTriedAgain(t *testing.T) {
	for _, status := range []int{408, 429} {
		f := newFake()
		f.ensureErrs = []error{&apiError{status, "later"}}
		a := newTestAgent(f)
		a.pullBackoff = noBackoff
		putEngine(a, "e1", goodArgs())
		waitPhase(t, a, "e1", "RUNNING")
		if n := f.count(&f.ensured); n != 2 {
			t.Errorf("%d: %d tries, want 2", status, n)
		}
	}
}

func TestABrokenPullGetsFiveTriesAndKeepsTheLastText(t *testing.T) {
	var out syncBuf
	f := newFake()
	for i := 1; i <= 6; i++ { // the sixth is never asked for
		f.ensureErrs = append(f.ensureErrs, fmt.Errorf("broken try %d", i))
	}
	a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
	waits := []time.Duration{a.pullBackoff(1), a.pullBackoff(2), a.pullBackoff(3), a.pullBackoff(4)}
	if want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}; !slices.Equal(waits, want) {
		t.Errorf("the waits are %v, want %v", waits, want)
	}
	var asked []int
	a.pullBackoff = func(try int) time.Duration {
		asked = append(asked, try)
		return 0
	}
	code, lines := failedEngine(t, a)
	if code != "image_pull_failed" || f.count(&f.ensured) != 5 || !slices.Equal(asked, []int{1, 2, 3, 4}) {
		t.Errorf("%s after %d tries with the waits %v, want image_pull_failed after 5 with 1 to 4", code, f.count(&f.ensured), asked)
	}
	sameLines(t, "the engine's log", lines, []string{"broken try 5"})
	want := "pull: try 1 of 5 broke, again in 0 s: broken try 1\n" +
		"pull: try 2 of 5 broke, again in 0 s: broken try 2\n" +
		"pull: try 3 of 5 broke, again in 0 s: broken try 3\n" +
		"pull: try 4 of 5 broke, again in 0 s: broken try 4\n" +
		"engine e1: pull: broken try 5\n"
	if got := out.String(); got != want {
		t.Errorf("log:\n got  %q\n want %q", got, want)
	}
}

func TestDeleteDuringAWaitEndsItAtOnce(t *testing.T) {
	var out syncBuf
	f := newFake()
	f.ensureErr = errors.New(resetPull)
	a := newAgent(agentKey, []string{testImage}, f, log.New(&out, "", 0))
	a.pullBackoff = func(int) time.Duration { return time.Hour }
	waiting := func(n int) {
		t.Helper()
		eventually(t, "a wait", func() bool { return strings.Count(out.String(), "broke, again in 3600 s") == n })
	}
	putEngine(a, "e1", goodArgs())
	waiting(1)
	code, body := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
	waitGone(t, a, "e1")
	if f.count(&f.ensured) != 1 || f.count(&f.creates) != 0 || f.container() != nil {
		t.Errorf("after the delete: %d tries, %d creates", f.count(&f.ensured), f.count(&f.creates))
	}
	// the error of a wait that its context ends is that context's
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() { ended <- a.pullImage(ctx, testImage) }()
	waiting(2)
	cancel()
	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want the context's error", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the wait did not end with its context")
	}
}
