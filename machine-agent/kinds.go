package main

// The engine kinds of the agent. Entries of AGENT_ALLOWED_IMAGES and AGENT_MORE_IMAGES are "kind=ref@sha256:..." (bare = vllm); the kind of the image
// picks the flag table and the command the container gets. The request never says which engine it is for.

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// kindTable is what a kind allows: its flags, the ones every request must carry, and a rule between flags.
type kindTable struct {
	flags    map[string]rule
	required []string
	extra    func(seen map[string]bool) string // first flag that breaks a rule between flags, "" when none
	keyEnv   string                            // the one environment name the request may carry: the engine key of this kind
}

var kinds = map[string]kindTable{"vllm": {flags, required, nil, keyEnv}, "basalt": basaltTable, "llamacpp": llamacppTable, "omni": omniTable}

// samplingRe: the sampling defaults of an image engine, one text with no other member: S steps from 1 to 50 and a guidance G with one decimal from 0.0 to
// 20.0. Anything else in it is refused, so no JSON parser reads it.
var samplingRe = regexp.MustCompile(`^\{"0": \{"num_inference_steps": ([1-9]|[1-4][0-9]|50), "guidance_scale": (1?[0-9]\.[0-9]|20\.0)\}\}$`)

// omniTable: the arguments of the vLLM-Omni image, which makes pictures. The first argument is the repository, as for vllm; the image has no entrypoint,
// so the agent writes "vllm serve" before it and --omni after it (engineCmd), and no request carries --omni. The size is in pixels, height times width.
// It is required because the engine's own default is 8K (7680x4320), and the sampling defaults because its 50 steps are wrong for the models offered.
// Two flags are optional and take one value each, no other width and no other format: --dtype float16 keeps files stored in float16 as they are, and
// --diffusion-load-format diffusers is the engine's generic loader, for a model class it has no code of its own for, and for 16-bit files of a class
// whose picture decoder has to run in 32 bits.
var omniTable = kindTable{
	flags: map[string]rule{
		"--revision":                 {matches(revRe)},
		"--served-model-name":        {matches(nameRe)},
		"--host":                     {exactly("0.0.0.0")},
		"--port":                     {exactly("8000")},
		"--max-generated-image-size": {between(262144, 4194304)},
		"--default-sampling-params":  {matches(samplingRe)},
		"--dtype":                    {exactly("float16")},
		"--diffusion-load-format":    {exactly("diffusers")},
	},
	required: []string{"--revision", "--served-model-name", "--host", "--port", "--max-generated-image-size", "--default-sampling-params"},
	keyEnv:   keyEnv,
}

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
	keyEnv:   keyEnv,
	extra: func(seen map[string]bool) string {
		if seen["--mock"] == seen["--model-file"] {
			return "--model-file"
		}
		return ""
	},
}

// llamacppTable: the arguments of the llama-server image. The first argument is the repository; the agent drops it, --revision and
// --gguf-file and builds -m from them (engineCmd). The flags that keep the model on the GPU and the probe alive are required: a
// misfit must fail at load, never spill to the CPU, and the probe reads /metrics. -fa, -ctk, -ctv and -t (the CPU threads) are optional. No -hf, no
// --model, no -m, no --timeout: the file is the one the download made. --kv-unified-per-slot is the context of one slot; -c is the whole pool.
var llamacppTable = kindTable{
	flags: map[string]rule{
		"--revision":            {matches(revRe)},
		"--gguf-file":           {ggufPath},
		"--mmproj":              {ggufPath}, // the projector of a model that reads pictures, from the same snapshot
		"--alias":               {matches(nameRe)},
		"--host":                {exactly("0.0.0.0")},
		"--port":                {exactly("8000")},
		"-np":                   {between(1, 64)},
		"-c":                    {between(256, 8388608)},
		"--kv-unified":          {},
		"--kv-unified-per-slot": {between(256, 1048576)},
		"-ngl":                  {exactly("all")},
		"--fit":                 {exactly("off")},
		"-fa":                   {exactly("on")},
		"-ctk":                  {oneOf("f16", "q8_0")},
		"-ctv":                  {oneOf("f16", "q8_0")},
		"--jinja":               {},
		"--metrics":             {},
		"--no-webui":            {},
		"-t":                    {between(1, 256)}, // b13326 has it (common/arg.cpp)
	},
	required: []string{"--revision", "--gguf-file", "--alias", "--host", "--port", "-np", "-c", "--kv-unified", "--kv-unified-per-slot", "-ngl", "--fit", "--jinja", "--metrics", "--no-webui"},
	keyEnv:   "LLAMA_API_KEY",
}

// ggufPath is a .gguf file name inside a snapshot.
func ggufPath(v string) bool { return safeRel(v) && strings.HasSuffix(v, ".gguf") }

// snapshotFile is the path of a file of a downloaded model inside the engine container: built from the repository, the revision
// and a file name that validate has checked, never taken from the request.
func snapshotFile(repo, rev, file string) string {
	return cacheTarget + "/hub/" + modelDir(repo) + "/snapshots/" + rev + "/" + file
}

// acceptedFlags is every flag of each kind's table, sorted: GET /v1/status answers it, so that a caller sends an optional flag only to an agent that
// takes it. It is made from the tables, never listed a second time.
func acceptedFlags() map[string][]string {
	m := map[string][]string{}
	for kind, t := range kinds {
		m[kind] = slices.Sorted(maps.Keys(t.flags))
	}
	return m
}

// parseEntry splits an entry of the two image lists: "basalt=ref" is basalt and ref, a bare ref is vllm. A kind that is not in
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

// engineCmd is the command of the engine's container, built from the arguments validate has accepted. vllm gets them as sent, and omni too, between
// "vllm serve <repository> --omni". basalt gets a path the agent builds from the repository, the revision and a file name (never a path from the request),
// then the settings; a mock gets no path, no --kv and no --ple-io. llamacpp gets -m and that path, then the other flags as sent, and
// for a projector --mmproj with its path, built the same way.
func engineCmd(kind string, args []string) []string {
	if kind == "llamacpp" {
		var rev, file, projector string
		rest := []string{}
		for i := 1; i < len(args); i++ {
			switch f := args[i]; {
			case f == "--revision":
				i++
				rev = args[i]
			case f == "--gguf-file":
				i++
				file = args[i]
			case f == "--mmproj":
				i++
				projector = args[i]
			default:
				rest = append(rest, f)
				if llamacppTable.flags[f].ok != nil {
					i++
					rest = append(rest, args[i])
				}
			}
		}
		cmd := append([]string{"-m", snapshotFile(args[0], rev, file)}, rest...)
		if projector != "" {
			cmd = append(cmd, "--mmproj", snapshotFile(args[0], rev, projector))
		}
		return cmd
	}
	if kind == "omni" {
		return append([]string{"vllm", "serve", args[0], "--omni"}, args[1:]...)
	}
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
		cmd = []string{"--model", snapshotFile(args[0], v["--revision"], v["--model-file"])}
	}
	cmd = append(cmd, "--alias", v["--alias"], "--context", v["--context"], "--slots", v["--slots"])
	for _, f := range []string{"--kv", "--ple-io"} {
		if x, ok := v[f]; ok && !mock {
			cmd = append(cmd, f, x)
		}
	}
	return cmd
}
