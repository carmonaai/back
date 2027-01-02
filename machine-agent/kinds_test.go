package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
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
	if c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": "llamacpp=" + testLlama})); err != nil || !slices.Equal(c.entries, []string{"llamacpp=" + testLlama}) {
		t.Errorf("a llamacpp= entry is accepted and kept as written: got %v %v", c.entries, err)
	}
	if c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": "omni=" + testOmni})); err != nil || !slices.Equal(c.entries, []string{"omni=" + testOmni}) {
		t.Errorf("an omni= entry is accepted and kept as written: got %v %v", c.entries, err)
	}
}

// ---- omni: the engine that makes pictures ----

const testOmni = "ghcr.io/example-owner/engine-omni@sha256:" + "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"

var omniEntries = []string{testImage, "omni=" + testOmni}

func omniGood() []string {
	return []string{"example-org/example-image", "--revision", strings.Repeat("a", 40), "--served-model-name", "org-1/example",
		"--host", "0.0.0.0", "--port", "8000", "--max-generated-image-size", "1048576", "--default-sampling-params", omniSampling("4", "1.0")}
}

// The one text of the sampling defaults the omni table takes: the steps and the guidance of stage 0.
func omniSampling(steps, guidance string) string {
	return `{"0": {"num_inference_steps": ` + steps + `, "guidance_scale": ` + guidance + `}}`
}

func omniSwap(flag, value string) []string {
	a := omniGood()
	a[slices.Index(a, flag)+1] = value
	return a
}

func TestOmniFlagTable(t *testing.T) {
	rows := []llamaRow{
		{"every required flag", omniGood(), ""},
		{"size low", omniSwap("--max-generated-image-size", "262144"), ""},
		{"size high", omniSwap("--max-generated-image-size", "4194304"), ""},
		{"size below", omniSwap("--max-generated-image-size", "262143"), "--max-generated-image-size"},
		{"size above", omniSwap("--max-generated-image-size", "4194305"), "--max-generated-image-size"},
		{"size as width and height", omniSwap("--max-generated-image-size", "1024x1024"), "--max-generated-image-size"},
		{"revision a branch", omniSwap("--revision", "main"), "--revision"},
		{"host loopback", omniSwap("--host", "127.0.0.1"), "--host"},
		{"port 8091", omniSwap("--port", "8091"), "--port"},
		{"--omni from the request", append(omniGood(), "--omni"), "--omni"},
		{"a vllm flag", append(omniGood(), "--max-model-len", "4096"), "--max-model-len"},
		{"remote code", append(omniGood(), "--trust-remote-code"), "--trust-remote-code"},
		{"another copy of the model", append(omniGood(), "--quantization", "fp8"), "--quantization"},
		{"a repeated flag", append(omniGood(), "--port", "8000"), "--port"},
		{"repository that climbs", append([]string{"../x"}, omniGood()[1:]...), "repository"},
		{"served name with a space", omniSwap("--served-model-name", "org-1/ex ample"), "--served-model-name"},
		{"one step", omniSwap("--default-sampling-params", omniSampling("1", "0.0")), ""},
		{"fifty steps, guidance twenty", omniSwap("--default-sampling-params", omniSampling("50", "20.0")), ""},
		{"nine steps, guidance nineteen and a half", omniSwap("--default-sampling-params", omniSampling("9", "19.5")), ""},
		{"files stored in float16", append(omniGood(), "--dtype", "float16"), ""},
		{"the generic loader", append(omniGood(), "--diffusion-load-format", "diffusers"), ""},
		{"both optional flags", append(omniGood(), "--dtype", "float16", "--diffusion-load-format", "diffusers"), ""},
		{"dtype with no value", append(omniGood(), "--dtype"), "--dtype"},
		{"dtype twice", append(omniGood(), "--dtype", "float16", "--dtype", "float16"), "--dtype"},
		{"load settings of its own", append(omniGood(), "--diffusers-load-kwargs", "{}"), "--diffusers-load-kwargs"},
		{"call settings of its own", append(omniGood(), "--diffusers-call-kwargs", "{}"), "--diffusers-call-kwargs"},
		{"settings of a custom pipeline", append(omniGood(), "--custom-pipeline-args", "{}"), "--custom-pipeline-args"},
		{"offload to memory", append(omniGood(), "--enable-cpu-offload"), "--enable-cpu-offload"},
	}
	for name, v := range map[string]string{
		"no step":               omniSampling("0", "1.0"),
		"fifty one steps":       omniSampling("51", "1.0"),
		"steps with a zero":     omniSampling("04", "1.0"),
		"guidance above twenty": omniSampling("4", "20.1"),
		"guidance thirty":       omniSampling("4", "30.0"),
		"guidance whole":        omniSampling("4", "1"),
		"guidance two decimals": omniSampling("4", "1.25"),
		"guidance negative":     omniSampling("4", "-1.0"),
		"a third setting":       `{"0": {"num_inference_steps": 4, "guidance_scale": 1.0, "seed": 1}}`,
		"a second stage":        `{"0": {"num_inference_steps": 4, "guidance_scale": 1.0}, "1": {}}`,
		"a setting of its own":  `{"0": {"num_inference_steps": 4, "guidance_scale": 1.0, "lora_path": "/x"}}`,
		"no spaces":             `{"0":{"num_inference_steps":4,"guidance_scale":1.0}}`,
		"a second line":         omniSampling("4", "1.0") + "\n",
		"a file name":           "defaults.json",
	} {
		rows = append(rows, llamaRow{name, omniSwap("--default-sampling-params", v), "--default-sampling-params"})
	}
	for _, v := range []string{"float32", "bfloat16", "auto", "fp16", "Float16"} {
		rows = append(rows, llamaRow{"dtype " + v, append(omniGood(), "--dtype", v), "--dtype"})
	}
	for _, v := range []string{"default", "custom_pipeline", "dummy", "Diffusers"} {
		rows = append(rows, llamaRow{"load format " + v, append(omniGood(), "--diffusion-load-format", v), "--diffusion-load-format"})
	}
	for _, f := range []string{"--revision", "--served-model-name", "--host", "--port", "--max-generated-image-size", "--default-sampling-params"} {
		a := omniGood()
		i := slices.Index(a, f)
		rows = append(rows, llamaRow{"missing " + f, slices.Delete(a, i, i+2), f})
	}
	for _, r := range rows {
		got := validate(omniEntries, request{Image: testOmni, Args: r.args, Env: map[string]string{keyEnv: testKey}})
		switch {
		case r.flag == "" && got != nil:
			t.Errorf("%s: refused: %+v", r.name, *got)
		case r.flag != "" && (got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != r.flag):
			t.Errorf("%s: got %+v, want 422 argument_not_allowed %q", r.name, got, r.flag)
		}
	}
	// the key is the one of vllm, and it is the only environment name
	for name, env := range map[string]map[string]string{llamaKey: llamaEnv(), "HF_TOKEN": {keyEnv: testKey, "HF_TOKEN": "x"}} {
		if got := validate(omniEntries, request{Image: testOmni, Args: omniGood(), Env: env}); got == nil || got.flag != name {
			t.Errorf("%s: got %+v, want a refusal of %s", name, got, name)
		}
	}
}

// The image has no entrypoint and the agent sends only Cmd: it writes "vllm serve" before the arguments and --omni after the repository. The key, the
// shared memory and the environment are those of a vllm engine; there is no volume of compiled code.
func TestOmniCmd(t *testing.T) {
	f := newFake()
	a := newAgent(agentKey, omniEntries, f, log.New(io.Discard, "", 0))
	b, _ := json.Marshal(request{Image: testOmni, Args: omniGood(), Env: map[string]string{keyEnv: testKey}})
	if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
		t.Fatalf("%d %s", code, body)
	}
	waitPhase(t, a, "e1", "RUNNING")
	want := []string{"vllm", "serve", "example-org/example-image", "--omni", "--revision", strings.Repeat("a", 40), "--served-model-name", "org-1/example",
		"--host", "0.0.0.0", "--port", "8000", "--max-generated-image-size", "1048576", "--default-sampling-params", omniSampling("4", "1.0")}
	s := f.spec
	if !slices.Equal(s.Args, want) {
		t.Errorf("the container got %q, want %q", s.Args, want)
	}
	if s.Image != testOmni || !maps.Equal(s.Env, map[string]string{keyEnv: testKey}) || s.Repo != "example-org/example-image" || s.ShmExtraGiB != 0 || s.Compiles {
		t.Errorf("the container: %+v", s)
	}
	optional := []string{"--dtype", "float16", "--diffusion-load-format", "diffusers"}
	if got := engineCmd("omni", append(omniGood(), optional...)); !slices.Equal(got[len(got)-len(optional):], optional) {
		t.Errorf("the command does not end with %q: %q", optional, got)
	}
}

// R6, the guard: a request for vllm reaches Docker with the arguments it sent, whatever else the allow list holds.
func TestVllmRecipesKeepTheSameSpecArgs(t *testing.T) {
	g := loadGolden(t)
	if len(g.Recipes) != 11 {
		t.Fatalf("the golden file holds eleven vllm recipes, it holds %d", len(g.Recipes))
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
		{"the threads of llama.cpp", basaltWith("-t", "4"), "-t"},
		{"the batch budget of vllm", basaltWith("--max-num-batched-tokens", "4096"), "--max-num-batched-tokens"},
		{"the offloading of vllm", basaltWith("--kv-offloading-size", "8"), "--kv-offloading-size"},
		{"the drafting of vllm", basaltWith("--speculative-config", `{"method":"mtp","num_speculative_tokens":1}`), "--speculative-config"},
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
	if want := `{"version":"3","images":["` + testImage + `","` + testBasalt + `","` + second + `"],"engine":null,"download":true}`; statusHead(body) != want {
		t.Errorf("got %s, want %s", body, want)
	}
}

// ---- llamacpp: the table, the command, the key of its own ----

const testLlama = "ghcr.io/example-owner/engine-llamacpp@sha256:" + "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
const llamaRev = "bc640142c66e1fdd12af0bd68f40445458f3869b"
const llamaKey = "LLAMA_API_KEY"

var threeEntries = []string{testImage, "basalt=" + testBasalt, "llamacpp=" + testLlama}

// llamaGood is the 31 tokens of WIRE section 1, the repository and every value counted.
func llamaGood() []string {
	return []string{"Qwen/Qwen3-4B-GGUF", "--revision", llamaRev, "--gguf-file", "Qwen3-4B-Q4_K_M.gguf", "--alias", "carmona/qwen3-4b-gguf",
		"--host", "0.0.0.0", "--port", "8000", "-np", "2", "-c", "16384", "--kv-unified", "--kv-unified-per-slot", "8192",
		"-ngl", "all", "--fit", "off", "-fa", "on", "-ctk", "f16", "-ctv", "f16", "--jinja", "--metrics", "--no-webui"}
}

// llamaDrop removes the flag and the n-1 tokens after it (n = 2 for a flag with a value, 1 for a flag alone).
func llamaDrop(flag string, n int) []string {
	a := llamaGood()
	i := slices.Index(a, flag)
	return slices.Delete(a, i, i+n)
}

func llamaSwap(flag, value string) []string {
	a := llamaGood()
	a[slices.Index(a, flag)+1] = value
	return a
}

func validateLlama(args []string, env map[string]string) *refusal {
	return validate(threeEntries, request{Image: testLlama, Args: args, Env: env})
}

func llamaEnv() map[string]string { return map[string]string{llamaKey: testKey} }

func putLlama(t *testing.T, args []string) Spec {
	t.Helper()
	f := newFake()
	a := newAgent(agentKey, threeEntries, f, log.New(io.Discard, "", 0))
	b, _ := json.Marshal(request{Image: testLlama, Args: args, Env: llamaEnv()})
	if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
		t.Fatalf("%d %s", code, body)
	}
	waitPhase(t, a, "e1", "RUNNING")
	return f.spec
}

// llamaRow is one request and the flag it is refused for ("" = accepted).
type llamaRow struct {
	name string
	args []string
	flag string
}

func TestLlamaFlagTable(t *testing.T) {
	bare := append(slices.Clone(llamaGood()[:22]), "--jinja", "--metrics", "--no-webui") // up to --fit off: no -fa, -ctk, -ctv
	rows := []llamaRow{
		{"every flag", llamaGood(), ""},
		{"without the optional -fa, -ctk, -ctv", bare, ""},
		{"a folder in the file name", llamaSwap("--gguf-file", "Q8_0/model-00001-of-00002.gguf"), ""},
		{"ctk q8_0", llamaSwap("-ctk", "q8_0"), ""},
		{"ctv q8_0", llamaSwap("-ctv", "q8_0"), ""},
		{"ctk q4_0", llamaSwap("-ctk", "q4_0"), "-ctk"},
		{"ctv bf16", llamaSwap("-ctv", "bf16"), "-ctv"},
		{"revision a branch", llamaSwap("--revision", "main"), "--revision"},
		{"alias with a space", llamaSwap("--alias", "a b"), "--alias"},
		{"file that climbs", llamaSwap("--gguf-file", "../a.gguf"), "--gguf-file"},
		{"file that climbs in the middle", llamaSwap("--gguf-file", "a/../b.gguf"), "--gguf-file"},
		{"file absolute", llamaSwap("--gguf-file", "/etc/a.gguf"), "--gguf-file"},
		{"file with an empty segment", llamaSwap("--gguf-file", "a//b.gguf"), "--gguf-file"},
		{"file safetensors", llamaSwap("--gguf-file", "a.safetensors"), "--gguf-file"},
		{"file basalt", llamaSwap("--gguf-file", "a.basalt"), "--gguf-file"},
		{"file with a space", llamaSwap("--gguf-file", "a b.gguf"), "--gguf-file"},
		{"host loopback", llamaSwap("--host", "127.0.0.1"), "--host"},
		{"port 8080", llamaSwap("--port", "8080"), "--port"},
		{"np low", llamaSwap("-np", "1"), ""},
		{"np high", llamaSwap("-np", "64"), ""},
		{"np zero", llamaSwap("-np", "0"), "-np"},
		{"np above", llamaSwap("-np", "65"), "-np"},
		{"c low", llamaSwap("-c", "256"), ""},
		{"c high", llamaSwap("-c", "8388608"), ""},
		{"c below", llamaSwap("-c", "255"), "-c"},
		{"c above", llamaSwap("-c", "8388609"), "-c"},
		{"c not a number", llamaSwap("-c", "16k"), "-c"},
		{"per slot low", llamaSwap("--kv-unified-per-slot", "256"), ""},
		{"per slot high", llamaSwap("--kv-unified-per-slot", "1048576"), ""},
		{"per slot below", llamaSwap("--kv-unified-per-slot", "255"), "--kv-unified-per-slot"},
		{"per slot above", llamaSwap("--kv-unified-per-slot", "1048577"), "--kv-unified-per-slot"},
		{"ngl 99", llamaSwap("-ngl", "99"), "-ngl"},
		{"ngl minus one", llamaSwap("-ngl", "-1"), "-ngl"},
		{"fit on", llamaSwap("--fit", "on"), "--fit"},
		{"fa off", llamaSwap("-fa", "off"), "-fa"},
		{"kv-unified with a value", append(slices.Clone(llamaGood()[:16]), append([]string{"x"}, llamaGood()[16:]...)...), "--kv-unified"},
		{"a repeated flag", append(llamaGood(), "-np", "2"), "-np"},
		{"a flag without its value", append(slices.Clone(bare), "-fa"), "-fa"},
		{"timeout", append(llamaGood(), "--timeout", "600"), "--timeout"},
		{"-hf", append(llamaGood(), "-hf", "Qwen/Qwen3-4B-GGUF"), "-hf"},
		{"--model", append(llamaGood(), "--model", "/etc/x"), "--model"},
		{"-m", append(llamaGood(), "-m", "/etc/x"), "-m"},
		{"a vllm flag", append(llamaGood(), "--max-model-len", "4096"), "--max-model-len"},
		{"a basalt flag", append(llamaGood(), "--slots", "2"), "--slots"},
		{"a projector that is no gguf", append(llamaGood(), "--mmproj", "x.bin"), "--mmproj"},
		{"threads low", append(llamaGood(), "-t", "1"), ""},
		{"threads high", append(llamaGood(), "-t", "256"), ""},
		{"threads zero", append(llamaGood(), "-t", "0"), "-t"},
		{"threads above", append(llamaGood(), "-t", "257"), "-t"},
		{"threads twice", append(llamaGood(), "-t", "8", "-t", "8"), "-t"},
		{"threads without a value", append(llamaGood(), "-t"), "-t"},
		{"the batch budget of vllm", append(llamaGood(), "--max-num-batched-tokens", "4096"), "--max-num-batched-tokens"},
		{"the offloading of vllm", append(llamaGood(), "--kv-offloading-size", "8"), "--kv-offloading-size"},
		{"the drafting of vllm", append(llamaGood(), "--speculative-config", `{"method":"mtp","num_speculative_tokens":1}`), "--speculative-config"},
		{"repository that climbs", append([]string{"../x"}, llamaGood()[1:]...), "repository"},
	}
	// a flag that is required, missing, is named; the other three are optional
	for _, f := range []string{"--revision", "--gguf-file", "--alias", "--host", "--port", "-np", "-c", "--kv-unified", "--kv-unified-per-slot", "-ngl", "--fit", "--jinja", "--metrics", "--no-webui"} {
		n := 2
		if slices.Contains([]string{"--kv-unified", "--jinja", "--metrics", "--no-webui"}, f) {
			n = 1
		}
		rows = append(rows, llamaRow{"missing " + f, llamaDrop(f, n), f})
	}
	for _, f := range []string{"-fa", "-ctk", "-ctv"} {
		rows = append(rows, llamaRow{"optional " + f + " missing", llamaDrop(f, 2), ""})
	}
	for _, r := range rows {
		got := validateLlama(r.args, llamaEnv())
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

// The projector llama-server loads is a .gguf of the downloaded snapshot under the rule of --gguf-file, and reaches it as a path the agent builds.
func TestLlamaProjector(t *testing.T) {
	with := func(value string) []string { return append(llamaGood(), "--mmproj", value) }
	for _, value := range []string{"../mmproj.gguf", "a/../mmproj.gguf", "/etc/mmproj.gguf", "mmproj.safetensors", "a b.gguf"} {
		if got := validateLlama(with(value), llamaEnv()); got == nil || got.flag != "--mmproj" {
			t.Errorf("%q: got %+v, want a refusal of --mmproj", value, got)
		}
	}
	const snapshot = "/root/.cache/huggingface/hub/models--Qwen--Qwen3-4B-GGUF/snapshots/" + llamaRev + "/"
	before := append(append([]string{}, llamaGood()[:1]...), append([]string{"--mmproj", "mmproj-F16.gguf"}, llamaGood()[1:]...)...)
	for _, args := range [][]string{with("mmproj-F16.gguf"), before} {
		got := engineCmd("llamacpp", args)
		if at := slices.Index(got, "--mmproj"); at < 0 || got[at+1] != snapshot+"mmproj-F16.gguf" || slices.Contains(got, "mmproj-F16.gguf") {
			t.Errorf("the container got %q", got)
		}
		if got[0] != "-m" {
			t.Errorf("the model comes first: %q", got)
		}
	}
}

func TestLlamaCmd(t *testing.T) {
	rest := []string{"--alias", "carmona/qwen3-4b-gguf", "--host", "0.0.0.0", "--port", "8000", "-np", "2", "-c", "16384", "--kv-unified",
		"--kv-unified-per-slot", "8192", "-ngl", "all", "--fit", "off", "-fa", "on", "-ctk", "f16", "-ctv", "f16", "--jinja", "--metrics", "--no-webui"}
	for _, c := range []struct{ file, path string }{
		{"Qwen3-4B-Q4_K_M.gguf", "Qwen3-4B-Q4_K_M.gguf"},
		{"Q8_0/model-00001-of-00002.gguf", "Q8_0/model-00001-of-00002.gguf"},
	} {
		s := putLlama(t, llamaSwap("--gguf-file", c.file))
		want := append([]string{"-m", "/root/.cache/huggingface/hub/models--Qwen--Qwen3-4B-GGUF/snapshots/" + llamaRev + "/" + c.path}, rest...)
		if !slices.Equal(s.Args, want) {
			t.Errorf("%s: the container got %q, want %q", c.file, s.Args, want)
		}
		if s.Image != testLlama || !maps.Equal(s.Env, llamaEnv()) {
			t.Errorf("%s: the image is the bare reference and the key is the one variable: %+v", c.file, s)
		}
		for _, gone := range []string{"Qwen/Qwen3-4B-GGUF", "--revision", llamaRev, "--gguf-file", c.file, "-hf", "--model"} {
			if slices.Contains(s.Args, gone) {
				t.Errorf("%q must not reach the container: %q", gone, s.Args)
			}
		}
	}
}

func TestLlamaCmdHoldsTheThreads(t *testing.T) {
	cmd := putLlama(t, append(llamaGood(), "-t", "8")).Args
	if i := slices.Index(cmd, "-t"); i < 0 || i+1 >= len(cmd) || cmd[i+1] != "8" {
		t.Errorf("want -t 8 in the command, got %q", cmd)
	}
}

// The name of the key is the kind's: the const of the first engine is not read for the others. Reading it in validate goes red here.
func TestKeyNameIsPerKind(t *testing.T) {
	for _, c := range []struct {
		name  string
		image string
		args  []string
		env   map[string]string
		flag  string // "" = accepted
	}{
		{"llama key on llamacpp", testLlama, llamaGood(), llamaEnv(), ""},
		{"vllm key on llamacpp", testLlama, llamaGood(), map[string]string{keyEnv: testKey}, keyEnv},
		{"both keys on llamacpp", testLlama, llamaGood(), map[string]string{keyEnv: testKey, llamaKey: testKey}, keyEnv},
		{"no key on llamacpp", testLlama, llamaGood(), nil, llamaKey},
		{"a short llama key", testLlama, llamaGood(), map[string]string{llamaKey: "short"}, llamaKey},
		{"llama key on vllm", testImage, goodArgs(), llamaEnv(), llamaKey},
		{"llama key on basalt", testBasalt, basaltGood(), llamaEnv(), llamaKey},
		{"vllm key on vllm", testImage, goodArgs(), map[string]string{keyEnv: testKey}, ""},
		{"vllm key on basalt", testBasalt, basaltGood(), map[string]string{keyEnv: testKey}, ""},
	} {
		got := validate(threeEntries, request{Image: c.image, Args: c.args, Env: c.env})
		switch {
		case c.flag == "" && got != nil:
			t.Errorf("%s: refused: %+v", c.name, *got)
		case c.flag != "" && (got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != c.flag):
			t.Errorf("%s: got %+v, want 422 argument_not_allowed %q", c.name, got, c.flag)
		}
	}
}

// R2, SCOPE 6: the only environment name that ever reaches an engine is its key.
func TestHfTokenEnvIsRefusedForEveryKind(t *testing.T) {
	for _, c := range []struct {
		image string
		args  []string
		key   string
	}{{testImage, goodArgs(), keyEnv}, {testBasalt, basaltGood(), keyEnv}, {testLlama, llamaGood(), llamaKey}} {
		for _, name := range []string{"HF_TOKEN", "HUGGING_FACE_HUB_TOKEN", "HF_HUB_OFFLINE"} {
			got := validate(threeEntries, request{Image: c.image, Args: c.args, Env: map[string]string{c.key: testKey, name: "x"}})
			if got == nil || got.code != "argument_not_allowed" || got.flag != clean(name) {
				t.Errorf("%s on %s: got %+v", name, c.image[:20], got)
			}
		}
	}
}

// The MS-22 recipes still pass on an allow list that holds the three kinds (the golden test checks them against their own).
func TestVllmAndBasaltAreUnchanged(t *testing.T) {
	g := loadGolden(t)
	for _, r := range g.Recipes {
		if got := validate(threeEntries, request{Image: g.Image, Args: r.Args, Env: map[string]string{keyEnv: g.EngineKey}}); got != nil {
			t.Errorf("vllm %s: refused: %+v", r.Name, *got)
		}
	}
	for _, k := range g.Kinds {
		if k.Kind != "basalt" {
			continue
		}
		for _, r := range k.Recipes {
			if got := validate(threeEntries, request{Image: k.Image, Args: r.Args, Env: map[string]string{keyEnv: g.EngineKey}}); got != nil {
				t.Errorf("basalt %s: refused: %+v", r.Name, *got)
			}
			if got := engineCmd("basalt", r.Args); !slices.Equal(got, r.Cmd) {
				t.Errorf("basalt %s: the command is %q, want %q", r.Name, got, r.Cmd)
			}
		}
	}
}

// The key of a llamacpp engine is *** in the log of a failed start.
func TestRunRedactsTheLlamaKey(t *testing.T) {
	canary := "CANARY-llama-key-9f3a7c1d5b2e"
	var out syncBuf
	f := newFake()
	f.ensureErr = fmt.Errorf("pull failed with %s", canary) // a daemon that echoes what it was given
	a := newAgent(agentKey, threeEntries, f, log.New(&out, "", 0))
	a.pullBackoff = noBackoff
	b, _ := json.Marshal(request{Image: testLlama, Args: llamaGood(), Env: map[string]string{llamaKey: canary}})
	if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
		t.Fatalf("%d %s", code, body)
	}
	waitPhase(t, a, "e1", "FAILED")
	if got := out.String(); strings.Contains(got, canary) || !strings.Contains(got, "***") {
		t.Errorf("the key must be *** in the log: %q", got)
	}
}

// ---- AGENT_MORE_IMAGES: a second list in the form of the allow list ----

const moreImages = "basalt=" + testBasalt + " , llamacpp=" + testLlama

func TestLoadConfigReadsMoreImages(t *testing.T) {
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_MORE_IMAGES": moreImages}))
	if err != nil || !slices.Equal(c.entries, threeEntries) {
		t.Errorf("the more entries come after the allowed one, in order: got %v %v", c.entries, err)
	}
	for _, none := range []string{unset, ""} {
		if c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_MORE_IMAGES": none})); err != nil || !slices.Equal(c.entries, []string{testImage}) {
			t.Errorf("%q adds nothing: got %v %v", none, c.entries, err)
		}
	}
	for _, bad := range []string{
		testImage,               // a ref of the allowed list
		"llamacpp=" + testImage, // the same under another kind
		"basalt=" + testBasalt + ",vllm=" + testBasalt, // twice in this list
		"CANARY=" + testBasalt,                         // a kind that does not exist
		"llamacpp=CANARY/x:v1",                         // not pinned
		"CANARY",
		testBasalt + ",", // an empty entry
	} {
		t.Run(bad, func(t *testing.T) {
			refused(t, "AGENT_MORE_IMAGES", cfgEnv(t, map[string]string{"AGENT_MORE_IMAGES": bad}))
		})
	}
}

// moreAgent is built as main builds it, with vLLM in AGENT_ALLOWED_IMAGES and the two other kinds in AGENT_MORE_IMAGES.
func moreAgent(t *testing.T, d Docker) *Agent {
	t.Helper()
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_MORE_IMAGES": moreImages}))
	if err != nil {
		t.Fatal(err)
	}
	return newAgent(agentKey, c.entries, d, log.New(io.Discard, "", 0))
}

func TestTheMoreImagesAreListedAndNotPulledAtStart(t *testing.T) {
	d := newDaemon(t)
	a := moreAgent(t, daemonClient(d))
	code, body := callAgent(a, "GET", "/v1/status", "", agentKey)
	wantCall(t, "status", code, statusHead(body), 200, `{"version":"3","images":["`+testImage+`","`+testBasalt+`","`+testLlama+`"],"engine":null,"download":true}`)
	awaitEnd(t, atStart(a))
	sameLines(t, "pulls", d.seen("POST /images/create"), []string{"POST /images/create?fromImage=vllm/vllm-openai&tag=" + imageDigest})
}

func TestAnEngineOfTheMoreListRunsByTheRulesOfItsKind(t *testing.T) {
	f := newFake()
	a := moreAgent(t, f)
	put := func(env map[string]string) (int, string) {
		b, _ := json.Marshal(request{Image: testLlama, Args: llamaGood(), Env: env})
		return callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey)
	}
	if code, body := put(map[string]string{keyEnv: testKey}); code != 422 || !strings.Contains(body, `"flag":"`+keyEnv+`"`) {
		t.Errorf("the key of vllm on llama.cpp: %d %s", code, body)
	}
	if code, body := put(llamaEnv()); code != 202 {
		t.Fatalf("%d %s", code, body)
	}
	waitPhase(t, a, "e1", "RUNNING")
	if s := f.spec; s.Image != testLlama || len(s.Args) == 0 || s.Args[0] != "-m" || !maps.Equal(s.Env, llamaEnv()) {
		t.Errorf("the container: %+v", s)
	}
}
