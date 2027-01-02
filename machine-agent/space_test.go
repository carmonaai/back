package main

// Tests of the room check: the memory a model needs, the free disk, and the deletion of the model that was used least recently.
// The readings of free disk and of memory are replaced, so no test fills a disk or needs a big machine. Every repository name
// here is made up.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// savedModel makes the folder of a downloaded model in the cache `root`: one blob of n bytes and, unless stamp is zero, a
// .carmona-used whose mtime is stamp.
func savedModel(t *testing.T, root, repo string, n int, stamp time.Time) string {
	t.Helper()
	dir := filepath.Join(root, "hub", modelDir(repo))
	if err := os.MkdirAll(filepath.Join(dir, "blobs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "blobs", "b0"), make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
	if !stamp.IsZero() {
		p := filepath.Join(dir, usedStamp)
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func chtimes(t *testing.T, path string, at time.Time) {
	t.Helper()
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatal(err)
	}
}

// spaceRig is an agent whose free disk is `base` plus the bytes of the model folders of `sizes` that are gone.
type spaceRig struct {
	t     *testing.T
	a     *Agent
	rec   *dlRecord
	logs  *syncBuf
	sizes map[string]uint64
	base  uint64
}

func newSpace(t *testing.T) *spaceRig {
	t.Helper()
	a := newTestAgent(newFake())
	a.cacheDir = t.TempDir()
	s := &spaceRig{t: t, a: a, rec: &dlRecord{repo: testRepo}, logs: &syncBuf{}, sizes: map[string]uint64{}}
	a.free = func(string) (uint64, error) {
		free := s.base
		for dir, n := range s.sizes {
			if !exists(dir) {
				free += n
			}
		}
		return free, nil
	}
	a.mem = func() (uint64, error) { return 0, errors.New("no reading") }
	return s
}

func (s *spaceRig) model(repo string, n int, stamp time.Time) string {
	dir := savedModel(s.t, s.a.cacheDir, repo, n, stamp)
	s.sizes[dir] = uint64(n)
	return dir
}

// room runs the check of a download of testRepo that still has `need` bytes to fetch and `memory` bytes of memory to ask for.
func (s *spaceRig) room(ctx context.Context, memory, need int64) *dlError {
	say := func(f string, v ...any) { fmt.Fprintf(s.logs, f+"\n", v...) }
	return s.a.room(ctx, s.rec, memory, say)(need)
}

func want(need int64) uint64 { return uint64(need) + diskMargin }

func codeIs(e *dlError) string {
	if e == nil {
		return "<nil>"
	}
	return e.code
}

func TestEnoughSpaceRemovesNothing(t *testing.T) {
	s := newSpace(t)
	old := s.model("old/one", 1000, time.Now().Add(-48*time.Hour))
	s.base = want(5000) // exactly enough
	if e := s.room(context.Background(), 0, 5000); e != nil {
		t.Fatalf("room: %s", codeIs(e))
	}
	if !exists(old) || s.logs.String() != "" || s.rec.needBytes != 0 || s.rec.freeBytes != 0 {
		t.Errorf("an old model was touched, or a number was set: %q %d %d", s.logs.String(), s.rec.needBytes, s.rec.freeBytes)
	}
}

func TestShortSpaceRemovesTheOldestUnusedModelFirst(t *testing.T) {
	s := newSpace(t)
	now := time.Now()
	oldest := s.model("aa/oldest", 4000, now.Add(-72*time.Hour))
	middle := s.model("bb/middle", 3000, now.Add(-48*time.Hour))
	newest := s.model("cc/newest", 2000, now.Add(-24*time.Hour))
	// The stamp decides, not the folder: the oldest model's folder is the newest by its own time.
	chtimes(t, oldest, now)
	chtimes(t, middle, now.Add(-100*time.Hour))
	chtimes(t, newest, now.Add(-100*time.Hour))
	s.base = want(1000) - 5000 // one model (4000) is not enough, two (7000) are
	if e := s.room(context.Background(), 0, 1000); e != nil {
		t.Fatalf("room: %s", codeIs(e))
	}
	if exists(oldest) || exists(middle) || !exists(newest) {
		t.Errorf("oldest present %v, middle present %v, newest present %v; want gone, gone, present", exists(oldest), exists(middle), exists(newest))
	}
	if got := s.logs.String(); got != "removed 2 old models\n" {
		t.Errorf("log %q", got)
	}
}

func TestAModelWithoutAStampIsAsOldAsItsFolder(t *testing.T) {
	for _, c := range []struct {
		name   string
		folder time.Duration // age of the folder with no stamp; the stamped model's stamp is 72 hours old
		gone   string
	}{{"bare folder newer", 24 * time.Hour, "stamped"}, {"bare folder older", 100 * time.Hour, "bare"}} {
		t.Run(c.name, func(t *testing.T) {
			s := newSpace(t)
			now := time.Now()
			dirs := map[string]string{
				"stamped": s.model("aa/stamped", 4000, now.Add(-72*time.Hour)),
				"bare":    s.model("bb/bare", 4000, time.Time{}),
			}
			chtimes(t, dirs["bare"], now.Add(-c.folder))
			s.base = want(1000) - 3000 // one model is enough
			if e := s.room(context.Background(), 0, 1000); e != nil {
				t.Fatalf("room: %s", codeIs(e))
			}
			for name, dir := range dirs {
				if exists(dir) == (name == c.gone) {
					t.Errorf("%s present %v, want %v", name, exists(dir), name != c.gone)
				}
			}
		})
	}
}

func TestTheModelBeingDownloadedIsNeverRemoved(t *testing.T) {
	s := newSpace(t)
	now := time.Now()
	own := s.model(testRepo, 5000, now.Add(-72*time.Hour)) // the oldest, and the one being fetched
	other := s.model("bb/other", 3000, now.Add(-24*time.Hour))
	s.base = want(1000) - 2000 // the other model alone is enough; the own one would be too, if it were a candidate
	if e := s.room(context.Background(), 0, 1000); e != nil {
		t.Fatalf("room: %s", codeIs(e))
	}
	if !exists(own) || exists(other) {
		t.Errorf("own present %v, other present %v; want present, gone", exists(own), exists(other))
	}
}

func TestNoRepositoryOfTheDownloadIsRemoved(t *testing.T) {
	s := newSpace(t)
	now := time.Now()
	further := s.model(sideRepo, 5000, now.Add(-72*time.Hour)) // the oldest, and a further repository of the download
	other := s.model("bb/other", 3000, now.Add(-24*time.Hour))
	s.rec.also = []string{sideRepo}
	s.base = want(1000) - 2000
	if e := s.room(context.Background(), 0, 1000); e != nil {
		t.Fatalf("room: %s", codeIs(e))
	}
	if !exists(further) || exists(other) {
		t.Errorf("further present %v, other present %v; want present, gone", exists(further), exists(other))
	}
}

// serving puts an engine's container on the rig's Docker; repo "" is one that an older agent started.
func (s *spaceRig) serving(state, repo string) *fakeDocker {
	f := s.a.docker.(*fakeDocker)
	f.ctr = &Container{ID: "e1", State: state, Repo: repo}
	return f
}

func TestTheServedModelIsNeverRemoved(t *testing.T) {
	for _, state := range []string{"running", "exited", "removing"} {
		t.Run(state, func(t *testing.T) {
			s := newSpace(t)
			now := time.Now()
			served := s.model("org/served", 5000, now.Add(-72*time.Hour)) // the oldest
			other := s.model("bb/other", 3000, now.Add(-24*time.Hour))
			s.serving(state, "org/served")
			s.base = want(1000) - 2000
			if e := s.room(context.Background(), 0, 1000); e != nil {
				t.Fatalf("room: %s", codeIs(e))
			}
			if !exists(served) || exists(other) {
				t.Errorf("served present %v, other present %v; want present, gone", exists(served), exists(other))
			}
		})
	}
}

func TestWhenOnlyTheServedModelCouldMakeRoomNothingIsRemoved(t *testing.T) {
	s := newSpace(t)
	now := time.Now()
	served := s.model("org/served", 5000, now.Add(-72*time.Hour))
	other := s.model("bb/other", 1000, now.Add(-24*time.Hour))
	s.serving("running", "org/served")
	s.base = want(1000) - 3000 // the other model gives 1000; the two would give 6000
	if e := s.room(context.Background(), 0, 1000); codeIs(e) != "disk_short" {
		t.Fatalf("room: %s, want disk_short", codeIs(e))
	}
	if !exists(served) || !exists(other) || s.rec.needBytes != int64(want(1000)) || s.rec.freeBytes != int64(s.base) {
		t.Errorf("served present %v, other present %v, needBytes %d, freeBytes %d", exists(served), exists(other), s.rec.needBytes, s.rec.freeBytes)
	}
}

func TestAnUnknownServedModelProtectsEveryModel(t *testing.T) {
	for name, setup := range map[string]func(*spaceRig){
		"an engine without the label": func(s *spaceRig) { s.serving("running", "") },
		"Docker does not answer":      func(s *spaceRig) { s.serving("running", "org/served").findErr = errors.New("gone") },
	} {
		t.Run(name, func(t *testing.T) {
			s := newSpace(t)
			other := s.model("bb/other", 3000, time.Now().Add(-24*time.Hour))
			setup(s)
			s.base = want(1000) - 2000
			if e := s.room(context.Background(), 0, 1000); codeIs(e) != "disk_short" {
				t.Fatalf("room: %s, want disk_short", codeIs(e))
			}
			if !exists(other) {
				t.Error("a model was removed although the served one is not known")
			}
		})
	}
}

func TestWhenItCannotFitNothingIsRemoved(t *testing.T) {
	s := newSpace(t)
	now := time.Now()
	one := s.model("aa/one", 1000, now.Add(-72*time.Hour))
	two := s.model("bb/two", 2000, now.Add(-48*time.Hour))
	s.base = want(1000) - 10000 // all the old models together give 3000
	if e := s.room(context.Background(), 0, 1000); codeIs(e) != "disk_short" {
		t.Fatalf("room: %s, want disk_short", codeIs(e))
	}
	if !exists(one) || !exists(two) || s.logs.String() != "" {
		t.Errorf("a model was removed or logged: %v %v %q", exists(one), exists(two), s.logs.String())
	}
	if s.rec.needBytes != int64(want(1000)) || s.rec.freeBytes != int64(s.base) {
		t.Errorf("needBytes %d freeBytes %d, want %d and %d", s.rec.needBytes, s.rec.freeBytes, want(1000), s.base)
	}
}

func TestOnlyModelFoldersAreCandidates(t *testing.T) {
	s := newSpace(t)
	hub := filepath.Join(s.a.cacheDir, "hub")
	longAgo := time.Now().Add(-1000 * time.Hour) // older than the candidate, so a wrong match would be deleted first
	var strays []string
	for _, name := range []string{".locks", "datasets--aa--bb", "models--noseparator"} {
		dir := filepath.Join(hub, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "x"), make([]byte, 9000), 0o644); err != nil {
			t.Fatal(err)
		}
		chtimes(t, dir, longAgo)
		strays = append(strays, dir)
	}
	file := filepath.Join(hub, "models--ff--file") // a file with a model folder's name
	if err := os.WriteFile(file, make([]byte, 9000), 0o644); err != nil {
		t.Fatal(err)
	}
	chtimes(t, file, longAgo)
	outside := t.TempDir() // a link with a model folder's name: it is never followed and never removed
	if err := os.WriteFile(filepath.Join(outside, "x"), make([]byte, 9000), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(hub, "models--gg--link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	strays = append(strays, file, link, filepath.Join(outside, "x"))
	candidate := s.model("old/one", 4000, time.Now().Add(-48*time.Hour))
	s.base = want(100) - 3000
	if e := s.room(context.Background(), 0, 100); e != nil {
		t.Fatalf("room: %s", codeIs(e))
	}
	if exists(candidate) {
		t.Error("the model folder was not removed")
	}
	for _, p := range strays {
		if !exists(p) {
			t.Errorf("%s was removed", filepath.Base(p))
		}
	}
}

func TestACancelDuringTheDeletionStopsAfterTheCurrentFolder(t *testing.T) {
	s := newSpace(t)
	now := time.Now()
	first := s.model("aa/first", 1000, now.Add(-72*time.Hour))
	second := s.model("bb/second", 1000, now.Add(-48*time.Hour))
	s.base = want(1000) - 1500 // together they fit, one is not enough
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reads, inner := 0, s.a.free
	s.a.free = func(dir string) (uint64, error) { // the second reading is the one after the first deletion
		if reads++; reads == 2 {
			cancel()
		}
		return inner(dir)
	}
	if e := s.room(ctx, 0, 1000); codeIs(e) != "cancelled" {
		t.Fatalf("room: %s, want cancelled", codeIs(e))
	}
	if exists(first) || !exists(second) {
		t.Errorf("first present %v, second present %v; want gone, present", exists(first), exists(second))
	}
}

func TestAFailingFreeReadingIsAnIoError(t *testing.T) {
	boom := errors.New("no reading")
	t.Run("before any deletion", func(t *testing.T) {
		s := newSpace(t)
		old := s.model("aa/old", 1000, time.Now().Add(-72*time.Hour))
		s.a.free = func(string) (uint64, error) { return 0, boom }
		if e := s.room(context.Background(), 0, 1000); codeIs(e) != "io_error" {
			t.Fatalf("room: %s, want io_error", codeIs(e))
		}
		if !exists(old) || s.rec.needBytes != 0 || s.rec.freeBytes != 0 {
			t.Errorf("old model present %v, needBytes %d, freeBytes %d; want present, 0, 0", exists(old), s.rec.needBytes, s.rec.freeBytes)
		}
	})
	t.Run("after a deletion", func(t *testing.T) {
		s := newSpace(t)
		now := time.Now()
		first := s.model("aa/first", 1000, now.Add(-72*time.Hour))
		second := s.model("bb/second", 1000, now.Add(-48*time.Hour))
		s.base = want(1000) - 1500 // together they fit, one is not enough
		reads, inner := 0, s.a.free
		s.a.free = func(dir string) (uint64, error) { // the second reading is the one after the first deletion
			if reads++; reads == 2 {
				return 0, boom
			}
			return inner(dir)
		}
		if e := s.room(context.Background(), 0, 1000); codeIs(e) != "io_error" {
			t.Fatalf("room: %s, want io_error", codeIs(e))
		}
		if exists(first) || !exists(second) || s.rec.needBytes != 0 || s.rec.freeBytes != 0 {
			t.Errorf("first present %v, second present %v, needBytes %d, freeBytes %d; want gone, present, 0, 0", exists(first), exists(second), s.rec.needBytes, s.rec.freeBytes)
		}
	})
}

func TestMemoryShortFailsBeforeAnyRequest(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	d.a.mem = func() (uint64, error) { return 1 << 30, nil }
	d.a.free = func(string) (uint64, error) { return 1 << 40, nil }
	b, _ := json.Marshal(dlRequest{Repo: testRepo, Revision: testRev, Files: []string{"config.json"}, MemoryBytes: 2 << 30})
	code, body := d.put("d1", string(b))
	wantCall(t, "put", code, body, 202, `{"id":"d1","phase":"CHECKING"}`)
	s := d.waitPhase("d1", "FAILED")
	if s.Error == nil || *s.Error != "memory_short" || s.NeedBytes != 2<<30 || s.FreeBytes != 1<<30 {
		t.Errorf("failed with %+v", s)
	}
	if n := d.hub.count("resolve") + d.hub.count("cdn"); n != 0 {
		t.Errorf("%d requests for a file after a memory refusal", n)
	}
}

func TestMemoryEqualToTheNeedFits(t *testing.T) {
	s := newSpace(t)
	s.base = want(0)
	s.a.mem = func() (uint64, error) { return 8 << 30, nil }
	if e := s.room(context.Background(), 8<<30, 0); e != nil {
		t.Errorf("exactly enough memory: %s", codeIs(e))
	}
	if e := s.room(context.Background(), 8<<30+1, 0); codeIs(e) != "memory_short" {
		t.Errorf("one byte short: %s", codeIs(e))
	}
}

func TestMemoryUnknownDoesNotBlock(t *testing.T) {
	s := newSpace(t) // mem fails
	s.base = want(0)
	if e := s.room(context.Background(), 1<<40, 0); e != nil {
		t.Fatalf("room: %s", codeIs(e))
	}
	if got := s.logs.String(); got != "memory unknown\n" {
		t.Errorf("log %q", got)
	}
}

func TestNoMemoryAskedMeansNoMemoryCheck(t *testing.T) {
	s := newSpace(t)
	s.base = want(0)
	s.a.mem = func() (uint64, error) { return 0, nil } // nothing available; but nothing was asked for
	if e := s.room(context.Background(), 0, 0); e != nil {
		t.Errorf("room: %s", codeIs(e))
	}
}

func TestPartFilesAreNotCountedTwice(t *testing.T) {
	files := threeFiles()
	total := int64(len(files["config.json"]) + len(files["model.safetensors"]) + len(files["sub/dir/tokenizer.model"]))
	for _, n := range []int{0, 250_000} {
		r := newRig(t, files, "model.safetensors")
		if n > 0 {
			r.part(files["model.safetensors"], n)
		}
		got := int64(-1)
		j := r.job("", "config.json", "model.safetensors", "sub/dir/tokenizer.model")
		j.check = func(need int64) *dlError { got = need; return nil }
		if err := r.h.fetch(context.Background(), r.root, j, r.p); err != nil {
			t.Fatal(err)
		}
		if got != total-int64(n) {
			t.Errorf("a part file of %d bytes: need %d, want %d", n, got, total-int64(n))
		}
	}
}

func TestSameContentIsCountedOnce(t *testing.T) {
	data := fill(40, 50_000)
	r := newRig(t, map[string][]byte{"a.bin": data, "sub/b.bin": data}, "a.bin", "sub/b.bin")
	got := int64(-1)
	j := r.job("", "a.bin", "sub/b.bin")
	j.check = func(need int64) *dlError { got = need; return nil }
	if err := r.h.fetch(context.Background(), r.root, j, r.p); err != nil {
		t.Fatal(err)
	}
	if got != 50_000 {
		t.Errorf("two paths with one content: need %d, want 50000", got)
	}
}

func TestACheckRefusalStopsTheFetchBeforeTheFirstRequest(t *testing.T) {
	r := newRig(t, threeFiles(), "model.safetensors")
	j := r.job("", "config.json")
	j.check = func(int64) *dlError { return &dlError{"disk_short"} }
	err := r.h.fetch(context.Background(), r.root, j, r.p)
	if got := codeOf(t, err); got != "disk_short" {
		t.Errorf("code %s", got)
	}
	if n := r.hub.count("resolve") + r.hub.count("cdn"); n != 0 || r.p.reported() != dlChecking {
		t.Errorf("%d file requests, phase %s", n, r.p.reported())
	}
}

func TestUsedStampIsTouchedAtDoneAndAtEngineCreate(t *testing.T) {
	d := newDL(t, threeFiles(), "model.safetensors")
	stamp := filepath.Join(d.dir(), usedStamp)
	age := func() time.Duration {
		fi, err := os.Stat(stamp)
		if err != nil {
			return 100 * 24 * time.Hour
		}
		return time.Since(fi.ModTime())
	}
	d.put("d1", dlBody("", "config.json"))
	d.waitPhase("d1", "DONE")
	if age() > time.Minute {
		t.Fatal("no fresh stamp after a download that reached DONE")
	}
	old := time.Now().Add(-48 * time.Hour)
	chtimes(t, stamp, old)
	d.put("d2", dlBody("", "config.json")) // the model is complete in the cache: DONE with no hub call, and still a use
	d.waitPhase("d2", "DONE")
	if age() > time.Minute {
		t.Error("the stamp was not refreshed by a download that found the model in the cache")
	}
	chtimes(t, stamp, old)
	var seen atomic.Int64 // the stamp's mtime at the moment the engine is created
	d.f.onCreate = func() {
		if fi, err := os.Stat(stamp); err == nil {
			seen.Store(fi.ModTime().UnixNano())
		}
	}
	args := goodArgs()
	args[0] = testRepo
	if code, body := putEngine(d.a, "e1", args); code != 202 {
		t.Fatalf("engine put: %d %s", code, body)
	}
	waitPhase(t, d.a, "e1", "RUNNING")
	if at := seen.Load(); at == 0 || time.Since(time.Unix(0, at)) > time.Minute {
		t.Error("the stamp was not refreshed before the engine was created")
	}
}

// The full disk and the eviction are proven here and nowhere else: no walk fills a real disk.
func TestFullDiskAndEvictionThroughTheRoutes(t *testing.T) {
	files := threeFiles()
	need := int64(len(files["config.json"]) + len(files["model.safetensors"]) + len(files["sub/dir/tokenizer.model"]))
	body := dlBody("", "config.json", "model.safetensors", "sub/dir/tokenizer.model")
	t.Run("nothing can make it fit", func(t *testing.T) {
		d := newDL(t, files, "model.safetensors")
		old := savedModel(t, d.root, "old/model", 5000, time.Now().Add(-48*time.Hour))
		d.a.free = func(string) (uint64, error) { return 1 << 20, nil } // a nearly full disk, whatever is removed
		if code, b := d.put("d1", body); code != 202 {
			t.Fatalf("put: %d %s", code, b)
		}
		s := d.waitPhase("d1", "FAILED")
		if s.Error == nil || *s.Error != "disk_short" || s.NeedBytes != int64(want(need)) || s.FreeBytes != 1<<20 {
			t.Errorf("failed with %+v, want disk_short, %d needed, %d free", s, want(need), 1<<20)
		}
		if !exists(old) || d.hub.count("resolve")+d.hub.count("cdn") != 0 {
			t.Errorf("old model present %v, or a file was requested", exists(old))
		}
	})
	t.Run("removing the oldest unused model is enough", func(t *testing.T) {
		d := newDL(t, files, "model.safetensors")
		now := time.Now()
		oldest := savedModel(t, d.root, "old/one", 5000, now.Add(-72*time.Hour))
		newer := savedModel(t, d.root, "new/two", 7000, now.Add(-24*time.Hour))
		d.a.free = func(string) (uint64, error) {
			free := want(need) - 3000
			if !exists(oldest) {
				free += 5000
			}
			if !exists(newer) {
				free += 7000
			}
			return free, nil
		}
		if code, b := d.put("d1", body); code != 202 {
			t.Fatalf("put: %d %s", code, b)
		}
		s := d.waitPhase("d1", "DONE")
		if s.Error != nil || s.NeedBytes != 0 || s.FreeBytes != 0 {
			t.Errorf("done with %+v", s)
		}
		if exists(oldest) || !exists(newer) {
			t.Errorf("oldest present %v, newer present %v; want gone, present", exists(oldest), exists(newer))
		}
		d.mustRead(filepath.Join(d.dir(), "snapshots", testRev, "config.json"), files["config.json"])
	})
}

func TestMeminfoParse(t *testing.T) {
	text := "MemTotal:       32000000 kB\nMemFree:         1000000 kB\nMemAvailable:   16384000 kB\nBuffers:            1 kB\n"
	if got, err := parseMeminfo(text, "MemAvailable"); err != nil || got != 16_777_216_000 {
		t.Errorf("got %d, %v, want 16777216000", got, err)
	}
	for _, bad := range []string{"", "MemTotal: 1 kB\n", "MemAvailable: lots kB\n", "MemAvailable: 5 MB\n", "MemAvailable:\n", "MemAvailable: -1 kB\n"} {
		if _, err := parseMeminfo(bad, "MemAvailable"); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestFreeBytesOnTheTempDir(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the agent reads free space and memory on Linux only")
	}
	if n, err := freeBytes(t.TempDir()); err != nil || n == 0 {
		t.Errorf("free bytes %d, %v", n, err)
	}
	if _, err := freeBytes(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("a folder that does not exist has no free space")
	}
	if n, err := memAvailable(); err != nil || n == 0 {
		t.Errorf("memory available %d, %v", n, err)
	}
}
