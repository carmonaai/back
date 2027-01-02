package main

// Room on the machine before the first byte of a download: the memory the model asks for, the disk it will fill and, when the
// disk is short, the deletion of whole old models, the one unused for the longest first. A model is "used" when its download
// reached DONE or an engine was created for it: both write the stamp .carmona-used in its folder.
//
// What may reach a log: counts and codes. Never a repository name (the name of a model folder is one), a path or a size per model.

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	diskMargin = 1 << 30         // room for the engine's own files and its compile cache; a guess, measured live in MS-16
	usedStamp  = ".carmona-used" // an empty file in a model's folder; its mtime is the last download or engine start of the model
)

// modelFolderRe is a folder of the cache that holds a model: models--org--name. Nothing else in the cache is ever removed.
var modelFolderRe = regexp.MustCompile(`^models--[^/]+--[^/]+$`)

// totalMemory is the MemTotal line of /proc/meminfo, or the container's own limit (memory.max of its cgroup) when that is smaller. "max" and no
// file are no limit.
// ponytail: cgroup v2 only; on a cgroup v1 host the container's limit is not seen and the machine's memory is answered.
func totalMemory(meminfo, limit string) (uint64, error) {
	total, err := parseMeminfo(meminfo, "MemTotal")
	if err != nil {
		return 0, err
	}
	if n, err := strconv.ParseUint(strings.TrimSpace(limit), 10, 64); err == nil {
		total = min(total, n)
	}
	return total, nil
}

// cpuMax is the text of cpu.max at the root of the agent container's cgroup (cgroup v2), "" when there is no such file: cgroup v1, Windows, a plain
// host.
func cpuMax() string {
	b, _ := os.ReadFile("/sys/fs/cgroup/cpu.max")
	return string(b)
}

// usableCores is n, or the CPUs of the quota in cpu.max ("<quota> <period>") when that is fewer: rounded down, so that one thread per core never
// asks for more than the quota, and at least 1. "max", no file and a text that does not read are no limit.
// ponytail: beside what the Go runtime counts, only the root's limit is read (cgroup v2); one on a level between the two is not seen.
func usableCores(limit string, n int) int {
	f := strings.Fields(limit)
	if len(f) != 2 {
		return n
	}
	quota, qerr := strconv.ParseUint(f[0], 10, 64)
	period, perr := strconv.ParseUint(f[1], 10, 64)
	if qerr != nil || perr != nil || period == 0 {
		return n
	}
	return int(max(1, min(quota/period, uint64(n))))
}

// parseMeminfo is the line of /proc/meminfo with this name (kB), in bytes.
func parseMeminfo(text, name string) (uint64, error) {
	for _, line := range strings.Split(text, "\n") {
		if f := strings.Fields(line); len(f) == 3 && f[0] == name+":" && f[2] == "kB" {
			if kb, err := strconv.ParseUint(f[1], 10, 64); err == nil {
				return kb * 1024, nil
			}
		}
	}
	return 0, errors.New("no " + name + " line")
}

// touchUsed stamps the model of repo as used now. A repository with no folder in the cache gets no stamp, and a stamp that
// cannot be written changes nothing but the order of the deletion (the folder's own time stands in for it).
func (a *Agent) touchUsed(repo string) {
	p := filepath.Join(a.cacheDir, "hub", modelDir(repo), usedStamp)
	now := time.Now()
	if os.Chtimes(p, now, now) != nil {
		os.WriteFile(p, nil, 0o644)
	}
}

type oldModel struct {
	dir  string
	size int64 // bytes of its blobs
	used time.Time
}

// oldModels lists the model folders of the cache, the one unused for the longest first: by the stamp's time, by the folder's own
// time when it has no stamp. A link or a file with such a name is not a folder and is left alone.
func (a *Agent) oldModels() []oldModel {
	hub := filepath.Join(a.cacheDir, "hub")
	rows, _ := os.ReadDir(hub)
	var out []oldModel
	for _, e := range rows {
		if !e.IsDir() || !modelFolderRe.MatchString(e.Name()) {
			continue
		}
		m := oldModel{dir: filepath.Join(hub, e.Name())}
		if fi, err := os.Stat(filepath.Join(m.dir, usedStamp)); err == nil {
			m.used = fi.ModTime()
		} else if fi, err := e.Info(); err == nil {
			m.used = fi.ModTime()
		}
		filepath.WalkDir(filepath.Join(m.dir, "blobs"), func(_ string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				if fi, err := d.Info(); err == nil {
					m.size += fi.Size()
				}
			}
			return nil
		})
		out = append(out, m)
	}
	slices.SortFunc(out, func(x, y oldModel) int { return cmp.Or(x.used.Compare(y.used), cmp.Compare(x.dir, y.dir)) })
	return out
}

// servedDir is the model folder of the engine e, "" with no engine. known is false for an engine that says no model (a
// container that an older agent started has no label): any folder may then be the served one.
func servedDir(e *engine) (dir string, known bool) {
	switch {
	case e == nil:
		return "", true
	case e.repo == "":
		return "", false
	}
	return modelDir(e.repo), true
}

// cachedModel is one model of the cache as GET /v1/status says it.
type cachedModel struct {
	Repo  string `json:"repo"`
	Bytes int64  `json:"bytes"` // the part files too
	InUse bool   `json:"inUse"`
}

// cached lists the models of the cache, the one unused for the longest first. In use: the model of the engine e, and those in
// the folders loading (of a download that has not ended, none with none).
func (a *Agent) cached(e *engine, loading []string) []cachedModel {
	served, known := servedDir(e)
	out := []cachedModel{}
	for _, m := range a.oldModels() {
		dir := filepath.Base(m.dir)
		repo := strings.Replace(strings.TrimPrefix(dir, "models--"), "--", "/", 1)
		out = append(out, cachedModel{repo, m.size, !known || dir == served || slices.Contains(loading, dir)})
	}
	return out
}

// room is the dlJob.check of one download: it is given the bytes still to fetch and answers nil, or the error that ends the
// download before any byte moves, with needBytes and freeBytes of the record set for disk_short and memory_short. memory is
// the memory the backend said the model needs (0: no number, no check).
//
// The disk must hold what is still to fetch plus diskMargin. When it does not, whole old models are deleted, oldest first,
// until it does; but only if all of them together could make it fit, so a download that cannot fit deletes nothing.
// Never a candidate: a repository of the download itself, and the model of the engine that may run beside it. When nothing says
// which that is (Docker does not answer, or a container with no label), no model is removed.
func (a *Agent) room(ctx context.Context, rec *dlRecord, memory int64, say func(string, ...any)) func(int64) *dlError {
	short := func(code string, need, free uint64) *dlError {
		a.mu.Lock()
		rec.needBytes, rec.freeBytes = int64(need), int64(free)
		a.mu.Unlock()
		return &dlError{code}
	}
	return func(need int64) *dlError {
		if memory > 0 {
			if have, err := a.mem(); err != nil { // an unknown memory does not block
				say("memory unknown")
			} else if have < uint64(memory) {
				return short("memory_short", uint64(memory), have)
			}
		}
		free, err := a.free(a.cacheDir)
		if err != nil {
			return &dlError{"io_error"}
		}
		goal := uint64(max(need, 0)) + diskMargin
		if free >= goal {
			return nil
		}
		a.mu.Lock()
		e, err := a.engine(ctx)
		a.mu.Unlock()
		var old []oldModel
		if served, known := servedDir(e); err == nil && known {
			mine := rec.dirs()
			old = slices.DeleteFunc(a.oldModels(), func(m oldModel) bool {
				dir := filepath.Base(m.dir)
				return dir == served || slices.Contains(mine, dir)
			})
		}
		reach := free
		for _, m := range old {
			reach += uint64(m.size)
		}
		if reach < goal {
			return short("disk_short", goal, free)
		}
		removed := 0
		defer func() {
			if removed > 0 {
				say("removed %d old models", removed)
			}
		}()
		for _, m := range old {
			if ctx.Err() != nil { // a removal cannot be undone: a cancel stops after the folder in hand
				return &dlError{"cancelled"}
			}
			if os.RemoveAll(m.dir) == nil {
				removed++
			} else {
				say("remove failed: io_error") // the next one is tried
			}
			if free, err = a.free(a.cacheDir); err != nil {
				return &dlError{"io_error"}
			}
			if free >= goal {
				return nil
			}
		}
		return short("disk_short", goal, free)
	}
}
