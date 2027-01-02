package main

// A pooling engine makes embeddings or reranks and answers no chat: the vllm table takes --runner pooling, with a window from 16, and the engine's door
// passes its two calls.

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

// poolingList is the argument list a pooling engine is started with: the four required flags, the runner and the window.
func poolingList(repo, window string) []string {
	return []string{repo, "--revision", strings.Repeat("a", 40), "--served-model-name", "org-1/example",
		"--host", "0.0.0.0", "--port", "8000", "--runner", "pooling", "--max-model-len", window}
}

func TestPoolingArgumentsAreAccepted(t *testing.T) {
	for _, args := range [][]string{poolingList("example-org/example-embedder", "512"), poolingList("example-org/example-reranker", "8192")} {
		if got := goodValidate(args); got != nil {
			t.Errorf("%s: refused: %+v", args[0], *got)
		}
	}
}

func TestPoolingTakesOneRunnerAndNoFreeText(t *testing.T) {
	good := poolingList("example-org/example-embedder", "512")
	if got := goodValidate(good); got != nil {
		t.Fatalf("the good list is refused: %+v", *got)
	}
	with := func(extra ...string) []string { return append(slices.Clone(good), extra...) }
	for _, c := range []struct {
		name string
		args []string
		flag string
	}{
		{"another runner", goodWith("--runner", "generate"), "--runner"},
		{"a runner without a value", goodWith("--runner"), "--runner"},
		{"the runner twice", with("--runner", "pooling"), "--runner"},
		{"a conversion", with("--convert", "embed"), "--convert"},
		{"config overrides", with("--hf-overrides", "{}"), "--hf-overrides"},
		{"pooler settings", with("--pooler-config", "{}"), "--pooler-config"},
		{"a chat template", with("--chat-template", "x"), "--chat-template"},
		{"remote code", with("--trust-remote-code"), "--trust-remote-code"},
	} {
		if got := goodValidate(c.args); got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != c.flag {
			t.Errorf("%s: got %+v, want 422 argument_not_allowed %q", c.name, got, c.flag)
		}
	}
}

// A sentence model's own window can be 128, so beside the runner the window starts at 16. A chat engine keeps 256.
func TestWindowUnder256OnlyForAPoolingEngine(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		ok   bool
	}{
		{"pooling 128", poolingList("example-org/example-embedder", "128"), true},
		{"pooling 16", poolingList("example-org/example-embedder", "16"), true},
		{"pooling 15", poolingList("example-org/example-embedder", "15"), false},
		{"chat 128", goodWith("--max-model-len", "128"), false},
		{"chat 255", goodWith("--max-model-len", "255"), false},
		{"chat 256", goodWith("--max-model-len", "256"), true},
	} {
		switch got := goodValidate(c.args); {
		case c.ok && got != nil:
			t.Errorf("%s: refused: %+v", c.name, *got)
		case !c.ok && (got == nil || got.flag != "--max-model-len"):
			t.Errorf("%s: got %+v, want --max-model-len refused", c.name, got)
		}
	}
}

func TestOnlyTheVllmTableHasTheRunner(t *testing.T) {
	for kind, names := range acceptedFlags() {
		if got := slices.Contains(names, "--runner"); got != (kind == "vllm") {
			t.Errorf("%s: takes --runner: %v", kind, got)
		}
	}
}

func TestDoorPassesTheTwoPoolingCallsAndNoOtherOfThem(t *testing.T) {
	u := newUpstream(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "engine says "+r.URL.Path) })
	p := u.proxy(t)
	for _, path := range []string{"/v1/embeddings", "/v1/rerank"} {
		if code, body := ask("POST", p.URL+path, ""); code != 200 || body != "engine says "+path {
			t.Errorf("POST %s: %d %q, want the engine's answer", path, code, body)
		}
	}
	passed := u.hits.Load()
	for _, c := range []struct{ method, path string }{
		{"GET", "/v1/embeddings"}, {"GET", "/v1/rerank"}, {"POST", "/rerank"}, {"POST", "/v2/rerank"}, {"POST", "/v2/embed"}, {"POST", "/score"},
		{"POST", "/v1/score"}, {"POST", "/pooling"}, {"POST", "/v1/classify"},
	} {
		if code, body := ask(c.method, p.URL+c.path, ""); code != 404 || body != "" {
			t.Errorf("%s %s: %d %q, want 404 with no body", c.method, c.path, code, body)
		}
	}
	if u.hits.Load() != passed {
		t.Errorf("%d refused requests reached the engine", u.hits.Load()-passed)
	}
}

// golden recipe args by name, a copy the caller may change.
func poolingRecipe(t *testing.T, name string) []string {
	t.Helper()
	for _, r := range loadGolden(t).Recipes {
		if r.Name == name {
			return slices.Clone(r.Args)
		}
	}
	t.Fatalf("no recipe %s in the golden file", name)
	return nil
}

// Two override texts and one template, exact; the template only with the yes-or-no reranker's override, that override never without it, all only beside
// the runner.
func TestPoolingTakesTheTwoFixedOverridesAndTheOneTemplateAndNothingElse(t *testing.T) {
	yesNo, gte := poolingRecipe(t, "golden-p-rerank-qwen3"), poolingRecipe(t, "golden-p-embed-gte")
	for _, args := range [][]string{yesNo, gte} {
		if got := goodValidate(args); got != nil {
			t.Fatalf("%s: refused: %+v", args[0], *got)
		}
	}
	value := func(args []string, flag, v string) []string {
		out := slices.Clone(args)
		out[slices.Index(out, flag)+1] = v
		return out
	}
	without := func(args []string, flag string, n int) []string {
		i := slices.Index(args, flag)
		return slices.Delete(slices.Clone(args), i, i+n)
	}
	template := yesNo[slices.Index(yesNo, "--chat-template")+1]
	overrides := yesNo[slices.Index(yesNo, "--hf-overrides")+1]
	for _, c := range []struct {
		name string
		args []string
		flag string
	}{
		{"another override", value(gte, "--hf-overrides", `{"architectures":["OtherModel"]}`), "--hf-overrides"},
		{"an override with one member more", value(yesNo, "--hf-overrides", strings.TrimSuffix(overrides, "}")+`,"x":1}`), "--hf-overrides"},
		{"a template with one character more", value(yesNo, "--chat-template", template+" "), "--chat-template"},
		{"a template file", value(yesNo, "--chat-template", "/vllm-workspace/examples/pooling/score/template/qwen3_reranker.jinja"), "--chat-template"},
		{"the reranker's override without its template", without(yesNo, "--chat-template", 2), "--hf-overrides"},
		{"the template without an override", without(yesNo, "--hf-overrides", 2), "--chat-template"},
		{"the template with the other override", value(yesNo, "--hf-overrides", gte[slices.Index(gte, "--hf-overrides")+1]), "--chat-template"},
		{"an override on a chat engine", without(gte, "--runner", 2), "--hf-overrides"},
		{"the reranker on a chat engine", without(yesNo, "--runner", 2), "--hf-overrides"},
		{"the override twice", append(slices.Clone(gte), "--hf-overrides", overrides), "--hf-overrides"},
	} {
		if got := goodValidate(c.args); got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != c.flag {
			t.Errorf("%s: got %+v, want 422 argument_not_allowed %q", c.name, got, c.flag)
		}
	}
}

func TestOnlyTheVllmTableTakesAnOverrideOrATemplate(t *testing.T) {
	for kind, names := range acceptedFlags() {
		for _, flag := range []string{"--hf-overrides", "--chat-template"} {
			if got := slices.Contains(names, flag); got != (kind == "vllm") {
				t.Errorf("%s: takes %s: %v", kind, flag, got)
			}
		}
	}
}
