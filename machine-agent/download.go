package main

// The download engine of the machine agent: lists a Hugging Face repository's tree, fetches the
// requested files with Range resume and a sha256 or git sha1 check, and lays them out the way huggingface_hub's cache
// does (blobs/<hash>, snapshots/<rev>/<path> as relative links). There is no route here: the download route calls fetch.
//
// What may reach a log: counts, status numbers, times, the protocol and the final code. Never a token, a URL (signed query strings are
// secrets), a Go network error text, or a repository, revision or file name. Errors leave this file as *dlError, a code.

import (
	"cmp"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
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
	"time"
)

const (
	hubBase       = "https://huggingface.co"
	parallelFiles = 4 // ponytail: one stream per file; split a big file into parallel Ranges only if a live run finds it slow
	copyChunk     = 256 << 10
	treePages     = 50      // at most this many pages of the tree listing
	treePageBytes = 8 << 20 // read per page
	maxRedirects  = 5
	attempts      = 3 // tries in a row that bring no new byte
	retryAfterCap = 60

	dlChecking    = "CHECKING"
	dlDownloading = "DOWNLOADING"
	dlDone        = "DONE"
)

var (
	relRe = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,200}$`)
	oidRe = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

	errBadRedirect = errors.New("redirect refused")
)

// dlError is what fetch returns: only the code (hf_unauthorized, hf_not_found, hf_rate_limited, network,
// checksum_mismatch, disk_short, memory_short, io_error, cancelled).
type dlError struct{ code string }

func (e *dlError) Error() string { return e.code }

// safeRel is the rule for a file name of a download: the pattern, no empty segment (so no leading or doubled "/"), no "..".
func safeRel(p string) bool {
	if !relRe.MatchString(p) {
		return false
	}
	for _, s := range strings.Split(p, "/") {
		if s == "" || s == ".." {
			return false
		}
	}
	return true
}

// modelDir is the folder of a repository in the cache: models--org--name.
func modelDir(repo string) string { return "models--" + strings.ReplaceAll(repo, "/", "--") }

// localCode is the code of a failed file operation: a full disk, or any other file error.
func localCode(err error) string {
	if errors.Is(err, syscall.ENOSPC) {
		return "disk_short"
	}
	return "io_error"
}

// retryAfter reads Retry-After as whole seconds, capped; 0 when it is absent or not a number of seconds.
func retryAfter(h http.Header) time.Duration {
	n, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After")))
	if err != nil || n <= 0 {
		return 0
	}
	return time.Duration(min(n, retryAfterCap)) * time.Second
}

// progress is what the route reads while fetch runs.
type progress struct {
	total, done           atomic.Int64
	filesTotal, filesDone atomic.Int32
	rehashing             atomic.Int32 // part files whose start is being re-hashed: the phase shows CHECKING meanwhile
	phase                 atomic.Value // string: dlChecking, dlDownloading, dlDone

	// Where the time of the files went. network, write, hashing and syncing are nanoseconds summed over the files that run at once, so together they
	// may be more than the clock from began to ended. The re-hash of a part file is in none of the four.
	network, write, hashing, syncing atomic.Int64
	fetched                          atomic.Int64              // bytes of files that came from the hub
	began, ended                     atomic.Pointer[time.Time] // the first request for a file, and the end of the last file
	proto                            atomic.Value              // string: of the last file's response, "" for any but HTTP/1.1 and HTTP/2.0
}

// elapsed is the clock from the first request for a file to the end of the last one; it still rises while files are fetched.
func (p *progress) elapsed() time.Duration {
	began, ended := p.began.Load(), p.ended.Load()
	switch {
	case began == nil:
		return 0
	case ended != nil:
		return ended.Sub(*began)
	}
	return time.Since(*began)
}

func (p *progress) protocol() string {
	s, _ := p.proto.Load().(string)
	return s
}

// lap adds the time since from to sum and answers the time now.
func lap(sum *atomic.Int64, from time.Time) time.Time {
	now := time.Now()
	sum.Add(int64(now.Sub(from)))
	return now
}

func (p *progress) setPhase(s string) { p.phase.Store(s) }

// reported is the phase to show: CHECKING while any prefix is re-hashed, so a long re-hash is a check and not a stall.
func (p *progress) reported() string {
	if p.rehashing.Load() > 0 {
		return dlChecking
	}
	s, _ := p.phase.Load().(string)
	return s
}

type hubClient struct {
	base, tokenHost string                          // "https://huggingface.co", "huggingface.co"
	hostOK          func(host string) bool          // hosts a request or a redirect may go to
	allowHTTP       bool                            // tests only; a field, never an environment value
	idle            time.Duration                   // no byte for this long: that attempt is cut
	backoff         func(attempt int) time.Duration // the wait after a failed attempt that had no Retry-After
	http            *http.Client                    // dial 15 s, TLS 15 s, response header 30 s, no overall timeout
	onRehash        func()                          // test hook, called inside the re-hash loop
}

func newHubClient() *hubClient {
	return &hubClient{
		base:      hubBase,
		tokenHost: "huggingface.co",
		hostOK: func(h string) bool {
			return h == "huggingface.co" || strings.HasSuffix(h, ".huggingface.co") || strings.HasSuffix(h, ".hf.co")
		},
		idle:    60 * time.Second,
		backoff: func(a int) time.Duration { return time.Duration(min(a, 2)) * 2 * time.Second }, // 2 s, 4 s
		http: &http.Client{Transport: &http.Transport{
			DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			TLSHandshakeTimeout:   15 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			MaxIdleConnsPerHost:   parallelFiles,
			ForceAttemptHTTP2:     true,
		}},
	}
}

// dlJob is one download: the files of a repository, and of the further ones in also, which are read without the token. log
// (may be nil) is called with the lines this file allows itself; the caller adds the id. check (may be nil) is called once,
// after the scan of every repository and before the first request for a file, with the bytes still to fetch in all of them; an
// answer other than nil ends the fetch with that error.
type dlJob struct {
	repo, rev string
	files     []string
	token     string
	also      []dlAlso
	log       func(string, ...any)
	check     func(need int64) *dlError
}

func (j dlJob) logf(format string, a ...any) {
	if j.log != nil {
		j.log(format, a...)
	}
}

// attemptErr is one failed try: the code fetch fails with when it gives up, whether another try may help, how long the
// hub asked to wait, and the HTTP status (0: no answer) for the log.
type attemptErr struct {
	code   string
	retry  bool
	again  bool // retry at once and do not count it (the first wrong hash)
	wait   time.Duration
	status int
}

// urlOK is the one rule for every address a request may go to: https (http only in tests) and a host on the list.
func (h *hubClient) urlOK(u *url.URL) bool {
	return (u.Scheme == "https" || u.Scheme == "http" && h.allowHTTP) && h.hostOK(u.Hostname())
}

// client is h.http with the redirect rule always in place, however h.http was built.
func (h *hubClient) client() *http.Client {
	c := &http.Client{}
	if h.http != nil {
		*c = *h.http
	}
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > maxRedirects || !h.urlOK(req.URL) {
			return errBadRedirect
		}
		// Go keeps Authorization for sub-domains of the first host, which would hand the token to a CDN host.
		if req.URL.Hostname() != h.tokenHost {
			req.Header.Del("Authorization")
		}
		return nil
	}
	return c
}

// stream is an answer whose body is cut when no byte arrives for idle.
type stream struct {
	*http.Response
	timer  *time.Timer
	idle   time.Duration
	cancel context.CancelFunc
}

func (s *stream) Read(p []byte) (int, error) {
	n, err := s.Body.Read(p)
	if n > 0 {
		s.timer.Reset(s.idle)
	}
	return n, err
}

func (s *stream) close() {
	s.timer.Stop()
	s.Body.Close()
	s.cancel()
}

// send makes one GET (the Range from byte `from` when from > 0). The token goes on this request only when it is for
// tokenHost. It answers with the stream for 200, 206 and 416; every other answer is an attemptErr, and no body is read.
func (h *hubClient) send(ctx context.Context, token, raw string, from int64) (*stream, *attemptErr) {
	u, err := url.Parse(raw)
	if err != nil || !h.urlOK(u) {
		return nil, &attemptErr{code: "network"}
	}
	actx, cancel := context.WithCancel(ctx)
	req, err := http.NewRequestWithContext(actx, http.MethodGet, raw, nil)
	if err != nil {
		cancel()
		return nil, &attemptErr{code: "network"}
	}
	req.Header.Set("Accept-Encoding", "identity") // raw bytes, so the counters are the tree's sizes
	if token != "" && u.Hostname() == h.tokenHost {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if from > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(from, 10)+"-")
	}
	resp, err := h.client().Do(req)
	if err != nil { // never read err's text: it holds the URL
		cancel()
		switch {
		case ctx.Err() != nil:
			return nil, &attemptErr{code: "cancelled"}
		case errors.Is(err, errBadRedirect):
			return nil, &attemptErr{code: "network"}
		}
		return nil, &attemptErr{code: "network", retry: true}
	}
	switch c := resp.StatusCode; {
	case c == 200 || c == 206 || c == 416:
		return &stream{resp, time.AfterFunc(h.idle, cancel), h.idle, cancel}, nil
	case c == 401 || c == 403:
		resp.Body.Close()
		cancel()
		return nil, &attemptErr{code: "hf_unauthorized", status: c}
	case c == 404:
		resp.Body.Close()
		cancel()
		return nil, &attemptErr{code: "hf_not_found", status: c}
	default:
		wait := retryAfter(resp.Header)
		resp.Body.Close()
		cancel()
		if c == 429 {
			return nil, &attemptErr{code: "hf_rate_limited", retry: true, wait: wait, status: c}
		}
		return nil, &attemptErr{code: "network", retry: true, wait: wait, status: c}
	}
}

// drive runs op until it succeeds, fails for good, or `attempts` tries in a row bring no new byte. A try that moved at
// least one byte resets the count, so a flaky link that keeps moving never fails; the backend's stall rule is the real limit.
func (h *hubClient) drive(ctx context.Context, op func(k int) (moved bool, ae *attemptErr)) *attemptErr {
	for k, fails := 1, 0; ; k++ {
		moved, ae := op(k)
		if ae == nil || !ae.retry {
			return ae
		}
		if ae.again {
			continue
		}
		if moved {
			fails = 0
		} else if fails++; fails >= attempts {
			return ae
		}
		wait := ae.wait
		if wait <= 0 {
			wait = h.backoff(max(fails, 1))
		}
		select {
		case <-ctx.Done():
			return &attemptErr{code: "cancelled"}
		case <-time.After(wait):
		}
	}
}

// treeEntry is one row of the hub's tree listing. For a big file lfs holds the sha256 and the size.
type treeEntry struct {
	Type string `json:"type"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	Oid  string `json:"oid"`
	Lfs  *struct {
		Oid  string `json:"oid"`
		Size int64  `json:"size"`
	} `json:"lfs"`
}

// remote is one requested file: what the tree says about it, and the counters of this download.
type remote struct {
	path, name string // name: the blob's name, lfs sha256 or the git sha1 of the content
	size       int64
	lfs        bool
	idx        int       // 0-based position, for the log
	sum        hash.Hash // of the bytes so far
	counted    int64     // bytes of this file in progress.done
	written    int64     // bytes written to disk by this download, all tries
	bad        int       // wrong hashes seen
}

// reset starts a new hash: sha256 of the content, or the git sha1 ("blob <len>\0" and then the content).
func (f *remote) reset() {
	if f.lfs {
		f.sum = sha256.New()
		return
	}
	f.sum = sha1.New()
	fmt.Fprintf(f.sum, "blob %d\x00", f.size)
}

// linkNext is the target of a `Link: <...>; rel="next"` header, or "".
func linkNext(header string) string {
	for _, part := range strings.Split(header, ",") {
		u, params, ok := strings.Cut(strings.TrimSpace(part), ">")
		if ok && strings.HasPrefix(u, "<") && strings.Contains(params, `rel="next"`) {
			return u[1:]
		}
	}
	return ""
}

func escPath(p string) string {
	s := strings.Split(p, "/")
	for i := range s {
		s[i] = url.PathEscape(s[i])
	}
	return strings.Join(s, "/")
}

// page reads one page of the tree: its rows and the address of the next page.
func (h *hubClient) page(ctx context.Context, token, raw string) ([]treeEntry, string, *attemptErr) {
	s, ae := h.send(ctx, token, raw, 0)
	if ae != nil {
		return nil, "", ae
	}
	defer s.close()
	var rows []treeEntry
	if s.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(s, treePageBytes)).Decode(&rows) != nil {
		if ctx.Err() != nil {
			return nil, "", &attemptErr{code: "cancelled"}
		}
		return nil, "", &attemptErr{code: "network", retry: true}
	}
	next := ""
	if l := linkNext(s.Header.Get("Link")); l != "" {
		u, _ := url.Parse(raw)
		if n, err := u.Parse(l); err == nil {
			next = n.String() // checked by urlOK when it is sent
		} else {
			return nil, "", &attemptErr{code: "network"}
		}
	}
	return rows, next, nil
}

// list reads the tree and answers the requested files (sorted, as asked) with their blob names and sizes.
func (h *hubClient) list(ctx context.Context, j dlJob, files []string) ([]*remote, *attemptErr) {
	found := map[string]treeEntry{}
	next := h.base + "/api/models/" + j.repo + "/tree/" + j.rev + "?recursive=true"
	for i := 0; i < treePages && next != ""; i++ {
		var rows []treeEntry
		var more string
		if ae := h.drive(ctx, func(int) (bool, *attemptErr) {
			var ae *attemptErr
			rows, more, ae = h.page(ctx, j.token, next)
			return false, ae
		}); ae != nil {
			return nil, ae
		}
		for _, e := range rows {
			if slices.Contains(files, e.Path) {
				found[e.Path] = e
			}
		}
		next = more
	}
	out := make([]*remote, 0, len(files))
	for i, p := range files {
		e, ok := found[p]
		if !ok || e.Type != "file" {
			return nil, &attemptErr{code: "hf_not_found"}
		}
		f := &remote{path: p, name: e.Oid, size: e.Size, idx: i}
		if e.Lfs != nil {
			f.name, f.size, f.lfs = e.Lfs.Oid, e.Lfs.Size, true
		}
		want := 40 // git sha1; the lfs sha256 is 64
		if f.lfs {
			want = 64
		}
		if len(f.name) != want || !oidRe.MatchString(f.name) || f.size < 0 {
			return nil, &attemptErr{code: "network"} // the hub's answer is not a tree
		}
		out = append(out, f)
	}
	return out, nil
}

// markerNames are the file names a `.carmona-complete-<rev>` marker lists, one per line.
func markerNames(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return strings.Fields(string(b)) // a name has no white space (safeRel)
}

// cachedSize answers the total size when the marker lists every file and each one's blob is there. No hub call.
func cachedSize(dir, rev string, files []string) (int64, bool) {
	have := markerNames(filepath.Join(dir, ".carmona-complete-"+rev))
	var total int64
	for _, f := range files {
		fi, err := os.Stat(filepath.Join(dir, "snapshots", rev, filepath.FromSlash(f))) // through the link: the blob
		if !slices.Contains(have, f) || err != nil || !fi.Mode().IsRegular() {
			return 0, false
		}
		total += fi.Size()
	}
	return total, true
}

// writeMarker is the last write of a download: the sorted union of the names already in the marker and the new ones.
func writeMarker(dir, rev string, files []string) error {
	path := filepath.Join(dir, ".carmona-complete-"+rev)
	all := slices.Compact(slices.Sorted(slices.Values(append(markerNames(path), files...))))
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(all, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// linkTo makes snapshots/<rev>/<path> a relative link to the blob; a correct link already there is kept.
func linkTo(dir, rev string, f *remote) error {
	link := filepath.Join(dir, "snapshots", rev, filepath.FromSlash(f.path))
	want := strings.Repeat("../", strings.Count(f.path, "/")+2) + "blobs/" + f.name // up to the model folder
	if got, err := os.Readlink(link); err == nil && got == want {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return err
	}
	os.Remove(link)
	return os.Symlink(want, link)
}

// run is the fetch of one repository: the files to get, and the first error of any of them.
type run struct {
	h      *hubClient
	j      dlJob
	p      *progress
	dir    string
	n      int // files requested, of every repository
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
	err    error
}

// fail keeps the first error and stops the other files.
func (r *run) fail(err error) {
	r.once.Do(func() {
		r.err = err
		r.cancel()
	})
}

// fetch downloads the files of j into root (the agent's cache folder), phase CHECKING, then DOWNLOADING, then DONE.
// It answers nil or a *dlError. A cancelled ctx leaves the .incomplete files where they are.
func (h *hubClient) fetch(ctx context.Context, root string, j dlJob, p *progress) error {
	err := h.fetchAll(ctx, root, j, p)
	if err != nil {
		j.logf("finished: %s", err)
		return err
	}
	j.logf("finished: done")
	return nil
}

// fetchAll plans every repository of j, the picked one first, asks for the room of all of them together and then fetches them
// one after the other. So a repository that the hub does not have or does not give, or a sum that does not fit, ends the
// download before one byte of a file, and DONE comes after the last file of the last repository.
func (h *hubClient) fetchAll(ctx context.Context, root string, j dlJob, p *progress) error {
	p.setPhase(dlChecking)
	jobs := []dlJob{j}
	for _, r := range j.also { // no token: it is for the picked repository only
		jobs = append(jobs, dlJob{repo: r.Repo, rev: r.Revision, files: r.Files, log: j.log})
	}
	var plans []*plan
	fetching := map[string]bool{} // by the path of the blob, over every repository: no two write one part file
	for _, one := range jobs {
		pl, err := h.plan(ctx, root, one, p, fetching)
		if err != nil {
			return err
		}
		if pl != nil {
			plans = append(plans, pl)
		}
	}
	if len(plans) == 0 { // everything was in the cache
		p.setPhase(dlDone)
		return nil
	}
	if j.check != nil {
		if e := j.check(max(p.total.Load()-p.done.Load(), 0)); e != nil {
			return e
		}
	}

	p.setPhase(dlDownloading)
	var err error
	atOnce := 0
	for _, pl := range plans {
		atOnce = max(atOnce, min(parallelFiles, len(pl.pending)))
		if err = h.get(ctx, pl, p); err != nil {
			break
		}
	}
	now := time.Now()
	p.ended.Store(&now)
	if n := p.fetched.Load(); n > 0 { // the one line that says where the time went: numbers and the protocol only
		sec := func(v *atomic.Int64) float64 { return time.Duration(v.Load()).Seconds() }
		j.logf("timing: %d bytes in %.1f s: network %.1f s, write %.1f s, hash %.1f s, sync %.1f s, %d files at once, %s",
			n, p.elapsed().Seconds(), sec(&p.network), sec(&p.write), sec(&p.hashing), sec(&p.syncing), atOnce, cmp.Or(p.protocol(), "another protocol"))
	}
	if err != nil {
		return err
	}
	p.setPhase(dlDone)
	return nil
}

// plan is what is left to do for one repository after its scan.
type plan struct {
	j                dlJob // of this repository alone; its files sorted, for the marker
	dir              string
	pending, sharing []*remote // to fetch, and to link only once their content is there
}

// plan adds the files of one repository to p and answers what is left to do for it: nil when the cache holds all of them.
// fetching are the blobs that this download already fetches.
func (h *hubClient) plan(ctx context.Context, root string, j dlJob, p *progress, fetching map[string]bool) (*plan, error) {
	// root is the agent's own folder, but repo, rev and names build paths, so they are checked again here.
	if !repoRe.MatchString(j.repo) || !revRe.MatchString(j.rev) || len(j.files) == 0 || slices.ContainsFunc(j.files, func(f string) bool { return !safeRel(f) }) {
		return nil, &dlError{"hf_not_found"}
	}
	j.files = slices.Compact(slices.Sorted(slices.Values(j.files)))
	dir := filepath.Join(root, "hub", modelDir(j.repo))

	if total, ok := cachedSize(dir, j.rev, j.files); ok { // a cached model starts with the hub unreachable
		p.total.Add(total)
		p.done.Add(total)
		p.filesTotal.Add(int32(len(j.files)))
		p.filesDone.Add(int32(len(j.files)))
		return nil, nil
	}

	rs, ae := h.list(ctx, j, j.files)
	if ae != nil {
		return nil, &dlError{ae.code}
	}
	before := int(p.filesTotal.Load()) // a file's number in the log counts over every repository
	var total int64
	for _, f := range rs {
		f.idx += before
		total += f.size
	}
	p.total.Add(total)
	p.filesTotal.Add(int32(len(rs)))
	for _, d := range []string{filepath.Join(dir, "blobs"), filepath.Join(dir, "snapshots", j.rev)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, &dlError{localCode(err)}
		}
	}

	// Scan: a final blob of the right size is done; a part file counts what it holds. This is what makes a resumed
	// download start above zero.
	// Two paths with the same content have the same blob name (and the same part file): the first one fetches it, the
	// others only get their link once it is there. Their bytes count as done at once, so total - done is what is left to fetch.
	pl := &plan{j: j, dir: dir}
	for _, f := range rs {
		blob := filepath.Join(dir, "blobs", f.name)
		if fetching[blob] {
			pl.sharing = append(pl.sharing, f)
			p.done.Add(f.size)
			continue
		}
		fetching[blob] = true
		if fi, err := os.Stat(blob); err == nil {
			if fi.Mode().IsRegular() && fi.Size() == f.size {
				if err := linkTo(dir, j.rev, f); err != nil {
					return nil, &dlError{localCode(err)}
				}
				p.done.Add(f.size)
				p.filesDone.Add(1)
				continue
			}
			os.Remove(blob) // not the content its name stands for
		}
		if fi, err := os.Stat(blob + ".incomplete"); err == nil {
			if fi.Size() > f.size {
				os.Remove(blob + ".incomplete")
			} else {
				f.counted = fi.Size()
				p.done.Add(f.counted)
			}
		}
		pl.pending = append(pl.pending, f)
	}
	return pl, nil
}

// get fetches the pending files of one repository, links those that share a content and writes the repository's marker.
func (h *hubClient) get(ctx context.Context, pl *plan, p *progress) error {
	r := &run{h: h, j: pl.j, p: p, dir: pl.dir, n: int(p.filesTotal.Load())}
	r.ctx, r.cancel = context.WithCancel(ctx)
	defer r.cancel()
	todo := make(chan *remote)
	var wg sync.WaitGroup
	for range min(parallelFiles, len(pl.pending)) {
		wg.Go(func() {
			for f := range todo {
				if err := r.file(f); err != nil {
					r.fail(err)
				}
			}
		})
	}
feed:
	for _, f := range pl.pending {
		select {
		case todo <- f:
		case <-r.ctx.Done():
			break feed
		}
	}
	close(todo)
	wg.Wait()
	if r.err != nil {
		return r.err
	}
	if ctx.Err() != nil {
		return &dlError{"cancelled"}
	}
	for _, f := range pl.sharing {
		if err := linkTo(pl.dir, pl.j.rev, f); err != nil {
			return &dlError{localCode(err)}
		}
		p.filesDone.Add(1)
	}
	if err := writeMarker(pl.dir, pl.j.rev, pl.j.files); err != nil {
		return &dlError{localCode(err)}
	}
	return nil
}

// file gets one file, with retries. It answers nil or a *dlError.
func (r *run) file(f *remote) error {
	ae := r.h.drive(r.ctx, func(k int) (bool, *attemptErr) {
		before := f.written
		ae := r.attempt(f, k)
		return f.written > before, ae
	})
	if ae != nil {
		return &dlError{ae.code}
	}
	return nil
}

// attempt is one try at one file: re-hash what is on disk, ask for the rest, write and hash it, and only after the
// hash matches rename the part file to its blob name and make the link.
func (r *run) attempt(f *remote, k int) *attemptErr {
	blob := filepath.Join(r.dir, "blobs", f.name)
	inc := blob + ".incomplete"
	var n int64
	if fi, err := os.Stat(inc); err == nil {
		n = fi.Size()
	}
	if n > f.size {
		os.Remove(inc)
		n = 0
	}
	r.p.done.Add(n - f.counted)
	f.counted = n
	f.reset()
	if ae := r.rehash(inc, n, f.sum); ae != nil {
		return ae
	}
	got := n // bytes of the file on disk after this try
	if n < f.size {
		asked := time.Now()
		r.p.began.CompareAndSwap(nil, &asked)
		s, ae := r.h.send(r.ctx, r.j.token, r.h.base+"/"+r.j.repo+"/resolve/"+r.j.rev+"/"+escPath(f.path), n)
		var status int
		if ae != nil {
			status = ae.status
		} else {
			status = s.StatusCode
		}
		r.j.logf("file %d of %d: attempt %d: status %d", f.idx+1, r.n, k, status)
		if ae != nil {
			return ae
		}
		defer s.close()
		proto := ""
		if s.Proto == "HTTP/1.1" || s.Proto == "HTTP/2.0" {
			proto = s.Proto
		}
		r.p.proto.Store(proto)
		switch s.StatusCode {
		case http.StatusPartialContent:
			if !strings.HasPrefix(s.Header.Get("Content-Range"), "bytes "+strconv.FormatInt(n, 10)+"-") {
				return &attemptErr{code: "network", retry: true}
			}
		case http.StatusOK: // the server ignored the Range: start over
			if n > 0 {
				os.Remove(inc)
				r.p.done.Add(-n)
				f.counted, n, got = 0, 0, 0
				f.reset()
			}
		default: // 416: the part file is not a prefix of this file
			if n > 0 {
				os.Remove(inc)
				r.p.done.Add(-n)
				f.counted = 0
				return &attemptErr{code: "network", retry: true, again: true}
			}
			return &attemptErr{code: "network", retry: true}
		}
		fh, err := os.OpenFile(inc, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
		if err != nil {
			return &attemptErr{code: localCode(err)}
		}
		defer fh.Close()
		buf := make([]byte, copyChunk)
		body := io.LimitReader(s, f.size-n+1) // one byte more than the rest: a longer body is seen, not stored without limit
		for {
			from := time.Now()
			m, rerr := body.Read(buf)
			from = lap(&r.p.network, from)
			if m > 0 {
				_, err := fh.Write(buf[:m])
				from = lap(&r.p.write, from)
				if err != nil {
					return &attemptErr{code: localCode(err)}
				}
				f.sum.Write(buf[:m])
				lap(&r.p.hashing, from)
				r.p.fetched.Add(int64(m)) // before done: who sees the byte sees a timing
				r.p.done.Add(int64(m))
				f.counted += int64(m)
				f.written += int64(m)
				got += int64(m)
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil { // a cut stream; never rerr's text
				if r.ctx.Err() != nil {
					return &attemptErr{code: "cancelled"}
				}
				return &attemptErr{code: "network", retry: true}
			}
		}
		from := time.Now()
		err = fh.Sync()
		lap(&r.p.syncing, from)
		if err != nil {
			return &attemptErr{code: localCode(err)}
		}
		if err := fh.Close(); err != nil {
			return &attemptErr{code: localCode(err)}
		}
		if got < f.size { // a short body
			return &attemptErr{code: "network", retry: true}
		}
	} else if f.size == 0 { // an empty file has no part file and no body
		if err := os.WriteFile(inc, nil, 0o644); err != nil {
			return &attemptErr{code: localCode(err)}
		}
	}

	if got != f.size || hex.EncodeToString(f.sum.Sum(nil)) != f.name {
		os.Remove(inc)
		r.p.done.Add(-f.counted)
		f.counted = 0
		f.bad++
		return &attemptErr{code: "checksum_mismatch", retry: f.bad < 2, again: true}
	}
	if err := os.Rename(inc, blob); err != nil {
		return &attemptErr{code: localCode(err)}
	}
	if err := linkTo(r.dir, r.j.rev, f); err != nil {
		return &attemptErr{code: localCode(err)}
	}
	r.p.filesDone.Add(1)
	return nil
}

// rehash feeds the first n bytes of the part file to w, so the hash can go on from there (its state cannot be saved).
// rehashing is above 0 meanwhile, so the status shows CHECKING.
func (r *run) rehash(path string, n int64, w io.Writer) *attemptErr {
	if n == 0 {
		return nil
	}
	r.p.rehashing.Add(1)
	defer r.p.rehashing.Add(-1)
	fh, err := os.Open(path)
	if err != nil {
		return &attemptErr{code: localCode(err)}
	}
	defer fh.Close()
	for seen := int64(0); seen < n; {
		if r.ctx.Err() != nil {
			return &attemptErr{code: "cancelled"}
		}
		if r.h.onRehash != nil {
			r.h.onRehash()
		}
		c := min(copyChunk, n-seen)
		if _, err := io.CopyN(w, fh, c); err != nil {
			return &attemptErr{code: localCode(err)}
		}
		seen += c
	}
	return nil
}
