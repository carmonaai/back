package main

// The engine kinds of the agent. AGENT_ALLOWED_IMAGES entries are "kind=ref@sha256:..." (bare = vllm); the kind of the image
// picks the flag table and the command the container gets. The request never says which engine it is for.

import "strings"

// kindTable is what a kind allows: its flags, the ones every request must carry, and a rule between flags.
type kindTable struct {
	flags    map[string]rule
	required []string
	extra    func(seen map[string]bool) string // first flag that breaks a rule between flags, "" when none
}

var kinds = map[string]kindTable{"vllm": {flags, required, nil}, "basalt": basaltTable}

// basaltTable: the arguments of our basalt image (engine-images/basalt). The first argument is the repository, as for vllm;
// the agent drops it, --revision and --model-file when it builds the command (engineCmd). No --host and no --port: the
// entry point fixes the port. --mock starts the engine without a model, so it and --model-file exclude each other.
var basaltTable = kindTable{
	flags: map[string]rule{
		"--revision":   {matches(revRe)},
		"--model-file": {func(v string) bool { return safeRel(v) && strings.HasSuffix(v, ".basalt") }},
		"--alias":      {matches(nameRe)},
		"--context":    {between(256, 1048576)},
		"--slots":      {between(1, 64)},
		"--kv":         {oneOf("int8", "nvfp4")},
		"--ple-io":     {oneOf("ram", "direct")},
		"--mock":       {},
	},
	required: []string{"--revision", "--alias", "--context", "--slots"},
	extra: func(seen map[string]bool) string {
		if seen["--mock"] == seen["--model-file"] {
			return "--model-file"
		}
		return ""
	},
}

// parseEntry splits an AGENT_ALLOWED_IMAGES entry: "basalt=ref" is basalt and ref, a bare ref is vllm. A kind that is not in
// kinds comes back as written, for the caller to refuse.
func parseEntry(e string) (kind, ref string) {
	if k, r, ok := strings.Cut(e, "="); ok && !strings.Contains(k, "@") {
		return k, r
	}
	return "vllm", e
}

// kindOf is the kind of the entry whose bare reference is image; false when no entry has it.
func kindOf(allowed []string, image string) (string, bool) {
	for _, e := range allowed {
		if kind, ref := parseEntry(e); ref == image {
			return kind, true
		}
	}
	return "", false
}

// engineCmd is the command of the engine's container, built from the arguments validate has accepted. vllm gets them as sent.
// basalt gets a path the agent builds from the repository, the revision and a file name (never a path from the request),
// then the settings; a mock gets no path, no --kv and no --ple-io.
func engineCmd(kind string, args []string) []string {
	if kind != "basalt" {
		return args
	}
	v := map[string]string{}
	for i := 1; i < len(args); i++ {
		if args[i] == "--mock" || i+1 >= len(args) {
			v[args[i]] = ""
			continue
		}
		v[args[i]] = args[i+1]
		i++
	}
	_, mock := v["--mock"]
	cmd := []string{"--mock"}
	if !mock {
		cmd = []string{"--model", cacheTarget + "/hub/" + modelDir(args[0]) + "/snapshots/" + v["--revision"] + "/" + v["--model-file"]}
	}
	cmd = append(cmd, "--alias", v["--alias"], "--context", v["--context"], "--slots", v["--slots"])
	for _, f := range []string{"--kv", "--ple-io"} {
		if x, ok := v[f]; ok && !mock {
			cmd = append(cmd, f, x)
		}
	}
	return cmd
}
