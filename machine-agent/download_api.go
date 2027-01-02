package main

// The download routes of the agent: PUT, GET and DELETE /v1/download/{id}. A download is its own resource: one transfer at a
// time, beside an engine only while its container runs, and no engine starts while one runs. The Hugging Face token travels
// in the body of the PUT, lives in the closure of the transfer's goroutine and nowhere else: not in the record, the engine's
// container, a log line, an answer or an error text. A body may also name an image of the allow list: the download is then
// DONE only when that image is on the machine too. A body may name further repositories: one download then fetches all of them,
// DONE comes after the last file of the last one, and the token is used for the picked repository only.

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const (
	dlFailed    = "FAILED"
	dlCancelled = "CANCELLED"

	offlineEnv = "HF_HUB_OFFLINE" // set by the agent when the model is in the cache; a request can never carry it (validate)
	speedRing  = 10               // samples of the done counter: with a tick of 1 s the speed is the average of 10 s
)

var tokenRe = regexp.MustCompile(`^hf_[A-Za-z0-9]{20,200}$`)

// dlAlso is a further repository of one download.
type dlAlso struct {
	Repo     string   `json:"repo"`
	Revision string   `json:"revision"`
	Files    []string `json:"files"`
}

// dlRequest is the body of PUT /v1/download/{id}.
type dlRequest struct {
	Repo        string   `json:"repo"`
	Revision    string   `json:"revision"`
	Files       []string `json:"files"`
	HFToken     string   `json:"hfToken"`
	MemoryBytes int64    `json:"memoryBytes"`
	Image       string   `json:"image,omitempty"` // of the allow list; the download is done only when it is on the machine too
	Also        []dlAlso `json:"also,omitempty"`  // further repositories fetched by the same download, without the token
}

func repoOK(repo string) bool { return len(repo) <= 200 && repoRe.MatchString(repo) }

// filesOK is the rule for the files of one repository: 1 to 512 safe names, none twice and no .py file, which is code that an
// engine could import: none is ever downloaded.
func filesOK(files []string) bool {
	seen := map[string]bool{}
	for _, f := range files {
		if !safeRel(f) || seen[f] || strings.HasSuffix(f, ".py") {
			return false
		}
		seen[f] = true
	}
	return len(files) >= 1 && len(files) <= 512
}

// check answers nil or the refusal of the first member that is wrong: the member's name for a value, never the value.
func (q dlRequest) check() *refusal {
	arg := func(flag string) *refusal { return &refusal{422, "argument_not_allowed", flag} }
	if !repoOK(q.Repo) {
		return arg("repo")
	}
	if !revRe.MatchString(q.Revision) {
		return arg("revision")
	}
	notFile := &refusal{422, "file_not_allowed", ""}
	if !filesOK(q.Files) {
		return notFile
	}
	if q.Also != nil { // absent is fine; [] is not
		if len(q.Also) < 1 || len(q.Also) > 4 {
			return arg("also")
		}
		// the picked repository may stand here again, at another commit
		seen := map[[2]string]bool{{q.Repo, q.Revision}: true}
		for _, r := range q.Also {
			at := [2]string{r.Repo, r.Revision}
			if !repoOK(r.Repo) || !revRe.MatchString(r.Revision) || seen[at] {
				return arg("also")
			}
			seen[at] = true
			if !filesOK(r.Files) {
				return notFile
			}
		}
	}
	if q.HFToken != "" && !tokenRe.MatchString(q.HFToken) {
		return arg("hfToken")
	}
	if q.MemoryBytes < 0 || q.MemoryBytes > 1<<50 {
		return arg("memoryBytes")
	}
	return nil
}

// hash is the identity of a download: the model, the revision, the set of files, the image and the further repositories, in any
// order. The token and the memory are not in it, so a retry with a new token is the same download.
func (q dlRequest) hash() string {
	also := slices.Clone(q.Also)
	for i := range also {
		also[i].Files = slices.Sorted(slices.Values(also[i].Files))
	}
	slices.SortFunc(also, func(x, y dlAlso) int {
		return cmp.Or(cmp.Compare(x.Repo, y.Repo), cmp.Compare(x.Revision, y.Revision))
	})
	b, _ := json.Marshal(struct {
		Repo     string   `json:"repo"`
		Revision string   `json:"revision"`
		Files    []string `json:"files"`
		Image    string   `json:"image,omitempty"`
		Also     []dlAlso `json:"also,omitempty"`
	}{q.Repo, q.Revision, slices.Sorted(slices.Values(q.Files)), q.Image, also})
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// dlRecord is the in-memory state of one download. It never holds the token. The fields up to cancelling are under a.mu.
type dlRecord struct {
	id, repo, body       string
	also                 []string    // the further repositories of the download
	phase, err           string      // phase is the last word only once it is terminal; while the transfer runs the answer reads prog
	needBytes, freeBytes int64       // filled when the error is disk_short or memory_short
	image                string      // the image the transfer has to pull; "" when none is named or it is on the machine
	fig                  pullFigures // of the last pull of image that has ended
	cancelling           bool
	prog                 *progress
	cancel               context.CancelFunc
	done                 chan struct{} // closed when the goroutine of the transfer has returned, after the phase is final
	bps                  atomic.Int64  // written by the sampler
}

// repos are the repositories of the download, the picked one first; one may stand here twice, at two commits.
func (d *dlRecord) repos() []string { return append([]string{d.repo}, d.also...) }

// dirs are their folders in the cache.
func (d *dlRecord) dirs() []string {
	dirs := d.repos()
	for i, repo := range dirs {
		dirs[i] = modelDir(repo)
	}
	return dirs
}

func terminal(phase string) bool { return phase == dlDone || phase == dlFailed || phase == dlCancelled }

// ownPull is the pull under way of the image d waits for (its own or the one at start), or nil. The caller holds a.mu.
func (a *Agent) ownPull(d *dlRecord) *pull {
	if a.pull != nil && a.pull.image == d.image {
		return a.pull
	}
	return nil
}

// shown is the phase an answer gives. The caller holds a.mu. A part file whose start is being re-hashed shows CHECKING
// (reported), so the backend sees a check and not a stall. With an image to pull, the files being done is not the end:
// DOWNLOADING while a layer is still to download, else CHECKING (Docker unpacks, which the backend counts as movement).
func (a *Agent) shown(d *dlRecord) string {
	if terminal(d.phase) {
		return d.phase
	}
	p := d.prog.reported()
	if p == dlDone && d.image != "" {
		if img := a.ownPull(d); img != nil && img.fig.left > 0 {
			return dlDownloading
		}
		return dlChecking
	}
	if p != "" {
		return p
	}
	return dlChecking
}

// decodeBody reads a request body of at most 64 KiB into v: one JSON object, no member v does not know. False after the 400.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err != nil || dec.Decode(v) != nil || dec.Decode(&struct{}{}) != io.EOF {
		reply(w, 400, refusal{code: "invalid_request"})
		return false
	}
	return true
}

func (a *Agent) putDownload(w http.ResponseWriter, r *http.Request, id string) {
	var q dlRequest
	if !decodeBody(w, r, &q) {
		return
	}
	if f := q.check(); f != nil {
		reply(w, f.status, *f)
		return
	}
	if _, ok := kindOf(a.entries, q.Image); q.Image != "" && !ok {
		reply(w, 422, refusal{code: "image_not_allowed"})
		return
	}
	body := q.hash()
	a.mu.Lock()
	defer a.mu.Unlock()
	e, err := a.engine(r.Context())
	if err != nil {
		a.unavailable(w, "PUT /v1/download", err)
		return
	}
	d := a.dl
	same := d != nil && d.id == id
	switch {
	case same && d.body != body:
		reply(w, 409, refusal{code: "download_conflict"})
		return
	case same && d.cancelling && !terminal(d.phase):
		reply(w, 409, refusal{code: "machine_busy"})
		return
	case same && (!terminal(d.phase) || d.phase == dlDone): // it runs or it is done, whatever the engine does
		reply(w, 200, engineRef{id, a.shown(d)})
		return
	// From here on a transfer would start; FAILED or CANCELLED of the same id goes on from the part files.
	case e != nil && !e.download && !(e.container && e.phase == phaseRunning): // beside an engine only when it runs
		reply(w, 409, refusal{code: "machine_busy"})
		return
	case d != nil && !terminal(d.phase): // another id's: one transfer at a time
		reply(w, 409, refusal{code: "machine_busy"})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	rec := &dlRecord{id: id, repo: q.Repo, body: body, phase: dlChecking, prog: &progress{}, cancel: cancel, done: make(chan struct{})}
	for _, r := range q.Also {
		rec.also = append(rec.also, r.Repo)
	}
	a.dl = rec
	a.log.Printf("download %s: started", id)
	go sample(rec.done, rec.prog.done.Load, &rec.bps, a.speedTick)
	go a.transfer(ctx, rec, q)
	reply(w, 202, engineRef{id, dlChecking})
}

// transfer is the goroutine of one download. It never takes a.mu while bytes move. q (the token) lives only here.
func (a *Agent) transfer(ctx context.Context, rec *dlRecord, q dlRequest) {
	defer close(rec.done)
	say := func(f string, v ...any) { a.log.Printf("download "+rec.id+": "+f, v...) }
	err := a.bring(ctx, rec, q, say)
	phase, code := dlDone, ""
	var de *dlError
	switch {
	case ctx.Err() != nil: // the DELETE owns the end
		phase = dlCancelled
	case errors.As(err, &de):
		phase, code = dlFailed, de.code
	case err != nil:
		phase, code = dlFailed, "io_error" // never err's text
	}
	if phase == dlDone {
		for _, repo := range rec.repos() {
			a.touchUsed(repo) // a model found in the cache counts as used too
		}
	}
	a.mu.Lock()
	rec.phase, rec.err = phase, code
	a.mu.Unlock()
	if code != "" {
		say("%s", code)
	} else {
		say("%s", phase)
	}
}

// imageRoom is kept free, on top of the files, for an image that has to be pulled.
// ponytail: one figure (vLLM is 30.7 GB) for every image but vLLM-Omni's; per kind once measured.
const imageRoom = 40 << 30

// imageRoomOf is the room for the image of this ref, told by the name of its repository: vLLM-Omni's takes 71 GB unpacked,
// 72 GB at the peak of the pull.
func imageRoomOf(ref string) int64 {
	name, _, _ := strings.Cut(ref, "@")
	name, _, _ = strings.Cut(path.Base(name), ":")
	if name == "vllm-omni" {
		return 85 << 30
	}
	return imageRoom
}

// bring fetches the files and then the image q names, when the machine does not have it. The room for both is asked before
// the first byte.
func (a *Agent) bring(ctx context.Context, rec *dlRecord, q dlRequest, say func(string, ...any)) error {
	noImage := func(err error) error { // Docker's words go on a line of their own; the download's line holds the code only
		if ctx.Err() == nil {
			a.log.Printf("pull: %s", a.redact(err))
		}
		return &dlError{"image_pull_failed"}
	}
	var extra int64 // the room the image takes; 0 with no image to pull
	if q.Image != "" {
		has, err := a.docker.HasImage(ctx, q.Image)
		if err != nil {
			return noImage(err)
		}
		if !has {
			extra = imageRoomOf(q.Image)
			a.mu.Lock()
			rec.image = q.Image
			a.mu.Unlock()
		}
	}
	room, asked := a.room(ctx, rec, q.MemoryBytes, say), false
	job := dlJob{repo: q.Repo, rev: q.Revision, files: q.Files, token: q.HFToken, also: q.Also, log: say,
		check: func(need int64) *dlError { asked = true; return room(need + extra) }}
	if err := a.hub.fetch(ctx, a.cacheDir, job, rec.prog); err != nil || extra == 0 {
		return err
	}
	if !asked { // every file was in the cache: the image still needs its room
		if e := room(extra); e != nil {
			return e
		}
	}
	if err := a.pullImage(ctx, q.Image); err != nil {
		return noImage(err)
	}
	return nil
}

// sample keeps the last speedRing readings of a byte counter until over is closed; the speed is the rise over the time they span.
func sample(over <-chan struct{}, count func() int64, bps *atomic.Int64, tick time.Duration) {
	type reading struct {
		at   time.Time
		done int64
	}
	var ring []reading
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		select {
		case <-over:
			bps.Store(0)
			return
		case now := <-t.C:
			ring = append(ring, reading{now, count()})
			if len(ring) > speedRing {
				ring = ring[1:]
			}
			first, last := ring[0], ring[len(ring)-1]
			var speed int64
			if span := last.at.Sub(first.at).Seconds(); span > 0 {
				speed = max(0, int64(float64(last.done-first.done)/span))
			}
			bps.Store(speed)
		}
	}
}

// dlTiming is the member timing of GET /v1/download/{id}: where the time of the files went (see progress). The image's pull is not in it.
type dlTiming struct {
	ElapsedMs int64   `json:"elapsedMs"`
	NetworkMs int64   `json:"networkMs"`
	WriteMs   int64   `json:"writeMs"`
	HashMs    int64   `json:"hashMs"`
	SyncMs    int64   `json:"syncMs"`
	Protocol  *string `json:"protocol"`
}

// timingOf is nil while no byte of a file has been fetched, and so for a model that was all in the cache.
func timingOf(p *progress) *dlTiming {
	if p.fetched.Load() == 0 {
		return nil
	}
	ms := func(v *atomic.Int64) int64 { return time.Duration(v.Load()).Milliseconds() }
	t := &dlTiming{ElapsedMs: p.elapsed().Milliseconds(), NetworkMs: ms(&p.network), WriteMs: ms(&p.write), HashMs: ms(&p.hashing), SyncMs: ms(&p.syncing)}
	if s := p.protocol(); s != "" {
		t.Protocol = &s
	}
	return t
}

func (a *Agent) getDownload(w http.ResponseWriter, id string) {
	a.mu.Lock()
	d := a.dl
	if d == nil || d.id != id {
		a.mu.Unlock()
		reply(w, 404, refusal{code: "unknown_download"})
		return
	}
	phase, errCode, need, free := a.shown(d), d.err, d.needBytes, d.freeBytes
	total, done, fig := d.prog.total.Load(), d.prog.done.Load(), d.fig
	var bps int64
	if phase == dlDownloading {
		bps = d.bps.Load()
	}
	if img := a.ownPull(d); img != nil {
		fig = img.fig
		if phase == dlDownloading && d.prog.reported() == dlDone { // the bytes that move are the image's
			bps = img.bps.Load()
		}
	}
	if d.image != "" { // the image's bytes beside the files'; the total is 0 while the pull's is not known
		done += fig.done
		switch {
		case phase == dlDone:
			total = done
		case fig.total == 0:
			total = 0
		default:
			total += fig.total
		}
	}
	a.mu.Unlock()
	out := struct {
		ID             string    `json:"id"`
		Phase          string    `json:"phase"`
		TotalBytes     int64     `json:"totalBytes"`
		DoneBytes      int64     `json:"doneBytes"`
		BytesPerSecond int64     `json:"bytesPerSecond"`
		FilesDone      int32     `json:"filesDone"`
		FilesTotal     int32     `json:"filesTotal"`
		NeedBytes      int64     `json:"needBytes"`
		FreeBytes      int64     `json:"freeBytes"`
		Error          *string   `json:"error"`
		Timing         *dlTiming `json:"timing"`
	}{d.id, phase, total, done, bps, d.prog.filesDone.Load(), d.prog.filesTotal.Load(), need, free, nil, timingOf(d.prog)}
	if errCode != "" {
		out.Error = &errCode
	}
	reply(w, 200, out)
}

// delDownload cancels the download and waits for the end of the transfer, at most a.stopWait, outside a.mu: a status read
// or a stop of another kind is never delayed by it.
func (a *Agent) delDownload(w http.ResponseWriter, r *http.Request, id string) {
	a.mu.Lock()
	d := a.dl
	if d == nil || d.id != id {
		a.mu.Unlock()
		reply(w, 200, struct{}{})
		return
	}
	if !terminal(d.phase) && !d.cancelling {
		d.cancelling = true
		d.cancel()
	}
	a.mu.Unlock()
	purge := r.URL.Query().Get("purge") == "1"
	t := time.NewTimer(a.stopWait)
	defer t.Stop()
	select {
	case <-d.done:
		if purge {
			a.purge(d)
		}
	case <-t.C:
		if purge {
			go func() { <-d.done; a.purge(d) }()
		}
	}
	a.mu.Lock()
	phase := a.shown(d)
	a.mu.Unlock()
	status := 200
	if !terminal(phase) {
		status = 202
	}
	reply(w, status, engineRef{id, phase})
}

// purge removes the part files in the folder of every repository of the download. A finished blob is never touched: nothing here
// evicts a model.
// ponytail: every part file of those folders, not only those of the requested files; the agent does not know a part file's name
// without the hub's tree, which needs the token it no longer holds.
func (a *Agent) purge(d *dlRecord) {
	for _, model := range d.dirs() {
		dir := filepath.Join(a.cacheDir, "hub", model, "blobs")
		rows, _ := os.ReadDir(dir)
		for _, row := range rows {
			if strings.HasSuffix(row.Name(), ".incomplete") {
				os.Remove(filepath.Join(dir, row.Name()))
			}
		}
	}
}

// dropAfter forgets a download once its transfer has ended (DELETE /v1/engine/{id}: the slot is then free and the id unknown).
func (a *Agent) dropAfter(d *dlRecord) {
	<-d.done
	a.mu.Lock()
	if a.dl == d {
		a.dl = nil
	}
	a.mu.Unlock()
}

// complete says whether the cache holds the model the engine is asked to serve: the marker MS-01 writes last. Then the engine
// starts offline and reads only the cache. args are the checked arguments of a vllm request: the repository, then flags.
func (a *Agent) complete(args []string) bool {
	i := slices.Index(args, "--revision")
	if len(args) == 0 || i < 0 || i+1 >= len(args) {
		return false
	}
	_, err := os.Stat(filepath.Join(a.cacheDir, "hub", modelDir(args[0]), ".carmona-complete-"+args[i+1]))
	return err == nil
}

// offline is the environment of the engine's container: the request's, plus HF_HUB_OFFLINE=1 when the model is complete in the
// cache. The request itself and its hash stay as they were.
func (a *Agent) offline(req request) map[string]string {
	if !a.complete(req.Args) {
		return req.Env
	}
	env := maps.Clone(req.Env)
	env[offlineEnv] = "1"
	return env
}
