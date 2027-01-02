package main

// Tests of the download engine against a hub on 127.0.0.1. They run inside `docker build --target test`
// because the layout uses symlinks. No test calls the real hub, and every token here is made up.

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const (
	testRepo = "acme/model-x"
	testRev  = "abababababababababababababababababababab"
	// a second repository of one download
	sideRepo = "acme/parts-y"
	sideRev  = "cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd"
	// the signature in the redirect address the hub answers with; it must never reach a log or an error
	canarySig = "CANARY-sig-4d8e1b7a6c3f"
)

func fill(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 7))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

func sha256hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func gitOid(b []byte) string {
	s := sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(b))), b...))
	return hex.EncodeToString(s[:])
}

func threeFiles() map[string][]byte {
	return map[string][]byte{
		"config.json":             []byte("hello\n"),
		"model.safetensors":       fill(1, 600_000),
		"sub/dir/tokenizer.model": fill(2, 70_000),
	}
}

// ---- a hub: the tree call, resolve (a 302 to a signed address) and the file bytes behind it (with Range) ----

type hit struct{ stage, path, rng, auth string }

type fakeHub struct {
	files   map[string][]byte
	more    map[string]map[string][]byte // other repositories, by "repo@revision"; no file name stands in two repositories
	lfs     map[string]bool
	srv     *httptest.Server
	release chan struct{} // closed at the end of a test: a handler that blocks stops waiting

	mu   sync.Mutex
	hits []hit

	onTree func(w http.ResponseWriter, r *http.Request) bool
	onFile func(w http.ResponseWriter, r *http.Request, stage, path string, data []byte) bool // true: answered
}

func newHub(files map[string][]byte, lfs ...string) *fakeHub {
	f := &fakeHub{files: files, lfs: map[string]bool{}, release: make(chan struct{})}
	for _, p := range lfs {
		f.lfs[p] = true
	}
	return f
}

// start opens the server. The release comes second, so it runs first at the end: a handler that blocks is let go before Close waits for it.
func (f *fakeHub) start(t *testing.T, tls bool) {
	t.Helper()
	if tls {
		f.srv = httptest.NewTLSServer(f)
	} else {
		f.srv = httptest.NewServer(f)
	}
	t.Cleanup(f.srv.Close)
	t.Cleanup(func() { close(f.release) })
}

// at is the files of a repository at a revision, nil when the hub does not have it.
func (f *fakeHub) at(repo, rev string) map[string][]byte {
	if repo == testRepo && rev == testRev {
		return f.files
	}
	return f.more[repo+"@"+rev]
}

// content is the file behind a signed address.
func (f *fakeHub) content(path string) ([]byte, bool) {
	for _, files := range append(slices.Collect(maps.Values(f.more)), f.files) {
		if d, ok := files[path]; ok {
			return d, true
		}
	}
	return nil, false
}

func (f *fakeHub) entries() []map[string]any { return f.rows(f.files) }

// rows is the tree listing of one repository's files.
func (f *fakeHub) rows(files map[string][]byte) []map[string]any {
	rows := []map[string]any{{"type": "directory", "path": "sub", "oid": gitOid(nil)}}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		d := files[p]
		row := map[string]any{"type": "file", "path": p, "size": len(d), "oid": gitOid(d)}
		if f.lfs[p] {
			row["oid"] = gitOid([]byte("pointer")) // not the content's id: the lfs one is what counts
			row["lfs"] = map[string]any{"oid": sha256hex(d), "size": len(d), "pointerSize": 134}
		}
		rows = append(rows, row)
	}
	return rows
}

func (f *fakeHub) record(stage, path string, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hits = append(f.hits, hit{stage, path, r.Header.Get("Range"), r.Header.Get("Authorization")})
}

func (f *fakeHub) count(stage string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, h := range f.hits {
		if h.stage == stage {
			n++
		}
	}
	return n
}

func (f *fakeHub) seen(stage string) []hit {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []hit
	for _, h := range f.hits {
		if h.stage == stage {
			out = append(out, h)
		}
	}
	return out
}

var (
	treePath    = regexp.MustCompile(`^/api/models/([^/]+/[^/]+)/tree/([0-9a-f]{40})$`)
	resolvePath = regexp.MustCompile(`^/([^/]+/[^/]+)/resolve/([0-9a-f]{40})/(.+)$`)
)

func (f *fakeHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tree, file := treePath.FindStringSubmatch(r.URL.Path), resolvePath.FindStringSubmatch(r.URL.Path)
	switch {
	case tree != nil && f.at(tree[1], tree[2]) != nil:
		f.record("tree", tree[1], r)
		if f.onTree != nil && f.onTree(w, r) {
			return
		}
		json.NewEncoder(w).Encode(f.rows(f.at(tree[1], tree[2])))
	case file != nil && f.at(file[1], file[2]) != nil:
		path := file[3]
		f.record("resolve", path, r)
		if f.onFile != nil && f.onFile(w, r, "resolve", path, f.at(file[1], file[2])[path]) {
			return
		}
		http.Redirect(w, r, "/cdn/"+path+"?X-Amz-Signature="+canarySig, http.StatusFound)
	case strings.HasPrefix(r.URL.Path, "/cdn/"):
		path := strings.TrimPrefix(r.URL.Path, "/cdn/")
		data, ok := f.content(path)
		if !ok {
			http.NotFound(w, r)
			return
		}
		f.record("cdn", path, r)
		if f.onFile != nil && f.onFile(w, r, "cdn", path, data) {
			return
		}
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	default:
		http.NotFound(w, r)
	}
}

// serveFull answers 200 with the whole body, whatever Range was asked.
func serveFull(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data)
}

// startOf is the n of "Range: bytes=n-", or 0 without one.
func startOf(r *http.Request) int {
	n := 0
	fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &n)
	return n
}

// cutShort answers like a link that drops: the real headers of the rest, but only `limit` bytes before the connection dies.
func cutShort(w http.ResponseWriter, r *http.Request, data []byte, limit int) {
	from := startOf(r)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)-from))
	if r.Header.Get("Range") != "" {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(data)-1, len(data)))
		w.WriteHeader(http.StatusPartialContent)
	}
	end := min(from+limit, len(data))
	w.Write(data[from:end])
	if end < len(data) {
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	}
}

// ---- the rig: a hub client pointed at the hub, a cache folder, a log ----

type rig struct {
	t    *testing.T
	hub  *fakeHub
	h    *hubClient
	root string
	p    *progress
	logs *syncBuf
}

func rigFor(t *testing.T, hub *fakeHub) *rig {
	t.Helper()
	h := newHubClient()
	h.base = hub.srv.URL
	h.tokenHost = "127.0.0.1"
	h.hostOK = func(string) bool { return true }
	h.allowHTTP = true
	h.backoff = func(int) time.Duration { return 0 }
	return &rig{t: t, hub: hub, h: h, root: t.TempDir(), p: &progress{}, logs: &syncBuf{}}
}

func newRig(t *testing.T, files map[string][]byte, lfs ...string) *rig {
	t.Helper()
	hub := newHub(files, lfs...)
	hub.start(t, false)
	return rigFor(t, hub)
}

func (r *rig) job(token string, files ...string) dlJob {
	return dlJob{repo: testRepo, rev: testRev, files: files, token: token, log: func(f string, a ...any) { fmt.Fprintf(r.logs, f+"\n", a...) }}
}

func (r *rig) fetch(token string, files ...string) error {
	return r.h.fetch(context.Background(), r.root, r.job(token, files...), r.p)
}

func (r *rig) dir() string { return filepath.Join(r.root, "hub", "models--acme--model-x") }

func (r *rig) blob(name string) string { return filepath.Join(r.dir(), "blobs", name) }

// part puts the first n bytes of data where an interrupted download of a LFS file leaves them.
func (r *rig) part(data []byte, n int) {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Join(r.dir(), "blobs"), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(r.blob(sha256hex(data))+".incomplete", data[:n], 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) mustRead(path string, want []byte) {
	r.t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		r.t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		r.t.Fatalf("%s holds %d bytes that are not the file's %d", path, len(got), len(want))
	}
}

func codeOf(t *testing.T, err error) string {
	t.Helper()
	var de *dlError
	if !errors.As(err, &de) {
		t.Fatalf("want a *dlError, got %T %v", err, err)
	}
	return de.code
}

func exists(path string) bool { _, err := os.Lstat(path); return err == nil }

// ---- layout, marker, skip ----

func TestFetchWritesTheHubLayout(t *testing.T) {
	files := threeFiles()
	r := newRig(t, files, "model.safetensors")
	if err := r.fetch("", "config.json", "model.safetensors", "sub/dir/tokenizer.model"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ path, blob, up string }{
		{"config.json", "ce013625030ba8dba906f756967f9e9ca394464a", "../../"}, // git's own id of "hello\n"
		{"model.safetensors", sha256hex(files["model.safetensors"]), "../../"},
		{"sub/dir/tokenizer.model", gitOid(files["sub/dir/tokenizer.model"]), "../../../../"},
	} {
		r.mustRead(r.blob(c.blob), files[c.path])
		link := filepath.Join(r.dir(), "snapshots", testRev, filepath.FromSlash(c.path))
		if got, err := os.Readlink(link); err != nil || got != c.up+"blobs/"+c.blob {
			t.Errorf("%s: link %q, %v", c.path, got, err)
		}
		r.mustRead(link, files[c.path]) // the link resolves to the bytes
	}
	if got, _ := os.ReadFile(filepath.Join(r.dir(), ".carmona-complete-"+testRev)); string(got) != "config.json\nmodel.safetensors\nsub/dir/tokenizer.model\n" {
		t.Errorf("marker %q", got)
	}
	var want int64
	for _, d := range files {
		want += int64(len(d))
	}
	if r.p.total.Load() != want || r.p.done.Load() != want || r.p.filesTotal.Load() != 3 || r.p.filesDone.Load() != 3 || r.p.reported() != "DONE" {
		t.Errorf("progress total %d done %d files %d/%d phase %s, want %d", r.p.total.Load(), r.p.done.Load(), r.p.filesDone.Load(), r.p.filesTotal.Load(), r.p.reported(), want)
	}
	if left, _ := filepath.Glob(r.blob("*.incomplete")); len(left) != 0 {
		t.Errorf("part files left: %v", left)
	}
	for _, h := range r.hub.hits {
		if h.auth != "" {
			t.Errorf("no token was given, and %s got Authorization", h.stage)
		}
	}
}

func TestMarkerShortCircuitMakesNoHubCall(t *testing.T) {
	files := threeFiles()
	r := newRig(t, files, "model.safetensors")
	if err := r.fetch("", "config.json", "model.safetensors", "sub/dir/tokenizer.model"); err != nil {
		t.Fatal(err)
	}
	r.hub.srv.Close() // from here on the hub is unreachable
	before := len(r.hub.hits)
	r.p = &progress{}
	if err := r.fetch("", "config.json", "sub/dir/tokenizer.model"); err != nil {
		t.Fatalf("a cached model must start with the hub unreachable: %v", err)
	}
	want := int64(len(files["config.json"]) + len(files["sub/dir/tokenizer.model"]))
	if len(r.hub.hits) != before || r.p.total.Load() != want || r.p.done.Load() != want || r.p.filesDone.Load() != 2 || r.p.reported() != "DONE" {
		t.Errorf("hits %d->%d, total %d done %d files %d phase %s, want %d", before, len(r.hub.hits), r.p.total.Load(), r.p.done.Load(), r.p.filesDone.Load(), r.p.reported(), want)
	}
}

func TestMarkerWithAMissingBlobGoesToTheHub(t *testing.T) {
	files := threeFiles()
	r := newRig(t, files, "model.safetensors")
	all := []string{"config.json", "model.safetensors", "sub/dir/tokenizer.model"}
	if err := r.fetch("", all...); err != nil {
		t.Fatal(err)
	}
	small := r.blob("ce013625030ba8dba906f756967f9e9ca394464a")
	if err := os.Remove(small); err != nil {
		t.Fatal(err)
	}
	r.p = &progress{}
	if err := r.fetch("", all...); err != nil {
		t.Fatal(err)
	}
	r.mustRead(small, files["config.json"])
	if got := r.hub.count("tree"); got != 2 {
		t.Errorf("the marker lists a file whose blob is gone, so the tree must be read again: %d tree calls", got)
	}
	if got := r.hub.count("resolve"); got != 4 { // 3 the first time, only the missing file the second
		t.Errorf("%d resolve calls, want 4", got)
	}
}

func TestFinalBlobIsSkipped(t *testing.T) {
	files := map[string][]byte{"model.safetensors": fill(3, 300_000)}
	r := newRig(t, files, "model.safetensors")
	data := files["model.safetensors"]
	if err := os.MkdirAll(filepath.Join(r.dir(), "blobs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(r.blob(sha256hex(data)), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if n := r.hub.count("resolve") + r.hub.count("cdn"); n != 0 {
		t.Errorf("%d requests for a finished file", n)
	}
	r.mustRead(filepath.Join(r.dir(), "snapshots", testRev, "model.safetensors"), data) // the link is made all the same
	if r.p.done.Load() != int64(len(data)) || r.p.filesDone.Load() != 1 {
		t.Errorf("done %d files %d", r.p.done.Load(), r.p.filesDone.Load())
	}
}

// Two paths with the same content have one blob name (lfs sha256 or git sha1): one fetch, and a link for each path.
func TestFilesWithTheSameContentShareOneFetch(t *testing.T) {
	for _, c := range []struct {
		name, a, b string
		lfs        bool
		data       []byte
	}{
		{"lfs", "a.bin", "sub/b.bin", true, fill(30, 3_000_000)},
		{"git sha1", "a.json", "sub/b.json", false, fill(31, 3_000_000)},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := map[string][]byte{c.a: c.data, c.b: c.data, "c.json": []byte("{}\n")}
			var lfs []string
			name := gitOid(c.data)
			if c.lfs {
				lfs, name = []string{c.a, c.b}, sha256hex(c.data)
			}
			r := newRig(t, files, lfs...)
			if err := r.fetch("", c.a, c.b, "c.json"); err != nil {
				t.Fatal(err)
			}
			r.mustRead(r.blob(name), c.data)
			for _, p := range []string{c.a, c.b} {
				link := filepath.Join(r.dir(), "snapshots", testRev, filepath.FromSlash(p))
				if got, err := os.Readlink(link); err != nil || !strings.HasSuffix(got, "blobs/"+name) {
					t.Errorf("%s: link %q, %v", p, got, err)
				}
				r.mustRead(link, c.data) // each path has its own link, and it resolves to the bytes
			}
			var forTheBlob int
			for _, h := range r.hub.seen("resolve") {
				if h.path == c.a || h.path == c.b {
					forTheBlob++
				}
			}
			if forTheBlob != 1 || r.hub.count("resolve") != 2 {
				t.Errorf("%d resolve requests for the shared blob and %d in all, want 1 and 2", forTheBlob, r.hub.count("resolve"))
			}
			want := int64(2*len(c.data) + 3)
			if r.p.total.Load() != want || r.p.done.Load() != want || r.p.filesTotal.Load() != 3 || r.p.filesDone.Load() != 3 {
				t.Errorf("total %d done %d files %d/%d, want %d and 3/3", r.p.total.Load(), r.p.done.Load(), r.p.filesDone.Load(), r.p.filesTotal.Load(), want)
			}
			if got, _ := os.ReadFile(filepath.Join(r.dir(), ".carmona-complete-"+testRev)); string(got) != c.a+"\nc.json\n"+c.b+"\n" {
				t.Errorf("marker %q", got)
			}
			if left, _ := filepath.Glob(r.blob("*.incomplete")); len(left) != 0 {
				t.Errorf("part files left: %v", left)
			}
		})
	}
	t.Run("the blob is already there", func(t *testing.T) {
		data := fill(32, 50_000)
		r := newRig(t, map[string][]byte{"a.bin": data, "b.bin": data}, "a.bin", "b.bin")
		if err := os.MkdirAll(filepath.Join(r.dir(), "blobs"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(r.blob(sha256hex(data)), data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := r.fetch("", "a.bin", "b.bin"); err != nil {
			t.Fatal(err)
		}
		if n := r.hub.count("resolve") + r.hub.count("cdn"); n != 0 {
			t.Errorf("%d requests for a finished blob", n)
		}
		for _, p := range []string{"a.bin", "b.bin"} {
			r.mustRead(filepath.Join(r.dir(), "snapshots", testRev, p), data)
		}
		if r.p.done.Load() != int64(2*len(data)) || r.p.filesDone.Load() != 2 {
			t.Errorf("done %d files %d", r.p.done.Load(), r.p.filesDone.Load())
		}
	})
}

// ---- resume ----

func TestFetchResumesFromTheIncompleteFile(t *testing.T) {
	data := fill(4, 600_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	const n = 250_000
	r.part(data, n)
	var doneAtRequest atomic.Int64
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage == "cdn" {
			doneAtRequest.Store(r.p.done.Load())
		}
		return false
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if got := r.hub.seen("cdn"); len(got) != 1 || got[0].rng != "bytes=250000-" {
		t.Errorf("requests %+v, want one with Range bytes=250000-", got)
	}
	if doneAtRequest.Load() != n {
		t.Errorf("done was %d when the request went out, want %d: a resumed download starts above zero", doneAtRequest.Load(), n)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
	if r.p.done.Load() != int64(len(data)) || r.p.total.Load() != int64(len(data)) {
		t.Errorf("done %d total %d", r.p.done.Load(), r.p.total.Load())
	}
	if exists(r.blob(sha256hex(data)) + ".incomplete") {
		t.Error("the part file is still there")
	}
}

func TestPrefixRehashReportsChecking(t *testing.T) {
	data := fill(5, 300_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.part(data, 100_000)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	r.h.onRehash = func() {
		once.Do(func() { close(entered) })
		<-release
	}
	var phaseAtRequest atomic.Value
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage == "cdn" {
			phaseAtRequest.Store(r.p.reported())
		}
		return false
	}
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	errc := make(chan error, 1)
	go func() { errc <- r.fetch("", "model.safetensors") }()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the re-hash never started")
	}
	if n, ph := r.p.rehashing.Load(), r.p.reported(); n < 1 || ph != "CHECKING" {
		t.Errorf("during the re-hash: rehashing %d, phase %s; want above 0 and CHECKING", n, ph)
	}
	unblock()
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
	if ph, _ := phaseAtRequest.Load().(string); ph != "DOWNLOADING" {
		t.Errorf("phase when the transfer began: %q, want DOWNLOADING", ph)
	}
	if n, ph := r.p.rehashing.Load(), r.p.reported(); n != 0 || ph != "DONE" {
		t.Errorf("after: rehashing %d, phase %s", n, ph)
	}
}

func TestFetchStartsOverWhenTheServerIgnoresRange(t *testing.T) {
	data := fill(6, 400_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.part(data, 150_000)
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "cdn" {
			return false
		}
		serveFull(w, d)
		return true
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if got := r.hub.seen("cdn"); len(got) != 1 || got[0].rng != "bytes=150000-" {
		t.Errorf("requests %+v", got)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
	if r.p.done.Load() != int64(len(data)) {
		t.Errorf("done %d, want %d: the bytes taken back must leave the counter", r.p.done.Load(), len(data))
	}
}

func TestScanDeletesAnIncompleteFileLargerThanTheFile(t *testing.T) {
	data := fill(7, 200_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.part(append(bytes.Clone(data), 1, 2, 3), len(data)+3)
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if got := r.hub.seen("cdn"); len(got) != 1 || got[0].rng != "" {
		t.Errorf("requests %+v, want one from zero", got)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
}

func TestCompletePartFileIsVerifiedWithoutARequest(t *testing.T) {
	data := fill(30, 300_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.part(data, len(data))
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if n := r.hub.count("cdn"); n != 0 {
		t.Errorf("%d requests for a part file that already holds every byte", n)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
	if r.p.done.Load() != int64(len(data)) {
		t.Errorf("done %d", r.p.done.Load())
	}
}

func TestCorruptCompletePartFileIsFetchedAgain(t *testing.T) {
	data := fill(31, 300_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	bad := bytes.Clone(data)
	bad[5] ^= 1
	r.part(data, 0)
	if err := os.WriteFile(r.blob(sha256hex(data))+".incomplete", bad, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if got := r.hub.seen("cdn"); len(got) != 1 || got[0].rng != "" {
		t.Errorf("requests %+v, want one from zero", got)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
	if r.p.done.Load() != int64(len(data)) {
		t.Errorf("done %d", r.p.done.Load())
	}
}

func TestRangeNotSatisfiableStartsOver(t *testing.T) {
	data := fill(32, 300_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.part(data, 100_000)
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage == "cdn" && req.Header.Get("Range") != "" {
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return true
		}
		return false
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if got := r.hub.seen("cdn"); len(got) != 2 || got[1].rng != "" {
		t.Errorf("requests %+v, want the ranged one and then one from zero", got)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
	if r.p.done.Load() != int64(len(data)) {
		t.Errorf("done %d", r.p.done.Load())
	}
}

func TestAnEmptyFileIsMadeWithoutARequestBody(t *testing.T) {
	r := newRig(t, map[string][]byte{"empty.txt": {}})
	if err := r.fetch("", "empty.txt"); err != nil {
		t.Fatal(err)
	}
	r.mustRead(r.blob("e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"), nil) // git's own id of the empty blob
	r.mustRead(filepath.Join(r.dir(), "snapshots", testRev, "empty.txt"), nil)
	if n := r.hub.count("cdn"); n != 0 {
		t.Errorf("%d requests for an empty file", n)
	}
}

func TestRetryCounterResetsOnProgress(t *testing.T) {
	data := fill(8, 600_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "cdn" {
			return false
		}
		cutShort(w, req, d, 100_000) // six tries, each moves a part: more than the three that fail with no byte
		return true
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatalf("a link that keeps moving must not fail: %v", err)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
	if n := r.hub.count("cdn"); n != 6 {
		t.Errorf("%d tries, want 6", n)
	}
	if r.p.done.Load() != int64(len(data)) {
		t.Errorf("done %d", r.p.done.Load())
	}
}

func Test429IsRetriedWithRetryAfter(t *testing.T) {
	data := fill(9, 50_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	var calls, gapMs atomic.Int64
	var first atomic.Int64
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "resolve" {
			return false
		}
		switch calls.Add(1) {
		case 1:
			first.Store(time.Now().UnixNano())
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return true
		case 2:
			gapMs.Store((time.Now().UnixNano() - first.Load()) / 1e6)
		}
		return false
	}
	if err := r.fetch("", "model.safetensors"); err != nil {
		t.Fatal(err)
	}
	if g := gapMs.Load(); g < 900 || g > 5000 { // backoff is 0 in this rig: the wait is the hub's
		t.Errorf("the second try came %d ms after the 429, want about 1000", g)
	}
	r.mustRead(r.blob(sha256hex(data)), data)
}

func TestRetryAfterIsCapped(t *testing.T) {
	for in, want := range map[string]time.Duration{"": 0, "0": 0, "-3": 0, "soon": 0, "7": 7 * time.Second, " 12 ": 12 * time.Second, "3600": 60 * time.Second, "99999999999999999999": 0} {
		if got := retryAfter(http.Header{"Retry-After": {in}}); got != want {
			t.Errorf("Retry-After %q: %v, want %v", in, got, want)
		}
	}
}

// ---- the hash ----

func TestWrongHashIsRetriedOnceThenChecksumMismatch(t *testing.T) {
	good := fill(10, 300_000)
	bad := bytes.Clone(good)
	bad[10] ^= 1
	for _, badTries := range []int{1, 2} {
		t.Run(fmt.Sprintf("bad %d times", badTries), func(t *testing.T) {
			r := newRig(t, map[string][]byte{"model.safetensors": good}, "model.safetensors")
			var calls atomic.Int32
			var onDisk atomic.Bool
			r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
				if stage != "cdn" {
					return false
				}
				n := calls.Add(1)
				if exists(r.blob(sha256hex(good))) {
					onDisk.Store(true) // seen by the second try: bad bytes under the blob name
				}
				if int(n) <= badTries {
					serveFull(w, bad)
					return true
				}
				return false
			}
			err := r.fetch("", "model.safetensors")
			if onDisk.Load() {
				t.Error("bad bytes existed under the blob name")
			}
			if badTries == 1 {
				if err != nil {
					t.Fatalf("one wrong hash is retried from zero: %v", err)
				}
				r.mustRead(r.blob(sha256hex(good)), good)
				if calls.Load() != 2 {
					t.Errorf("%d tries, want 2", calls.Load())
				}
				return
			}
			if c := codeOf(t, err); c != "checksum_mismatch" || calls.Load() != 2 {
				t.Errorf("code %s after %d tries, want checksum_mismatch after 2", c, calls.Load())
			}
			if exists(r.blob(sha256hex(good))) || exists(r.blob(sha256hex(good))+".incomplete") || r.p.done.Load() != 0 {
				t.Errorf("a failed hash must leave nothing: done %d", r.p.done.Load())
			}
		})
	}
}

// A hub that sends more than the tree says (here without end) must not fill the disk: the body is read up to one byte
// past the rest, the file is refused as a wrong hash and fetched once more, and the part file never holds more than
// size+1 bytes. The handler stays in step with the client: it sends a chunk, waits until the client has stored it, and
// stops when the client leaves, so the part file's size is seen after every chunk.
func TestABodyLongerThanTheTreeSizeIsCutOff(t *testing.T) {
	const size = 100_000
	data := fill(34, size)
	for _, n := range []int{0, 40_000} {
		t.Run(fmt.Sprintf("a part file of %d bytes", n), func(t *testing.T) {
			r := newRig(t, map[string][]byte{"model.bin": data}, "model.bin")
			inc := r.blob(sha256hex(data)) + ".incomplete"
			if n > 0 {
				r.part(data, n)
			}
			var tries atomic.Int32
			var peak atomic.Int64 // the largest the part file was seen
			chunk := bytes.Repeat([]byte{'x'}, 32<<10)
			r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
				if stage != "cdn" {
					return false
				}
				tries.Add(1)
				from := startOf(req)
				if from > 0 {
					w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, size-1, size))
					w.WriteHeader(http.StatusPartialContent)
				}
				for sent := 0; ; {
					if _, err := w.Write(chunk); err != nil {
						return true
					}
					w.(http.Flusher).Flush()
					sent += len(chunk)
					for give := time.After(2 * time.Second); ; {
						fi, err := os.Stat(inc)
						if err == nil {
							peak.Store(max(peak.Load(), fi.Size()))
						}
						if peak.Load() > size+1 {
							return true // too much on disk: end the answer, the assertion below tells
						}
						if err == nil && fi.Size() >= int64(from+sent) {
							break // the client has stored the chunk: send the next
						}
						select {
						case <-req.Context().Done():
							return true
						case <-give:
							return true
						case <-time.After(time.Millisecond):
						}
					}
				}
			}
			if got := codeOf(t, r.fetch("", "model.bin")); got != "checksum_mismatch" || tries.Load() != 2 {
				t.Errorf("code %s after %d tries, want checksum_mismatch after 2 (the first wrong hash is retried once)", got, tries.Load())
			}
			if p := peak.Load(); p == 0 || p > size+1 {
				t.Errorf("the part file was seen at %d bytes, want between 1 and %d (the file's size plus one)", p, size+1)
			}
			if exists(inc) || exists(r.blob(sha256hex(data))) {
				t.Error("a refused body must leave neither a part file nor a blob")
			}
		})
	}
}

// ---- statuses ----

func TestStatusesMapToCodes(t *testing.T) {
	tests := []struct {
		name, stage string
		status      int
		want        string
		tries       int
	}{
		{"401 on the tree", "tree", 401, "hf_unauthorized", 1},
		{"500 on the tree", "tree", 500, "network", 3},
		{"401", "resolve", 401, "hf_unauthorized", 1},
		{"403", "resolve", 403, "hf_unauthorized", 1},
		{"404", "resolve", 404, "hf_not_found", 1},
		{"429", "resolve", 429, "hf_rate_limited", 3},
		{"500", "resolve", 500, "network", 3},
		{"503 behind the redirect", "cdn", 503, "network", 3},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, map[string][]byte{"model.bin": fill(11, 1000)}, "model.bin")
			reply := func(w http.ResponseWriter) bool { w.WriteHeader(c.status); return true }
			r.hub.onTree = func(w http.ResponseWriter, req *http.Request) bool { return c.stage == "tree" && reply(w) }
			r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
				return stage == c.stage && reply(w)
			}
			if got := codeOf(t, r.fetch("", "model.bin")); got != c.want {
				t.Errorf("code %s, want %s", got, c.want)
			}
			if got := r.hub.count(c.stage); got != c.tries {
				t.Errorf("%d requests at %s, want %d", got, c.stage, c.tries)
			}
		})
	}
	t.Run("not in the tree", func(t *testing.T) {
		r := newRig(t, map[string][]byte{"model.bin": fill(11, 1000)}, "model.bin")
		if got := codeOf(t, r.fetch("", "model.bin", "nope.bin")); got != "hf_not_found" || r.hub.count("resolve") != 0 {
			t.Errorf("code %s, resolve calls %d", got, r.hub.count("resolve"))
		}
	})
	t.Run("a folder is not a file", func(t *testing.T) {
		r := newRig(t, map[string][]byte{"model.bin": fill(11, 1000)}, "model.bin")
		if got := codeOf(t, r.fetch("", "sub")); got != "hf_not_found" {
			t.Errorf("code %s", got)
		}
	})
	t.Run("a name the rule refuses never reaches the hub", func(t *testing.T) {
		r := newRig(t, map[string][]byte{"model.bin": fill(11, 1000)}, "model.bin")
		if got := codeOf(t, r.fetch("", "../x")); got != "hf_not_found" || len(r.hub.hits) != 0 {
			t.Errorf("code %s, hits %d", got, len(r.hub.hits))
		}
	})
}

// The blob name comes from the hub's tree answer and goes into a file path and a link text. Anything but a lowercase hex
// id of the right length for its kind (40 for git, 64 for lfs), or a size below zero, is refused before a request, and
// nothing is made outside the model's folder.
func TestATreeAnswerWithAnUnsafeBlobNameOrSizeIsRefused(t *testing.T) {
	data := fill(33, 1000)
	hex40, hex64 := gitOid(data), sha256hex(data)
	for _, c := range []struct {
		name, oid string
		lfs, good bool
		size      int
	}{
		{"a good git id (the control)", hex40, false, true, 1000},
		{"a good lfs id (the control)", hex64, true, true, 1000},
		{"a path", "../../x", false, false, 1000},
		{"a path as long as a git id", "../../" + hex40[:34], false, false, 1000},
		{"a path as long as an lfs id", "../../" + hex64[:58], true, false, 1000},
		{"39 hex", hex40[:39], false, false, 1000},
		{"41 hex", hex40 + "a", false, false, 1000},
		{"63 hex on an lfs entry", hex64[:63], true, false, 1000},
		{"65 hex on an lfs entry", hex64 + "a", true, false, 1000},
		{"upper case", strings.Repeat("A", 40), false, false, 1000},
		{"upper case on an lfs entry", strings.Repeat("A", 64), true, false, 1000},
		{"a git length on an lfs entry", hex40, true, false, 1000},
		{"an lfs length on a plain entry", hex64, false, false, 1000},
		{"a negative size", hex40, false, false, -1},
		{"a negative lfs size", hex64, true, false, -1},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, map[string][]byte{"model.bin": data})
			r.hub.onTree = func(w http.ResponseWriter, req *http.Request) bool {
				row := map[string]any{"type": "file", "path": "model.bin", "size": c.size, "oid": c.oid}
				if c.lfs {
					row["oid"] = hex40
					row["lfs"] = map[string]any{"oid": c.oid, "size": c.size}
				}
				json.NewEncoder(w).Encode([]any{row})
				return true
			}
			err := r.fetch("", "model.bin")
			if c.good {
				if err != nil {
					t.Fatalf("a good tree answer was refused: %v", err)
				}
				return
			}
			if got := codeOf(t, err); got != "network" || r.hub.count("resolve") != 0 {
				t.Errorf("code %s, %d resolve requests, want network and none", got, r.hub.count("resolve"))
			}
			parent := filepath.Dir(r.root) // the test's own folder: nothing but root may be in it
			filepath.Walk(parent, func(p string, _ os.FileInfo, _ error) error {
				if in := p == parent || p == r.root || p == filepath.Join(r.root, "hub") || p == r.dir() || strings.HasPrefix(p, r.dir()+string(filepath.Separator)); !in {
					t.Errorf("%s was made outside the model folder", p)
				}
				return nil
			})
		})
	}
}

func TestTreeFollowsLinkNextAndChecksTheHost(t *testing.T) {
	files := threeFiles()
	for _, c := range []struct{ name, host, want string }{{"the same hub", "", ""}, {"a host the list refuses", "http://evil.test", "network"}} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, files, "model.safetensors")
			r.h.hostOK = func(h string) bool { return h == "127.0.0.1" }
			r.hub.onTree = func(w http.ResponseWriter, req *http.Request) bool {
				rows := r.hub.entries()
				if req.URL.Query().Get("cursor") == "" {
					base := c.host
					if base == "" {
						base = r.hub.srv.URL
					}
					w.Header().Set("Link", `<`+base+req.URL.Path+`?recursive=true&cursor=2>; rel="next"`)
					rows = rows[:2] // the folder and config.json
				} else {
					rows = rows[2:]
				}
				json.NewEncoder(w).Encode(rows)
				return true
			}
			err := r.fetch("", "config.json", "model.safetensors", "sub/dir/tokenizer.model")
			if c.want == "" {
				if err != nil || r.hub.count("tree") != 2 {
					t.Fatalf("err %v after %d tree calls, want 2", err, r.hub.count("tree"))
				}
				return
			}
			if got := codeOf(t, err); got != c.want || r.hub.count("tree") != 1 {
				t.Errorf("code %s after %d tree calls", got, r.hub.count("tree"))
			}
		})
	}
}

// ---- the token, redirects, secrets ----

// dialLocal sends every address to the machine's own loopback, keeping the port: a name like cdn.localhost then reaches a test server.
func dialLocal() *http.Client {
	return &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		_, port, _ := net.SplitHostPort(addr)
		return (&net.Dialer{}).DialContext(ctx, network, "127.0.0.1:"+port)
	}}}
}

func portOf(t *testing.T, s *httptest.Server) string {
	t.Helper()
	u, err := url.Parse(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	return u.Port()
}

func TestTokenGoesOnlyToTheHubHost(t *testing.T) {
	token := "hf_" + strings.Repeat("a", 30)
	for _, c := range []struct{ name, tokenHost, cdnHost string }{
		{"a sub-domain of the hub host (Go would keep the header)", "localhost", "cdn.localhost"},
		{"another host", "127.0.0.1", "localhost"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := fill(12, 200_000)
			r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
			var cdnAuth, cdnHits atomic.Int32
			cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				cdnHits.Add(1)
				if req.Header.Get("Authorization") != "" {
					cdnAuth.Add(1)
				}
				http.ServeContent(w, req, "", time.Time{}, bytes.NewReader(data))
			}))
			t.Cleanup(cdn.Close)
			r.h.http = dialLocal()
			r.h.tokenHost = c.tokenHost
			r.h.base = "http://" + c.tokenHost + ":" + portOf(t, r.hub.srv)
			r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
				if stage != "resolve" {
					return false
				}
				http.Redirect(w, req, "http://"+c.cdnHost+":"+portOf(t, cdn)+"/blob?sig="+canarySig, http.StatusFound)
				return true
			}
			if err := r.fetch(token, "model.safetensors"); err != nil {
				t.Fatal(err)
			}
			r.mustRead(r.blob(sha256hex(data)), data)
			if cdnHits.Load() == 0 || cdnAuth.Load() != 0 {
				t.Errorf("the second host got %d requests, %d with Authorization", cdnHits.Load(), cdnAuth.Load())
			}
			for _, h := range r.hub.hits {
				if h.auth != "Bearer "+token {
					t.Errorf("%s to the hub host carried %q", h.stage, h.auth)
				}
			}
		})
	}
}

func TestTokenIsNotSentToAnotherHostOfTheTreeLink(t *testing.T) {
	token := "hf_" + strings.Repeat("b", 30)
	files := map[string][]byte{"config.json": []byte("hello\n")}
	r := newRig(t, files)
	r.h.http = dialLocal() // localhost is on the list, but it is not the token host
	r.hub.onTree = func(w http.ResponseWriter, req *http.Request) bool {
		rows := r.hub.entries()
		if req.URL.Query().Get("cursor") == "" {
			w.Header().Set("Link", `<http://localhost:`+portOf(t, r.hub.srv)+req.URL.Path+`?recursive=true&cursor=2>; rel="next"`)
			rows = rows[:1]
		} else {
			rows = rows[1:]
		}
		json.NewEncoder(w).Encode(rows)
		return true
	}
	if err := r.fetch(token, "config.json"); err != nil {
		t.Fatal(err)
	}
	got := r.hub.seen("tree")
	if len(got) != 2 || got[0].auth != "Bearer "+token || got[1].auth != "" {
		t.Errorf("tree requests %+v: the token belongs to the first host only", got)
	}
}

func TestRedirectsToRefusedPlacesFail(t *testing.T) {
	data := fill(13, 5000)
	files := map[string][]byte{"model.safetensors": data}
	var other atomic.Int32
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		other.Add(1)
		w.Write(data)
	}))
	t.Cleanup(elsewhere.Close)

	t.Run("to http when only https is allowed", func(t *testing.T) {
		hub := newHub(files, "model.safetensors")
		hub.start(t, true)
		r := rigFor(t, hub)
		r.h.http = hub.srv.Client()
		r.h.allowHTTP = false
		hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
			http.Redirect(w, req, elsewhere.URL+"/x", http.StatusFound)
			return true
		}
		if got := codeOf(t, r.fetch("", "model.safetensors")); got != "network" || other.Load() != 0 || hub.count("resolve") != 1 {
			t.Errorf("code %s, %d requests reached the other host, %d resolve tries (a refused redirect is not retried)", got, other.Load(), hub.count("resolve"))
		}
	})
	t.Run("to a host the list refuses", func(t *testing.T) {
		r := newRig(t, files, "model.safetensors")
		r.h.hostOK = func(h string) bool { return h != "localhost" }
		r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
			http.Redirect(w, req, "http://localhost:"+portOf(t, elsewhere)+"/x", http.StatusFound)
			return true
		}
		if got := codeOf(t, r.fetch("", "model.safetensors")); got != "network" || other.Load() != 0 {
			t.Errorf("code %s, %d requests reached the other host", got, other.Load())
		}
	})
	t.Run("more than five redirects", func(t *testing.T) {
		r := newRig(t, files, "model.safetensors")
		r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
			http.Redirect(w, req, req.URL.Path, http.StatusFound) // to itself, for ever
			return true
		}
		if got := codeOf(t, r.fetch("", "model.safetensors")); got != "network" || r.hub.count("resolve") != 6 {
			t.Errorf("code %s after %d requests, want the first and five redirects", got, r.hub.count("resolve"))
		}
	})
}

func TestNoSecretInErrorsOrLog(t *testing.T) {
	token := "hf_CANARYtoken9f3a7c1d5b2e8a4c6d0b1"
	secrets := []string{token, canarySig, "CANARY", testRepo, "model-x", "acme", testRev, "safetensors", "config.json", "127.0.0.1", "http://", "Bearer"}
	data := fill(14, 100_000)
	files := map[string][]byte{"model.safetensors": data, "config.json": []byte("{}")}
	codeWord := regexp.MustCompile(`^[a-z_]+$`)
	check := func(t *testing.T, r *rig, err error, wantStatusLine bool) {
		t.Helper()
		got := r.logs.String()
		if !strings.Contains(got, "finished: ") || wantStatusLine && !strings.Contains(got, ": status ") {
			t.Errorf("the log lacks the lines it should have: %q", got)
		}
		if err != nil {
			codeOf(t, err) // a *dlError
			if !codeWord.MatchString(err.Error()) {
				t.Errorf("the error is more than a code: %q", err)
			}
		}
		for _, s := range secrets {
			if strings.Contains(got, s) || err != nil && strings.Contains(err.Error(), s) {
				t.Errorf("a secret %q reached the log or the error: %q %v", s, got, err)
			}
		}
	}
	t.Run("a download through a signed address", func(t *testing.T) {
		r := newRig(t, files, "model.safetensors")
		err := r.fetch(token, "config.json", "model.safetensors")
		if err != nil {
			t.Fatal(err)
		}
		check(t, r, nil, true)
	})
	t.Run("a failing answer whose body holds the secrets", func(t *testing.T) {
		r := newRig(t, files, "model.safetensors")
		r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
			if stage != "cdn" {
				return false
			}
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "boom %s %s %s", token, canarySig, req.URL.String())
			return true
		}
		err := r.fetch(token, "model.safetensors")
		if c := codeOf(t, err); c != "network" {
			t.Errorf("code %s", c)
		}
		check(t, r, err, true)
	})
	t.Run("a refusal on the tree", func(t *testing.T) {
		r := newRig(t, files, "model.safetensors")
		r.hub.onTree = func(w http.ResponseWriter, req *http.Request) bool {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, `{"error":"token %s refused for %s"}`, token, testRepo)
			return true
		}
		err := r.fetch(token, "model.safetensors")
		if c := codeOf(t, err); c != "hf_unauthorized" {
			t.Errorf("code %s", c)
		}
		check(t, r, err, false) // the tree call logs only the final line
	})
}

// ---- stop, stall, parallel ----

func TestCancelKeepsTheIncompleteFile(t *testing.T) {
	data := fill(15, 600_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "cdn" {
			return false
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(d)))
		w.Write(d[:100_000])
		w.(http.Flusher).Flush()
		select { // blocks mid body
		case <-req.Context().Done():
		case <-r.hub.release:
		}
		return true
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errc := make(chan error, 1)
	go func() { errc <- r.h.fetch(ctx, r.root, r.job("", "model.safetensors"), r.p) }()
	for deadline := time.Now().Add(5 * time.Second); r.p.done.Load() < 100_000; {
		if time.Now().After(deadline) {
			t.Fatal("the first bytes never arrived")
		}
		time.Sleep(5 * time.Millisecond)
	}
	start := time.Now()
	cancel()
	err := <-errc
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("cancel took %v", took)
	}
	if c := codeOf(t, err); c != "cancelled" {
		t.Errorf("code %s", c)
	}
	if fi, err := os.Stat(r.blob(sha256hex(data)) + ".incomplete"); err != nil || fi.Size() != 100_000 {
		t.Errorf("the part file must stay: %v", err)
	}
	if exists(r.blob(sha256hex(data))) {
		t.Error("a cancelled download made a blob")
	}
}

func TestStalledStreamIsCutByTheIdleCheck(t *testing.T) {
	data := fill(16, 100_000)
	r := newRig(t, map[string][]byte{"model.safetensors": data}, "model.safetensors")
	r.h.idle = 50 * time.Millisecond
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "cdn" {
			return false
		}
		w.Header().Set("Content-Length", strconv.Itoa(len(d)))
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush() // the headers, and then nothing
		select {
		case <-req.Context().Done():
		case <-r.hub.release:
		}
		return true
	}
	start := time.Now()
	err := r.fetch("", "model.safetensors")
	if c := codeOf(t, err); c != "network" || r.hub.count("cdn") != 3 {
		t.Errorf("code %s after %d tries, want network after 3 with no byte", c, r.hub.count("cdn"))
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("took %v", took)
	}
}

func TestFirstErrorCancelsTheOthersAndIsTheOneReturned(t *testing.T) {
	files := map[string][]byte{"a.bin": fill(17, 1000), "b.bin": fill(18, 1000), "c.bin": fill(19, 1000)}
	r := newRig(t, files, "a.bin", "b.bin", "c.bin")
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "resolve" {
			return false
		}
		if path == "a.bin" {
			w.WriteHeader(http.StatusNotFound)
			return true
		}
		select { // the others wait until they are cancelled
		case <-req.Context().Done():
		case <-r.hub.release:
		}
		return true
	}
	start := time.Now()
	if c := codeOf(t, r.fetch("", "a.bin", "b.bin", "c.bin")); c != "hf_not_found" {
		t.Errorf("code %s, want the first error, hf_not_found", c)
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("the other files were not stopped: %v", took)
	}
}

func TestFilesGoInParallelUpToFour(t *testing.T) {
	files := map[string][]byte{}
	var names []string
	for i := range 6 {
		n := fmt.Sprintf("f%d.bin", i)
		files[n] = fill(uint64(20+i), 3000)
		names = append(names, n)
	}
	r := newRig(t, files, names...)
	var cur, peak atomic.Int32
	var open sync.Once
	gate := make(chan struct{})
	r.hub.onFile = func(w http.ResponseWriter, req *http.Request, stage, path string, d []byte) bool {
		if stage != "cdn" {
			return false
		}
		n := cur.Add(1)
		defer cur.Add(-1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		if n >= parallelFiles {
			open.Do(func() { close(gate) })
		}
		select {
		case <-gate:
		case <-time.After(3 * time.Second):
		}
		return false
	}
	if err := r.fetch("", names...); err != nil {
		t.Fatal(err)
	}
	if peak.Load() != parallelFiles {
		t.Errorf("at most %d files at once, want %d", peak.Load(), parallelFiles)
	}
	if r.p.filesDone.Load() != 6 {
		t.Errorf("files done %d", r.p.filesDone.Load())
	}
}

// ---- small pieces ----

func TestSafeRel(t *testing.T) {
	for p, want := range map[string]bool{
		"..":                           false,
		"../x":                         false,
		"a/../b":                       false,
		"/x":                           false,
		"a//b":                         false,
		"a/":                           false,
		"":                             false,
		`a\b`:                          false,
		"a b":                          false,
		strings.Repeat("a", 201):       false,
		strings.Repeat("a", 200):       true,
		"a/b.safetensors":              true,
		"config.json":                  true,
		"a..b/c":                       true,
		"model-00001-of-2.safetensors": true,
	} {
		if got := safeRel(p); got != want {
			t.Errorf("safeRel(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestLocalCode(t *testing.T) {
	full := &os.PathError{Op: "write", Path: "x", Err: syscall.ENOSPC}
	other := &os.PathError{Op: "open", Path: "x", Err: os.ErrPermission}
	for _, c := range []struct {
		err  error
		want string
	}{{full, "disk_short"}, {fmt.Errorf("wrapped: %w", full), "disk_short"}, {other, "io_error"}, {errors.New("boom"), "io_error"}} {
		if got := localCode(c.err); got != c.want {
			t.Errorf("localCode(%v) = %s, want %s", c.err, got, c.want)
		}
	}
}

func TestModelDir(t *testing.T) {
	if got := modelDir("acme/model-x"); got != "models--acme--model-x" {
		t.Errorf("%s", got)
	}
}

func TestDockerfileCopiesTheCABundle(t *testing.T) {
	b, err := os.ReadFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	const want = "COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt"
	i, u := strings.Index(s, want), strings.Index(s, "\nUSER ")
	if i < 0 || u < i {
		t.Errorf("the runtime image needs the CA bundle (the agent speaks HTTPS to the hub), before USER:\n%s", s)
	}
	if !strings.Contains(s, "USER 65532:65532") {
		t.Error("the image keeps its numeric user")
	}
}
