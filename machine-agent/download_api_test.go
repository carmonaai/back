package main

// Tests of the download routes (PUT, GET, DELETE /v1/download/{id}) over the hub of download_test.go and the in-memory Docker
// of agent_test.go. Every token here is made up and has only the shape of one.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const goodToken = "hf_abcdefghijklmnopqrstuvwxyz0123"

// dlRig is an agent whose download engine talks to the test hub and whose cache is the rig's folder.
type dlRig struct {
	*rig
	a *Agent
	f *fakeDocker
}

func dlAgent(t *testing.T, r *rig, l *log.Logger) *dlRig {
	t.Helper()
	f := newFake()
	a := newAgent(agentKey, []string{testImage}, f, l)
	a.hub, a.cacheDir, a.speedTick = r.h, r.root, 5*time.Millisecond
	t.Cleanup(func() { // a transfer that still runs must end before the cache folder is removed
		a.mu.Lock()
		d := a.dl
		a.mu.Unlock()
		if d != nil {
			d.cancel()
			<-d.done
		}
	})
	return &dlRig{r, a, f}
}

func newDL(t *testing.T, files map[string][]byte, lfs ...string) *dlRig {
	t.Helper()
	return dlAgent(t, newRig(t, files, lfs...), log.New(io.Discard, "", 0))
}

func dlBody(token string, files ...string) string {
	b, _ := json.Marshal(dlRequest{Repo: testRepo, Revision: testRev, Files: files, HFToken: token})
	return string(b)
}

func (d *dlRig) put(id, body string) (int, string) {
	return callAgent(d.a, "PUT", "/v1/download/"+id, body, agentKey)
}
func (d *dlRig) get(id string) (int, string) {
	return callAgent(d.a, "GET", "/v1/download/"+id, "", agentKey)
}
func (d *dlRig) del(id, query string) (int, string) {
	return callAgent(d.a, "DELETE", "/v1/download/"+id+query, "", agentKey)
}
func (d *dlRig) status() string {
	_, b := callAgent(d.a, "GET", "/v1/status", "", agentKey)
	return statusHead(b)
}

// runEngine starts the engine e1 (it serves org/model) and waits until it runs.
func (d *dlRig) runEngine() {
	d.t.Helper()
	if code, body := putEngine(d.a, "e1", goodArgs()); code != 202 {
		d.t.Fatalf("engine put: %d %s", code, body)
	}
	waitPhase(d.t, d.a, "e1", "RUNNING")
}

type dlStatus struct {
	ID, Phase             string
	TotalBytes, DoneBytes int64
	BytesPerSecond        int64
	FilesDone, FilesTotal int
	NeedBytes, FreeBytes  int64
	Error                 *string
	Timing                *struct {
		ElapsedMs, NetworkMs int64
		Protocol             *string
	}
}

func (d *dlRig) wait(id, what string, ok func(dlStatus) bool) dlStatus {
	d.t.Helper()
	var s dlStatus
	eventually(d.t, what, func() bool {
		s = dlStatus{}
		code, body := d.get(id)
		return code == 200 && json.Unmarshal([]byte(body), &s) == nil && ok(s)
	})
	return s
}

func (d *dlRig) waitPhase(id, phase string) dlStatus {
	d.t.Helper()
	return d.wait(id, id+" to be "+phase, func(s dlStatus) bool { return s.Phase == phase })
}

// hold makes the hub send `first` bytes of path from where the client asks, in small steps, and then wait for the gate, for the end of
// the request or for the end of the test. Once the gate is closed a request is served as usual.
func (d *dlRig) hold(path string, first int, gate chan struct{}) {
	d.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, p string, data []byte) bool {
		select {
		case <-gate:
			return false
		default:
		}
		if stage != "cdn" || p != path {
			return false
		}
		from := startOf(req)
		w.Header().Set("Content-Length", strconv.Itoa(len(data)-from))
		if from > 0 {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(data)-1, len(data)))
			w.WriteHeader(http.StatusPartialContent)
		}
		end := min(from+first, len(data))
		for sent := from; sent < end; {
			n := min(4096, end-sent)
			w.Write(data[sent : sent+n])
			w.(http.Flusher).Flush()
			sent += n
			time.Sleep(2 * time.Millisecond) // the speed has time to be seen
		}
		w.(http.Flusher).Flush()
		select {
		case <-gate:
		case <-req.Context().Done():
			return true
		case <-d.hub.release:
			return true
		}
		w.Write(data[end:])
		return true
	}
}

// stuckRehash makes the re-hash of a part file wait: the transfer is then in a place the cancel cannot reach until unblock is called.
func (d *dlRig) stuckRehash() (entered <-chan struct{}, unblock func()) {
	in, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	d.h.onRehash = func() {
		once.Do(func() { close(in) })
		<-release
	}
	return in, sync.OnceFunc(func() { close(release) })
}

func awaitEntered(t *testing.T, entered <-chan struct{}) {
	t.Helper()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the re-hash never started")
	}
}

func idle(engine string) string {
	return `{"version":"3","images":["` + testImage + `"],"engine":` + engine + `,"download":true}`
}

// ---- PUT and the status ----

func TestDownloadPutNewIs202AndStatusSaysDownloadTrue(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	code, body := d.put("d1", dlBody(goodToken, "config.json"))
	wantCall(t, "put", code, body, 202, `{"id":"d1","phase":"CHECKING"}`)
	d.waitPhase("d1", "DONE")
	if got := d.status(); got != idle("null") {
		t.Errorf("status after a finished download: %s", got)
	}
}

func TestStatusShowsADownloadAsTheEngineWhenThereIsNone(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	wantCall(t, "idle", 200, d.status(), 200, idle("null"))
	gate := make(chan struct{})
	d.hold("model.safetensors", 1000, gate)
	d.put("d1", dlBody("", "model.safetensors"))
	eventually(t, "the download to be the engine", func() bool { return d.status() == idle(`{"id":"d1","phase":"PULLING"}`) })
	close(gate)
	d.waitPhase("d1", "DONE")
	wantCall(t, "done", 200, d.status(), 200, idle("null")) // a finished download is not an engine
}

func TestDownloadSameBodyIs200(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	gate := make(chan struct{})
	d.hold("model.safetensors", 10_000, gate)
	d.put("d1", dlBody(goodToken, "config.json", "model.safetensors"))
	// another token and another order of the files are the same download
	code, body := d.put("d1", dlBody("hf_"+strings.Repeat("b", 30), "model.safetensors", "config.json"))
	var ref engineRef
	if json.Unmarshal([]byte(body), &ref) != nil || code != 200 || ref.ID != "d1" || ref.Phase != "CHECKING" && ref.Phase != "DOWNLOADING" {
		t.Errorf("same body while it runs: %d %s", code, body)
	}
	close(gate)
	d.waitPhase("d1", "DONE")
	code, body = d.put("d1", dlBody(goodToken, "config.json", "model.safetensors"))
	wantCall(t, "same body when done", code, body, 200, `{"id":"d1","phase":"DONE"}`)
	if n := d.hub.count("tree"); n != 1 {
		t.Errorf("the hub's tree was read %d times, want 1: the same body must not start again", n)
	}
}

func TestDownloadOtherBodyIs409Conflict(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("d1", dlBody("", "model.safetensors"))
	code, body := d.put("d1", dlBody("", "config.json"))
	wantCall(t, "other files, same id", code, body, 409, `{"code":"download_conflict"}`)
	code, body = d.put("d2", dlBody("", "model.safetensors"))
	wantCall(t, "other id", code, body, 409, `{"code":"machine_busy"}`)
}

func TestDownloadBesideARunningEngineIs202AndTheEngineStaysTheAnswer(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.runEngine()
	gate := make(chan struct{})
	d.hold("model.safetensors", 10_000, gate)
	code, body := d.put("e1-s1", dlBody("", "model.safetensors"))
	wantCall(t, "beside a running engine", code, body, 202, `{"id":"e1-s1","phase":"CHECKING"}`)
	d.waitPhase("e1-s1", "DOWNLOADING")
	if got, want := d.status(), idle(`{"id":"e1","phase":"RUNNING"}`); got != want {
		t.Errorf("status: %s, want %s", got, want)
	}
	code, body = callAgent(d.a, "GET", "/v1/engine/e1", "", agentKey)
	if code != 200 || !strings.Contains(body, `"phase":"RUNNING"`) {
		t.Errorf("GET engine: %d %s", code, body)
	}
	code, body = callAgent(d.a, "GET", "/v1/engine/e1-s1", "", agentKey)
	wantCall(t, "the download is not an engine", code, body, 404, `{"code":"unknown_engine"}`)
	d.f.execLines = []string{"0, 1, 2, 3, 4, 5" + notAsked}
	if code, body = callAgent(d.a, "GET", "/v1/engine/e1/gpu", "", agentKey); code != 200 {
		t.Errorf("GPU read beside a download: %d %s", code, body)
	}
	code, body = d.del("e1-s1", "") // never touches the engine
	wantCall(t, "delete the download", code, body, 200, `{"id":"e1-s1","phase":"CANCELLED"}`)
	if got, want := d.status(), idle(`{"id":"e1","phase":"RUNNING"}`); got != want || d.f.count(&d.f.stops) != 0 {
		t.Errorf("after the delete: %s, stops %d", got, d.f.stops)
	}
}

func TestDownloadBesideAnEngineThatIsNotRunningIs409Busy(t *testing.T) {
	for name, make_ := range map[string]func(*dlRig){
		"pulling": func(d *dlRig) {
			d.f.gate = make(chan struct{})
			putEngine(d.a, "e1", goodArgs())
		},
		"starting": func(d *dlRig) {
			release := make(chan struct{})
			d.t.Cleanup(func() { close(release) })
			d.f.onCreate = func() { <-release }
			putEngine(d.a, "e1", goodArgs())
			eventually(d.t, "the create", func() bool { return d.f.count(&d.f.creates) == 1 })
		},
		"failed": func(d *dlRig) {
			d.f.ensureErr = errors.New("registry unreachable")
			d.a.pullBackoff = noBackoff
			putEngine(d.a, "e1", goodArgs())
			waitPhase(d.t, d.a, "e1", "FAILED")
		},
		"stopping": func(d *dlRig) {
			d.runEngine()
			release := make(chan struct{})
			d.t.Cleanup(func() { close(release) })
			d.f.stopGate = release
			callAgent(d.a, "DELETE", "/v1/engine/e1", "", agentKey)
		},
		"exited":   func(d *dlRig) { d.runEngine(); d.f.setState("exited", 1) },
		"removing": func(d *dlRig) { d.runEngine(); d.f.setState("removing", 0) },
		"created":  func(d *dlRig) { d.runEngine(); d.f.setState("created", 0) },
	} {
		t.Run(name, func(t *testing.T) {
			d := newDL(t, threeFiles())
			make_(d)
			for _, id := range []string{"e1", "e1-s1"} {
				code, body := d.put(id, dlBody("", "config.json"))
				wantCall(t, "download "+id, code, body, 409, `{"code":"machine_busy"}`)
			}
			if d.hub.count("tree") != 0 {
				t.Error("a refused download reached the hub")
			}
		})
	}
}

func TestASecondDownloadBesideTheEngineIs409AndTheFirstGoesOn(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.runEngine()
	gate := make(chan struct{})
	d.hold("model.safetensors", 10_000, gate)
	d.put("e1-s1", dlBody("", "model.safetensors"))
	code, body := d.put("e1-s2", dlBody("", "config.json"))
	wantCall(t, "a second id", code, body, 409, `{"code":"machine_busy"}`)
	code, body = d.put("e1-s1", dlBody("", "config.json"))
	wantCall(t, "other files, same id", code, body, 409, `{"code":"download_conflict"}`)
	close(gate)
	d.waitPhase("e1-s1", "DONE")
}

func TestTheSameDownloadIs200WhateverTheEngineDoes(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.runEngine()
	gate := make(chan struct{})
	d.hold("model.safetensors", 10_000, gate)
	d.put("e1-s1", dlBody("", "model.safetensors"))
	d.waitPhase("e1-s1", "DOWNLOADING")
	release := make(chan struct{})
	d.f.stopGate = release
	callAgent(d.a, "DELETE", "/v1/engine/e1", "", agentKey)
	code, body := d.put("e1-s1", dlBody("", "model.safetensors"))
	wantCall(t, "running, the engine stops", code, body, 200, `{"id":"e1-s1","phase":"DOWNLOADING"}`)
	close(gate)
	d.waitPhase("e1-s1", "DONE")
	code, body = d.put("e1-s1", dlBody("", "model.safetensors"))
	wantCall(t, "done, the engine stops", code, body, 200, `{"id":"e1-s1","phase":"DONE"}`)
	code, body = d.put("e1-s2", dlBody("", "config.json"))
	wantCall(t, "a new one while the engine stops", code, body, 409, `{"code":"machine_busy"}`)
	close(release)
	waitGone(t, d.a, "e1")
}

func TestDeleteOfTheEngineLeavesTheDownloadBeside(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.runEngine()
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("e1-s1", dlBody("", "model.safetensors"))
	d.waitPhase("e1-s1", "DOWNLOADING")
	code, body := callAgent(d.a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete the engine", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
	waitGone(t, d.a, "e1")
	code, body = callAgent(d.a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete the engine again", code, body, 200, `{}`)
	if got, want := d.status(), idle(`{"id":"e1-s1","phase":"PULLING"}`); got != want {
		t.Errorf("the download as the engine: %s, want %s", got, want)
	}
	if s := d.read("e1-s1"); s.Phase != "DOWNLOADING" {
		t.Errorf("the download after the engine went: %+v", s)
	}
	code, body = d.del("e1-s1", "")
	wantCall(t, "delete the download", code, body, 200, `{"id":"e1-s1","phase":"CANCELLED"}`)
	if got := d.status(); got != idle("null") {
		t.Errorf("after both deletes: %s", got)
	}
}

// The id of a download may be the engine's own: DELETE of the engine stops the engine and leaves the download.
func TestDeleteOfTheEngineWithADownloadOfItsIdStopsTheEngine(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.runEngine()
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("e1", dlBody("", "model.safetensors"))
	d.waitPhase("e1", "DOWNLOADING")
	code, body := callAgent(d.a, "DELETE", "/v1/engine/e1", "", agentKey)
	wantCall(t, "delete the engine", code, body, 202, `{"id":"e1","phase":"STOPPING"}`)
	eventually(t, "the engine to stop", func() bool { return d.f.count(&d.f.stops) == 1 })
	if s := d.read("e1"); s.Phase != "DOWNLOADING" {
		t.Errorf("the download of the same id: %+v", s)
	}
}

func TestEnginePutBesideADownloadAnswersAsBefore(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.runEngine()
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("e1-s1", dlBody("", "model.safetensors"))
	code, body := putEngine(d.a, "e1", goodArgs())
	wantCall(t, "the same engine", code, body, 200, `{"id":"e1","phase":"RUNNING"}`)
	code, body = putEngine(d.a, "e1", goodWith("--max-num-seqs", "8"))
	wantCall(t, "another body", code, body, 409, `{"code":"engine_conflict"}`)
	for _, id := range []string{"e2", "e1-s1"} {
		code, body = putEngine(d.a, id, goodArgs())
		wantCall(t, "engine "+id, code, body, 409, `{"code":"machine_busy"}`)
	}
	if code, _ := d.get("e1-s1"); code != 200 {
		t.Errorf("the download went with an engine put: %d", code)
	}
}

func TestDockerDownDuringADownloadIs503ExceptForTheDownloadRead(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("d1", dlBody("", "model.safetensors"))
	d.f.mu.Lock()
	d.f.findErr = errors.New("docker is gone")
	d.f.mu.Unlock()
	for _, c := range [][2]string{{"GET", "/v1/status"}, {"GET", "/v1/engine/d1"}, {"GET", "/v1/engine/d1/gpu"}, {"DELETE", "/v1/engine/d1"}} {
		code, body := callAgent(d.a, c[0], c[1], "", agentKey)
		wantCall(t, c[0]+" "+c[1], code, body, 503, `{"code":"docker_unavailable"}`)
	}
	code, body := d.put("d1", dlBody("", "model.safetensors"))
	wantCall(t, "PUT download", code, body, 503, `{"code":"docker_unavailable"}`)
	d.read("d1")
}

// ---- the status: the disk and the cache ----

// cached is the end of a status body: the member cached with these models.
func cached(models ...string) string { return `,"cached":[` + strings.Join(models, ",") + `]}` }

func model(repo string, bytes int, inUse bool) string {
	return fmt.Sprintf(`{"repo":%q,"bytes":%d,"inUse":%t}`, repo, bytes, inUse)
}

func TestStatusVersion3SaysTheFreeDiskAndTheCachedModels(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.a.free = func(string) (uint64, error) { return 5_000_000_000, nil } // room for the download below
	d.a.machine = readMachine(func() (uint64, error) { return 8 << 30, nil })
	listed, _ := json.Marshal(tableFlags())
	machine := fmt.Sprintf(`,"machine":{"cores":%d,"memoryBytes":8589934592},"flags":%s`, runtime.GOMAXPROCS(0), listed)
	full := func() string {
		_, body := callAgent(d.a, "GET", "/v1/status", "", agentKey)
		return body
	}
	if got, want := full(), strings.TrimSuffix(idle("null"), "}")+`,"diskFreeBytes":5000000000`+machine+cached(); got != want {
		t.Errorf("an empty cache: %s, want %s", got, want)
	}
	now := time.Now()
	old := savedModel(t, d.root, "old/one", 1000, now.Add(-72*time.Hour))
	if err := os.WriteFile(filepath.Join(old, "blobs", "x.incomplete"), make([]byte, 500), 0o644); err != nil {
		t.Fatal(err)
	}
	served := savedModel(t, d.root, "org/model", 2000, now.Add(-48*time.Hour))
	savedModel(t, d.root, "new/two", 3000, now.Add(-24*time.Hour))
	d.runEngine()
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("e1-s1", dlBody("", "model.safetensors"))
	d.wait("e1-s1", "the first bytes", func(s dlStatus) bool { return s.DoneBytes == 10_000 })
	chtimes(t, d.dir(), now.Add(-96*time.Hour)) // the order is by use: the one being fetched has no stamp yet
	chtimes(t, filepath.Join(served, usedStamp), now.Add(-48*time.Hour))
	want := strings.TrimSuffix(idle(`{"id":"e1","phase":"RUNNING"}`), "}") + `,"diskFreeBytes":5000000000` + machine +
		cached(model("acme/model-x", 10_000, true), model("old/one", 1500, false), model("org/model", 2000, true), model("new/two", 3000, false))
	if got := full(); got != want {
		t.Errorf("served and downloading:\n%s, want\n%s", got, want)
	}
	d.a.free = func(string) (uint64, error) { return 0, errors.New("no reading") }
	d.del("e1-s1", "")
	code, body := callAgent(d.a, "GET", "/v1/status", "", agentKey)
	if code != 200 || !strings.Contains(body, `"diskFreeBytes":null,`) || !strings.Contains(body, model("acme/model-x", 10_000, false)) {
		t.Errorf("unreadable disk, the download cancelled: %d %s", code, body)
	}
	d.f.mu.Lock()
	d.f.ctr.Repo = "" // an engine an older agent started: what it serves is not known
	d.f.mu.Unlock()
	if got := full(); strings.Contains(got, `"inUse":false`) || !strings.Contains(got, model("old/one", 1500, true)) {
		t.Errorf("an engine without the label: %s", got)
	}
}

func TestCachedKnowsTheServedModelWhileTheEnginePullsAndStops(t *testing.T) {
	d := newDL(t, threeFiles())
	now := time.Now()
	savedModel(t, d.root, "old/one", 1000, now.Add(-72*time.Hour))
	savedModel(t, d.root, "org/model", 2000, now.Add(-48*time.Hour))
	want := cached(model("old/one", 1000, false), model("org/model", 2000, true))
	check := func(when string) {
		t.Helper()
		if _, body := callAgent(d.a, "GET", "/v1/status", "", agentKey); !strings.HasSuffix(body, want) {
			t.Errorf("%s: %s", when, body)
		}
	}
	gate, release := make(chan struct{}), make(chan struct{})
	d.f.gate, d.f.stopGate = gate, release
	putEngine(d.a, "e1", goodArgs())
	check("pulling")
	close(gate)
	waitPhase(t, d.a, "e1", "RUNNING")
	check("running")
	callAgent(d.a, "DELETE", "/v1/engine/e1", "", agentKey)
	check("stopping")
	close(release)
	waitGone(t, d.a, "e1")
}

func TestEnginePutWhileDownloadActiveIs409Busy(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("d1", dlBody("", "model.safetensors"))
	for _, id := range []string{"d1", "e1"} {
		code, body := putEngine(d.a, id, goodArgs())
		wantCall(t, "engine "+id, code, body, 409, `{"code":"machine_busy"}`)
	}
	if d.f.count(&d.f.ensured) != 0 || d.f.container() != nil {
		t.Error("a refused engine reached Docker")
	}
	_, body := callAgent(d.a, "GET", "/v1/engine/d1", "", agentKey)
	if !strings.Contains(body, `"phase":"PULLING"`) || !strings.Contains(body, `"log":[]`) {
		t.Errorf("GET engine of the download's id: %s", body)
	}
}

func TestEnginePutAfterDoneFreesTheRecord(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.put("d1", dlBody("", "config.json"))
	d.waitPhase("d1", "DONE")
	code, body := putEngine(d.a, "d1", goodArgs())
	wantCall(t, "engine of the same id", code, body, 202, `{"id":"d1","phase":"PULLING"}`)
	waitPhase(t, d.a, "d1", "RUNNING")
	code, body = d.get("d1")
	wantCall(t, "the record is gone", code, body, 404, `{"code":"unknown_download"}`)
}

func TestDownloadOfAnotherIdAfterDoneStartsNew(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.put("d1", dlBody("", "config.json"))
	d.waitPhase("d1", "DONE")
	code, body := d.put("d2", dlBody("", "config.json"))
	wantCall(t, "d2", code, body, 202, `{"id":"d2","phase":"CHECKING"}`)
	d.waitPhase("d2", "DONE")
	code, body = d.get("d1")
	wantCall(t, "d1", code, body, 404, `{"code":"unknown_download"}`)
	code, body = callAgent(d.a, "DELETE", "/v1/engine/d2", "", agentKey) // a finished record of this id is dropped
	wantCall(t, "delete engine", code, body, 200, `{}`)
	if code, _ = d.get("d2"); code != 404 {
		t.Errorf("GET d2 after DELETE engine: %d", code)
	}
}

func TestFailedDownloadShowsItsCodeAndStartsAgainWithTheSameBody(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.put("d1", dlBody("", "no-such-file.bin"))
	s := d.waitPhase("d1", "FAILED")
	if s.Error == nil || *s.Error != "hf_not_found" || d.status() != idle("null") {
		t.Errorf("failed: %+v, status %s", s, d.status())
	}
	code, body := d.put("d1", dlBody("", "no-such-file.bin"))
	wantCall(t, "same body after FAILED", code, body, 202, `{"id":"d1","phase":"CHECKING"}`)
	d.waitPhase("d1", "FAILED")
	if n := d.hub.count("tree"); n != 2 {
		t.Errorf("the hub's tree was read %d times, want 2", n)
	}
}

// ---- what the body may hold ----

func TestDownloadBadMembersAre422WithFlagAndNoValue(t *testing.T) {
	mk := func(f func(*dlRequest)) string {
		q := dlRequest{Repo: testRepo, Revision: testRev, Files: []string{"config.json"}}
		f(&q)
		b, _ := json.Marshal(q)
		return string(b)
	}
	many := make([]string, 513)
	for i := range many {
		many[i] = "f" + strconv.Itoa(i)
	}
	notFile, bad := `{"code":"file_not_allowed"}`, func(flag string) string { return `{"code":"argument_not_allowed","flag":"` + flag + `"}` }
	for _, c := range []struct{ name, body, want string }{
		{"repo", mk(func(q *dlRequest) { q.Repo = "CANARY-no-slash" }), bad("repo")},
		{"revision", mk(func(q *dlRequest) { q.Revision = "CANARY" }), bad("revision")},
		{"repo before revision", mk(func(q *dlRequest) { q.Repo, q.Revision = "CANARY", "CANARY" }), bad("repo")},
		{"dot dot", mk(func(q *dlRequest) { q.Files = []string{"a/../CANARY"} }), notFile},
		{"leading slash", mk(func(q *dlRequest) { q.Files = []string{"/etc/CANARY"} }), notFile},
		{"513 files", mk(func(q *dlRequest) { q.Files = many }), notFile},
		{"no files", mk(func(q *dlRequest) { q.Files = nil }), notFile},
		{"duplicate", mk(func(q *dlRequest) { q.Files = []string{"a", "b", "a"} }), notFile},
		{"a Python file", mk(func(q *dlRequest) { q.Files = []string{"config.json", "CANARY.py"} }), notFile},
		{"a Python file in a folder", mk(func(q *dlRequest) { q.Files = []string{"transformer/CANARY.py"} }), notFile},
		{"token too short", mk(func(q *dlRequest) { q.HFToken = "hf_CANARY" }), bad("hfToken")},
		{"token x", mk(func(q *dlRequest) { q.HFToken = "hf_x" }), bad("hfToken")},
		{"token without hf_", mk(func(q *dlRequest) { q.HFToken = "xx_" + strings.Repeat("a", 30) }), bad("hfToken")},
		{"token 201 characters", mk(func(q *dlRequest) { q.HFToken = "hf_" + strings.Repeat("a", 201) }), bad("hfToken")},
		{"token with a dash", mk(func(q *dlRequest) { q.HFToken = "hf_" + strings.Repeat("a", 29) + "-" }), bad("hfToken")},
		{"negative memory", mk(func(q *dlRequest) { q.MemoryBytes = -1 }), bad("memoryBytes")},
		{"memory over 2^50", mk(func(q *dlRequest) { q.MemoryBytes = 1<<50 + 1 }), bad("memoryBytes")},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newDL(t, threeFiles())
			code, body := d.put("d1", c.body)
			wantCall(t, c.name, code, body, 422, c.want)
			if d.hub.count("tree") != 0 {
				t.Error("a refused body reached the hub")
			}
			if code, _ := d.get("d1"); code != 404 {
				t.Errorf("a refused body left a record: GET answers %d", code)
			}
		})
	}
}

// A diffusers folder: the index at the root, the weights, the configs and the tokenizer in folders. Every file lands in the snapshot under its own name.
func TestADiffusersFolderIsDownloaded(t *testing.T) {
	weights := []string{"text_encoder/model.safetensors", "transformer/diffusion_pytorch_model.safetensors", "vae/diffusion_pytorch_model.safetensors"}
	names := append([]string{"model_index.json", "scheduler/scheduler_config.json", "tokenizer/tokenizer.json", "transformer/config.json"}, weights...)
	files := map[string][]byte{}
	for i, n := range names {
		files[n] = fill(uint64(i+1), 1_000+i)
	}
	d := newDL(t, files, weights...)
	d.roomy()
	if code, body := d.put("d1", dlBody("", names...)); code != 202 {
		t.Fatalf("%d %s", code, body)
	}
	d.waitPhase("d1", "DONE")
	for _, n := range names {
		d.mustRead(filepath.Join(d.dir(), "snapshots", testRev, filepath.FromSlash(n)), files[n])
	}
}

func TestDownloadEdgeValuesAreAccepted(t *testing.T) {
	d := newDL(t, threeFiles())
	files512 := make([]string, 512)
	for i := range files512 {
		files512[i] = "f" + strconv.Itoa(i)
	}
	for i, c := range []struct {
		q    dlRequest
		want int
	}{
		{dlRequest{Files: files512}, 202},
		{dlRequest{Files: []string{"a"}, HFToken: "hf_" + strings.Repeat("a", 200), MemoryBytes: 1 << 50}, 202},
		{dlRequest{Files: []string{"a"}, HFToken: "hf_" + strings.Repeat("a", 19)}, 422},
		{dlRequest{Files: []string{"a"}, HFToken: "hf_" + strings.Repeat("a", 20)}, 202},
	} {
		c.q.Repo, c.q.Revision = testRepo, testRev
		b, _ := json.Marshal(c.q)
		id := "d" + strconv.Itoa(i+1)
		if code, body := d.put(id, string(b)); code != c.want {
			t.Errorf("case %d: %d %s, want %d", i, code, body, c.want)
		} else if code == 202 { // none of these files is in the hub: the download ends at once
			d.waitPhase(id, "FAILED")
		}
	}
}

func TestUnknownMemberIs400(t *testing.T) {
	d := newDL(t, threeFiles())
	good := dlBody(goodToken, "config.json")
	for name, body := range map[string]string{
		"an extra member":  strings.Replace(good, "{", `{"extra":1,`, 1),
		"an engine member": strings.Replace(good, "{", `{"args":[],`, 1),
		"two objects":      good + good,
		"cut off":          good[:len(good)-3],
		"empty":            "",
		"over 64 KiB":      `{"repo":"` + strings.Repeat("a", 70<<10) + `"}`,
	} {
		code, got := d.put("d1", body)
		wantCall(t, name, code, got, 400, `{"code":"invalid_request"}`)
	}
	// The engine's own decoder keeps refusing what it does not know: the token is never an engine member.
	code, body := callAgent(d.a, "PUT", "/v1/engine/e1", strings.Replace(putBody(goodArgs(), testKey), "{", `{"hfToken":"`+goodToken+`",`, 1), agentKey)
	wantCall(t, "engine body with hfToken", code, body, 400, `{"code":"invalid_request"}`)
	if d.f.count(&d.f.ensured) != 0 {
		t.Error("a refused engine body reached Docker")
	}
}

// ---- GET ----

func TestGetDownloadShowsCountersAndSpeed(t *testing.T) {
	files := threeFiles()
	var total int64
	for _, b := range files {
		total += int64(len(b))
	}
	d := newDL(t, files, "model.safetensors")
	gate := make(chan struct{})
	d.hold("model.safetensors", 200_000, gate)
	d.put("d1", dlBody(goodToken, "config.json", "model.safetensors", "sub/dir/tokenizer.model"))
	s := d.wait("d1", "a speed above zero", func(s dlStatus) bool { return s.BytesPerSecond > 0 })
	if s.Phase != "DOWNLOADING" || s.TotalBytes != total || s.FilesTotal != 3 || s.Error != nil || s.NeedBytes != 0 || s.FreeBytes != 0 || s.DoneBytes <= 0 {
		t.Errorf("while it runs: %+v (total %d)", s, total)
	}
	s = d.wait("d1", "every byte the hub let through and two files counted", func(s dlStatus) bool { return s.DoneBytes == 200_000+6+70_000 && s.FilesDone == 2 })
	if s.TotalBytes != total {
		t.Errorf("paused: %+v", s)
	}
	d.wait("d1", "the speed to fall to zero", func(s dlStatus) bool { return s.BytesPerSecond == 0 && s.Phase == "DOWNLOADING" })
	close(gate)
	s = d.waitPhase("d1", "DONE")
	if s.DoneBytes != total || s.FilesDone != 3 || s.BytesPerSecond != 0 {
		t.Errorf("done: %+v", s)
	}
}

func TestUnknownDownloadIs404UnknownDownload(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	code, body := d.get("d1")
	wantCall(t, "no download", code, body, 404, `{"code":"unknown_download"}`)
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("d1", dlBody("", "model.safetensors"))
	code, body = d.get("d2")
	wantCall(t, "another id", code, body, 404, `{"code":"unknown_download"}`)
	code, body = d.get("A_B")
	wantCall(t, "a bad id", code, body, 400, `{"code":"invalid_request"}`)
	code, body = callAgent(d.a, "POST", "/v1/download/d1", "", agentKey)
	wantCall(t, "another method", code, body, 404, `{"code":"not_found"}`)
	for _, m := range []string{"PUT", "GET", "DELETE"} {
		if code, body := callAgent(d.a, m, "/v1/download/d1", dlBody("", "config.json"), ""); code != 401 || body != "" {
			t.Errorf("%s without the key: %d %q", m, code, body)
		}
	}
}

func TestGetDownloadSaysCheckingWhileAPrefixIsRehashed(t *testing.T) {
	data := fill(5, 300_000)
	d := newDL(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	d.part(data, 100_000)
	entered, unblock := d.stuckRehash()
	defer unblock()
	gate := make(chan struct{})
	d.hold("model.safetensors", 50_000, gate)
	d.a.speedTick = time.Hour // the sampler never speaks: the speed below is the one the test sets
	d.put("d1", dlBody("", "model.safetensors"))
	awaitEntered(t, entered)
	d.a.mu.Lock()
	d.a.dl.bps.Store(777)
	d.a.mu.Unlock()
	s := d.read("d1")
	if s.Phase != "CHECKING" || s.BytesPerSecond != 0 || s.DoneBytes != 100_000 || s.TotalBytes != 300_000 {
		t.Errorf("during the re-hash: %+v", s)
	}
	unblock()
	d.waitPhase("d1", "DOWNLOADING")
	close(gate)
	d.waitPhase("d1", "DONE")
}

func (d *dlRig) read(id string) dlStatus {
	d.t.Helper()
	code, body := d.get(id)
	var s dlStatus
	if code != 200 || json.Unmarshal([]byte(body), &s) != nil {
		d.t.Fatalf("GET download %s: %d %s", id, code, body)
	}
	return s
}

// ---- DELETE ----

// cancelMidFile starts a download that stops half way through the big file, waits for the bytes, and sends the DELETE.
func cancelMidFile(t *testing.T, query string) (d *dlRig, data []byte, gate chan struct{}, code int, body string) {
	t.Helper()
	data = fill(6, 300_000)
	d = newDL(t, map[string][]byte{"model.safetensors": data, "config.json": []byte("hello\n")}, "model.safetensors")
	gate = make(chan struct{})
	d.hold("model.safetensors", 100_000, gate)
	d.put("d1", dlBody(goodToken, "config.json", "model.safetensors"))
	d.wait("d1", "the bytes before the stop", func(s dlStatus) bool { return s.DoneBytes >= 100_006 })
	code, body = d.del("d1", query)
	return
}

func TestDeleteDownloadCancelsAndKeepsIncomplete(t *testing.T) {
	d, data, gate, code, body := cancelMidFile(t, "")
	wantCall(t, "delete", code, body, 200, `{"id":"d1","phase":"CANCELLED"}`)
	inc := d.blob(sha256hex(data)) + ".incomplete"
	if fi, err := os.Stat(inc); err != nil || fi.Size() < 100_000 || fi.Size() >= 300_000 {
		t.Errorf("the part file after a cancel: %v %v", fi, err)
	}
	if !exists(d.blob(gitOid([]byte("hello\n")))) {
		t.Error("a finished file went with the cancel")
	}
	if s := d.read("d1"); s.Phase != "CANCELLED" || s.Error != nil {
		t.Errorf("GET after the cancel: %+v", s)
	}
	if got := d.status(); got != idle("null") {
		t.Errorf("status after the cancel: %s", got)
	}
	// the same PUT again goes on from the part file
	close(gate)
	code, body = d.put("d1", dlBody(goodToken, "config.json", "model.safetensors"))
	wantCall(t, "put after the cancel", code, body, 202, `{"id":"d1","phase":"CHECKING"}`)
	d.waitPhase("d1", "DONE")
}

func TestDeletePurgeRemovesIncomplete(t *testing.T) {
	d, data, _, code, body := cancelMidFile(t, "?purge=1")
	wantCall(t, "delete", code, body, 200, `{"id":"d1","phase":"CANCELLED"}`)
	if exists(d.blob(sha256hex(data)) + ".incomplete") {
		t.Error("purge left the part file")
	}
	if !exists(d.blob(gitOid([]byte("hello\n")))) {
		t.Error("purge removed a finished file")
	}
}

func TestDeleteUnknownDownloadIs200Empty(t *testing.T) {
	d := newDL(t, threeFiles())
	code, body := d.del("d9", "?purge=1")
	wantCall(t, "unknown id", code, body, 200, `{}`)
}

func TestDeleteWaitsOutsideTheLockAndAnswers202WhenTheTransferIsStuck(t *testing.T) {
	data := fill(8, 300_000)
	d := newDL(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	d.part(data, 100_000)
	entered, unblock := d.stuckRehash()
	defer unblock()
	d.a.stopWait = 600 * time.Millisecond
	d.put("d1", dlBody("", "model.safetensors"))
	awaitEntered(t, entered)
	type answer struct {
		code int
		body string
	}
	answered := make(chan answer, 1)
	go func() { c, b := d.del("d1", ""); answered <- answer{c, b} }()
	var slowest time.Duration
	timed := func() string { // a read of the status while the DELETE waits must not wait for it
		start := time.Now()
		defer func() { slowest = max(slowest, time.Since(start)) }()
		return d.status()
	}
	eventually(t, "the cancel to start", func() bool { return timed() == idle(`{"id":"d1","phase":"STOPPING"}`) })
	timed()
	if slowest > 200*time.Millisecond {
		t.Errorf("GET /v1/status waited %v for a DELETE", slowest)
	}
	select {
	case a := <-answered:
		wantCall(t, "delete of a stuck transfer", a.code, a.body, 202, `{"id":"d1","phase":"CHECKING"}`)
	case <-time.After(5 * time.Second):
		t.Fatal("the DELETE never answered")
	}
	unblock()
	d.waitPhase("d1", "CANCELLED")
}

func TestDeleteEngineCancelsTheDownloadOfThatId(t *testing.T) {
	data := fill(7, 300_000)
	d := newDL(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	d.part(data, 100_000)
	entered, unblock := d.stuckRehash()
	defer unblock()
	d.put("d1", dlBody("", "model.safetensors"))
	awaitEntered(t, entered)
	code, body := callAgent(d.a, "DELETE", "/v1/engine/d1", "", agentKey)
	wantCall(t, "delete engine", code, body, 202, `{"id":"d1","phase":"STOPPING"}`)
	code, body = d.put("d1", dlBody("", "model.safetensors")) // not "it runs": it is going away
	wantCall(t, "the same put while it is cancelled", code, body, 409, `{"code":"machine_busy"}`)
	code, body = callAgent(d.a, "GET", "/v1/engine/d1", "", agentKey)
	if code != 200 || !strings.Contains(body, `"phase":"STOPPING"`) {
		t.Errorf("GET engine while it stops: %d %s", code, body)
	}
	unblock()
	waitGone(t, d.a, "d1")
	code, body = d.get("d1")
	wantCall(t, "GET download after it", code, body, 404, `{"code":"unknown_download"}`)
	if d.f.count(&d.f.ensured) != 0 || d.f.count(&d.f.stops) != 0 {
		t.Error("the cancel of a download reached Docker")
	}
}

// ---- restart ----

func TestRestartResumes(t *testing.T) {
	data := fill(9, 600_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	first := dlAgent(t, r, log.New(io.Discard, "", 0))
	gate := make(chan struct{})
	first.hold("model.safetensors", 200_000, gate)
	first.put("d1", dlBody(goodToken, "model.safetensors"))
	first.wait("d1", "the bytes before the restart", func(s dlStatus) bool { return s.DoneBytes == 200_000 })
	first.del("d1", "")
	fi, err := os.Stat(r.blob(sha256hex(data)) + ".incomplete")
	if err != nil || fi.Size() != 200_000 {
		t.Fatalf("the part file the first agent left: %v %v", fi, err)
	}
	close(gate)

	again := dlAgent(t, r, log.New(io.Discard, "", 0)) // a new agent: its memory is empty, the cache is the same
	if code, _ := again.get("d1"); code != 404 {
		t.Errorf("the new agent knows the download: %d", code)
	}
	code, body := again.put("d1", dlBody(goodToken, "model.safetensors"))
	wantCall(t, "put on the new agent", code, body, 202, `{"id":"d1","phase":"CHECKING"}`)
	s := again.waitPhase("d1", "DONE")
	if s.DoneBytes != 600_000 || s.TotalBytes != 600_000 {
		t.Errorf("after the restart: %+v", s)
	}
	cdn := r.hub.seen("cdn")
	if last := cdn[len(cdn)-1]; last.rng != "bytes=200000-" {
		t.Errorf("the second transfer asked for %q, want only the missing bytes", last.rng)
	}
	r.mustRead(filepath.Join(r.dir(), "snapshots", testRev, "model.safetensors"), data)
}

func TestRestartResumesBesideTheEngine(t *testing.T) {
	data := fill(9, 600_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	first := dlAgent(t, r, log.New(io.Discard, "", 0))
	first.runEngine()
	gate := make(chan struct{})
	first.hold("model.safetensors", 200_000, gate)
	first.put("e1-s1", dlBody("", "model.safetensors"))
	first.wait("e1-s1", "the bytes before the restart", func(s dlStatus) bool { return s.DoneBytes == 200_000 })
	first.del("e1-s1", "")
	close(gate)

	again := dlAgent(t, r, log.New(io.Discard, "", 0))
	again.a.docker, again.f = first.f, first.f // the container stays; the agent's memory does not
	code, body := again.get("e1-s1")
	wantCall(t, "the new agent", code, body, 404, `{"code":"unknown_download"}`)
	_, body = callAgent(again.a, "GET", "/v1/status", "", agentKey)
	if !strings.HasPrefix(body, strings.TrimSuffix(idle(`{"id":"e1","phase":"RUNNING"}`), "}")) || !strings.Contains(body, model("acme/model-x", 200_000, false)) {
		t.Errorf("status after the restart: %s", body)
	}
	code, body = again.put("e1-s1", dlBody("", "model.safetensors"))
	wantCall(t, "put on the new agent", code, body, 202, `{"id":"e1-s1","phase":"CHECKING"}`)
	again.waitPhase("e1-s1", "DONE")
	cdn := r.hub.seen("cdn")
	if last := cdn[len(cdn)-1]; last.rng != "bytes=200000-" {
		t.Errorf("the second transfer asked for %q, want only the missing bytes", last.rng)
	}
}

// ---- the image ----

// The vLLM-Omni image takes 71 GB unpacked, so the room kept for it is larger than the one kept for every other image. It is
// told by the name of its repository.
func TestTheRoomKeptForAnImageIsByItsRepository(t *testing.T) {
	digest := "@sha256:" + strings.Repeat("d", 64)
	omni := "vllm/vllm-omni:v0.36.0" + digest
	for image, want := range map[string]int64{
		omni: 85 << 30,
		"registry.example:5000/mirror/vllm-omni" + digest: 85 << 30,
		"registry.example/vllm/vllm-omni-other" + digest:  40 << 30,
		"registry.example/vllm-omni/engine" + digest:      40 << 30,
		testImage: 40 << 30,
		testOmni:  40 << 30,
	} {
		if got := imageRoomOf(image); got != want {
			t.Errorf("%s: %d GiB, want %d", image, got>>30, want>>30)
		}
	}

	// and a download asks the disk for that room: 60 GiB hold the other images, not this one
	d := newDL(t, threeFiles())
	d.a.entries = []string{testImage, "omni=" + omni}
	d.a.free = func(string) (uint64, error) { return 60 << 30, nil }
	d.put("d1", imageBody(omni, "config.json"))
	s := d.waitPhase("d1", "FAILED")
	if need := int64(6 + 85<<30 + 1<<30); s.Error == nil || *s.Error != "disk_short" || s.NeedBytes != need {
		t.Errorf("%+v, want disk_short with needBytes %d", s, need)
	}
}

var otherImage = "registry.example/engine@sha256:" + strings.Repeat("0", 64)

// imageBody is dlBody with the member image.
func imageBody(image string, files ...string) string {
	return strings.Replace(dlBody("", files...), "{", `{"image":"`+image+`",`, 1)
}

// roomy gives the machine a disk with room for any image.
func (d *dlRig) roomy() { d.a.free = func(string) (uint64, error) { return 1 << 40, nil } }

// pulling makes the fake's next pull report what the test sends and end when the gate is closed.
func (d *dlRig) pulling() (figs chan pullFigures, gate chan struct{}) {
	figs, gate = make(chan pullFigures), make(chan struct{})
	d.f.mu.Lock()
	defer d.f.mu.Unlock()
	d.f.figs, d.f.gate = figs, gate
	return
}

func said(t *testing.T, figs chan pullFigures, f pullFigures) {
	t.Helper()
	select {
	case figs <- f:
	case <-time.After(5 * time.Second):
		t.Error("no pull takes the figures")
	}
}

// waitFigures waits until the download's answer has this phase and these bytes, every file being done.
func (d *dlRig) waitFigures(id, phase string, done, total int64) {
	d.t.Helper()
	var last dlStatus
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		if last = d.read(id); last.Phase == phase && last.DoneBytes == done && last.TotalBytes == total && last.FilesDone == last.FilesTotal {
			return
		}
	}
	d.t.Fatalf("want %s %d of %d, got %+v", phase, done, total, last)
}

func TestADownloadWithAnImageIsDoneOnlyWhenTheImageIsPulled(t *testing.T) {
	const size = 6 + 600_000 // config.json and model.safetensors
	d := newDL(t, threeFiles(), "model.safetensors")
	d.roomy()
	d.runEngine()
	figs, gate := d.pulling()
	body := imageBody(testImage, "config.json", "model.safetensors")
	code, got := d.put("e1-s1", body)
	wantCall(t, "put", code, got, 202, `{"id":"e1-s1","phase":"CHECKING"}`)
	eventually(t, "the pull of the download", func() bool { return d.f.count(&d.f.ensured) == 2 }) // the engine's was the first
	d.waitFigures("e1-s1", "CHECKING", size, 0)                                                    // before the first figure
	code, got = d.put("e1-s1", body)
	wantCall(t, "the same PUT while the image is pulled", code, got, 200, `{"id":"e1-s1","phase":"CHECKING"}`)
	said(t, figs, pullFigures{done: 100, layers: 2, left: 2})
	d.waitFigures("e1-s1", "DOWNLOADING", size+100, 0) // a total nobody knows yet
	said(t, figs, pullFigures{done: 1000, total: 4000, layers: 2, left: 1})
	d.waitFigures("e1-s1", "DOWNLOADING", size+1000, size+4000)
	n := int64(1000)
	d.wait("e1-s1", "the speed of the pull", func(s dlStatus) bool {
		n++
		said(t, figs, pullFigures{done: n, total: 4000, layers: 2, left: 1})
		return s.BytesPerSecond > 0
	})
	said(t, figs, pullFigures{done: 4000, total: 4000, layers: 2}) // Docker unpacks
	d.waitFigures("e1-s1", "CHECKING", size+4000, size+4000)
	if s := d.read("e1-s1"); s.BytesPerSecond != 0 {
		t.Errorf("speed while it unpacks: %+v", s)
	}
	close(gate)
	d.waitPhase("e1-s1", "DONE")
	d.waitFigures("e1-s1", "DONE", size+4000, size+4000)
	code, got = d.put("e1-s1", body)
	wantCall(t, "the same PUT when done", code, got, 200, `{"id":"e1-s1","phase":"DONE"}`)
}

// The pull at start is under way when the download wants its image. Only a pull of that very image is the download's.
func TestOnlyThePullOfItsOwnImageCountsForADownload(t *testing.T) {
	for name, c := range map[string]struct {
		image, phase string
		bytes        int64 // of the image, in the end
	}{
		"the pull at start brings it":     {testImage, "DOWNLOADING", 4000},
		"the pull at start is of another": {otherImage, "CHECKING", 0},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDL(t, threeFiles())
			d.roomy()
			d.a.entries = append(d.a.entries, otherImage) // a.images[0] stays the one of the pull at start
			figs, gate := d.pulling()
			ended := atStart(d.a)
			said(t, figs, pullFigures{done: 1000, total: 4000, layers: 2, left: 1})
			d.put("d1", imageBody(c.image, "config.json"))
			if c.bytes > 0 {
				d.waitFigures("d1", c.phase, 6+1000, 6+4000)
				said(t, figs, pullFigures{done: 4000, total: 4000, layers: 2})
			} else {
				d.waitFigures("d1", c.phase, 6, 0)
			}
			close(gate)
			awaitEnd(t, ended)
			d.waitPhase("d1", "DONE")
			d.waitFigures("d1", "DONE", 6+c.bytes, 6+c.bytes)
		})
	}
}

func TestAnImageThatIsNotAllowedIs422AndAnotherImageIsAConflict(t *testing.T) {
	d := newDL(t, threeFiles())
	code, got := d.put("d1", imageBody(otherImage, "config.json"))
	wantCall(t, "not allowed", code, got, 422, `{"code":"image_not_allowed"}`)
	if code, _ := d.get("d1"); code != 404 || d.hub.count("tree") != 0 {
		t.Errorf("a refused image started something: GET %d, %d tree calls", code, d.hub.count("tree"))
	}
	d.a.entries = append(d.a.entries, otherImage)
	d.f.has = true
	d.put("d1", imageBody(testImage, "config.json"))
	d.waitPhase("d1", "DONE")
	for what, body := range map[string]string{"another image": imageBody(otherImage, "config.json"), "no image": dlBody("", "config.json")} {
		code, got = d.put("d1", body)
		wantCall(t, what+" on the same id", code, got, 409, `{"code":"download_conflict"}`)
	}
}

func TestAFailedImagePullIsImagePullFailedAndTheSamePutStartsAgain(t *testing.T) {
	for name, c := range map[string]struct{ inspect, pull error }{
		"the inspect": {inspect: errors.New("docker: 500 no daemon")},
		"the pull":    {pull: errors.New("docker: pull failed: manifest unknown")},
	} {
		t.Run(name, func(t *testing.T) {
			logs := &syncBuf{}
			d := dlAgent(t, newRig(t, threeFiles()), log.New(logs, "", 0))
			d.roomy()
			d.f.hasErr, d.f.ensureErr = c.inspect, c.pull
			body := imageBody(testImage, "config.json")
			d.put("d1", body)
			if s := d.waitPhase("d1", "FAILED"); s.Error == nil || *s.Error != "image_pull_failed" {
				t.Errorf("failed: %+v", s)
			}
			for _, line := range []string{"pull: " + errors.Join(c.inspect, c.pull).Error() + "\n", "download d1: image_pull_failed\n"} {
				if !strings.Contains(logs.String(), line) {
					t.Errorf("the log lacks %q: %s", line, logs.String())
				}
			}
			if c.inspect != nil && d.hub.count("tree") != 0 {
				t.Error("a machine whose images cannot be read fetched files")
			}
			d.f.mu.Lock()
			d.f.hasErr, d.f.ensureErr = nil, nil
			d.f.mu.Unlock()
			code, got := d.put("d1", body)
			wantCall(t, "the same PUT", code, got, 202, `{"id":"d1","phase":"CHECKING"}`)
			d.waitPhase("d1", "DONE")
		})
	}
}

func TestABrokenImagePullOfADownloadIsTriedAgain(t *testing.T) {
	d := newDL(t, threeFiles())
	d.roomy()
	d.a.pullBackoff = noBackoff
	d.f.ensureErrs = []error{errors.New(resetPull)}
	d.put("d1", imageBody(testImage, "config.json"))
	d.waitPhase("d1", "DONE")
	if n := d.f.count(&d.f.ensured); n != 2 {
		t.Errorf("%d tries, want 2", n)
	}
}

func TestDeleteOfADownloadDuringAWaitEndsItAtOnce(t *testing.T) {
	d := newDL(t, threeFiles())
	d.roomy()
	d.a.pullBackoff = func(int) time.Duration { return time.Hour }
	d.f.ensureErr = errors.New(resetPull)
	d.put("d1", imageBody(testImage, "config.json"))
	eventually(t, "the broken try", func() bool { return d.f.count(&d.f.ensured) == 1 })
	code, got := d.del("d1", "")
	wantCall(t, "delete", code, got, 200, `{"id":"d1","phase":"CANCELLED"}`)
	if n := d.f.count(&d.f.ensured); n != 1 {
		t.Errorf("%d tries, want the broken one only", n)
	}
}

func TestDeleteDuringTheImagePullIsCancelled(t *testing.T) {
	logs := &syncBuf{}
	d := dlAgent(t, newRig(t, threeFiles()), log.New(logs, "", 0))
	d.roomy()
	d.pulling()
	d.put("d1", imageBody(testImage, "config.json"))
	eventually(t, "the pull", func() bool { return d.f.count(&d.f.ensured) == 1 })
	code, got := d.del("d1", "")
	wantCall(t, "delete", code, got, 200, `{"id":"d1","phase":"CANCELLED"}`)
	if s := d.read("d1"); s.Error != nil || strings.Contains(logs.String(), "pull:") {
		t.Errorf("a cancel is no failed pull: %+v, log %s", s, logs.String())
	}
}

func TestNoRoomForTheImageMovesNoByte(t *testing.T) {
	d := newDL(t, threeFiles())
	d.a.free = func(string) (uint64, error) { return 30 << 30, nil }
	short := func(id string, need int64) {
		t.Helper()
		d.put(id, imageBody(testImage, "config.json"))
		s := d.waitPhase(id, "FAILED")
		if s.Error == nil || *s.Error != "disk_short" || s.NeedBytes != need || s.FreeBytes != 30<<30 {
			t.Errorf("%s: %+v, want disk_short with needBytes %d", id, s, need)
		}
		if d.f.count(&d.f.ensured) != 0 {
			t.Errorf("%s: an image was pulled into a disk that has no room for it", id)
		}
	}
	short("d1", 6+40<<30+1<<30) // the file, the image and the margin
	if n := d.hub.count("resolve"); n != 0 {
		t.Errorf("%d file requests before the room was there", n)
	}
	d.put("d2", dlBody("", "config.json"))
	d.waitPhase("d2", "DONE")
	short("d3", 40<<30+1<<30) // every file is cached: the image still needs its room
	d.f.mu.Lock()
	d.f.has = true
	d.f.mu.Unlock()
	d.put("d4", imageBody(testImage, "config.json")) // the image is there: no extra room
	d.waitPhase("d4", "DONE")
	d.waitFigures("d4", "DONE", 6, 6)
	if d.f.count(&d.f.ensured) != 0 {
		t.Error("an image that is there was pulled")
	}
}

// ---- the token ----

func TestTokenCanaryIsInNoLogNoAnswerNoContainer(t *testing.T) {
	canary := "hf_CANARYtoken9f3a7c1d5b2e4d8e1b7a6c3f"
	hub := newHub(threeFiles(), "model.safetensors")
	hub.start(t, false)
	var out syncBuf
	d := dlAgent(t, rigFor(t, hub), log.New(&out, "", 0))
	var treeFails atomic.Bool
	treeFails.Store(true)
	hub.onTree = func(w http.ResponseWriter, req *http.Request) bool { // a hub that answers with what it was given
		if treeFails.Load() {
			http.Error(w, "denied for "+req.Header.Get("Authorization"), http.StatusInternalServerError)
		}
		return treeFails.Load()
	}
	hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, p string, data []byte) bool {
		tok := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
		switch stage {
		case "resolve": // the token in the address of the redirect
			http.Redirect(w, req, "/cdn/"+p+"?X-Amz-Signature="+tok, http.StatusFound)
		case "cdn":
			http.Error(w, "denied for "+tok+" at "+req.URL.RawQuery, http.StatusInternalServerError)
		}
		return stage == "cdn" || stage == "resolve"
	}
	body := dlBody(canary, "model.safetensors")
	for _, tree := range []bool{true, false} { // first the tree call fails, then the file call does
		treeFails.Store(tree)
		if code, got := d.put("d1", body); code != 202 {
			t.Fatalf("put: %d %s", code, got)
		}
		if s := d.waitPhase("d1", "FAILED"); s.Error == nil || *s.Error != "network" {
			t.Fatalf("the download should fail with the code network: %+v", s)
		}
	}
	if h := hub.seen("resolve"); len(h) == 0 || h[0].auth != "Bearer "+canary {
		t.Fatalf("the token never reached the hub, so the test proves nothing: %+v", h)
	}
	code, got := putEngine(d.a, "e1", goodArgs())
	if code != 202 {
		t.Fatalf("engine put after the failed download: %d %s", code, got)
	}
	waitPhase(t, d.a, "e1", "RUNNING")
	seen := []string{out.String(), d.status(), fmt.Sprintf("%+v", d.f.spec)}
	for _, path := range []string{"/v1/download/d1", "/v1/engine/e1", "/v1/engine/d1"} {
		_, b := callAgent(d.a, "GET", path, "", agentKey)
		seen = append(seen, b)
	}
	_, b := d.get("d1")
	seen = append(seen, b)
	for _, s := range seen {
		if strings.Contains(s, canary) || strings.Contains(s, canary[3:]) || strings.Contains(s, "CANARY") {
			t.Errorf("the token is in %q", s)
		}
	}
	logged := out.String()
	for _, want := range []string{"download d1: started", "download d1: network"} {
		if !strings.Contains(logged, want) {
			t.Errorf("the log lacks %q: %s", want, logged)
		}
	}
	for _, name := range []string{testRepo, testRev, "model.safetensors", "config.json", "127.0.0.1"} {
		if strings.Contains(logged, name) {
			t.Errorf("the log names %q: %s", name, logged)
		}
	}
	env := d.f.spec.Env
	if _, ok := env["HF_TOKEN"]; ok || len(env) != 1 {
		t.Errorf("the engine's environment: %v", slices.Sorted(maps.Keys(env)))
	}
}

// ---- offline start ----

func markerFor(t *testing.T, cache, repoDir, rev string) {
	t.Helper()
	dir := filepath.Join(cache, "hub", repoDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".carmona-complete-"+rev), []byte("config.json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestOfflineIsSetOnlyWhenTheMarkerExists(t *testing.T) {
	rev := strings.Repeat("a", 40) // the revision of goodArgs
	for _, c := range []struct {
		name, folder, rev string // the marker to put in the cache, if any
		offline           bool
	}{
		{"no marker", "", "", false},
		{"a marker of another revision", "models--org--model", strings.Repeat("b", 40), false},
		{"a marker of another model", "models--org--other", rev, false},
		{"the marker of the model and revision", "models--org--model", rev, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake()
			a := newTestAgent(f)
			a.cacheDir = t.TempDir()
			if c.folder != "" {
				markerFor(t, a.cacheDir, c.folder, c.rev)
			}
			putEngine(a, "e1", goodArgs())
			waitPhase(t, a, "e1", "RUNNING")
			want := map[string]string{keyEnv: testKey}
			if c.offline {
				want["HF_HUB_OFFLINE"] = "1"
			}
			if !maps.Equal(f.spec.Env, want) {
				t.Errorf("the container's environment: %v, want the names %v", slices.Sorted(maps.Keys(f.spec.Env)), slices.Sorted(maps.Keys(want)))
			}
			if want := (request{Image: testImage, Args: goodArgs(), Env: map[string]string{keyEnv: testKey}}).hash(); f.spec.Body != want {
				t.Error("the offline setting changed the body label of the container")
			}
		})
	}
}

func TestRequestEnvHFHubOfflineIsRefused(t *testing.T) {
	f := newFake()
	a := newTestAgent(f)
	b, _ := json.Marshal(request{Image: testImage, Args: goodArgs(), Env: map[string]string{keyEnv: testKey, "HF_HUB_OFFLINE": "1"}})
	code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey)
	wantCall(t, "HF_HUB_OFFLINE in the request", code, body, 422, `{"code":"argument_not_allowed","flag":"HF_HUB_OFFLINE"}`)
	if f.count(&f.ensured) != 0 {
		t.Error("a refused request reached Docker")
	}
}

func TestEnginePutWithoutDownloadIsUnchanged(t *testing.T) {
	g := loadGolden(t)
	for _, r := range g.Recipes {
		t.Run(r.Name, func(t *testing.T) {
			f := newFake()
			a := newAgent(agentKey, []string{g.Image}, f, log.New(io.Discard, "", 0))
			a.cacheDir = t.TempDir()
			b, _ := json.Marshal(request{Image: g.Image, Args: r.Args, Env: map[string]string{keyEnv: g.EngineKey}})
			if code, body := callAgent(a, "PUT", "/v1/engine/e1", string(b), agentKey); code != 202 {
				t.Fatalf("put: %d %s", code, body)
			}
			waitPhase(t, a, "e1", "RUNNING")
			if !slices.Equal(f.spec.Args, r.Args) || !maps.Equal(f.spec.Env, map[string]string{keyEnv: g.EngineKey}) {
				t.Errorf("recipe %s: args %v env names %v", r.Name, f.spec.Args, slices.Sorted(maps.Keys(f.spec.Env)))
			}
		})
	}
}

// ---- the setting ----

func TestConfigCacheDir(t *testing.T) {
	c, err := loadConfig(cfgEnv(t, nil))
	if err != nil || c.cacheDir != "/cache" {
		t.Errorf("the default: %q %v", c.cacheDir, err)
	}
	c, err = loadConfig(cfgEnv(t, map[string]string{"AGENT_CACHE_DIR": "/data/hf"}))
	if err != nil || c.cacheDir != "/data/hf" {
		t.Errorf("a set value: %q %v", c.cacheDir, err)
	}
	refused(t, "AGENT_CACHE_DIR", cfgEnv(t, map[string]string{"AGENT_CACHE_DIR": "CANARY/relative"}))
}

// ---- the timing: where the time of a download went ----

// slow makes the hub answer path in two halves, each after the test says so. Before the first, only the headers are sent.
func (d *dlRig) slow(path string) (first, rest chan struct{}) {
	first, rest = make(chan struct{}), make(chan struct{})
	d.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, p string, data []byte) bool {
		if stage != "cdn" || p != path {
			return false
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.(http.Flusher).Flush()
		for _, part := range []struct {
			gate  chan struct{}
			bytes []byte
		}{{first, data[:len(data)/2]}, {rest, data[len(data)/2:]}} {
			select {
			case <-part.gate:
			case <-req.Context().Done():
				return true
			case <-d.hub.release:
				return true
			}
			w.Write(part.bytes)
			w.(http.Flusher).Flush()
		}
		return true
	}
	return first, rest
}

func TestDownloadTimingSaysWhereTheTimeWent(t *testing.T) {
	files := threeFiles()
	d := newDL(t, files, "model.safetensors")
	first, rest := d.slow("model.safetensors")
	d.put("d1", dlBody("", "model.safetensors"))
	d.wait("d1", "the file to be asked", func(s dlStatus) bool { return s.Phase == "DOWNLOADING" && d.hub.count("cdn") == 1 })
	if _, body := d.get("d1"); !strings.Contains(body, `"timing":null`) {
		t.Errorf("no byte of a file is here yet: %s", body)
	}
	close(first)
	half := int64(len(files["model.safetensors"]) / 2)
	s := d.wait("d1", "half of the file", func(s dlStatus) bool { return s.DoneBytes == half })
	if s.Timing == nil {
		t.Fatal("bytes are here and there is no timing")
	}
	time.Sleep(30 * time.Millisecond) // the wait that the clock and networkMs must show
	if later := d.read("d1"); later.Timing == nil || later.Timing.ElapsedMs < s.Timing.ElapsedMs+20 {
		t.Errorf("the clock does not rise while the file is fetched: %+v then %+v", s.Timing, later.Timing)
	}
	close(rest)
	s = d.waitPhase("d1", "DONE")
	_, body := d.get("d1")
	if !regexp.MustCompile(`"timing":\{"elapsedMs":\d+,"networkMs":\d+,"writeMs":\d+,"hashMs":\d+,"syncMs":\d+,"protocol":"HTTP/1\.1"\}`).MatchString(body) {
		t.Errorf("the timing of a finished download: %s", body)
	}
	if s.Timing.NetworkMs < 20 || s.Timing.ElapsedMs < s.Timing.NetworkMs {
		t.Errorf("a hub that answers slowly: %+v", s.Timing)
	}
	time.Sleep(5 * time.Millisecond)
	if later := d.read("d1"); later.Timing.ElapsedMs != s.Timing.ElapsedMs {
		t.Errorf("the clock still rises after the last file: %d then %d", s.Timing.ElapsedMs, later.Timing.ElapsedMs)
	}
	p := d.a.dl.prog
	for name, c := range map[string]*atomic.Int64{"network": &p.network, "write": &p.write, "hash": &p.hashing, "sync": &p.syncing} {
		if c.Load() <= 0 {
			t.Errorf("the time of %s was not counted", name)
		}
	}
}

func TestDownloadTimingClockStandsAfterACancel(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.hold("model.safetensors", 10_000, make(chan struct{}))
	d.put("d1", dlBody("", "model.safetensors"))
	d.wait("d1", "the first bytes", func(s dlStatus) bool { return s.DoneBytes == 10_000 })
	d.del("d1", "")
	s := d.read("d1")
	time.Sleep(5 * time.Millisecond)
	if later := d.read("d1"); s.Timing == nil || later.Timing == nil || later.Timing.ElapsedMs != s.Timing.ElapsedMs {
		t.Errorf("a cancelled download: %+v then %+v", s.Timing, later.Timing)
	}
}

// Every download counts from zero, and one that fetched no byte of a file has no timing.
func TestDownloadTimingIsNullWithoutAFetch(t *testing.T) {
	var logs syncBuf
	d := dlAgent(t, newRig(t, threeFiles(), "model.safetensors"), log.New(&logs, "", 0))
	d.put("d1", dlBody("", "config.json"))
	if s := d.waitPhase("d1", "DONE"); s.Timing == nil {
		t.Error("a fetched file has no timing")
	}
	d.put("d2", dlBody("", "config.json"))
	d.waitPhase("d2", "DONE")
	if _, body := d.get("d2"); !strings.Contains(body, `"timing":null`) {
		t.Errorf("the model was in the cache: %s", body)
	}
	if n := strings.Count(logs.String(), "timing:"); n != 1 {
		t.Errorf("%d timing lines, want the one of the download that fetched: %s", n, logs.String())
	}
	first, rest := d.slow("model.safetensors")
	d.put("d3", dlBody("", "model.safetensors"))
	d.wait("d3", "the file to be asked", func(s dlStatus) bool { return s.Phase == "DOWNLOADING" && d.hub.count("cdn") == 2 })
	if _, body := d.get("d3"); !strings.Contains(body, `"timing":null`) {
		t.Errorf("a second download starts at zero: %s", body)
	}
	close(first)
	close(rest)
	d.waitPhase("d3", "DONE")
}

func TestDownloadTimingLineNamesNoRepositoryFileOrHost(t *testing.T) {
	var logs syncBuf
	d := dlAgent(t, newRig(t, threeFiles(), "model.safetensors"), log.New(&logs, "", 0))
	d.put("d1", dlBody(goodToken, "config.json", "model.safetensors", "sub/dir/tokenizer.model"))
	d.waitPhase("d1", "DONE")
	var lines []string
	for _, l := range strings.Split(logs.String(), "\n") {
		if strings.Contains(l, "timing:") {
			lines = append(lines, l)
		}
	}
	want := regexp.MustCompile(`^download d1: timing: 670006 bytes in [0-9]+\.[0-9] s: network [0-9]+\.[0-9] s, write [0-9]+\.[0-9] s, hash [0-9]+\.[0-9] s, sync [0-9]+\.[0-9] s, 3 files at once, HTTP/1\.1$`)
	if len(lines) != 1 || !want.MatchString(lines[0]) {
		t.Fatalf("the timing line: %q", lines)
	}
	for _, not := range []string{testRepo, "acme", "model-x", "config", "safetensors", "tokenizer", "sub/", "127.0.0.1", testRev, canarySig, goodToken} {
		if strings.Contains(lines[0], not) {
			t.Errorf("the line holds %q: %s", not, lines[0])
		}
	}
}

// The protocol is the last response's: HTTP/1.1 or HTTP/2.0, and any other text is null.
func TestDownloadTimingProtocol(t *testing.T) {
	files := map[string][]byte{"config.json": []byte("hello\n")}
	t.Run("HTTP/2.0", func(t *testing.T) {
		hub := newHub(files)
		hub.srv = httptest.NewUnstartedServer(hub)
		hub.srv.EnableHTTP2 = true
		hub.srv.StartTLS()
		t.Cleanup(hub.srv.Close)
		r := rigFor(t, hub)
		r.h.http, r.h.allowHTTP = hub.srv.Client(), false
		d := dlAgent(t, r, log.New(io.Discard, "", 0))
		d.put("d1", dlBody("", "config.json"))
		if s := d.waitPhase("d1", "DONE"); s.Timing == nil || s.Timing.Protocol == nil || *s.Timing.Protocol != "HTTP/2.0" {
			t.Errorf("over TLS with HTTP/2: %+v", s.Timing)
		}
	})
	t.Run("any other text", func(t *testing.T) {
		d := newDL(t, files)
		d.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, p string, data []byte) bool {
			if stage != "cdn" {
				return false
			}
			c, rw, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return true
			}
			defer c.Close()
			fmt.Fprintf(rw, "HTTP/1.0 200 OK\r\nContent-Length: %d\r\n\r\n%s", len(data), data)
			rw.Flush()
			return true
		}
		d.put("d1", dlBody("", "config.json"))
		d.waitPhase("d1", "DONE")
		if _, body := d.get("d1"); !strings.Contains(body, `"protocol":null}`) {
			t.Errorf("an HTTP/1.0 answer: %s", body)
		}
	})
}

// ---- one download, several repositories ----

// The files of the picked repository (threeFiles, 670,006 bytes) and the entry of the second one (sideFiles, 300,000 bytes).
var (
	pickedFiles = []string{"config.json", "model.safetensors", "sub/dir/tokenizer.model"}
	sideEntry   = dlAlso{Repo: sideRepo, Revision: sideRev, Files: []string{"encoder.bin", "vae/vae.bin"}}
)

func sideFiles() map[string][]byte {
	return map[string][]byte{"encoder.bin": fill(50, 200_000), "vae/vae.bin": fill(51, 100_000)}
}

// twoRepos is a rig whose hub holds a second repository beside threeFiles, on a machine with room for both.
func twoRepos(t *testing.T) *dlRig {
	t.Helper()
	d := newDL(t, threeFiles(), "model.safetensors", "encoder.bin", "vae/vae.bin", "shared.bin")
	d.hub.more = map[string]map[string][]byte{sideRepo + "@" + sideRev: sideFiles()}
	d.roomy()
	return d
}

// alsoBody is dlBody with further repositories.
func alsoBody(token string, files []string, also ...dlAlso) string {
	b, _ := json.Marshal(dlRequest{Repo: testRepo, Revision: testRev, Files: files, HFToken: token, Also: also})
	return string(b)
}

func (d *dlRig) repoDir(repo string) string { return filepath.Join(d.root, "hub", modelDir(repo)) }

// marker is the text of the marker of a repository at a revision, "" with none.
func (d *dlRig) marker(repo, rev string) string {
	b, _ := os.ReadFile(filepath.Join(d.repoDir(repo), ".carmona-complete-"+rev))
	return string(b)
}

func (d *dlRig) snapshot(repo, rev, name string) string {
	return filepath.Join(d.repoDir(repo), "snapshots", rev, filepath.FromSlash(name))
}

func TestASecondRepositoryThatDoesNotFitMovesNoByte(t *testing.T) {
	d := twoRepos(t)
	d.a.free = func(string) (uint64, error) { return want(800_000), nil } // room for the picked repository alone
	d.put("d1", alsoBody("", pickedFiles, sideEntry))
	s := d.waitPhase("d1", "FAILED")
	if s.Error == nil || *s.Error != "disk_short" || s.NeedBytes != int64(want(970_006)) || s.FreeBytes != int64(want(800_000)) {
		t.Errorf("%+v, want disk_short with needBytes %d", s, want(970_006))
	}
	if n := d.hub.count("resolve") + d.hub.count("cdn"); n != 0 {
		t.Errorf("%d requests for a file before the room was there", n)
	}
}

func TestDoneOnlyAfterTheLastRepository(t *testing.T) {
	d := twoRepos(t)
	gate := make(chan struct{})
	d.hold("encoder.bin", 10_000, gate)
	d.put("d1", alsoBody("", pickedFiles, sideEntry))
	s := d.wait("d1", "the second repository under way", func(s dlStatus) bool { return s.DoneBytes == 670_006+100_000+10_000 })
	if s.Phase != "DOWNLOADING" || s.TotalBytes != 970_006 || s.FilesDone != 4 || s.FilesTotal != 5 || s.Timing == nil {
		t.Fatalf("while the second repository is fetched: %+v", s)
	}
	if d.marker(testRepo, testRev) == "" || d.marker(sideRepo, sideRev) != "" {
		t.Errorf("markers %q and %q, want the picked repository's only", d.marker(testRepo, testRev), d.marker(sideRepo, sideRev))
	}
	time.Sleep(20 * time.Millisecond)
	if again := d.read("d1"); again.Timing == nil || again.Timing.ElapsedMs <= s.Timing.ElapsedMs {
		t.Errorf("the clock of the files stopped: %d ms, then %+v", s.Timing.ElapsedMs, again.Timing)
	}
	close(gate)
	end := d.waitPhase("d1", "DONE")
	if end.TotalBytes != 970_006 || end.DoneBytes != 970_006 || end.FilesDone != 5 || end.FilesTotal != 5 {
		t.Errorf("done: %+v", end)
	}
	if got := d.marker(sideRepo, sideRev); got != "encoder.bin\nvae/vae.bin\n" {
		t.Errorf("marker of the second repository %q", got)
	}
	for name, data := range sideFiles() {
		d.mustRead(d.snapshot(sideRepo, sideRev, name), data)
	}
	for _, repo := range []string{testRepo, sideRepo} {
		if !exists(filepath.Join(d.repoDir(repo), usedStamp)) {
			t.Errorf("%s has no stamp of use", repo)
		}
	}
}

func TestAMissingSecondRepositoryStopsBeforeTheFirstByte(t *testing.T) {
	gated := func(d *dlRig) {
		d.hub.onTree = func(w http.ResponseWriter, r *http.Request) bool {
			if !strings.Contains(r.URL.Path, sideRepo) {
				return false
			}
			w.WriteHeader(http.StatusUnauthorized)
			return true
		}
	}
	for name, c := range map[string]struct {
		repo, code string
		hub        func(*dlRig)
	}{
		"gone":  {"acme/gone", "hf_not_found", func(*dlRig) {}},
		"gated": {sideRepo, "hf_unauthorized", gated},
	} {
		t.Run(name, func(t *testing.T) {
			d := twoRepos(t)
			c.hub(d)
			entry := sideEntry
			entry.Repo = c.repo
			d.put("d1", alsoBody("", pickedFiles, entry))
			if s := d.waitPhase("d1", "FAILED"); s.Error == nil || *s.Error != c.code {
				t.Errorf("%+v, want %s", s, c.code)
			}
			if n := d.hub.count("resolve") + d.hub.count("cdn"); n != 0 {
				t.Errorf("%d requests for a file", n)
			}
		})
	}
}

func TestAFailureInALaterRepositoryKeepsWhatIsFinished(t *testing.T) {
	d := twoRepos(t)
	d.hub.onFile = func(w http.ResponseWriter, r *http.Request, stage, path string, data []byte) bool {
		if path != "encoder.bin" {
			return false
		}
		w.WriteHeader(http.StatusNotFound)
		return true
	}
	d.put("d1", alsoBody("", pickedFiles, sideEntry))
	if s := d.waitPhase("d1", "FAILED"); s.Error == nil || *s.Error != "hf_not_found" {
		t.Errorf("%+v, want hf_not_found", s)
	}
	if d.marker(testRepo, testRev) == "" || d.marker(sideRepo, sideRev) != "" {
		t.Errorf("markers %q and %q, want the picked repository's only", d.marker(testRepo, testRev), d.marker(sideRepo, sideRev))
	}
}

// A repository that is fetched after the failed one would end well, and its success must not stand for the whole download.
func TestAFailureInThePickedRepositoryFetchesNoFurtherOne(t *testing.T) {
	d := twoRepos(t)
	d.hub.onFile = func(w http.ResponseWriter, r *http.Request, stage, path string, data []byte) bool {
		if path != "model.safetensors" {
			return false
		}
		w.WriteHeader(http.StatusNotFound)
		return true
	}
	d.put("d1", alsoBody("", pickedFiles, sideEntry))
	s := d.wait("d1", "the end of the download", func(s dlStatus) bool { return s.Phase == "FAILED" || s.Phase == "DONE" })
	if s.Phase != "FAILED" || s.Error == nil || *s.Error != "hf_not_found" {
		t.Errorf("%+v, want FAILED with hf_not_found", s)
	}
	for _, h := range d.hub.seen("resolve") {
		if slices.Contains(sideEntry.Files, h.path) {
			t.Errorf("%s of the further repository was asked for", h.path)
		}
	}
}

func TestTheTokenGoesToThePickedRepositoryOnly(t *testing.T) {
	d := twoRepos(t)
	d.put("d1", alsoBody(goodToken, pickedFiles, sideEntry))
	d.waitPhase("d1", "DONE")
	asked := map[string]int{}
	for _, stage := range []string{"tree", "resolve", "cdn"} {
		for _, h := range d.hub.seen(stage) {
			repo, auth := sideRepo, ""
			if h.path == testRepo || slices.Contains(pickedFiles, h.path) {
				repo, auth = testRepo, "Bearer "+goodToken
			}
			if h.auth != auth {
				t.Errorf("%s of %s carried %q", stage, repo, h.auth)
			}
			asked[repo]++
		}
	}
	if asked[testRepo] != 7 || asked[sideRepo] != 5 {
		t.Errorf("requests per repository: %v", asked)
	}
}

func TestAlsoIsPartOfTheDownloadIdentity(t *testing.T) {
	// A body without also hashes as it did before there was one: a download under way stays the same one.
	plain := dlRequest{Repo: testRepo, Revision: testRev, Files: []string{"model.safetensors", "config.json"}}
	if got := plain.hash(); got != "10b6a1ac3bb1086027f9713b68238be5e988ac3ad2848fab3fe8cbc3e5db86ec" {
		t.Errorf("hash of a body without also: %s", got)
	}
	d := twoRepos(t)
	d.hub.more[testRepo+"@"+sideRev] = map[string][]byte{"lora.bin": fill(52, 1_000)}
	beside := dlAlso{Repo: testRepo, Revision: sideRev, Files: []string{"lora.bin"}}
	code, got := d.put("d1", alsoBody("", pickedFiles, sideEntry, beside))
	wantCall(t, "put", code, got, 202, `{"id":"d1","phase":"CHECKING"}`)
	d.waitPhase("d1", "DONE")
	turned := sideEntry
	turned.Files = []string{"vae/vae.bin", "encoder.bin"}
	code, got = d.put("d1", alsoBody("", pickedFiles, beside, turned))
	wantCall(t, "the same in another order", code, got, 200, `{"id":"d1","phase":"DONE"}`)
	fewer := sideEntry
	fewer.Files = []string{"encoder.bin"}
	for what, body := range map[string]string{
		"a file less":   alsoBody("", pickedFiles, fewer, beside),
		"an entry less": alsoBody("", pickedFiles, sideEntry),
		"no also":       dlBody("", pickedFiles...),
	} {
		code, got = d.put("d1", body)
		wantCall(t, what, code, got, 409, `{"code":"download_conflict"}`)
	}
}

func TestABadAlsoIsRefused(t *testing.T) {
	entry := func(repo, rev string, files ...string) dlAlso {
		return dlAlso{Repo: repo, Revision: rev, Files: files}
	}
	with := func(also ...dlAlso) string { return alsoBody("", []string{"config.json"}, also...) }
	raw := func(also string) string {
		return strings.Replace(dlBody("", "config.json"), "{", `{"also":`+also+",", 1)
	}
	notFile, bad := `{"code":"file_not_allowed"}`, `{"code":"argument_not_allowed","flag":"also"}`
	fine := entry(sideRepo, sideRev, "encoder.bin")
	many := make([]string, 513)
	for i := range many {
		many[i] = "f" + strconv.Itoa(i)
	}
	var five []dlAlso
	for i := range 5 {
		five = append(five, entry("acme/part-"+strconv.Itoa(i), sideRev, "a"))
	}
	for _, c := range []struct {
		name, body string
		status     int
		want       string
	}{
		{"an empty list", raw("[]"), 422, bad},
		{"five entries", with(five...), 422, bad},
		{"the same entry twice", with(fine, fine), 422, bad},
		{"the picked repository at the picked commit", with(entry(testRepo, testRev, "a")), 422, bad},
		{"a bad repository", with(entry("CANARY-no-slash", sideRev, "a")), 422, bad},
		{"a repository of 201 characters", with(entry("a/"+strings.Repeat("b", 199), sideRev, "a")), 422, bad},
		{"a bad revision", with(entry(sideRepo, "CANARY", "a")), 422, bad},
		{"a Python file", with(fine, entry("acme/other", sideRev, "CANARY.py")), 422, notFile},
		{"dot dot", with(entry(sideRepo, sideRev, "../CANARY")), 422, notFile},
		{"no files", with(entry(sideRepo, sideRev)), 422, notFile},
		{"a file twice", with(entry(sideRepo, sideRev, "a", "a")), 422, notFile},
		{"513 files", with(entry(sideRepo, sideRev, many...)), 422, notFile},
		{"a token of its own", raw(`[{"repo":"` + sideRepo + `","revision":"` + sideRev + `","files":["a"],"hfToken":"` + goodToken + `"}]`), 400, `{"code":"invalid_request"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newDL(t, threeFiles())
			code, body := d.put("d1", c.body)
			wantCall(t, c.name, code, body, c.status, c.want)
			if d.hub.count("tree") != 0 {
				t.Error("a refused body reached the hub")
			}
			if code, _ := d.get("d1"); code != 404 {
				t.Errorf("a refused body left a record: GET answers %d", code)
			}
		})
	}
}

// Four entries are the most. The picked repository may be one of them at another commit: both lie in one model folder, and a
// content both commits name is fetched once.
func TestThePickedRepositoryAtAnotherCommitIsFetchedBeside(t *testing.T) {
	weights := threeFiles()["model.safetensors"]
	other := map[string][]byte{"shared.bin": weights, "more.bin": fill(53, 5_000)}
	d := twoRepos(t)
	d.hub.more[testRepo+"@"+sideRev] = other
	also := []dlAlso{{Repo: testRepo, Revision: sideRev, Files: []string{"more.bin", "shared.bin"}}}
	for i := range 3 {
		repo := "acme/small-" + strconv.Itoa(i)
		name := "small-" + strconv.Itoa(i) + ".bin"
		d.hub.more[repo+"@"+sideRev] = map[string][]byte{name: []byte("small\n")}
		also = append(also, dlAlso{Repo: repo, Revision: sideRev, Files: []string{name}})
	}
	code, got := d.put("d1", alsoBody("", pickedFiles, also...))
	wantCall(t, "put", code, got, 202, `{"id":"d1","phase":"CHECKING"}`)
	const size = 670_006 + 605_000 + 3*6
	if s := d.waitPhase("d1", "DONE"); s.TotalBytes != size || s.DoneBytes != size || s.FilesDone != 8 || s.FilesTotal != 8 {
		t.Errorf("done: %+v, want %d bytes of 8 files", s, size)
	}
	fetched := 0
	for _, h := range d.hub.seen("cdn") {
		if h.path == "shared.bin" || h.path == "model.safetensors" {
			fetched++
		}
	}
	if fetched != 1 {
		t.Errorf("one content of two commits was fetched %d times", fetched)
	}
	d.mustRead(d.snapshot(testRepo, testRev, "model.safetensors"), weights)
	for name, data := range other {
		d.mustRead(d.snapshot(testRepo, sideRev, name), data)
	}
	if got := d.marker(testRepo, sideRev); got != "more.bin\nshared.bin\n" {
		t.Errorf("marker of the other commit %q", got)
	}
}

func TestEveryRepositoryOfADownloadIsInUseAndLosesItsPartFiles(t *testing.T) {
	d := twoRepos(t)
	savedModel(t, d.root, "old/one", 1000, time.Now().Add(-72*time.Hour))
	d.hold("encoder.bin", 10_000, make(chan struct{}))
	d.put("d1", alsoBody("", pickedFiles, sideEntry))
	d.wait("d1", "the second repository under way", func(s dlStatus) bool { return s.DoneBytes == 670_006+100_000+10_000 })
	_, body := callAgent(d.a, "GET", "/v1/status", "", agentKey)
	for _, entry := range []string{model(testRepo, 670_006, true), model(sideRepo, 110_000, true), model("old/one", 1000, false)} {
		if !strings.Contains(body, entry) {
			t.Errorf("the status lacks %s: %s", entry, body)
		}
	}
	if err := os.WriteFile(filepath.Join(d.repoDir(testRepo), "blobs", "x.incomplete"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, got := d.del("d1", "?purge=1")
	wantCall(t, "delete", code, got, 200, `{"id":"d1","phase":"CANCELLED"}`)
	for _, repo := range []string{testRepo, sideRepo} {
		if left, _ := filepath.Glob(filepath.Join(d.repoDir(repo), "blobs", "*.incomplete")); len(left) != 0 {
			t.Errorf("part files left: %v", left)
		}
	}
}
