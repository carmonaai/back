package main

import (
	"encoding/json"
	"io"
	"log"
	"slices"
	"strings"
	"testing"
)

// The engine kinds: AGENT_ALLOWED_IMAGES entries, one flag table per kind, the command of a basalt container.

const testBasalt = "ghcr.io/example-owner/engine-basalt@sha256:" + "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
const basaltRev = "e986e975935d96b01f491dd9f9bf4ca9dce112d5"

var bothEntries = []string{testImage, "basalt=" + testBasalt}

func basaltGood() []string {
	return []string{"jesdga/Qwen4-35B-A3B-Basalt", "--revision", basaltRev, "--model-file", "Qwen4-35B-A3B-NVFP4.basalt",
		"--alias", "org-1/example", "--context", "4096", "--slots", "2"}
}

func basaltWith(extra ...string) []string { return append(basaltGood(), extra...) }

// basaltSwap replaces the value after flag.
func basaltSwap(flag, value string) []string {
	a := basaltGood()
	a[slices.Index(a, flag)+1] = value
	return a
}

func basaltDrop(flag string, n int) []string {
	a := basaltGood()
	i := slices.Index(a, flag)
	return slices.Delete(a, i, i+n)
}

func validateOn(image string, args []string) *refusal {
	return validate(bothEntries, request{Image: image, Args: args, Env: map[string]string{keyEnv: testKey}})
}

func TestParseEntry(t *testing.T) {
	for _, c := range []struct{ in, kind, ref string }{
		{testImage, "vllm", testImage},
		{"vllm=" + testImage, "vllm", testImage},
		{"basalt=" + testBasalt, "basalt", testBasalt},
		{"llamacpp=" + testBasalt, "llamacpp", testBasalt},
		{"nope=" + testBasalt, "nope", testBasalt},
	} {
		if kind, ref := parseEntry(c.in); kind != c.kind || ref != c.ref {
			t.Errorf("%q: got %q %q, want %q %q", c.in, kind, ref, c.kind, c.ref)
		}
	}
	if kind, ok := kindOf(bothEntries, testBasalt); kind != "basalt" || !ok {
		t.Errorf("the basalt image: got %q %v", kind, ok)
	}
	if kind, ok := kindOf(bothEntries, testImage); kind != "vllm" || !ok {
		t.Errorf("the bare entry is vllm: got %q %v", kind, ok)
	}
	for _, image := range []string{"", "basalt=" + testBasalt, testBasalt + "x"} {
		if kind, ok := kindOf(bothEntries, image); ok || kind != "" {
			t.Errorf("%q is not an image of the list: got %q %v", image, kind, ok)
		}
	}
}

func TestLoadConfigRefusesABadKindAndTwiceTheSameRef(t *testing.T) {
	for _, bad := range []string{
		"CANARY=" + testBasalt,                         // a kind that does not exist
		"llamacpp=" + testBasalt,                       // a kind that is not built yet
		"basalt=CANARY/x@sha256:" + "short",            // the part after = still has the digest rule
		"basalt=",                                      // nothing after =
		testImage + "," + testImage,                    // the same ref twice
		testImage + ",basalt=" + testImage,             // the same ref under two kinds
		"basalt=" + testBasalt + ",vllm=" + testBasalt, // the same ref under two kinds
	} {
		t.Run(bad, func(t *testing.T) {
			refused(t, "AGENT_ALLOWED_IMAGES", cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": bad}))
		})
	}
	want := []string{testImage, "basalt=" + testBasalt}
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": testImage + " , basalt=" + testBasalt}))
	if err != nil || !slices.Equal(c.entries, want) {
		t.Errorf("a bare entry and a basalt entry: got %v %v, want %v", c.entries, err, want)
	}
	if c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": "vllm=" + testImage})); err != nil || !slices.Equal(c.entries, []string{"vllm=" + testImage}) {
		t.Errorf("a vllm= entry is kept as written: got %v %v", c.entries, err)
	}
}

// R6, the guard: a request for vllm reaches Docker with the arguments it sent, whatever else the allow list holds.
func TestVllmRecipesKeepTheSameSpecArgs(t *testing.T) {
	g := loadGolden(t)
	if len(g.Recipes) != 5 {
		t.Fatalf("the golden file holds five vllm recipes, it holds %d", len(g.Recipes))
	}
	for _, r := range g.Recipes {
		f := newFake()
		a := newAgent(agentKey, bothEntries, f, log.New(io.Discard, "", 0))
		b, _ := json.Marshal(request{Image: g.Image, Args: r.Args, Env: map[string]string{keyEnv: g.EngineKey}})
		if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
			t.Fatalf("%s: %d %s", r.Name, code, body)
		}
		waitPhase(t, a, "e1", "RUNNING")
		if !slices.Equal(f.spec.Args, r.Args) {
			t.Errorf("%s: the container got %q, want %q", r.Name, f.spec.Args, r.Args)
		}
	}
}

func putBasalt(t *testing.T, args []string) (*fakeDocker, Spec) {
	t.Helper()
	f := newFake()
	a := newAgent(agentKey, bothEntries, f, log.New(io.Discard, "", 0))
	b, _ := json.Marshal(request{Image: testBasalt, Args: args, Env: map[string]string{keyEnv: testKey}})
	if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
		t.Fatalf("%d %s", code, body)
	}
	waitPhase(t, a, "e1", "RUNNING")
	return f, f.spec
}

func TestBasaltRequestBuildsTheCmd(t *testing.T) {
	_, s := putBasalt(t, basaltWith("--kv", "int8", "--ple-io", "ram"))
	want := []string{"--model", "/root/.cache/huggingface/hub/models--jesdga--Qwen4-35B-A3B-Basalt/snapshots/" + basaltRev + "/Qwen4-35B-A3B-NVFP4.basalt",
		"--alias", "org-1/example", "--context", "4096", "--slots", "2", "--kv", "int8", "--ple-io", "ram"}
	if !slices.Equal(s.Args, want) {
		t.Errorf("the container got %q, want %q", s.Args, want)
	}
	if s.Image != testBasalt || s.Env[keyEnv] != testKey {
		t.Errorf("the image is the bare reference and the key is the one variable: %+v", s)
	}
	for _, gone := range []string{"jesdga/Qwen4-35B-A3B-Basalt", "--revision", basaltRev, "--model-file"} {
		if slices.Contains(s.Args, gone) {
			t.Errorf("%q must not reach the container: %q", gone, s.Args)
		}
	}
	// --kv and --ple-io are optional; without them the command ends at --slots
	_, s = putBasalt(t, basaltGood())
	if len(s.Args) != 8 || s.Args[7] != "2" {
		t.Errorf("without --kv and --ple-io: %q", s.Args)
	}
}

func TestBasaltMockHasNoModel(t *testing.T) {
	mock := []string{"jesdga/Qwen4-35B-A3B-Basalt", "--revision", basaltRev, "--mock", "--alias", "org-1/example", "--context", "4096", "--slots", "2"}
	_, s := putBasalt(t, mock)
	if want := []string{"--mock", "--alias", "org-1/example", "--context", "4096", "--slots", "2"}; !slices.Equal(s.Args, want) {
		t.Errorf("the container got %q, want %q", s.Args, want)
	}
	// a mock engine loads nothing: --kv and --ple-io of the request are not passed on
	_, s = putBasalt(t, append(slices.Clone(mock), "--kv", "nvfp4", "--ple-io", "direct"))
	if slices.Contains(s.Args, "--kv") || slices.Contains(s.Args, "--ple-io") || slices.Contains(s.Args, "--model") {
		t.Errorf("a mock command has no model, no --kv, no --ple-io: %q", s.Args)
	}
}

func TestBasaltFlagTable(t *testing.T) {
	rows := []struct {
		name string
		args []string
		flag string // "" = accepted
	}{
		{"the minimum", basaltGood(), ""},
		{"kv int8", basaltWith("--kv", "int8"), ""},
		{"kv nvfp4", basaltWith("--kv", "nvfp4"), ""},
		{"kv auto", basaltWith("--kv", "auto"), "--kv"},
		{"kv fp8", basaltWith("--kv", "fp8"), "--kv"},
		{"ple-io ram", basaltWith("--ple-io", "ram"), ""},
		{"ple-io direct", basaltWith("--ple-io", "direct"), ""},
		{"ple-io disk", basaltWith("--ple-io", "disk"), "--ple-io"},
		{"context low", basaltSwap("--context", "256"), ""},
		{"context high", basaltSwap("--context", "1048576"), ""},
		{"context below", basaltSwap("--context", "255"), "--context"},
		{"context above", basaltSwap("--context", "1048577"), "--context"},
		{"context not a number", basaltSwap("--context", "4k"), "--context"},
		{"slots low", basaltSwap("--slots", "1"), ""},
		{"slots high", basaltSwap("--slots", "64"), ""},
		{"slots zero", basaltSwap("--slots", "0"), "--slots"},
		{"slots above", basaltSwap("--slots", "65"), "--slots"},
		{"alias with a slash", basaltSwap("--alias", "carmona/qwen4-35b-a3b"), ""},
		{"alias with a space", basaltSwap("--alias", "a b"), "--alias"},
		{"alias with a semicolon", basaltSwap("--alias", "a;b"), "--alias"},
		{"alias of 129", basaltSwap("--alias", strings.Repeat("a", 129)), "--alias"},
		{"revision a branch", basaltSwap("--revision", "main"), "--revision"},
		{"revision uppercase", basaltSwap("--revision", strings.ToUpper(basaltRev)), "--revision"},
		{"model file in a folder", basaltSwap("--model-file", "sub/a.basalt"), ""},
		{"model file that climbs", basaltSwap("--model-file", "../a.basalt"), "--model-file"},
		{"model file in the middle that climbs", basaltSwap("--model-file", "a/../b.basalt"), "--model-file"},
		{"model file absolute", basaltSwap("--model-file", "/etc/a.basalt"), "--model-file"},
		{"model file with an empty segment", basaltSwap("--model-file", "a//b.basalt"), "--model-file"},
		{"model file gguf", basaltSwap("--model-file", "a.gguf"), "--model-file"},
		{"model file safetensors", basaltSwap("--model-file", "a.safetensors"), "--model-file"},
		{"model file with a space", basaltSwap("--model-file", "a b.basalt"), "--model-file"},
		{"mock alone", append(basaltDrop("--model-file", 2), "--mock"), ""},
		{"mock with a value", append(basaltDrop("--model-file", 2), "--mock", "true"), "--mock"},
		{"mock with a model file", basaltWith("--mock"), "--model-file"},
		{"neither a model file nor mock", basaltDrop("--model-file", 2), "--model-file"},
		{"missing revision", basaltDrop("--revision", 2), "--revision"},
		{"missing alias", basaltDrop("--alias", 2), "--alias"},
		{"missing context", basaltDrop("--context", 2), "--context"},
		{"missing slots", basaltDrop("--slots", 2), "--slots"},
		{"a repeated flag", basaltWith("--slots", "2"), "--slots"},
		{"a flag without its value", basaltWith("--kv"), "--kv"},
		{"no host", basaltWith("--host", "0.0.0.0"), "--host"},
		{"no port", basaltWith("--port", "8000"), "--port"},
		{"no model", basaltWith("--model", "/etc/x"), "--model"},
		{"repository that climbs", append([]string{"../x"}, basaltGood()[1:]...), "repository"},
		{"no arguments", nil, "repository"},
	}
	for _, r := range rows {
		got := validateOn(testBasalt, r.args)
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

// The table is the one of the image, not the one the first flag looks like (a lookup by the first flag goes red here).
func TestKindFollowsTheImageNotTheArgs(t *testing.T) {
	for _, c := range []struct {
		name  string
		image string
		args  []string
		flag  string
	}{
		{"basalt arguments on the vllm image", testImage, basaltGood(), "--model-file"},
		{"vllm arguments on the basalt image", testBasalt, goodArgs(), "--served-model-name"},
		{"language-model-only on basalt", testBasalt, basaltWith("--language-model-only"), "--language-model-only"},
		{"reasoning-parser on basalt", testBasalt, basaltWith("--reasoning-parser", "qwen3"), "--reasoning-parser"},
		{"max-model-len on basalt", testBasalt, basaltWith("--max-model-len", "4096"), "--max-model-len"},
		{"mock on the vllm image", testImage, goodWith("--mock"), "--mock"},
		{"an image that is on no list", "registry.example/x@sha256:" + strings.Repeat("1", 64), basaltGood(), ""},
	} {
		got := validateOn(c.image, c.args)
		switch {
		case got == nil:
			t.Errorf("%s: accepted", c.name)
		case c.flag == "" && got.code != "image_not_allowed":
			t.Errorf("%s: got %+v, want image_not_allowed", c.name, *got)
		case c.flag != "" && (got.status != 422 || got.code != "argument_not_allowed" || got.flag != c.flag):
			t.Errorf("%s: got %d %s %q, want 422 argument_not_allowed %q", c.name, got.status, got.code, got.flag, c.flag)
		}
	}
	for _, args := range [][]string{goodArgs(), goodWith("--language-model-only"), goodWith("--reasoning-parser", "qwen3")} { // vllm keeps both rows
		if got := validateOn(testImage, args); got != nil {
			t.Errorf("vllm refused: %+v", *got)
		}
	}
	if got := validateOn(testBasalt, basaltGood()); got != nil {
		t.Errorf("basalt refused on its own image: %+v", *got)
	}
	// an environment name other than the key is refused for basalt too (R2: no token reaches the engine)
	got := validate(bothEntries, request{Image: testBasalt, Args: basaltGood(), Env: map[string]string{keyEnv: testKey, "HF_TOKEN": "x"}})
	if got == nil || got.code != "argument_not_allowed" || got.flag != "HF_TOKEN" {
		t.Errorf("HF_TOKEN on basalt: got %+v", got)
	}
}

func TestStatusImagesAreBare(t *testing.T) {
	second := "registry.example/b@sha256:" + strings.Repeat("2", 64)
	a := newAgent(agentKey, []string{"vllm=" + testImage, "basalt=" + testBasalt, second}, newFake(), log.New(io.Discard, "", 0))
	_, body := callAgent(a, "GET", "/v1/status", "", agentKey)
	if want := `{"version":"2","images":["` + testImage + `","` + testBasalt + `","` + second + `"],"engine":null,"download":true}`; body != want {
		t.Errorf("got %s, want %s", body, want)
	}
}
