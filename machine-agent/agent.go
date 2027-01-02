package main

// The machine agent runs one engine container from an allow list (PLAN 3.6). This file holds the allow list.

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"math"
	"net/http"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const keyEnv = "VLLM_API_KEY"

// request is the body of PUT /v1/engine/{id}.
type request struct {
	Image string            `json:"image"`
	Args  []string          `json:"args"`
	Env   map[string]string `json:"env"`
}

// refusal is what validate answers when it says no: the HTTP status, the code, and the first offending flag or env name.
type refusal struct {
	status int
	code   string
	flag   string
}

var (
	idRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	repoRe = regexp.MustCompile(`^\w[\w.-]*/\w[\w.-]*$`)
	revRe  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	nameRe = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,128}$`)
	keyRe  = regexp.MustCompile(`^[\x21-\x7E]{16,256}$`)
	intRe  = regexp.MustCompile(`^[1-9][0-9]{0,6}$`)
	fracRe = regexp.MustCompile(`^0\.([0-9]{1,2})$`)

	// draftRe is the one drafting value, with the draft head inside the model. A "model" in it would make the engine load a second repository nobody
	// checked, so it is one fixed text with one digit and is never read as JSON.
	draftRe = regexp.MustCompile(`^\{"method":"mtp","num_speculative_tokens":[1-4]\}$`)
)

func validID(id string) bool { return idRe.MatchString(id) }

// A flag of the table of PLAN 3.6: ok checks its value; a flag without ok takes none.
type rule struct{ ok func(string) bool }

func exactly(want string) func(string) bool { return func(v string) bool { return v == want } }
func oneOf(want ...string) func(string) bool {
	return func(v string) bool { return slices.Contains(want, v) }
}
func matches(re *regexp.Regexp) func(string) bool { return re.MatchString }
func between(lo, hi int) func(string) bool {
	return func(v string) bool {
		n, err := strconv.Atoi(v)
		return intRe.MatchString(v) && err == nil && n >= lo && n <= hi
	}
}

// memory is 0.N or 0.NN from 0.10 to 0.98.
func memory(v string) bool {
	m := fracRe.FindStringSubmatch(v)
	if m == nil {
		return false
	}
	n, _ := strconv.Atoi(m[1])
	if len(m[1]) == 1 {
		n *= 10
	}
	return n >= 10 && n <= 98
}

// The two --hf-overrides a pooling engine may be started with (deployment-service's EngineRecipe writes them): the original Qwen3 reranker read as a
// classifier of its two answers, and a GTE repository read as its author's class. qwen3Template is that reranker's chat_template.jinja, byte for byte.
const (
	qwen3Overrides = `{"architectures":["Qwen3ForSequenceClassification"],"classifier_from_token":["no","yes"],"is_original_qwen3_reranker":true}`
	gteOverrides   = `{"architectures":["GteNewModel"]}`
	qwen3Template  = `{%- set instruction = messages | selectattr("role", "eq", "system") | map(attribute="content") | first | default("Given a web search query, retrieve relevant passages that answer the query") -%}
{%- set query_text = messages | selectattr("role", "eq", "query") | map(attribute="content") | first -%}
{%- set document_text = messages | selectattr("role", "eq", "document") | map(attribute="content") | first -%}
<|im_start|>system
Judge whether the Document meets the requirements based on the Query and the Instruct provided. Note that the answer can only be "yes" or "no".<|im_end|>
<|im_start|>user
<Instruct>: {{ instruction }}
<Query>: {{ query_text }}
<Document>: {{ document_text }}<|im_end|>
<|im_start|>assistant
<think>

</think>


`
)

var flags = map[string]rule{
	"--revision":               {matches(revRe)},
	"--served-model-name":      {matches(nameRe)},
	"--host":                   {exactly("0.0.0.0")},
	"--port":                   {exactly("8000")},
	"--max-model-len":          {between(16, 1048576)}, // under 256 only beside --runner: see validate
	"--max-num-seqs":           {between(1, 64)},
	"--max-num-queued-reqs":    {between(1, 64)},
	"--shutdown-timeout":       {exactly("600")},
	"--kv-cache-dtype":         {oneOf("auto", "fp8")},
	"--gpu-memory-utilization": {memory},
	"--scheduling-policy":      {exactly("priority")},
	// For files stored in float16 whose config names another width or none: the engine would run them in another width than the one they have.
	"--dtype": {exactly("float16")},
	// A new parser is a new word here and in the recipe (EngineRecipe): a tool parser by the words of the model's chat template, a reasoning parser by
	// its model type, only for a model whose template thinks.
	"--tool-call-parser":             {oneOf("hermes", "qwen3_xml", "glm47", "gemma4")},
	"--reasoning-parser":             {oneOf("qwen3", "gemma4", "glm45")},
	"--tensor-parallel-size":         {between(2, 8)},
	"--enable-prompt-tokens-details": {},
	"--enable-per-request-metrics":   {},
	"--enable-auto-tool-choice":      {},
	"--language-model-only":          {}, // a model that reads images, run without pictures: no image tower is built

	// An engine that makes embeddings or reranks, and answers no chat.
	"--runner":        {exactly("pooling")},
	"--hf-overrides":  {oneOf(qwen3Overrides, gteOverrides)},
	"--chat-template": {exactly(qwen3Template)},

	// vLLM serving pictures (the recipe's three, each one fixed text): at most four a request and no video or audio, no processor cache, and a name that
	// resolves nowhere as the only web domain a picture is taken from.
	"--limit-mm-per-prompt":   {exactly(`{"image":4,"video":0,"audio":0}`)},
	"--mm-processor-cache-gb": {exactly("0")},
	"--allowed-media-domains": {exactly("none.invalid")},

	// vLLM's switch back to sizing the KV cache from its estimate (vllm/engine/arg_utils.py of 0.35.0). 0.30.0 does not know it and does not start
	// with it, so it comes from the request and the agent never adds it.
	"--no-enable-extensible-kv-cache": {},

	// The speed settings. Each name and value form is the same in vLLM 0.30.0 and 0.35.0 (vllm/engine/arg_utils.py).
	"--max-num-batched-tokens": {between(2048, 65536)},
	"--kv-offloading-size":     {between(1, 1024)}, // GiB of the conversation cache in RAM: see offloadGiB
	"--speculative-config":     {matches(draftRe)},
}

// offloadSpareGiB is the RAM that must stay free beside the cache of --kv-offloading-size, for the engine, Docker and the system: our judgment, not
// measured.
const offloadSpareGiB = 16

// offloadGiB is the size of --kv-offloading-size in arguments validate has accepted, 0 without it. The cache is a file in /dev/shm, so the number sizes
// that and must fit the machine's RAM. Only the vllm table holds the flag, and no value or repository starts with a dash.
func offloadGiB(args []string) int {
	i := slices.Index(args, "--kv-offloading-size")
	if i < 0 {
		return 0
	}
	n, _ := strconv.Atoi(args[i+1])
	return n
}

var required = []string{"--revision", "--served-model-name", "--host", "--port"}

// clean keeps the characters of [A-Za-z0-9_-] before the first "=", at most 40: the only text the agent ever puts in an
// error about a request. A "--flag=value" token is named by the flag alone, never by its value.
func clean(s string) string {
	s, _, _ = strings.Cut(s, "=")
	b := make([]byte, 0, 40)
	for i := 0; i < len(s) && len(b) < 40; i++ {
		if c := s[i]; c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			b = append(b, c)
		}
	}
	return string(b)
}

func notAllowed(name string) *refusal { return &refusal{422, "argument_not_allowed", clean(name)} }

// validate is the allow list: a pure function, nil when the request may run. allowed is the entries as set (a bare entry is
// vllm). The order of the checks is the order of PLAN 3.6 (image, env, args), so the first offender is the same every time;
// the flag table is the one of the image's kind, then the rule between flags of that kind.
func validate(allowed []string, r request) *refusal {
	kind, ok := kindOf(allowed, r.Image)
	if !ok {
		return &refusal{422, "image_not_allowed", ""}
	}
	table := kinds[kind]
	for _, name := range slices.Sorted(maps.Keys(r.Env)) {
		if name != table.keyEnv {
			return notAllowed(name)
		}
	}
	if !keyRe.MatchString(r.Env[table.keyEnv]) {
		return notAllowed(table.keyEnv)
	}
	a := r.Args
	if len(a) == 0 || len(a[0]) > 200 || !repoRe.MatchString(a[0]) {
		return notAllowed("repository")
	}
	seen := map[string]bool{}
	last := "repository" // a stray value is named by the flag before it, never by itself
	for i := 1; i < len(a); i++ {
		t := a[i]
		rl, known := table.flags[t]
		if !known {
			if strings.HasPrefix(t, "-") {
				return notAllowed(t)
			}
			return notAllowed(last)
		}
		last = t
		if seen[t] {
			return notAllowed(t)
		}
		seen[t] = true
		if rl.ok == nil {
			continue
		}
		i++
		if i >= len(a) || strings.HasPrefix(a[i], "-") || !rl.ok(a[i]) {
			return notAllowed(t)
		}
	}
	// Only a pooling engine has a window under 256 (a sentence model's own can be 128). A chat engine keeps that floor.
	if seen["--max-model-len"] && !seen["--runner"] {
		if n, _ := strconv.Atoi(a[slices.Index(a, "--max-model-len")+1]); n < 256 {
			return notAllowed("--max-model-len")
		}
	}
	// The overrides and the template belong to a pooling engine. The template goes with the yes-or-no reranker's override, and that override never
	// without it: the engine would score with no instructions.
	yesNo := seen["--hf-overrides"] && a[slices.Index(a, "--hf-overrides")+1] == qwen3Overrides
	switch {
	case seen["--hf-overrides"] && (!seen["--runner"] || yesNo && !seen["--chat-template"]):
		return notAllowed("--hf-overrides")
	case seen["--chat-template"] && !yesNo:
		return notAllowed("--chat-template")
	}
	for _, f := range table.required {
		if !seen[f] {
			return notAllowed(f)
		}
	}
	if table.extra != nil {
		if f := table.extra(seen); f != "" {
			return notAllowed(f)
		}
	}
	return nil
}

// ---- Docker and the one slot ----

const (
	phasePulling  = "PULLING"
	phaseStarting = "STARTING"
	phaseRunning  = "RUNNING"
	phaseStopping = "STOPPING"
	phaseExited   = "EXITED"
	phaseFailed   = "FAILED"
)

// Spec is what the agent asks Docker to create. The Docker settings of PLAN 3.6 (all GPUs, shm 2 GiB, the cache volume, for vLLM the volume of what
// it compiles and TMPDIR=/dev/shm, the engine port published on one host address only (config.bind), stop timeout 660, no restart, no-new-privileges)
// belong to the Docker client, never to the request; the one thing a request moves is how far shm grows (ShmExtraGiB).
type Spec struct {
	ID    string // the label carmona.engine
	Name  string // carmona-engine-<id>
	Body  string // the label carmona.body: sha-256 of the canonical request
	Image string
	Args  []string
	Env   map[string]string
	Repo  string // the label carmona.repo: the repository the engine serves

	ShmExtraGiB int  // shm over the 2 GiB of every engine: offloadGiB of the arguments
	Compiles    bool // a vLLM engine: it gets the volume of what it compiles, and its temporary files go to shm
}

// Container is the one container that carries the label carmona.engine.
type Container struct {
	ID       string // the label carmona.engine
	Body     string // the label carmona.body
	State    string // Docker's State.Status: created, running, paused, restarting, removing, exited, dead
	ExitCode int
	Repo     string // the label carmona.repo; "" for a container of an older agent
	Compiles bool   // the volume of what vLLM compiles is mounted in it
}

// Docker is the part of the container runtime the agent uses; docker.go implements it over the unix socket. Any error
// is a 503 docker_unavailable on a request and a FAILED engine in the background. Calls made for a request (Find, Logs)
// must have a timeout of their own: the agent's lock is held around Find.
type Docker interface {
	// HasImage says whether the image is on the machine.
	HasImage(ctx context.Context, image string) (bool, error)
	// EnsureImage inspects the image and pulls it when it is missing; a pull that fails, also inside a 200 stream, is an error.
	// report gets the figures after every message of a pull's stream that is not a repeat.
	EnsureImage(ctx context.Context, image string, report func(pullFigures)) error
	// Create makes the container (not started) with the labels of s.
	Create(ctx context.Context, s Spec) error
	Start(ctx context.Context, name string) error
	// Find returns the container with the label carmona.engine in any state, or nil, nil.
	Find(ctx context.Context) (*Container, error)
	// Logs returns the last n lines of the container's log, demultiplexed, with the engine key replaced by ***.
	Logs(ctx context.Context, name string, n int) ([]string, error)
	// Stop stops the container with a grace period of graceSeconds; a container that is not running is not an error.
	Stop(ctx context.Context, name string, graceSeconds int) error
	// Remove removes the container, forced.
	Remove(ctx context.Context, name string) error
	// RemoveCompiled removes the volume of what vLLM compiled; one that is not there is not an error.
	RemoveCompiled(ctx context.Context) error
	// Exec runs cmd in the running container and returns the exec id (also when the call ends in an error after the exec was made),
	// the lines of its standard output and its exit code. A container that is not running is errNotRunning; an exec that still
	// runs when its stream has ended is errExecRunning.
	Exec(ctx context.Context, name string, cmd []string) (id string, lines []string, exitCode int, err error)
	// ExecRunning says whether the exec is still running; an exec Docker does not know is not running.
	ExecRunning(ctx context.Context, id string) (bool, error)
}

// gpuCmd is the one command the agent runs in an engine's container. Nothing of a request is in it. nvidia-smi refuses the whole command for a name
// it does not know, so a name comes in only after a check against its --help-query-gpu.
var gpuCmd = []string{"nvidia-smi", "--query-gpu=index,memory.used,memory.total,utilization.gpu,temperature.gpu,power.draw," +
	"driver_version,power.limit,power.max_limit,pcie.link.gen.max,pcie.link.width.current", "--format=csv,noheader,nounits"}

func containerName(id string) string { return "carmona-engine-" + id }

// record is the in-memory state of an engine that has no (running) container yet: a pull, a failure, or a stop.
// Everything else is the container (found by its label), so a restart of the agent loses only a running pull.
type record struct {
	id, body string
	repo     string   // the repository the engine serves, "" when its container has no label
	phase    string   // PULLING, STARTING or FAILED
	err      string   // the FAILED code
	why      []string // FAILED: what the failed call said, as lines, without the secrets; the log of the answer
	stopping bool
	cancel   context.CancelFunc
	done     chan struct{} // closed when the goroutine of run has returned
}

// Agent holds one engine and one download. ponytail: one mutex, also around the Docker lookup; a hung daemon blocks the handlers until
// the client's timeout, which is fine for a machine that runs one engine.
type Agent struct {
	key     string
	images  []string // the bare references, what /v1/status answers
	entries []string // AGENT_ALLOWED_IMAGES and then AGENT_MORE_IMAGES, as set: "kind=ref" or a bare ref (vllm)
	docker  Docker
	log     *log.Logger
	mu      sync.Mutex
	rec     *record
	dl      *dlRecord // the download, active or finished; it may run beside a running engine (under mu)
	pull    *pull     // the image pull under way, one at a time (under mu)
	ident   *identity // TLS mode only (tls.go): the certificate made at start and what GET /v1/identity answers

	hub       *hubClient
	cacheDir  string        // the agent's view of the model cache: hub/models--org--name/...
	speedTick time.Duration // the gap of the samples behind bytesPerSecond (the download's and the pull's)
	stopWait  time.Duration // how long DELETE /v1/download waits for the transfer to end

	free   func(dir string) (uint64, error) // free bytes under dir (space_linux.go); tests replace it
	mem    func() (uint64, error)           // available memory in bytes (space_linux.go); tests replace it
	cpuMax func() string                    // the text of the cgroup's cpu.max (space.go); tests replace it

	pullBackoff func(try int) time.Duration // the wait after try number try of a pull that broke (pullImage)

	gpu        sync.Mutex    // held by the one GPU read at a time, for its whole exec
	gpuPending string        // the exec of a read that did not end cleanly; under gpu
	gpuTimeout time.Duration // the three calls of a read, together

	machine machineInfo // read once, at the start
}

// newAgent takes the allow list as set: "kind=ref" entries and bare refs (vllm). images keeps the bare references, never nil.
func newAgent(key string, entries []string, d Docker, l *log.Logger) *Agent {
	images := []string{}
	for _, e := range entries {
		_, ref := parseEntry(e)
		images = append(images, ref)
	}
	return &Agent{key: key, images: images, entries: slices.Clone(entries), docker: d, log: l, gpuTimeout: 5 * time.Second,
		hub: newHubClient(), cacheDir: "/cache", speedTick: time.Second, stopWait: 5 * time.Second, free: freeBytes, mem: memAvailable,
		cpuMax: cpuMax, machine: readMachine(memTotal), pullBackoff: pullWait}
}

// engine is what is on the machine as an engine, or nil.
type engine struct {
	id, body, phase, errCode string
	repo                     string // the repository it serves, "" when nothing says
	exit                     *int
	container                bool
	download                 bool     // there is no engine, and the download shows as one: no container, no log
	log                      []string // a record's why
}

// engine answers the record, else the container, else the download that has not ended (a caller that reads only the status
// then sees a busy machine). The caller holds a.mu.
func (a *Agent) engine(ctx context.Context) (*engine, error) {
	if r := a.rec; r != nil {
		e := &engine{id: r.id, body: r.body, repo: r.repo, phase: r.phase, errCode: r.err, log: r.why}
		if r.stopping {
			e.phase = phaseStopping
		}
		return e, nil
	}
	c, err := a.docker.Find(ctx)
	if err != nil {
		return nil, err
	}
	if c == nil {
		d := a.dl
		if d == nil || terminal(d.phase) { // a finished download is not an engine
			return nil, nil
		}
		e := &engine{id: d.id, repo: d.repo, phase: phasePulling, download: true}
		if d.cancelling {
			e.phase = phaseStopping
		}
		return e, nil
	}
	e := &engine{id: c.ID, body: c.Body, repo: c.Repo, container: true}
	switch c.State {
	case "running", "paused", "restarting":
		e.phase = phaseRunning
	case "removing":
		e.phase = phaseStopping
	case "exited", "dead":
		e.phase, e.exit = phaseExited, &c.ExitCode
	default: // created, and anything unknown: no goroutine drives it, so it will never start
		e.phase, e.errCode = phaseFailed, "engine_start_failed"
	}
	return e, nil
}

// ---- the image pull ----

// pull is the image pull under way. fig and the times are under a.mu. fig and done are those of the try that runs, start is that of the first.
type pull struct {
	image                   string
	over                    chan struct{} // closed when the pull has ended
	fig                     pullFigures
	start, last, downloaded time.Time // of the start, of the last change, and of the end of the last layer's download
	done, bps               atomic.Int64
}

// pullAnswer is the member pull of GET /v1/engine/{id}.
type pullAnswer struct {
	DoneBytes      int64 `json:"doneBytes"`
	TotalBytes     int64 `json:"totalBytes"`
	BytesPerSecond int64 `json:"bytesPerSecond"`
	IdleSeconds    int64 `json:"idleSeconds"`
}

// pullTries is the most tries one pull gets.
const pullTries = 5

// pullWait is the wait after a broken try: 2, 4, 8 and 16 s, 30 s together. No wait reaches the 30 s without movement after which deployment-service
// lets the limit of the start run on.
func pullWait(try int) time.Duration { return time.Second << try }

// hopeless are the words of a pull's error after which a new try cannot help: the registry has no such image, or none for this machine, or refuses it,
// or the disk is full. The list names the hopeless errors and not the passing ones: an unknown text costs 30 s of waits, giving up costs the rental.
var hopeless = []string{"manifest unknown", "not found", "denied", "unauthorized", "no matching manifest", "no space left on device"}

// tryAgain says whether a new try of a pull that ended in err may help. A 4xx of Docker says the request is wrong, except a timeout and a rate limit.
func tryAgain(err error) bool {
	var ae *apiError
	if errors.As(err, &ae) && ae.status < 500 && ae.status != 408 && ae.status != 429 {
		return false
	}
	text := strings.ToLower(err.Error())
	return !slices.ContainsFunc(hopeless, func(word string) bool { return strings.Contains(text, word) })
}

// pullImage makes sure the image is on the machine, one pull at a time. A caller that finds a pull under way (the one at start) waits for its end,
// or for its own context, and then looks for itself: an image that arrived is only inspected, and after a failed pull it pulls again.
// A try that breaks is followed by another (tryAgain, pullTries); the pull stays under way between them. secrets are taken out of the line each such
// try logs.
func (a *Agent) pullImage(ctx context.Context, image string, secrets ...string) error {
	a.mu.Lock()
	for a.pull != nil {
		over := a.pull.over
		a.mu.Unlock()
		select {
		case <-over:
		case <-ctx.Done():
			return ctx.Err()
		}
		a.mu.Lock()
	}
	now := time.Now()
	p := &pull{image: image, over: make(chan struct{}), start: now, last: now}
	a.pull = p
	a.mu.Unlock()
	go sample(p.over, p.done.Load, &p.bps, a.speedTick)
	report := func(f pullFigures) {
		p.done.Store(f.done)
		a.mu.Lock()
		defer a.mu.Unlock()
		p.fig, p.last = f, time.Now()
		if f.left > 0 {
			p.downloaded = time.Time{}
		} else if p.downloaded.IsZero() {
			p.downloaded = p.last
		}
	}
	var err error
	for try := 1; ; try++ {
		if err = a.docker.EnsureImage(ctx, image, report); err == nil || try == pullTries || ctx.Err() != nil || !tryAgain(err) {
			break
		}
		wait := a.pullBackoff(try)
		a.log.Printf("pull: try %d of %d broke, again in %d s: %s", try, pullTries, int(wait.Seconds()), a.redact(err, secrets...))
		select {
		case <-time.After(wait):
		case <-ctx.Done():
		}
		if ctx.Err() != nil { // also when the wait was over at the same moment: no further pull is sent
			err = ctx.Err()
			break
		}
	}
	a.mu.Lock()
	a.pull = nil
	fig, down := p.fig, p.downloaded
	if d := a.dl; d != nil && d.image == image && fig.layers > 0 { // a download that waits for this image keeps the figures
		d.fig = fig
	}
	a.mu.Unlock()
	close(p.over)
	if err == nil && fig.layers > 0 { // no layer: the image was there
		end := time.Now()
		if down.IsZero() {
			down = end
		}
		a.log.Printf("pull: %d layers, %d bytes, downloaded after %d s, unpacked after %d s",
			fig.layers, fig.done, int(down.Sub(p.start).Seconds()), int(end.Sub(p.start).Seconds()))
	}
	return err
}

// ---- HTTP ----

func (a *Agent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if a.ident != nil && r.URL.Path == "/v1/identity" && r.Method == http.MethodGet { // TLS mode: before the bearer, which never crosses an unpinned link
		a.serveIdentity(w, r)
		return
	}
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || len(got) != len(a.key) || subtle.ConstantTimeCompare([]byte(got), []byte(a.key)) != 1 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.URL.Path == "/v1/status" && r.Method == http.MethodGet {
		a.status(w, r)
		return
	}
	if id, ok := strings.CutPrefix(r.URL.Path, "/v1/download/"); ok {
		if !validID(id) {
			reply(w, 400, refusal{code: "invalid_request"})
			return
		}
		switch r.Method {
		case http.MethodPut:
			a.putDownload(w, r, id)
			return
		case http.MethodGet:
			a.getDownload(w, id)
			return
		case http.MethodDelete:
			a.delDownload(w, r, id)
			return
		}
	}
	if id, ok := strings.CutPrefix(r.URL.Path, "/v1/engine/"); ok {
		if gpuID, isGPU := strings.CutSuffix(id, "/gpu"); isGPU && r.Method == http.MethodGet && validID(gpuID) {
			a.gpuRead(w, r, gpuID)
			return
		}
		if !validID(id) {
			reply(w, 400, refusal{code: "invalid_request"})
			return
		}
		switch r.Method {
		case http.MethodPut:
			a.put(w, r, id)
			return
		case http.MethodGet:
			a.get(w, r, id)
			return
		case http.MethodDelete:
			a.del(w, r, id)
			return
		}
	}
	reply(w, 404, refusal{code: "not_found"})
}

type engineRef struct {
	ID    string `json:"id"`
	Phase string `json:"phase"`
}

// reply writes v as JSON; a refusal is written as the error body {"code":...} with the flag when there is one.
func reply(w http.ResponseWriter, status int, v any) {
	if f, ok := v.(refusal); ok {
		v = struct {
			Code string `json:"code"`
			Flag string `json:"flag,omitempty"`
		}{f.code, f.flag}
	}
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(b, '\n'))
}

// unavailable answers a Docker error. The text goes to the log with the keys replaced, never to the caller.
func (a *Agent) unavailable(w http.ResponseWriter, route string, err error) {
	a.log.Printf("%s: docker: %s", route, a.redact(err))
	reply(w, 503, refusal{code: "docker_unavailable"})
}

// hfShape is a Hugging Face token wherever it stands. The agent keeps no token past its download, so it can only be known by its shape.
var hfShape = regexp.MustCompile(`hf_[A-Za-z0-9]{20,}`)

// redact is the text of err with the secrets taken out (the ones given, the agent's key, a Hugging Face token) and then cut to its end.
func (a *Agent) redact(err error, secrets ...string) string {
	s := err.Error()
	for _, k := range append(secrets, a.key) {
		if k != "" {
			s = strings.ReplaceAll(s, k, "***")
		}
	}
	return endOf(hfShape.ReplaceAllString(s, "***"))
}

// causes cuts a redacted error text into lines where the runtime joins its words, with ": ". The service keeps only the last 5 lines, 80 characters of
// each, so one long line would show the runtime's boilerplate and not the cause.
func causes(text string) []string {
	var lines []string
	for _, part := range strings.Split(strings.ReplaceAll(text, "\n", ": "), ": ") {
		if strings.TrimSpace(part) != "" {
			lines = append(lines, part)
		}
	}
	return lines
}

// machineInfo is what GET /v1/status says the machine is; what cannot be read is null.
type machineInfo struct {
	Cores       int     `json:"cores"`
	MemoryBytes *uint64 `json:"memoryBytes"`
}

// readMachine takes the cores from the Go runtime, which counts the CPU affinity and the container's CPU quota (rounded up, and never below 2 on a
// machine that has 2). The status lowers that to the quota in cpu.max at the root of the container's cgroup (usableCores): a rented machine can hold
// its provider's limit only there, with the agent in a child cgroup whose own cpu.max is "max", and then the runtime does not see it.
func readMachine(mem func() (uint64, error)) machineInfo {
	m := machineInfo{Cores: runtime.GOMAXPROCS(0)}
	if n, err := mem(); err == nil {
		m.MemoryBytes = &n
	}
	return m
}

func (a *Agent) status(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	e, err := a.engine(r.Context())
	var loading []string // the model folders of a download that has not ended
	if d := a.dl; d != nil && !terminal(d.phase) {
		loading = d.dirs()
	}
	a.mu.Unlock()
	if err != nil {
		a.unavailable(w, "GET /v1/status", err)
		return
	}
	machine := a.machine
	machine.Cores = usableCores(a.cpuMax(), machine.Cores)
	out := struct {
		Version       string              `json:"version"`
		Images        []string            `json:"images"`
		Engine        *engineRef          `json:"engine"`
		Download      bool                `json:"download"`
		DiskFreeBytes *uint64             `json:"diskFreeBytes"`
		Machine       machineInfo         `json:"machine"`
		Flags         map[string][]string `json:"flags"`
		Cached        []cachedModel       `json:"cached"`
	}{Version: "3", Images: a.images, Download: true, Machine: machine, Flags: acceptedFlags(), Cached: a.cached(e, loading)} // the disk is walked outside a.mu
	if e != nil {
		out.Engine = &engineRef{e.id, e.phase}
	}
	if free, err := a.free(a.cacheDir); err == nil {
		out.DiskFreeBytes = &free
	}
	reply(w, 200, out)
}

// logTail is how many lines of the engine's log a GET returns. The cause of a failed start sat 65 lines from the end of a 159 line log, so 40 showed
// only the wrapper's traceback. Docker's own read is capped at 1 MiB (docker.go), and 200 lines of the 4 KB the real log has are 800 KB.
const logTail = 200

func (a *Agent) get(w http.ResponseWriter, r *http.Request, id string) {
	a.mu.Lock()
	e, err := a.engine(r.Context())
	var pulling *pullAnswer
	if p := a.pull; p != nil && e != nil && e.phase == phasePulling {
		pulling = &pullAnswer{p.fig.done, p.fig.total, p.bps.Load(), int64(time.Since(p.last).Seconds())}
	}
	a.mu.Unlock()
	if err != nil {
		a.unavailable(w, "GET /v1/engine", err)
		return
	}
	if e == nil || e.id != id {
		reply(w, 404, refusal{code: "unknown_engine"})
		return
	}
	lines := append([]string{}, e.log...)
	if e.container {
		if lines, err = a.docker.Logs(r.Context(), containerName(id), logTail); err != nil {
			a.unavailable(w, "GET /v1/engine", err)
			return
		}
		lines = append([]string{}, lines[max(0, len(lines)-logTail):]...)
	}
	out := struct {
		ID       string      `json:"id"`
		Phase    string      `json:"phase"`
		ExitCode *int        `json:"exitCode"`
		Error    *string     `json:"error"`
		Log      []string    `json:"log"`
		Pull     *pullAnswer `json:"pull"`
	}{e.id, e.phase, e.exit, nil, lines, pulling}
	if e.phase == phaseFailed && e.errCode != "" {
		out.Error = &e.errCode
	}
	reply(w, 200, out)
}

// ---- the GPU read ----

var (
	gpuIntRe    = regexp.MustCompile(`^[0-9]{1,9}$`)
	gpuDecRe    = regexp.MustCompile(`^[0-9]{1,9}(\.[0-9]{1,3})?$`)
	gpuPowerRe  = regexp.MustCompile(`^[0-9]{1,6}(\.[0-9]{1,3})?$`)
	gpuDriverRe = regexp.MustCompile(`^[0-9.]{1,20}$`)
)

const maxGPUs = 16

// gpuCard is one card as the agent answers it (the backend reads the first seven): a value the card does not report is null.
type gpuCard struct {
	Index              int      `json:"index"`
	MemoryUsedMib      *int     `json:"memoryUsedMib"`
	MemoryTotalMib     *int     `json:"memoryTotalMib"`
	UtilizationPercent *int     `json:"utilizationPercent"`
	TemperatureC       *int     `json:"temperatureC"`
	PowerWatts         *float64 `json:"powerWatts"`

	// The five below never cost the reading: a text that is not a value is null and the card is still answered.
	Driver          *string  `json:"driver"`
	PowerLimitWatts *float64 `json:"powerLimitWatts"`
	PowerMaxWatts   *float64 `json:"powerMaxWatts"`
	PcieGen         *int     `json:"pcieGen"`   // the highest this card reaches in this machine
	PcieWidth       *int     `json:"pcieWidth"` // the lanes in use now
}

func unreported(s string) bool { return s == "" || s == "[N/A]" || s == "[Not Supported]" }

// optInt reads a whole number by a pattern (never ParseFloat alone: it takes NaN, Inf and 1e999, and json.Marshal fails on them). ok is false for any
// other text; a value the card does not report is nil and ok.
func optInt(s string) (v *int, ok bool) {
	if unreported(s) {
		return nil, true
	}
	n, err := strconv.Atoi(s)
	return &n, gpuIntRe.MatchString(s) && err == nil
}

// optRound reads the fields nvidia-smi may print with decimals (a real machine prints a temperature of 49.47) and rounds them half up to a whole number.
func optRound(s string) (v *int, ok bool) {
	if unreported(s) {
		return nil, true
	}
	x, err := strconv.ParseFloat(s, 64)
	n := int(math.Round(x))
	return &n, gpuDecRe.MatchString(s) && err == nil
}

func optPower(s string) (v *float64, ok bool) {
	if unreported(s) {
		return nil, true
	}
	w, err := strconv.ParseFloat(s, 64)
	return &w, gpuPowerRe.MatchString(s) && err == nil
}

func optDriver(s string) *string {
	if !gpuDriverRe.MatchString(s) {
		return nil
	}
	return &s
}

// orNull drops the value of a text that optInt or optPower did not accept.
func orNull[T any](v *T, ok bool) *T {
	if !ok {
		return nil
	}
	return v
}

// parseGPUs reads the lines of nvidia-smi, the fields in the order of gpuCmd: one line per card, at most 16, each of eleven fields, the index from 0 to
// 255 and rising. False is no reading. The first six fields are strict, the five after them are not.
func parseGPUs(lines []string) ([]gpuCard, bool) {
	if len(lines) == 0 || len(lines) > maxGPUs {
		return nil, false
	}
	cards := make([]gpuCard, 0, len(lines))
	for _, line := range lines {
		f := strings.Split(line, ",")
		if len(f) != 11 {
			return nil, false
		}
		for i := range f {
			f[i] = strings.TrimSpace(f[i])
		}
		index, ok := optInt(f[0])
		if !ok || index == nil || *index > 255 || len(cards) > 0 && *index <= cards[len(cards)-1].Index {
			return nil, false
		}
		c := gpuCard{Index: *index}
		var oks [5]bool
		c.MemoryUsedMib, oks[0] = optRound(f[1])
		c.MemoryTotalMib, oks[1] = optRound(f[2])
		c.UtilizationPercent, oks[2] = optRound(f[3])
		c.TemperatureC, oks[3] = optRound(f[4])
		c.PowerWatts, oks[4] = optPower(f[5])
		if slices.Contains(oks[:], false) {
			return nil, false
		}
		c.Driver = optDriver(f[6])
		c.PowerLimitWatts = orNull(optPower(f[7]))
		c.PowerMaxWatts = orNull(optPower(f[8]))
		c.PcieGen = orNull(optInt(f[9]))
		c.PcieWidth = orNull(optInt(f[10]))
		cards = append(cards, c)
	}
	return cards, true
}

// gpuRead answers what the cards of the engine's machine show now. The lock a.mu is held only around the lookup; the exec runs outside it, so a stop
// is never delayed. One read at a time: a second request answers 503 at once (TryLock).
func (a *Agent) gpuRead(w http.ResponseWriter, r *http.Request, id string) {
	a.mu.Lock()
	e, err := a.engine(r.Context())
	a.mu.Unlock()
	if err != nil {
		a.unavailable(w, "GET /v1/engine/{id}/gpu", err)
		return
	}
	switch {
	case e == nil || e.id != id:
		reply(w, 404, refusal{code: "unknown_engine"})
		return
	case !e.container || e.phase != phaseRunning:
		reply(w, 409, refusal{code: "engine_not_running"})
		return
	}
	if !a.gpu.TryLock() {
		reply(w, 503, refusal{code: "gpu_unavailable"})
		return
	}
	defer a.gpu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), a.gpuTimeout)
	defer cancel()
	cards, err := a.readGPUs(ctx, id)
	switch {
	case err == nil:
		reply(w, 200, struct {
			Gpus []gpuCard `json:"gpus"`
		}{cards})
	case errors.Is(err, errNotRunning):
		reply(w, 409, refusal{code: "engine_not_running"})
	case dialFailed(err) && ctx.Err() == nil:
		a.log.Printf("GET /v1/engine/{id}/gpu: 503, docker unreachable") // not a.unavailable: it logs the error text
		reply(w, 503, refusal{code: "docker_unavailable"})
	default:
		var ae *apiError
		if errors.As(err, &ae) {
			a.log.Printf("GET /v1/engine/{id}/gpu: 503, docker status %d", ae.status) // the status only: never Docker's text
		} else {
			a.log.Printf("GET /v1/engine/{id}/gpu: 503")
		}
		reply(w, 503, refusal{code: "gpu_unavailable"})
	}
}

// readGPUs runs the exec. The caller holds a.gpu. Docker has no call that ends an exec, so an exec that did not end cleanly (a timeout, a stream that
// stopped, one still running) is kept in a.gpuPending, and no new exec starts until Docker says it is no longer running.
func (a *Agent) readGPUs(ctx context.Context, id string) ([]gpuCard, error) {
	if a.gpuPending != "" {
		running, err := a.docker.ExecRunning(ctx, a.gpuPending)
		if err != nil {
			return nil, err
		}
		if running {
			return nil, errExecRunning
		}
		a.gpuPending = ""
	}
	execID, lines, exit, err := a.docker.Exec(ctx, containerName(id), gpuCmd)
	if err != nil {
		if execID != "" {
			a.gpuPending = execID
		}
		return nil, err
	}
	cards, ok := parseGPUs(lines)
	if exit != 0 || !ok {
		return nil, errors.New("no reading")
	}
	return cards, nil
}

func (a *Agent) put(w http.ResponseWriter, r *http.Request, id string) {
	var req request
	if !decodeBody(w, r, &req) {
		return
	}
	if f := validate(a.entries, req); f != nil {
		reply(w, f.status, *f)
		return
	}
	// shm is memory: a cache the machine cannot hold ends with the kernel stopping processes.
	if n := offloadGiB(req.Args); n > 0 && (a.machine.MemoryBytes == nil || uint64(n+offloadSpareGiB)<<30 > *a.machine.MemoryBytes) {
		f := notAllowed("--kv-offloading-size")
		reply(w, f.status, *f)
		return
	}
	body := req.hash()
	// The check "no other engine" and the reservation of the slot are one step under one lock (PLAN 3.6).
	a.mu.Lock()
	defer a.mu.Unlock()
	e, err := a.engine(r.Context())
	if err != nil {
		a.unavailable(w, "PUT /v1/engine", err)
		return
	}
	switch {
	case e == nil:
	case e.download || e.id != id || e.phase == phaseStopping:
		reply(w, 409, refusal{code: "machine_busy"})
		return
	case e.body != body:
		reply(w, 409, refusal{code: "engine_conflict"})
		return
	default:
		reply(w, 200, engineRef{e.id, e.phase})
		return
	}
	a.dl = nil // a finished download is not wanted any more: e is nil, so it is not active
	ctx, cancel := context.WithCancel(context.Background())
	rec := &record{id: id, body: body, repo: req.Args[0], phase: phasePulling, cancel: cancel, done: make(chan struct{})}
	a.rec = rec
	go a.run(ctx, rec, req)
	reply(w, 202, engineRef{id, phasePulling})
}

func (r request) hash() string {
	b, _ := json.Marshal(r) // a struct and a map: the same request always gives the same bytes
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// del stops the engine. The optional query graceSeconds (1 to stopGrace) is the grace the stop gives the engine before
// the kill; absent, it is stopGrace. A bad value is refused before the lookup, so an unknown engine answers 400 too.
func (a *Agent) del(w http.ResponseWriter, r *http.Request, id string) {
	grace := stopGrace
	if q := r.URL.Query(); q.Has("graceSeconds") {
		n, err := strconv.Atoi(q.Get("graceSeconds"))
		if err != nil || n < 1 || n > stopGrace {
			reply(w, 400, refusal{code: "invalid_request"})
			return
		}
		grace = n
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	e, err := a.engine(r.Context())
	if err != nil {
		a.unavailable(w, "DELETE /v1/engine", err)
		return
	}
	if d := a.dl; d != nil && d.id == id && (e == nil || e.download) { // the download of this id: cancel it, or drop its finished record
		if terminal(d.phase) {
			a.dl = nil
			reply(w, 200, struct{}{})
			return
		}
		if !d.cancelling {
			d.cancelling = true
			d.cancel()
			go a.dropAfter(d)
		}
		reply(w, 202, engineRef{id, phaseStopping})
		return
	}
	if e == nil || e.id != id {
		reply(w, 200, struct{}{})
		return
	}
	if a.rec == nil { // a container with no record: a record makes the slot busy while it is stopped
		done := make(chan struct{})
		close(done)
		a.rec = &record{id: id, body: e.body, repo: e.repo, cancel: func() {}, done: done}
	}
	if rec := a.rec; !rec.stopping {
		rec.stopping = true
		rec.cancel()
		go a.stop(rec, grace)
	}
	reply(w, 202, engineRef{id, phaseStopping})
}

// ---- the background ----

// run pulls, creates and starts. The create and the start look at the context again just before they call Docker, so a
// DELETE that arrived meanwhile leaves no container that would load a model after the machine was released.
func (a *Agent) run(ctx context.Context, r *record, req request) {
	defer close(r.done)
	kind, _ := kindOf(a.entries, req.Image) // validate has found it
	key := req.Env[kinds[kind].keyEnv]      // the one value the request's environment can hold (validate)
	fail := func(code, step string, err error) {
		if ctx.Err() != nil { // cancelled: the DELETE owns the end
			return
		}
		a.log.Printf("engine %s: %s: %s", r.id, step, a.redact(err, key))
		// The record keeps Docker's own words: "docker: 500" says nothing to a customer, and a refusal with no words has no line.
		var ae *apiError
		if errors.As(err, &ae) {
			err = errors.New(ae.msg)
		}
		why := causes(a.redact(err, key))
		a.mu.Lock()
		r.phase, r.err, r.why = phaseFailed, code, why
		a.mu.Unlock()
	}
	if err := a.pullImage(ctx, req.Image, key); err != nil {
		fail("image_pull_failed", "pull", err)
		return
	}
	if ctx.Err() != nil {
		return
	}
	a.mu.Lock()
	r.phase = phaseStarting
	a.mu.Unlock()
	name := containerName(r.id)
	a.touchUsed(req.Args[0]) // the model is in use from here: the deletion for room puts it last
	// An engine whose model is complete in the cache starts offline (the container's environment only; the request and its hash stay).
	if err := a.docker.Create(ctx, Spec{ID: r.id, Name: name, Body: r.body, Image: req.Image, Args: engineCmd(kind, req.Args), Env: a.offline(req), Repo: req.Args[0], ShmExtraGiB: offloadGiB(req.Args), Compiles: kind == "vllm"}); err != nil {
		fail("engine_start_failed", "create", err)
		return
	}
	if ctx.Err() != nil {
		return
	}
	if err := a.docker.Start(ctx, name); err != nil {
		fail("engine_start_failed", "start", err)
		return
	}
	a.mu.Lock() // the container is the truth from here on
	if a.rec == r && !r.stopping {
		a.rec = nil
	}
	a.mu.Unlock()
}

// bootPull is the pull at start (AGENT_PULL_AT_START, a rented machine): the one image of AGENT_ALLOWED_IMAGES, while the model downloads. A
// failure, after the tries of pullImage, is one line of the log and no more: the start of an engine pulls by itself.
func (a *Agent) bootPull(ctx context.Context) {
	if err := a.pullImage(ctx, a.images[0]); err != nil && ctx.Err() == nil {
		a.log.Printf("pull at start: %s", a.redact(err))
	}
}

// stop waits for the goroutine of run, then stops and removes whatever container exists; the record goes either way
// (a container that could not be removed is reported by its own state and the backend asks again).
func (a *Agent) stop(r *record, grace int) {
	<-r.done
	if err := a.remove(context.Background(), r.id, grace); err != nil {
		a.log.Printf("engine %s: stop: %s", r.id, a.redact(err))
	}
	a.mu.Lock()
	if a.rec == r {
		a.rec = nil
	}
	a.mu.Unlock()
}

func (a *Agent) remove(ctx context.Context, id string, grace int) error {
	c, err := a.docker.Find(ctx)
	if err != nil || c == nil || c.ID != id {
		return err
	}
	name := containerName(id)
	if err := a.docker.Stop(ctx, name, grace); err != nil {
		return err
	}
	if err := a.docker.Remove(ctx, name); err != nil {
		return err
	}
	// A kept volume may never keep an engine from starting: vLLM reads some of its files without a try, and one that a kill cut short would stop every
	// later start. The agent does not know whether an engine was ever ready, so each one that ended by itself with an error takes the volume along. c is
	// what Find saw before the stop: an engine stopped on request was still running then.
	if c.Compiles && c.ExitCode != 0 && (c.State == "exited" || c.State == "dead") {
		if err := a.docker.RemoveCompiled(ctx); err != nil {
			a.log.Printf("engine %s: the compiled cache of vLLM stays: %s", id, a.redact(err))
		}
	}
	return nil
}
