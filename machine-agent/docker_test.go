package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// The tests of the Docker client (docker.go) and of the configuration (main.go). The client talks to a fake daemon that
// listens on a unix socket in a temp folder, so the real client, the real wire and the real agent are under test; nothing
// needs a GPU or a real Docker. The tests of main.go live here because the task owns no second test file. All addresses are
// from the documentation range 192.0.2.0/24.

const (
	daemonText  = "CANARY-DAEMON-TEXT"
	imageDigest = "sha256:626d4b152473e627bf5e90e91e4e37a654e9e3701c27926e89acec55a6cc3c56"
	pullOK      = `{"status":"Pulling from vllm/vllm-openai","id":"v0.35.0"}` + "\n" + `{"status":"Status: Downloaded newer image"}` + "\n"
	engineName  = "carmona-engine-e1"
)

type daemonCtr struct {
	name, id string
	labels   map[string]string
	env      []string
	state    string
	exit     int
	logs     []byte           // the log, already framed
	mounts   []map[string]any // as the inspect says them: the volume's Name and where it is mounted
}

type fakeDaemon struct {
	mu       sync.Mutex
	socket   string
	calls    []string // "METHOD /path?k=v&k2=v2", the query decoded and sorted
	ctrs     map[string]*daemonCtr
	hasImage bool
	pull     string         // the body of the 200 answer to a pull
	feed     chan string    // when set, a pull sends what the test sends, line by line, until the test closes it
	created  map[string]any // the body of the last create call
	fail     int            // when set, every call answers with this status and daemonText

	refuse map[string]string // by "METHOD /path": that one call answers 500 with this message

	// exec: what the daemon answers to the three calls of an exec
	execBody, startBody map[string]any // the bodies of the last create-exec and start calls
	execOut             []byte         // the framed output of the exec
	execExit            int
	execRunning         bool // the exec json says Running
	startStatus         int  // when set, the start call answers with this status
	hangStart           bool // the start call never answers

	first []func(http.ResponseWriter) // what the first pulls answer, one each; a later one gets pull or feed

	volumeStatus int // when set, the removal of a volume answers with this status
}

// frame is one frame of a container log: stream 1 is stdout, 2 is stderr, then the 8-byte header of the Docker API.
func frame(stream byte, text string) []byte {
	h := make([]byte, 8)
	h[0] = stream
	binary.BigEndian.PutUint32(h[4:], uint32(len(text)))
	return append(h, text...)
}

func newDaemon(t *testing.T) *fakeDaemon {
	t.Helper()
	dir, err := os.MkdirTemp("", "d") // short: a unix socket path is limited to about 100 characters
	if err != nil {
		t.Fatal(err)
	}
	d := &fakeDaemon{socket: filepath.Join(dir, "s"), ctrs: map[string]*daemonCtr{}, pull: pullOK}
	l, err := net.Listen("unix", d.socket)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(d.serve)}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close(); os.RemoveAll(dir) })
	return d
}

func say(w http.ResponseWriter, code int, text string) {
	w.WriteHeader(code)
	b, _ := json.Marshal(map[string]string{"message": text})
	w.Write(b)
}

func (d *fakeDaemon) serve(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	line := r.Method + " " + r.URL.Path
	if len(q) > 0 {
		var parts []string
		for _, k := range slices.Sorted(maps.Keys(q)) {
			parts = append(parts, k+"="+q.Get(k))
		}
		line += "?" + strings.Join(parts, "&")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls = append(d.calls, line)
	if d.fail != 0 {
		say(w, d.fail, daemonText)
		return
	}
	if msg, ok := d.refuse[r.Method+" "+r.URL.Path]; ok {
		say(w, 500, msg)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/")
	switch {
	case r.Method == "GET" && strings.HasPrefix(path, "images/") && strings.HasSuffix(path, "/json"):
		if d.hasImage {
			io.WriteString(w, "{}")
		} else {
			say(w, 404, "No such image")
		}
	case r.Method == "POST" && path == "images/create":
		d.pullAnswer(w, r)
	case r.Method == "POST" && path == "containers/create":
		d.create(w, r, q.Get("name"))
	case r.Method == "GET" && path == "containers/json":
		d.list(w, q)
	case r.Method == "DELETE" && strings.HasPrefix(path, "volumes/"):
		if d.volumeStatus != 0 {
			say(w, d.volumeStatus, daemonText)
			return
		}
		w.WriteHeader(204)
	case strings.HasPrefix(path, "exec/"):
		d.exec(w, r, strings.TrimPrefix(path, "exec/"))
	case strings.HasPrefix(path, "containers/"):
		name, verb, _ := strings.Cut(strings.TrimPrefix(path, "containers/"), "/")
		d.container(w, r, name, verb)
	default:
		say(w, 404, "page not found")
	}
}

// pullAnswer is the 200 stream of a pull; a pull that fails says so inside it. d.mu is held, and released while the test feeds the stream.
func (d *fakeDaemon) pullAnswer(w http.ResponseWriter, r *http.Request) {
	if len(d.first) > 0 {
		next := d.first[0]
		d.first = d.first[1:]
		next(w)
		return
	}
	w.WriteHeader(200)
	feed := d.feed
	if feed == nil {
		io.WriteString(w, d.pull)
		d.hasImage = !strings.Contains(d.pull, "errorDetail")
		return
	}
	w.(http.Flusher).Flush()
	d.mu.Unlock()
	defer d.mu.Lock()
	for {
		select {
		case <-r.Context().Done(): // the caller gave up
			return
		case line, more := <-feed:
			if !more {
				d.with(func() { d.hasImage = true })
				return
			}
			io.WriteString(w, line+"\n")
			w.(http.Flusher).Flush()
		}
	}
}

func (d *fakeDaemon) create(w http.ResponseWriter, r *http.Request, name string) {
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		say(w, 400, err.Error())
		return
	}
	if _, dup := d.ctrs[name]; dup {
		say(w, 409, "name in use")
		return
	}
	c := &daemonCtr{name: name, id: "id-" + name, state: "created", labels: map[string]string{}}
	for k, v := range body["Labels"].(map[string]any) {
		c.labels[k] = v.(string)
	}
	for _, e := range body["Env"].([]any) {
		c.env = append(c.env, e.(string))
	}
	for _, m := range body["HostConfig"].(map[string]any)["Mounts"].([]any) {
		m := m.(map[string]any)
		c.mounts = append(c.mounts, map[string]any{"Type": m["Type"], "Name": m["Source"], "Destination": m["Target"]})
	}
	d.ctrs[name], d.created = c, body
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]any{"Id": c.id, "Warnings": []string{}})
}

func (d *fakeDaemon) list(w http.ResponseWriter, q url.Values) {
	var f struct{ Label []string }
	json.Unmarshal([]byte(q.Get("filters")), &f)
	out := []map[string]any{}
	for _, name := range slices.Sorted(maps.Keys(d.ctrs)) {
		c := d.ctrs[name]
		ok := q.Get("all") == "1" || c.state == "running"
		for _, l := range f.Label {
			_, has := c.labels[l]
			ok = ok && has
		}
		if ok {
			out = append(out, map[string]any{"Id": c.id, "Names": []string{"/" + c.name}, "Labels": c.labels, "State": c.state})
		}
	}
	json.NewEncoder(w).Encode(out)
}

func (d *fakeDaemon) container(w http.ResponseWriter, r *http.Request, name, verb string) {
	var c *daemonCtr
	for _, x := range d.ctrs {
		if x.name == name || x.id == name {
			c = x
		}
	}
	if c == nil {
		say(w, 404, "No such container: "+name)
		return
	}
	switch {
	case r.Method == "GET" && verb == "json":
		json.NewEncoder(w).Encode(map[string]any{"Id": c.id, "Name": "/" + c.name,
			"State":  map[string]any{"Status": c.state, "ExitCode": c.exit},
			"Config": map[string]any{"Labels": c.labels, "Env": c.env}, "Mounts": c.mounts})
	case r.Method == "GET" && verb == "logs":
		w.Header().Set("Content-Type", "application/vnd.docker.multiplexed-stream")
		w.WriteHeader(200)
		for b := c.logs; len(b) > 0; { // three bytes at a time: headers and payloads are cut in the middle
			n := min(3, len(b))
			w.Write(b[:n])
			w.(http.Flusher).Flush()
			b = b[n:]
			time.Sleep(time.Millisecond)
		}
	case r.Method == "POST" && verb == "exec":
		if c.state == "paused" {
			say(w, 409, "Container is paused")
			return
		}
		d.execBody = map[string]any{}
		json.NewDecoder(r.Body).Decode(&d.execBody)
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]any{"Id": "exec-1"})
	case r.Method == "POST" && verb == "start":
		if c.state == "running" {
			w.WriteHeader(304)
			return
		}
		c.state = "running"
		w.WriteHeader(204)
	case r.Method == "POST" && verb == "stop":
		if c.state != "running" {
			w.WriteHeader(304)
			return
		}
		c.state, c.exit = "exited", 137
		w.WriteHeader(204)
	case r.Method == "DELETE" && verb == "":
		delete(d.ctrs, c.name)
		w.WriteHeader(204)
	default:
		say(w, 404, "page not found")
	}
}

func (d *fakeDaemon) exec(w http.ResponseWriter, r *http.Request, rest string) {
	id, verb, _ := strings.Cut(rest, "/")
	if id != "exec-1" {
		say(w, 404, "No such exec instance")
		return
	}
	switch {
	case r.Method == "POST" && verb == "start":
		d.startBody = map[string]any{}
		json.NewDecoder(r.Body).Decode(&d.startBody)
		if d.startStatus != 0 {
			say(w, d.startStatus, daemonText)
			return
		}
		if d.hangStart {
			d.mu.Unlock()
			<-r.Context().Done()
			d.mu.Lock()
			return
		}
		w.Header().Set("Content-Type", "application/vnd.docker.multiplexed-stream")
		w.WriteHeader(200)
		w.Write(d.execOut)
	case r.Method == "GET" && verb == "json":
		out := map[string]any{"ID": id, "Running": d.execRunning, "ExitCode": d.execExit}
		if d.execRunning {
			out["ExitCode"] = nil
		}
		json.NewEncoder(w).Encode(out)
	default:
		say(w, 404, "page not found")
	}
}

func (d *fakeDaemon) add(c *daemonCtr) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if c.labels == nil {
		c.labels = map[string]string{}
	}
	d.ctrs[c.name] = c
}

// seen lists the calls that start with one of the prefixes, in order ("" lists them all).
func (d *fakeDaemon) seen(prefixes ...string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []string
	for _, c := range d.calls {
		for _, p := range prefixes {
			if strings.HasPrefix(c, p) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// with changes the daemon between calls: the handlers read these fields under the same lock.
func (d *fakeDaemon) with(f func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f()
}

func (d *fakeDaemon) createdBody() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.created
}

func daemonClient(d *fakeDaemon) *dockerClient {
	return newDocker(d.socket, "192.0.2.10", "carmona-hf-cache")
}

func agentOver(d *fakeDaemon) *Agent {
	return newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(io.Discard, "", 0))
}

// runEngine asks the agent for the engine e1 over the real client and waits until it runs.
func runEngine(t *testing.T, d *fakeDaemon) *Agent {
	t.Helper()
	a := agentOver(d)
	if code, body := putEngine(a, "e1", goodArgs()); code != 202 {
		t.Fatalf("PUT: got %d %s, want 202", code, body)
	}
	waitPhase(t, a, "e1", "RUNNING")
	return a
}

// sameJSON compares got with a JSON literal, whatever the order of the keys.
func sameJSON(t *testing.T, what string, got any, want string) {
	t.Helper()
	var w any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("%s: bad literal: %v", what, err)
	}
	g, _ := json.Marshal(got)
	wb, _ := json.Marshal(w)
	if !bytes.Equal(g, wb) {
		t.Errorf("%s: got %s, want %s", what, g, wb)
	}
}

func sameLines(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got  %q\n want %q", what, got, want)
	}
}

func TestFramedLogIsDemultiplexed(t *testing.T) {
	d := newDaemon(t)
	var stream []byte
	for _, f := range [][]byte{frame(1, "out one\n"), frame(2, "err one\r\n"), frame(1, "hel"), frame(2, "err two\n"),
		frame(1, "lo\n"), frame(1, "no newline at the end")} {
		stream = append(stream, f...)
	}
	d.add(&daemonCtr{name: engineName, id: "id-1", state: "running", logs: stream})
	got, err := daemonClient(d).Logs(context.Background(), engineName, 40)
	if err != nil {
		t.Fatal(err)
	}
	// a line split over two frames is one line; the lines come in the order they were completed
	sameLines(t, "lines", got, []string{"out one", "err one", "err two", "hello", "no newline at the end"})
	sameLines(t, "logs call", d.seen("GET /containers/"+engineName+"/logs"),
		[]string{"GET /containers/" + engineName + "/logs?stderr=1&stdout=1&tail=40"})
}

func TestKeyIsReplacedInTheLog(t *testing.T) {
	const secret = "SECRETKEY-012345678901234567890123456789"
	d := newDaemon(t)
	var stream []byte
	for _, f := range [][]byte{frame(1, "api key "+secret+" loaded\n"), frame(2, "again "+secret[:20]), frame(2, secret[20:]+" split\n")} {
		stream = append(stream, f...)
	}
	d.add(&daemonCtr{name: engineName, id: "id-1", state: "running", env: []string{"PATH=/bin", "VLLM_API_KEY=" + secret}, logs: stream})
	got, err := daemonClient(d).Logs(context.Background(), engineName, 40)
	if err != nil {
		t.Fatal(err)
	}
	sameLines(t, "lines", got, []string{"api key *** loaded", "again *** split"})
}

// The key a llamacpp container carries is masked too, also when a frame cut it; leaving the const in Logs goes red here.
func TestLogsMaskTheLlamaKey(t *testing.T) {
	const secret = "LLAMASECRET-012345678901234567890123456789"
	d := newDaemon(t)
	var stream []byte
	for _, f := range [][]byte{frame(1, "api key "+secret+" loaded\n"), frame(2, "again "+secret[:20]), frame(2, secret[20:]+" split\n")} {
		stream = append(stream, f...)
	}
	d.add(&daemonCtr{name: engineName, id: "id-1", state: "running", env: []string{"PATH=/bin", "LLAMA_API_KEY=" + secret}, logs: stream})
	got, err := daemonClient(d).Logs(context.Background(), engineName, 40)
	if err != nil {
		t.Fatal(err)
	}
	sameLines(t, "lines", got, []string{"api key *** loaded", "again *** split"})
}

func TestCreateBodyHasGpuAndShmAndStopTimeoutAndLabels(t *testing.T) {
	d := newDaemon(t)
	err := daemonClient(d).Create(context.Background(), Spec{ID: "e1", Name: engineName, Body: "abc123", Image: testImage,
		Args: goodArgs(), Env: map[string]string{keyEnv: testKey}, Repo: "org/model"})
	if err != nil {
		t.Fatal(err)
	}
	sameLines(t, "create call", d.seen("POST /containers/create"), []string{"POST /containers/create?name=" + engineName})
	body := d.createdBody()
	hc := body["HostConfig"].(map[string]any)
	// the field sets are closed: nothing the plan does not name (a bind, privileged, host networking) can be added unseen
	sameJSON(t, "top-level fields", slices.Sorted(maps.Keys(body)), `["Cmd","Env","ExposedPorts","Healthcheck","HostConfig","Image","Labels","StopTimeout"]`)
	sameJSON(t, "HostConfig fields", slices.Sorted(maps.Keys(hc)), `["DeviceRequests","Mounts","PortBindings","RestartPolicy","SecurityOpt","ShmSize"]`)
	sameJSON(t, "DeviceRequests", hc["DeviceRequests"], `[{"Driver":"nvidia","Count":-1,"Capabilities":[["gpu"]]}]`)
	sameJSON(t, "ShmSize", hc["ShmSize"], `2147483648`)
	sameJSON(t, "Mounts", hc["Mounts"], `[{"Type":"volume","Source":"carmona-hf-cache","Target":"/root/.cache/huggingface"}]`)
	sameJSON(t, "PortBindings", hc["PortBindings"], `{"8000/tcp":[{"HostIp":"192.0.2.10","HostPort":"8000"}]}`)
	sameJSON(t, "RestartPolicy", hc["RestartPolicy"], `{"Name":"no"}`)
	sameJSON(t, "SecurityOpt", hc["SecurityOpt"], `["no-new-privileges"]`)
	sameJSON(t, "StopTimeout", body["StopTimeout"], `660`)
	sameJSON(t, "Healthcheck", body["Healthcheck"], `{"Test":["NONE"]}`) // the image's own health check (llama.cpp asks port 8080) must not mark a healthy engine unhealthy
	sameJSON(t, "Labels", body["Labels"], `{"carmona.engine":"e1","carmona.body":"abc123","carmona.repo":"org/model"}`)
	sameJSON(t, "ExposedPorts", body["ExposedPorts"], `{"8000/tcp":{}}`)
	sameJSON(t, "Image", body["Image"], `"`+testImage+`"`)
	args, _ := json.Marshal(goodArgs())
	sameJSON(t, "Cmd", body["Cmd"], string(args))
}

// The cache in RAM of --kv-offloading-size is a file in /dev/shm: the create call asks for that much more, and no other setting moves.
func TestShmGrowsWithTheOffloadingSizeAndNoOtherSettingMoves(t *testing.T) {
	create := func(extra ...string) (body map[string]any, shm any) {
		d := newDaemon(t)
		a := agentOver(d)
		a.machine = readMachine(func() (uint64, error) { return 2 << 40, nil })
		if code, out := putEngine(a, "e1", goodWith(extra...)); code != 202 {
			t.Fatalf("PUT: got %d %s, want 202", code, out)
		}
		waitPhase(t, a, "e1", "RUNNING")
		body = d.createdBody()
		hc := body["HostConfig"].(map[string]any)
		shm = hc["ShmSize"]
		delete(hc, "ShmSize")
		delete(body, "Cmd") // the arguments and their hash differ by the flag itself
		delete(body, "Labels")
		return body, shm
	}
	plain, shm := create()
	sameJSON(t, "ShmSize without the flag", shm, `2147483648`)
	want, _ := json.Marshal(plain)
	for gib, bytes := range map[string]string{"1": "3221225472", "24": "27917287424"} {
		body, shm := create("--kv-offloading-size", gib)
		sameJSON(t, "ShmSize with "+gib+" GiB", shm, bytes)
		sameJSON(t, "the rest with "+gib+" GiB", body, string(want))
	}
}

func TestKeyIsInTheEnvOfTheCreateCallAndInNoArgument(t *testing.T) {
	d := newDaemon(t)
	runEngine(t, d)
	body := d.createdBody()
	sameJSON(t, "Env", body["Env"], `["VLLM_API_KEY=`+testKey+`","TMPDIR=/dev/shm"]`)
	cmd, _ := json.Marshal(body["Cmd"])
	if strings.Contains(string(cmd), testKey) {
		t.Errorf("the key is in the arguments: %s", cmd)
	}
	for _, c := range d.seen("") {
		if strings.Contains(c, testKey) {
			t.Errorf("the key is in a request line: %q", c)
		}
	}
}

// ---- the volume of what vLLM compiles ----

const compiledGone = "DELETE /volumes/carmona-hf-cache-vllm"

// runKind asks the agent for the engine e1 of one image and waits until it runs.
func runKind(t *testing.T, a *Agent, image string, args []string, env map[string]string) {
	t.Helper()
	b, _ := json.Marshal(request{Image: image, Args: args, Env: env})
	if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
		t.Fatalf("PUT: got %d %s, want 202", code, body)
	}
	waitPhase(t, a, "e1", "RUNNING")
}

// endAndStartAgain sets the state the engine's container is in, stops the engine by the agent and starts it once more.
func endAndStartAgain(t *testing.T, a *Agent, d *fakeDaemon, state string, exit int, image string, args []string) {
	t.Helper()
	d.with(func() { d.ctrs[engineName].state, d.ctrs[engineName].exit = state, exit })
	if code, body := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey); code != 202 {
		t.Fatalf("DELETE: got %d %s, want 202", code, body)
	}
	waitGone(t, a, "e1")
	runKind(t, a, image, args, map[string]string{keyEnv: testKey})
}

// vLLM keeps what it compiles at its start in a second volume, named after the model cache's; the other kinds get the model cache only. Nothing about
// the volume is in the environment. A vLLM engine has one setting of the agent there, the shared memory as its temporary folder; the other kinds none.
func TestOnlyAVllmEngineMountsTheCompiledVolume(t *testing.T) {
	const model = `{"Type":"volume","Source":"my-cache","Target":"/root/.cache/huggingface"}`
	const compiled = `{"Type":"volume","Source":"my-cache-vllm","Target":"/root/.cache/vllm"}`
	for _, c := range []struct {
		kind, image, mounts, keyName string
		args                         []string
		env                          map[string]string
	}{
		{"vllm", testImage, "[" + model + "," + compiled + "]", keyEnv, goodArgs(), map[string]string{keyEnv: testKey}},
		{"basalt", testBasalt, "[" + model + "]", keyEnv, basaltGood(), map[string]string{keyEnv: testKey}},
		{"llamacpp", testLlama, "[" + model + "]", llamaKey, llamaGood(), llamaEnv()},
		{"omni", testOmni, "[" + model + "]", keyEnv, omniGood(), map[string]string{keyEnv: testKey}},
	} {
		t.Run(c.kind, func(t *testing.T) {
			d := newDaemon(t)
			entries := append(slices.Clone(threeEntries), "omni="+testOmni)
			a := newAgent(agentKey, entries, newDocker(d.socket, "192.0.2.10", "my-cache"), log.New(io.Discard, "", 0))
			runKind(t, a, c.image, c.args, c.env)
			body := d.createdBody()
			sameJSON(t, "Mounts", body["HostConfig"].(map[string]any)["Mounts"], c.mounts)
			env := `"` + c.keyName + `=` + testKey + `"`
			if c.kind == "vllm" {
				env += `,"TMPDIR=/dev/shm"`
			}
			sameJSON(t, "Env", body["Env"], "["+env+"]")
		})
	}
}

// vLLM reads some of the files it keeps without a try, so one that a kill cut short would stop every later start: the volume of an engine that ended
// by itself with an error goes with it, before the next create, and a removal that fails is one line of the log and nothing more.
func TestAnEngineThatEndedWithAnErrorLosesItsCompiledVolume(t *testing.T) {
	for name, c := range map[string]struct{ status, lines int }{
		"removed": {0, 0}, "not there": {404, 0}, "in use": {409, 1}, "the daemon fails": {500, 1},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDaemon(t)
			d.with(func() { d.volumeStatus = c.status })
			var out syncBuf
			a := newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(&out, "", 0))
			runKind(t, a, testImage, goodArgs(), map[string]string{keyEnv: testKey})
			endAndStartAgain(t, a, d, "exited", 1, testImage, goodArgs())
			create := "POST /containers/create?name=" + engineName
			sameLines(t, "calls", d.seen("POST /containers/create", "DELETE "),
				[]string{create, "DELETE /containers/" + engineName + "?force=1", compiledGone, create})
			if got := out.String(); strings.Count(got, "\n") != c.lines || strings.Count(got, "compiled cache") != c.lines {
				t.Errorf("the log: %q, want %d line about the compiled cache", got, c.lines)
			}
		})
	}
}

// Every other end keeps the volume: the next start is what it is kept for.
func TestEveryOtherEndKeepsTheCompiledVolume(t *testing.T) {
	for name, c := range map[string]struct {
		image, state string
		exit         int
		args         []string
	}{
		"stopped on request":              {testImage, "running", 0, goodArgs()},
		"ended with the exit code 0":      {testImage, "exited", 0, goodArgs()},
		"a start that Docker refused":     {testImage, "created", 128, goodArgs()},
		"basalt that ended with an error": {testBasalt, "exited", 1, basaltGood()},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDaemon(t)
			a := newAgent(agentKey, threeEntries, daemonClient(d), log.New(io.Discard, "", 0))
			runKind(t, a, c.image, c.args, map[string]string{keyEnv: testKey})
			endAndStartAgain(t, a, d, c.state, c.exit, c.image, c.args)
			if got := d.seen("DELETE /volumes/"); len(got) != 0 {
				t.Errorf("a volume was removed: %q", got)
			}
		})
	}
}

// Only the agent names the volume and where it is mounted: a member, a variable or a flag of a request that would is refused, and Docker is not asked.
func TestNoRequestCanSetTheCompiledVolumeOrItsPath(t *testing.T) {
	body := func(args []string, env map[string]string, more string) string {
		b, _ := json.Marshal(request{Image: testImage, Args: args, Env: env})
		return strings.TrimSuffix(string(b), "}") + more + "}"
	}
	key := map[string]string{keyEnv: testKey}
	for name, c := range map[string]struct {
		body, want string
		code       int
	}{
		"a volume": {body(goodArgs(), key, `,"volume":"other"`), `{"code":"invalid_request"}`, 400},
		"mounts":   {body(goodArgs(), key, `,"mounts":[{"Source":"/","Target":"/root/.cache/vllm"}]`), `{"code":"invalid_request"}`, 400},
		"the variable of the folder": {body(goodArgs(), map[string]string{keyEnv: testKey, "VLLM_CACHE_ROOT": "/tmp/x"}, ""),
			`{"code":"argument_not_allowed","flag":"VLLM_CACHE_ROOT"}`, 422},
		"the setting of the folder": {body(goodWith("--compilation-config", `{"cache_dir":"/tmp/x"}`), key, ""),
			`{"code":"argument_not_allowed","flag":"--compilation-config"}`, 422},
	} {
		d := newDaemon(t)
		code, got := callAgent(agentOver(d), "PUT", "/v1/engine/e1", c.body, agentKey)
		wantCall(t, name, code, got, c.code, c.want)
		if calls := d.seen(""); len(calls) != 0 {
			t.Errorf("%s: Docker was asked: %q", name, calls)
		}
	}
}

func TestMissingImageIsPulledThenCreated(t *testing.T) {
	steps := []string{"GET /images/", "POST /images/", "POST /containers/"}
	t.Run("missing", func(t *testing.T) {
		d := newDaemon(t)
		runEngine(t, d)
		sameLines(t, "calls", d.seen(steps...), []string{
			"GET /images/" + testImage + "/json",
			"POST /images/create?fromImage=vllm/vllm-openai&tag=" + imageDigest,
			"POST /containers/create?name=" + engineName,
			"POST /containers/" + engineName + "/start",
		})
	})
	t.Run("present", func(t *testing.T) {
		d := newDaemon(t)
		d.with(func() { d.hasImage = true })
		runEngine(t, d)
		sameLines(t, "calls", d.seen(steps...), []string{
			"GET /images/" + testImage + "/json",
			"POST /containers/create?name=" + engineName,
			"POST /containers/" + engineName + "/start",
		})
	})
}

func TestHasImage(t *testing.T) {
	d := newDaemon(t)
	c := daemonClient(d)
	for _, want := range []bool{false, true} { // 404, then 200
		d.with(func() { d.hasImage = want })
		if has, err := c.HasImage(context.Background(), testImage); has != want || err != nil {
			t.Errorf("got %v %v, want %v", has, err, want)
		}
	}
	d.with(func() { d.fail = 500 })
	if has, err := c.HasImage(context.Background(), testImage); has || err == nil {
		t.Errorf("a daemon error: got %v %v", has, err)
	}
	call := "GET /images/" + testImage + "/json"
	sameLines(t, "calls", d.seen("GET /images/"), []string{call, call, call})
}

func TestFailedPullInsideA200IsFailedImagePullFailed(t *testing.T) {
	d := newDaemon(t)
	d.with(func() {
		d.pull = `{"status":"Pulling from vllm/vllm-openai"}` + "\n" + `{"errorDetail":{"message":"manifest unknown"},"error":"manifest unknown"}` + "\n"
	})
	if err := daemonClient(d).EnsureImage(context.Background(), testImage, func(pullFigures) {}); err == nil {
		t.Error("a pull that failed inside the 200 stream was taken for a success")
	}
	a := agentOver(d)
	if code, body := putEngine(a, "e1", goodArgs()); code != 202 {
		t.Fatalf("PUT: got %d %s, want 202", code, body)
	}
	waitPhase(t, a, "e1", "FAILED")
	if _, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey); !strings.Contains(body, `"error":"image_pull_failed"`) {
		t.Errorf("the failed pull is not reported as image_pull_failed: %s", body)
	}
	if got := d.seen("POST /containers/"); len(got) != 0 {
		t.Errorf("a container was made after a failed pull: %q", got)
	}
}

func TestDaemonErrorIs503DockerUnavailable(t *testing.T) {
	d := newDaemon(t)
	d.with(func() { d.fail = 500 })
	wantNo := func(what string, a *Agent) {
		t.Helper()
		code, body := callAgent(a, "GET", "/v1/status", "", agentKey)
		wantCall(t, what, code, body, 503, `{"code":"docker_unavailable"}`) // and so not a word of the daemon's text
	}
	wantNo("the daemon answers 500", agentOver(d))
	gone := newDocker(filepath.Join(t.TempDir(), "no-such-socket"), "192.0.2.10", "carmona-hf-cache")
	wantNo("no daemon at all", newAgent(agentKey, []string{testImage}, gone, log.New(io.Discard, "", 0)))
}

func TestStopThenRemove(t *testing.T) {
	t.Run("client", func(t *testing.T) {
		d := newDaemon(t)
		d.add(&daemonCtr{name: engineName, id: "id-1", state: "running"})
		c, ctx := daemonClient(d), context.Background()
		if err := c.Stop(ctx, engineName, 660); err != nil {
			t.Fatal(err)
		}
		if err := c.Remove(ctx, engineName); err != nil {
			t.Fatal(err)
		}
		sameLines(t, "calls", d.seen("POST /containers/"+engineName+"/stop", "DELETE"),
			[]string{"POST /containers/" + engineName + "/stop?t=660", "DELETE /containers/" + engineName + "?force=1"})
		// the goal state is "not running" and "gone": a container that already is, is not an error
		if err := c.Stop(ctx, engineName, 660); err != nil {
			t.Errorf("stop of an absent container: %v", err)
		}
		if err := c.Remove(ctx, engineName); err != nil {
			t.Errorf("remove of an absent container: %v", err)
		}
		d.add(&daemonCtr{name: engineName, id: "id-2", state: "exited"})
		if err := c.Stop(ctx, engineName, 660); err != nil {
			t.Errorf("stop of a stopped container: %v", err)
		}
		d.with(func() { d.fail = 500 })
		if c.Stop(ctx, engineName, 660) == nil || c.Remove(ctx, engineName) == nil {
			t.Error("a daemon error was taken for a success")
		}
	})
	t.Run("a short grace", func(t *testing.T) {
		d := newDaemon(t)
		d.add(&daemonCtr{name: engineName, id: "id-1", state: "running"})
		if err := daemonClient(d).Stop(context.Background(), engineName, 10); err != nil {
			t.Fatal(err)
		}
		sameLines(t, "calls", d.seen("POST /containers/"+engineName+"/stop"), []string{"POST /containers/" + engineName + "/stop?t=10"})
	})
	t.Run("delete over the agent", func(t *testing.T) {
		d := newDaemon(t)
		a := runEngine(t, d)
		if code, body := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey); code != 202 {
			t.Fatalf("DELETE: got %d %s, want 202", code, body)
		}
		waitGone(t, a, "e1")
		sameLines(t, "calls", d.seen("POST /containers/"+engineName+"/stop", "DELETE"),
			[]string{"POST /containers/" + engineName + "/stop?t=660", "DELETE /containers/" + engineName + "?force=1"})
	})
	t.Run("delete over the agent with a short grace", func(t *testing.T) {
		d := newDaemon(t)
		a := runEngine(t, d)
		if code, body := callAgent(a, "DELETE", "/v1/engine/e1?graceSeconds=10", "", agentKey); code != 202 {
			t.Fatalf("DELETE: got %d %s, want 202", code, body)
		}
		waitGone(t, a, "e1")
		sameLines(t, "calls", d.seen("POST /containers/"+engineName+"/stop", "DELETE"),
			[]string{"POST /containers/" + engineName + "/stop?t=10", "DELETE /containers/" + engineName + "?force=1"})
	})
}

func TestRestartFindsTheContainerByLabel(t *testing.T) {
	d := newDaemon(t)
	same := request{Image: testImage, Args: goodArgs(), Env: map[string]string{keyEnv: testKey}}
	d.add(&daemonCtr{name: "unrelated", id: "id-0", state: "running"})
	d.add(&daemonCtr{name: engineName, id: "id-1", state: "exited", exit: 137,
		labels: map[string]string{"carmona.engine": "e1", "carmona.body": same.hash(), "carmona.repo": "org/model"}})
	if c, err := daemonClient(d).Find(context.Background()); err != nil || c == nil || c.Repo != "org/model" {
		t.Errorf("the repository label: %+v %v", c, err)
	}
	a := agentOver(d) // a fresh agent: nothing in its memory, the container is the truth
	code, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	if code != 200 || !strings.Contains(body, `"phase":"EXITED"`) || !strings.Contains(body, `"exitCode":137`) {
		t.Errorf("GET: got %d %s, want 200 EXITED 137", code, body)
	}
	if code, body := putEngine(a, "e1", goodArgs()); code != 200 {
		t.Errorf("identical PUT: got %d %s, want 200", code, body)
	}
	code, body = putEngine(a, "e1", goodWith("--max-model-len", "4096"))
	wantCall(t, "PUT with another body", code, body, 409, `{"code":"engine_conflict"}`)
	got := d.seen("GET /containers/json")
	if len(got) == 0 || got[0] != `GET /containers/json?all=1&filters={"label":["carmona.engine"]}` {
		t.Errorf("the lookup is not by the label: %q", got)
	}
	// no labelled container: no engine (the unrelated one is not ours)
	e := newDaemon(t)
	e.add(&daemonCtr{name: "unrelated", id: "id-0", state: "running"})
	code, body = callAgent(agentOver(e), "GET", "/v1/status", "", agentKey)
	if code != 200 || !strings.Contains(body, `"engine":null`) {
		t.Errorf("status without an engine: got %d %s", code, body)
	}
}

// ---- the configuration ----

const unset = "\x00unset"

// cfgEnv is a good environment with a key file; over replaces values (unset removes one).
func cfgEnv(t *testing.T, over map[string]string) func(string) string {
	t.Helper()
	keyFile := filepath.Join(t.TempDir(), "agent_key")
	if err := os.WriteFile(keyFile, []byte(strings.Repeat("k", 43)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"AGENT_LISTEN": "192.0.2.10:7870", "AGENT_KEY_FILE": keyFile, "AGENT_ALLOWED_IMAGES": testImage,
		"AGENT_ENGINE_BIND": "192.0.2.10"}
	for k, v := range over {
		if v == unset {
			delete(env, k)
		} else {
			env[k] = v
		}
	}
	return func(k string) string { return env[k] }
}

// refused checks that loading fails, names the variable, and never says the value (CANARY is in every bad value).
func refused(t *testing.T, name string, env func(string) string) {
	t.Helper()
	_, err := loadConfig(env)
	if err == nil {
		t.Errorf("%s: accepted", name)
		return
	}
	if !strings.Contains(err.Error(), name) || strings.Contains(err.Error(), "CANARY") {
		t.Errorf("%s: the error must name the variable and never the value, got %q", name, err)
	}
}

func TestConfigRefusesAMissingOrBadValueNamingTheVariableNeverTheValue(t *testing.T) {
	for _, c := range []struct{ name, value string }{
		{"AGENT_LISTEN", unset}, {"AGENT_LISTEN", "CANARY"}, {"AGENT_LISTEN", ":7870"}, {"AGENT_LISTEN", "[::]:7870"},
		{"AGENT_LISTEN", "[0:0:0:0:0:0:0:0]:7870"}, {"AGENT_LISTEN", "0.0.0.0:CANARY"}, {"AGENT_LISTEN", "0.0.0.0:0"},
		{"AGENT_LISTEN", "0.0.0.0:70000"},
		{"AGENT_KEY_FILE", "/CANARY/no/such/file"},
		{"AGENT_ALLOWED_IMAGES", unset}, {"AGENT_ALLOWED_IMAGES", "CANARY"}, {"AGENT_ALLOWED_IMAGES", ","},
		{"AGENT_ENGINE_BIND", unset}, {"AGENT_ENGINE_BIND", "0.0.0.0"}, {"AGENT_ENGINE_BIND", "::"}, {"AGENT_ENGINE_BIND", "CANARY"},
		{"AGENT_ENGINE_BIND", "192.0.2.10:8000"},
		{"AGENT_CACHE_VOLUME", "/CANARY"}, {"AGENT_CACHE_VOLUME", "CANARY:/etc"}, {"AGENT_CACHE_VOLUME", "-CANARY"},
		{"AGENT_DOCKER_SOCKET", "CANARY/relative.sock"},
	} {
		t.Run(c.name+"="+c.value, func(t *testing.T) {
			refused(t, c.name, cfgEnv(t, map[string]string{c.name: c.value}))
		})
	}
}

func TestConfigAcceptsGoodValuesAndHasNoEnginePort(t *testing.T) {
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_ENGINE_PORT": "CANARY"})) // there is no such variable: the port is 8000 in code
	if err != nil {
		t.Fatal(err)
	}
	if c.listen != "192.0.2.10:7870" || c.bind != "127.0.0.1" || c.door != "192.0.2.10:8000" || c.key != strings.Repeat("k", 43) || !slices.Equal(c.entries, []string{testImage}) {
		t.Errorf("config: %+v", c)
	}
	if c.volume != "carmona-hf-cache" || c.socket != "/var/run/docker.sock" {
		t.Errorf("defaults: volume %q socket %q", c.volume, c.socket)
	}
	for _, listen := range []string{"192.0.2.10:7870", "[2001:db8::1]:7870"} {
		if _, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_LISTEN": listen})); err != nil {
			t.Errorf("AGENT_LISTEN %q refused: %v", listen, err)
		}
	}
	c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_CACHE_VOLUME": "my_cache-1.x", "AGENT_DOCKER_SOCKET": "/run/docker.sock"}))
	if err != nil || c.volume != "my_cache-1.x" || c.socket != "/run/docker.sock" {
		t.Errorf("set values: %+v %v", c, err)
	}
}

func TestAllowedImagesMustEndInDigest(t *testing.T) {
	const name = "vllm/vllm-openai"
	hex64 := strings.Repeat("a", 64)
	for _, bad := range []string{
		"CANARY/vllm:v0.30.0",                          // a tag is not a digest
		"CANARY/vllm@sha256:" + hex64[:63],             // 63 hex
		"CANARY/vllm@sha256:" + hex64 + "a",            // 65 hex
		"CANARY/vllm@sha256:" + strings.ToUpper(hex64), // upper case
		"CANARY/vllm@sha256:" + hex64 + " x",           // something after the digest
		"@sha256:" + hex64,                             // no name
		testImage + ",CANARY/vllm:v0.30.0",             // one bad entry spoils the list
		testImage + ",",                                // an empty entry
		"CANARY/vllm@sha512:" + hex64,                  // not sha256
		"CANARY/vllm @sha256:" + hex64,                 // a space in the name
	} {
		t.Run(bad, func(t *testing.T) {
			refused(t, "AGENT_ALLOWED_IMAGES", cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": bad}))
		})
	}
	second := name + ":v1@sha256:" + hex64
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_ALLOWED_IMAGES": testImage + " , " + second}))
	if err != nil || !slices.Equal(c.entries, []string{testImage, second}) {
		t.Errorf("two good entries: %v %v", c.entries, err)
	}
}

func TestKeyFileUnder32CharactersIsRefused(t *testing.T) {
	key := func(n int) string { return "CANARY" + strings.Repeat("k", n-6) }
	for _, c := range []struct {
		name, content string
		ok            bool
	}{
		{"31 characters", key(31), false},
		{"31 characters and a newline", key(31) + "\n", false},
		{"empty", "", false},
		{"only a newline", "\n", false},
		{"a space inside", key(20) + " " + key(20), false},
		{"two lines", key(32) + "\n" + key(32) + "\n", false},
		{"32 characters", key(32), true},
		{"32 characters and a newline", key(32) + "\n", true},
		{"32 characters and CRLF", key(32) + "\r\n", true},
		{"a long key", key(200), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "k")
			if err := os.WriteFile(file, []byte(c.content), 0o600); err != nil {
				t.Fatal(err)
			}
			env := cfgEnv(t, map[string]string{"AGENT_KEY_FILE": file})
			if !c.ok {
				refused(t, "AGENT_KEY_FILE", env)
				return
			}
			got, err := loadConfig(env)
			if err != nil || got.key != strings.TrimRight(c.content, "\r\n") {
				t.Errorf("got key %q, err %v", got.key, err)
			}
		})
	}
}

// ---- exec: the GPU read over the real client ----

const gpuLine = "0, 5123, 8192, 37, 61, 142.31\n"

func runningDaemon(t *testing.T, out ...[]byte) *fakeDaemon {
	t.Helper()
	d := newDaemon(t)
	d.add(&daemonCtr{name: engineName, id: "id-1", state: "running", labels: map[string]string{labelEngine: "e1"}})
	d.with(func() { d.execOut = bytes.Join(out, nil) })
	return d
}

func TestExecBodiesAreFixedAndTheCallsAreThree(t *testing.T) {
	d := runningDaemon(t, frame(1, gpuLine))
	id, lines, exit, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	if err != nil || id != "exec-1" || exit != 0 {
		t.Fatalf("got %q %d %v", id, exit, err)
	}
	sameLines(t, "lines", lines, []string{strings.TrimSuffix(gpuLine, "\n")})
	sameLines(t, "calls", d.seen(""), []string{"POST /containers/" + engineName + "/exec", "POST /exec/exec-1/start", "GET /exec/exec-1/json"})
	sameJSON(t, "create body", d.execBody, `{"AttachStdout":true,"AttachStderr":false,"Tty":false,"Cmd":["nvidia-smi",
		"--query-gpu=index,memory.used,memory.total,utilization.gpu,temperature.gpu,power.draw,driver_version,power.limit,power.max_limit,pcie.link.gen.max,pcie.link.width.current","--format=csv,noheader,nounits"]}`)
	sameJSON(t, "start body", d.startBody, `{"Detach":false,"Tty":false}`)
}

func TestExecReturnsTheExitCode(t *testing.T) {
	d := runningDaemon(t, frame(1, gpuLine))
	d.with(func() { d.execExit = 9 })
	_, _, exit, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	if err != nil || exit != 9 {
		t.Errorf("got %d %v, want exit 9 and no error", exit, err)
	}
}

func TestExecStillRunningAfterTheStreamIsAnErrorWithTheId(t *testing.T) {
	d := runningDaemon(t, frame(1, gpuLine))
	d.with(func() { d.execRunning = true })
	id, _, _, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	if !errors.Is(err, errExecRunning) || id != "exec-1" {
		t.Errorf("got %q %v", id, err)
	}
}

func TestExecOnAContainerThatIsNotRunningIsErrNotRunning(t *testing.T) {
	d := newDaemon(t)
	_, _, _, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	if !errors.Is(err, errNotRunning) {
		t.Errorf("no container: %v", err)
	}
	d.add(&daemonCtr{name: engineName, id: "id-1", state: "paused"})
	if _, _, _, err = daemonClient(d).Exec(context.Background(), engineName, gpuCmd); !errors.Is(err, errNotRunning) {
		t.Errorf("paused: %v", err)
	}
	d = runningDaemon(t)
	d.with(func() { d.startStatus = 409 })
	if id, _, _, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd); !errors.Is(err, errNotRunning) || id != "exec-1" {
		t.Errorf("start 409: %q %v", id, err)
	}
}

func TestExecOtherDockerAnswersAreAnApiErrorOfTheirOwn(t *testing.T) {
	d := runningDaemon(t)
	d.with(func() { d.startStatus = 404 }) // the exec is gone: not "the engine is not running"
	_, _, _, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	var ae *apiError
	if errors.Is(err, errNotRunning) || !errors.As(err, &ae) || ae.status != 404 {
		t.Errorf("start 404: %v", err)
	}
	d = runningDaemon(t)
	d.with(func() { d.fail = 500 })
	id, _, _, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	if !errors.As(err, &ae) || ae.status != 500 || id != "" {
		t.Errorf("create 500: %q %v", id, err)
	}
}

func TestExecAStreamThatIsNotFramedIsAnErrorWithTheId(t *testing.T) {
	d := runningDaemon(t, []byte("0, 1, 2, 3, 4, 5\n   ")) // 8 bytes of text: the first byte is not a stream
	id, _, _, err := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	if err == nil || id != "exec-1" {
		t.Errorf("got %q %v", id, err)
	}
}

func TestExecDeadlineReturnsTheIdOfTheStuckExec(t *testing.T) {
	d := runningDaemon(t)
	d.with(func() { d.hangStart = true })
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	id, _, _, err := daemonClient(d).Exec(ctx, engineName, gpuCmd)
	if err == nil || id != "exec-1" {
		t.Errorf("got %q %v", id, err)
	}
}

func TestExecOutputIsCappedAt64KiB(t *testing.T) {
	d := runningDaemon(t, frame(1, strings.Repeat("a", 200<<10)+"\n"), frame(1, gpuLine))
	_, lines, _, _ := daemonClient(d).Exec(context.Background(), engineName, gpuCmd)
	total := 0
	for _, l := range lines {
		total += len(l)
	}
	if total > 64<<10 {
		t.Errorf("%d bytes read, the cap is 64 KiB", total)
	}
}

func TestExecRunningReadsTheJson(t *testing.T) {
	d := runningDaemon(t)
	c := daemonClient(d)
	for _, want := range []bool{true, false} {
		d.with(func() { d.execRunning = want })
		if got, err := c.ExecRunning(context.Background(), "exec-1"); err != nil || got != want {
			t.Errorf("want %v: got %v %v", want, got, err)
		}
	}
	if got, err := c.ExecRunning(context.Background(), "exec-2"); err != nil || got {
		t.Errorf("an exec that is gone is not running: %v %v", got, err)
	}
	d.with(func() { d.fail = 500 })
	if _, err := c.ExecRunning(context.Background(), "exec-1"); err == nil {
		t.Error("a daemon error is an error")
	}
}

func TestExecOverNoSocketIsADialFailure(t *testing.T) {
	gone := newDocker(filepath.Join(t.TempDir(), "no-such-socket"), "192.0.2.10", "carmona-hf-cache")
	_, _, _, err := gone.Exec(context.Background(), engineName, gpuCmd)
	if !dialFailed(err) {
		t.Errorf("got %v", err)
	}
	d := runningDaemon(t)
	d.with(func() { d.fail = 500 })
	if _, _, _, err = daemonClient(d).Exec(context.Background(), engineName, gpuCmd); dialFailed(err) {
		t.Errorf("a 500 is not a dial failure: %v", err)
	}
}

func TestTheGpuReadOverTheRealClient(t *testing.T) {
	d := newDaemon(t)
	a := runEngine(t, d)
	d.with(func() {
		d.execOut = bytes.Join([][]byte{frame(1, "0, 5123, 8192, 37, 61, 142.31, 580.65.06, 300.00, 350.00, 4, 16\n"), frame(1, "1, [N/A], 8192, 0, 40, 25.5"+notAsked+"\n")}, nil)
	})
	code, body := callAgent(a, "GET", "/v1/engine/e1/gpu", "", agentKey)
	wantCall(t, "two cards", code, body, 200, `{"gpus":[`+
		`{"index":0,"memoryUsedMib":5123,"memoryTotalMib":8192,"utilizationPercent":37,"temperatureC":61,"powerWatts":142.31,`+
		`"driver":"580.65.06","powerLimitWatts":300,"powerMaxWatts":350,"pcieGen":4,"pcieWidth":16},`+
		`{"index":1,"memoryUsedMib":null,"memoryTotalMib":8192,"utilizationPercent":0,"temperatureC":40,"powerWatts":25.5`+nulls+`}]}`)
	d.with(func() { d.execRunning = true })
	code, body = callAgent(a, "GET", "/v1/engine/e1/gpu", "", agentKey)
	wantCall(t, "an exec that does not end", code, body, 503, noReading)
	code, body = callAgent(a, "GET", "/v1/engine/e1/gpu", "", agentKey)
	wantCall(t, "and no new exec", code, body, 503, noReading)
	if n := len(d.seen("POST /containers/" + engineName + "/exec")); n != 2 {
		t.Errorf("%d exec calls, want 2 (the first read and the one that did not end)", n)
	}
}

// ---- the pull: how far it is, and the pull at start ----

// Both stores of Docker: the classic one says Waiting and Verifying Checksum, the containerd one unpacks by a clock and not by bytes, and may finish a
// small layer with no Downloading at all. Every message is one report: the downloaded bytes and the total, which is 0 until every layer has a size.
func TestPullReportsTheDownloadedBytesOfAllLayers(t *testing.T) {
	type step struct {
		line        string
		done, total int64
	}
	for _, c := range []struct {
		name   string
		layers int
		steps  []step
	}{
		{"classic store", 3, []step{
			{`{"status":"Pulling from vllm/vllm-openai","id":"v0.35.0"}`, 0, 0}, // the tag is not a layer
			{`{"status":"Already exists","progressDetail":{},"id":"aaa"}`, 0, 0},
			{`{"status":"Pulling fs layer","progressDetail":{},"id":"bbb"}`, 0, 0},
			{`{"status":"Pulling fs layer","progressDetail":{},"id":"ccc"}`, 0, 0},
			{`{"status":"Waiting","progressDetail":{},"id":"ccc"}`, 0, 0},
			{`{"status":"Downloading","progressDetail":{"current":100,"total":1000},"progress":"[=> ]","id":"bbb"}`, 100, 0}, // ccc has no size yet
			{`{"status":"Downloading","progressDetail":{"current":50,"total":500},"id":"ccc"}`, 150, 1500},
			{`{"status":"Retrying in 5 seconds","progressDetail":{},"id":"ccc"}`, 150, 1500}, // an unknown word is movement only
			{`{"status":"Verifying Checksum","progressDetail":{},"id":"bbb"}`, 1050, 1500},
			{`{"status":"Download complete","progressDetail":{},"id":"bbb"}`, 1050, 1500},
			{`{"status":"Extracting","progressDetail":{"current":7,"total":1000},"id":"bbb"}`, 1050, 1500}, // unpacked bytes are not downloaded ones
			{`{"status":"Download complete","progressDetail":{},"id":"ccc"}`, 1500, 1500},
			{`{"status":"Pull complete","progressDetail":{},"id":"bbb"}`, 1500, 1500},
			{`{"status":"Status: Downloaded newer image for vllm/vllm-openai"}`, 1500, 1500},
		}},
		{"containerd store", 2, []step{
			{`{"status":"Pulling fs layer","progressDetail":{},"id":"ddd"}`, 0, 0},
			{`{"status":"Pulling fs layer","progressDetail":{},"id":"eee"}`, 0, 0},
			{`{"status":"Downloading","progressDetail":{"current":200,"total":2000},"id":"ddd"}`, 200, 0},
			{`{"status":"Download complete","progressDetail":{},"id":"eee"}`, 200, 2000}, // over with no size: it adds none and holds nothing up
			{`{"status":"Extracting","progressDetail":{"current":3,"units":"s"},"id":"ddd"}`, 2000, 2000},
			{`{"status":"Pull complete","progressDetail":{},"id":"ddd"}`, 2000, 2000},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newDaemon(t)
			var lines []string
			for _, s := range c.steps {
				lines = append(lines, s.line)
			}
			d.with(func() { d.pull = strings.Join(lines, "\n") })
			var got []pullFigures
			if err := daemonClient(d).EnsureImage(context.Background(), testImage, func(f pullFigures) { got = append(got, f) }); err != nil {
				t.Fatal(err)
			}
			if len(got) != len(c.steps) {
				t.Fatalf("%d reports for %d messages", len(got), len(c.steps))
			}
			for i, s := range c.steps {
				if got[i].done != s.done || got[i].total != s.total {
					t.Errorf("after %s: got %d of %d, want %d of %d", s.line, got[i].done, got[i].total, s.done, s.total)
				}
			}
			if last := got[len(got)-1]; last.layers != c.layers || last.left != 0 {
				t.Errorf("at the end: %d layers, %d left, want %d and 0", last.layers, last.left, c.layers)
			}
		})
	}
}

// fedDaemon is a daemon whose pull says what the test sends.
func fedDaemon(t *testing.T) (*fakeDaemon, chan string) {
	t.Helper()
	d, feed := newDaemon(t), make(chan string)
	d.with(func() { d.feed = feed })
	return d, feed
}

// send gives the pull under way its next messages; with no pull that takes them the test fails and does not hang.
func send(t *testing.T, feed chan string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		select {
		case feed <- line:
		case <-time.After(5 * time.Second):
			t.Fatal("no pull takes the stream")
		}
	}
}

func layerAt(status, id string, current, total int) string {
	return fmt.Sprintf(`{"status":%q,"progressDetail":{"current":%d,"total":%d},"id":%q}`, status, current, total, id)
}

// atStart runs the pull at start as main does; the channel closes when it has ended.
func atStart(a *Agent) <-chan struct{} {
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		a.bootPull(context.Background())
	}()
	return ended
}

func awaitEnd(t *testing.T, ended <-chan struct{}) {
	t.Helper()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the pull at start did not end")
	}
}

func getE1(a *Agent) string {
	_, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	return body
}

const anyWait = 100 * time.Millisecond // room for an engine start to make a pull of its own, were it to

func TestPullAtStartAndEngineStartShareOnePull(t *testing.T) {
	d, feed := fedDaemon(t)
	a := agentOver(d)
	ended := atStart(a)
	send(t, feed, layerAt("Downloading", "bbb", 1000, 4000))
	if code, body := putEngine(a, "e1", goodArgs()); code != 202 {
		t.Fatalf("PUT: got %d %s, want 202", code, body)
	}
	time.Sleep(anyWait)
	var golden struct{ PullingEngine json.RawMessage }
	b, err := os.ReadFile("testdata/agent-contract.json")
	if err == nil {
		err = json.Unmarshal(b, &golden)
	}
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := json.Compact(&want, golden.PullingEngine); err != nil {
		t.Fatal(err)
	}
	if got := getE1(a); got != want.String() { // byte for byte: pull is the last member
		t.Errorf("the answer while the image is pulled:\n got  %s\n want %s", got, &want)
	}
	close(feed)
	waitPhase(t, a, "e1", "RUNNING")
	awaitEnd(t, ended)
	sameLines(t, "pulls", d.seen("POST /images/create"), []string{"POST /images/create?fromImage=vllm/vllm-openai&tag=" + imageDigest})
}

func TestFailedPullAtStartIsOneLineAndTheEngineStartPullsAgain(t *testing.T) {
	d, feed := fedDaemon(t)
	logs := &syncBuf{}
	a := newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(logs, "", 0))
	ended := atStart(a)
	send(t, feed, `{"status":"Pulling from vllm/vllm-openai"}`)
	putEngine(a, "e1", goodArgs())
	time.Sleep(anyWait)
	d.with(func() { d.feed = nil }) // the next pull gets pullOK
	send(t, feed, `{"errorDetail":{"message":"manifest unknown"}}`)
	awaitEnd(t, ended)
	waitPhase(t, a, "e1", "RUNNING")
	if n := len(d.seen("POST /images/create")); n != 2 {
		t.Errorf("%d pulls, want the failed one and the engine's own", n)
	}
	if got := logs.String(); got != "pull at start: docker: pull failed: manifest unknown\n" {
		t.Errorf("log: %q", got)
	}
}

// A pull at start that has failed after its tries does not fail the engine start that waited for it: that start pulls by itself, with tries of its own.
func TestTheStartThatWaitedForAFailedPullAtStartHasItsOwnTries(t *testing.T) {
	d := newDaemon(t)
	b := broke(resetCause)
	d.with(func() { d.first = []func(http.ResponseWriter){b, b, b, b, b, b} }) // five tries at start, then the first of the engine's own
	a := agentOver(d)
	release := make(chan struct{})
	a.pullBackoff = func(int) time.Duration {
		<-release
		return 0
	}
	ended := atStart(a)
	eventually(t, "the broken try", func() bool { return len(d.seen("POST /images/create")) == 1 })
	putEngine(a, "e1", goodArgs())
	time.Sleep(anyWait) // the engine start now waits for the pull at start
	close(release)
	awaitEnd(t, ended)
	waitPhase(t, a, "e1", "RUNNING")
	if n := len(d.seen("POST /images/create")); n != 7 {
		t.Errorf("%d pulls, want five at start and two of the engine's own", n)
	}
}

func TestDeleteOfAnEngineThatWaitsLeavesThePullAtStartRunning(t *testing.T) {
	d, feed := fedDaemon(t)
	a := agentOver(d)
	ended := atStart(a)
	send(t, feed, layerAt("Downloading", "bbb", 1000, 4000))
	putEngine(a, "e1", goodArgs())
	time.Sleep(anyWait)
	code, body := callAgent(a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
	waitGone(t, a, "e1")
	select {
	case <-ended:
		t.Fatal("the delete ended the pull at start")
	default:
	}
	send(t, feed, layerAt("Download complete", "bbb", 0, 0))
	close(feed)
	awaitEnd(t, ended)
	if n := len(d.seen("POST /images/create")); n != 1 {
		t.Errorf("%d pulls, want 1", n)
	}
	if got := d.seen("POST /containers/"); len(got) != 0 {
		t.Errorf("a container after the delete: %q", got)
	}
}

// The engine's own pull (no pull at start, as on a machine of one's own): the figures move, the speed is measured, the idle time grows while nothing comes
// and starts again with the unpacking, and the end of the pull is one line of numbers. The stream starts, as Docker's does, with a message of no layer:
// that moment must not pass for the end of the downloads.
func TestEngineAnswerSaysHowFarItsPullIs(t *testing.T) {
	d, feed := fedDaemon(t)
	logs := &syncBuf{}
	a := newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(logs, "", 0))
	a.speedTick = 10 * time.Millisecond
	figures := func() (p struct{ DoneBytes, TotalBytes, BytesPerSecond, IdleSeconds int64 }) {
		var out struct {
			Pull *struct{ DoneBytes, TotalBytes, BytesPerSecond, IdleSeconds int64 }
		}
		if err := json.Unmarshal([]byte(getE1(a)), &out); err == nil && out.Pull != nil {
			p = *out.Pull
		}
		return
	}
	putEngine(a, "e1", goodArgs())
	send(t, feed, `{"status":"Pulling from vllm/vllm-openai","id":"v0.35.0"}`, layerAt("Downloading", "bbb", 1000, 3000), layerAt("Downloading", "ccc", 0, 1000))
	eventually(t, "the first bytes", func() bool { p := figures(); return p.DoneBytes == 1000 && p.TotalBytes == 4000 })
	time.Sleep(50 * time.Millisecond) // a few samples of the first figure
	send(t, feed, layerAt("Downloading", "bbb", 2000, 3000))
	eventually(t, "a speed", func() bool { return figures().BytesPerSecond > 0 })
	// Docker's containerd store says a layer's last line again every 100 ms while nothing moves; the lines of several layers come in turn.
	idleWhileSaid := func(what string, lines ...string) {
		eventually(t, what, func() bool {
			send(t, feed, lines...)
			return figures().IdleSeconds == 1
		})
	}
	idleWhileSaid("a second of one line again and again", layerAt("Downloading", "bbb", 2000, 3000))
	send(t, feed, layerAt("Downloading", "ccc", 500, 1000))
	eventually(t, "new bytes to count as movement", func() bool { return figures().IdleSeconds == 0 })
	idleWhileSaid("a second of two layers' lines in turn", layerAt("Downloading", "bbb", 2000, 3000), layerAt("Downloading", "ccc", 500, 1000))
	send(t, feed, layerAt("Download complete", "bbb", 0, 0), layerAt("Download complete", "ccc", 0, 0))
	eventually(t, "all downloaded", func() bool { p := figures(); return p.DoneBytes == 4000 && p.IdleSeconds == 0 })
	eventually(t, "a second of silent unpacking", func() bool { return figures().IdleSeconds == 1 })
	send(t, feed, layerAt("Extracting", "bbb", 10, 3000))
	eventually(t, "the unpacking to count as movement", func() bool { return figures().IdleSeconds == 0 })
	send(t, feed, layerAt("Pull complete", "bbb", 0, 0), layerAt("Pull complete", "ccc", 0, 0))
	close(feed)
	waitPhase(t, a, "e1", "RUNNING")
	if body := getE1(a); !strings.HasSuffix(body, `"pull":null}`) {
		t.Errorf("a running engine: %s", body)
	}
	if got := logs.String(); got != "pull: 2 layers, 4000 bytes, downloaded after 2 s, unpacked after 3 s\n" {
		t.Errorf("log: %q", got)
	}
}

// broke is a pull's answer whose stream ends in this error.
func broke(text string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		fmt.Fprintf(w, `{"status":"Pulling from vllm/vllm-openai"}`+"\n"+`{"errorDetail":{"message":%q},"error":%q}`+"\n", text, text)
	}
}

func TestABrokenPullIsTriedAgain(t *testing.T) {
	for name, c := range map[string]struct {
		first func(http.ResponseWriter)
		said  string // by the log line of the broken try
	}{
		"a reset connection":            {broke(resetCause), resetPull},
		"a stream cut inside a message": {func(w http.ResponseWriter) { io.WriteString(w, `{"status":"Downloading","progr`) }, "unexpected EOF"},
		"a 500 of Docker":               {func(w http.ResponseWriter) { say(w, 500, "an internal error") }, "docker: 500 an internal error"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDaemon(t)
			d.with(func() { d.first = []func(http.ResponseWriter){c.first} })
			logs := &syncBuf{}
			a := newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(logs, "", 0))
			a.pullBackoff = noBackoff
			putEngine(a, "e1", goodArgs())
			waitPhase(t, a, "e1", "RUNNING")
			if n := len(d.seen("POST /images/create")); n != 2 {
				t.Errorf("%d pulls, want the broken one and one more", n)
			}
			if got, want := logs.String(), "pull: try 1 of 5 broke, again in 0 s: "+c.said+"\n"; got != want {
				t.Errorf("log:\n got  %q\n want %q", got, want)
			}
		})
	}
}

// The engine start that waits for the pull at start goes on waiting while that pull waits for its next try.
func TestTheWaitAfterABrokenPullKeepsTheOnePull(t *testing.T) {
	d := newDaemon(t)
	d.with(func() { d.first = []func(http.ResponseWriter){broke(resetCause)} })
	a := agentOver(d)
	release := make(chan struct{})
	a.pullBackoff = func(int) time.Duration {
		<-release
		return 0
	}
	ended := atStart(a)
	eventually(t, "the broken try", func() bool { return len(d.seen("POST /images/create")) == 1 })
	putEngine(a, "e1", goodArgs())
	eventually(t, "a second of waiting in the answer", func() bool {
		body := getE1(a)
		return strings.Contains(body, `"phase":"PULLING"`) && strings.Contains(body, `"idleSeconds":1}`)
	})
	if n := len(d.seen("POST /images/create")); n != 1 {
		t.Errorf("%d pulls during the wait, want the broken one only", n)
	}
	close(release)
	waitPhase(t, a, "e1", "RUNNING")
	awaitEnd(t, ended)
	if n := len(d.seen("POST /images/create")); n != 2 {
		t.Errorf("%d pulls, want 2", n)
	}
}

func TestPullAtStartNeedsExactlyOneImage(t *testing.T) {
	c, err := loadConfig(cfgEnv(t, map[string]string{"AGENT_PULL_AT_START": "1"}))
	if err != nil || !c.pullAtStart {
		t.Errorf("one image and the flag: %v %v", c.pullAtStart, err)
	}
	if c, err = loadConfig(cfgEnv(t, nil)); err != nil || c.pullAtStart {
		t.Errorf("no flag: %v %v", c.pullAtStart, err)
	}
	two := testImage + ",basalt=vllm/other@sha256:" + strings.Repeat("a", 64)
	refused(t, "AGENT_PULL_AT_START", cfgEnv(t, map[string]string{"AGENT_PULL_AT_START": "1", "AGENT_ALLOWED_IMAGES": two}))
	refused(t, "AGENT_PULL_AT_START", cfgEnv(t, map[string]string{"AGENT_PULL_AT_START": "CANARY"}))
	// AGENT_MORE_IMAGES does not count: its images are not pulled at start
	c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_PULL_AT_START": "1", "AGENT_MORE_IMAGES": moreImages}))
	if err != nil || !c.pullAtStart || len(c.entries) != 3 {
		t.Errorf("one allowed image and two more: %v %v %v", c.pullAtStart, c.entries, err)
	}
}

// ---- why a start was refused ----

// What a real machine answered: the runtime's own words first, 176 bytes of them, and the cause at the end.
const sysctlRefusal = "failed to create task for container: failed to create shim task: OCI runtime create failed: runc create failed: " +
	"unable to start container process: error during container init: open sysctl net.ipv4.ip_unprivileged_port_start file: unsafe procfs detected"

var sysctlLines = []string{"failed to create task for container", "failed to create shim task", "OCI runtime create failed", "runc create failed",
	"unable to start container process", "error during container init", "open sysctl net.ipv4.ip_unprivileged_port_start file", "unsafe procfs detected"}

// failedEngine asks for the engine e1, waits until it is FAILED and gives the error word and the log of the GET.
func failedEngine(t *testing.T, a *Agent) (string, []string) {
	t.Helper()
	if code, body := putEngine(a, "e1", goodArgs()); code != 202 {
		t.Fatalf("PUT: got %d %s, want 202", code, body)
	}
	waitPhase(t, a, "e1", "FAILED")
	_, body := callAgent(a, "GET", "/v1/engine/e1", "", agentKey)
	var got struct {
		Error string
		Log   []string
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err, body)
	}
	return got.Error, got.Log
}

func TestAStartThatDockerRefusesSaysWhyInTheLog(t *testing.T) {
	inStream := `{"errorDetail":{"message":"` + sysctlRefusal + `"},"error":"` + sysctlRefusal + `"}` + "\n"
	for name, c := range map[string]struct {
		call, stream, code string
		first              []string // what stands before Docker's own words
	}{
		"start":                   {call: "POST /containers/" + engineName + "/start", code: "engine_start_failed"},
		"create":                  {call: "POST /containers/create", code: "engine_start_failed"},
		"pull":                    {call: "POST /images/create", code: "image_pull_failed"},
		"pull, inside its answer": {stream: inStream, code: "image_pull_failed", first: []string{"docker", "pull failed"}},
	} {
		d := newDaemon(t)
		d.with(func() {
			if c.call != "" {
				d.refuse = map[string]string{c.call: sysctlRefusal}
			} else {
				d.pull = c.stream
			}
		})
		logs := &syncBuf{}
		a := newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(logs, "", 0))
		a.pullBackoff = noBackoff
		code, lines := failedEngine(t, a)
		if code != c.code {
			t.Errorf("%s: error %q, want %q", name, code, c.code)
		}
		sameLines(t, name, lines, append(c.first, sysctlLines...))
		if got := logs.String(); !strings.Contains(got, sysctlRefusal) {
			t.Errorf("%s: the agent's log must hold the whole text: %q", name, got)
		}
	}
}

// A long answer keeps its end, also one longer than 4 KiB: the cause stands there.
func TestALongRefusalOfDockerKeepsItsEnd(t *testing.T) {
	d := newDaemon(t)
	d.with(func() {
		d.refuse = map[string]string{"POST /containers/" + engineName + "/start": strings.Repeat("boilerplate ", 500) + ": the cause"}
	})
	logs := &syncBuf{}
	_, lines := failedEngine(t, newAgent(agentKey, []string{testImage}, daemonClient(d), log.New(logs, "", 0)))
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "...") || lines[1] != "the cause" {
		t.Fatalf("the log: %q", lines)
	}
	if n := len(strings.Join(lines, ": ")); n != 1000 {
		t.Errorf("%d bytes kept, want 1000", n)
	}
	if got := logs.String(); !strings.HasSuffix(got, ": the cause\n") || len(got) > 1100 {
		t.Errorf("the agent's log: %q", got)
	}
}
