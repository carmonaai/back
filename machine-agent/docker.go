package main

// The Docker Engine API over the unix socket (PLAN 3.6): net/http with a unix dialer, no docker CLI, no SDK, no shell.
// The engine key goes in the Env of the create call, so it is in no argument list and in no URL. The path has no API
// version, so the daemon answers with its newest; every field used here is old and stable.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	enginePort     = "8000" // the engine's port; the flag table accepts --port only as this
	cacheTarget    = "/root/.cache/huggingface"
	compiledTarget = "/root/.cache/vllm" // what vLLM compiles at its start (compiled)
	stopGrace      = 660                 // seconds: above the engine's own --shutdown-timeout 600; the default of a stop and the most a DELETE may ask for
	labelEngine    = "carmona.engine"
	labelBody      = "carmona.body"
	labelRepo      = "carmona.repo"
	lookupTimeout  = 10 * time.Second // Find and Logs: the agent's lock is held around Find
	callTimeout    = 2 * time.Minute  // create, start and remove; a pull has none (the DELETE cancels it)
)

type dockerClient struct {
	http         *http.Client
	bind, volume string // config.bind and AGENT_CACHE_VOLUME
}

var _ Docker = (*dockerClient)(nil)

// compiled is the volume of compiledTarget, which a second start of a vLLM engine reuses. Its name is made from the model cache's, so no setting and
// no request names it, and Docker makes it at the first create that mounts it. Only the engine images of the allow list write there.
// ponytail: nothing removes an old entry and the size has no ceiling: vLLM adds one per model, settings and engine version until the volume is removed
// by hand, or with an engine that failed (Agent.remove). A limit needs a rule for which entry is old.
func (d *dockerClient) compiled() string { return d.volume + "-vllm" }

func newDocker(socket, bind, volume string) *dockerClient {
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}
	// No keep-alive: a connection to a local socket is cheap, and a stale one after a daemon restart is not worth a retry rule.
	return &dockerClient{http: &http.Client{Transport: &http.Transport{DialContext: dial, DisableKeepAlives: true}}, bind: bind, volume: volume}
}

// apiError is an answer of 400 or more. The daemon's text goes to the agent's log and, for a pull, create or start that failed, into the log of the
// FAILED engine that GET /v1/engine/{id} answers to the authenticated service (run, agent.go), both times with the secrets taken out (redact). No other
// answer holds it.
type apiError struct {
	status int
	msg    string
}

func (e *apiError) Error() string { return fmt.Sprintf("docker: %d %s", e.status, e.msg) }

// maxText is the most of one error text that the agent keeps, in bytes.
const maxText = 1000

// endOf keeps the end of s, at most maxText bytes with the "..." that says something is left out, and cuts no character in two. The end, because the
// runtime puts its own words first and the cause last. Only for a text the secrets are out of already: a cut could leave a part of one.
func endOf(s string) string {
	if len(s) <= maxText {
		return s
	}
	i := len(s) - maxText + len("...")
	for i < len(s) && !utf8.RuneStart(s[i]) {
		i++
	}
	return "..." + s[i:]
}

// absent is true for a 404: the thing the call is about is not there.
func absent(err error) bool {
	var ae *apiError
	return errors.As(err, &ae) && ae.status == 404
}

// do makes one call. The caller closes the body of a successful answer.
func (d *dockerClient) do(ctx context.Context, method, path string, q url.Values, body any) (*http.Response, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	u := url.URL{Scheme: "http", Host: "docker", Path: path, RawQuery: q.Encode()}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		var m struct{ Message string }
		json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&m)
		return nil, &apiError{resp.StatusCode, m.Message}
	}
	return resp, nil // 304 (already started, already stopped) is an answer too
}

// send is a call whose answer has no content.
func (d *dockerClient) send(ctx context.Context, timeout time.Duration, method, path string, q url.Values, body any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	resp, err := d.do(ctx, method, path, q, body)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (d *dockerClient) get(ctx context.Context, path string, q url.Values, out any) error {
	resp, err := d.do(ctx, "GET", path, q, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

// pullQuery is what the Docker CLI sends for a reference with a digest: the name without its tag, and the digest as the tag.
func pullQuery(image string) url.Values {
	name, digest, ok := strings.Cut(image, "@")
	if !ok {
		return url.Values{"fromImage": {image}}
	}
	if i := strings.LastIndex(name, ":"); i > strings.LastIndex(name, "/") {
		name = name[:i]
	}
	return url.Values{"fromImage": {name}, "tag": {digest}}
}

// pullFigures is how far a pull is, as the stream of Docker has said it so far.
type pullFigures struct {
	done, total int64 // downloaded bytes of all layers; total is 0 until every layer has a size
	layers      int
	left        int // layers whose download is not over
}

type layer struct {
	done, total int64
	downloaded  bool
}

// figures sums the layers. Docker says a size only when a layer starts, so the total waits for the last of them; a layer that is over with no size
// (it was there already) adds none.
func figures(layers map[string]layer) pullFigures {
	f := pullFigures{layers: len(layers)}
	sized := true
	for _, l := range layers {
		f.done += l.done
		f.total += l.total
		if !l.downloaded {
			f.left++
			sized = sized && l.total > 0
		}
	}
	if !sized {
		f.total = 0
	}
	return f
}

// HasImage says whether the image is on the machine.
func (d *dockerClient) HasImage(ctx context.Context, image string) (bool, error) {
	err := d.get(ctx, "/images/"+image+"/json", nil, &struct{}{})
	if absent(err) {
		return false, nil
	}
	return err == nil, err
}

func (d *dockerClient) EnsureImage(ctx context.Context, image string, report func(pullFigures)) error {
	if has, err := d.HasImage(ctx, image); has || err != nil {
		return err
	}
	resp, err := d.do(ctx, "POST", "/images/create", pullQuery(image), nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// The answer is 200 and a stream of progress messages; a pull that fails says so inside the stream.
	dec := json.NewDecoder(resp.Body)
	layers := map[string]layer{}
	said := map[string][3]any{} // per id, the status, current and total it said last
	for {
		var m struct {
			ID, Status     string
			ProgressDetail struct{ Current, Total int64 }
			Error          string
			ErrorDetail    struct{ Message string }
		}
		if err := dec.Decode(&m); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		if m.Error != "" || m.ErrorDetail.Message != "" {
			return errors.New("docker: pull failed: " + cmp.Or(m.ErrorDetail.Message, m.Error)) // Docker says the same text in both
		}
		// The containerd store says a layer's line again every 100 ms while nothing moves: a repeat is no movement and is not reported.
		now := [3]any{m.Status, m.ProgressDetail.Current, m.ProgressDetail.Total}
		if said[m.ID] == now {
			continue
		}
		said[m.ID] = now
		// The words of both of Docker's stores (classic and containerd). Any other word, and the message with the tag as its id, is movement only.
		switch l := layers[m.ID]; m.Status {
		case "Pulling fs layer", "Waiting":
			layers[m.ID] = l
		case "Downloading":
			layers[m.ID] = layer{done: m.ProgressDetail.Current, total: m.ProgressDetail.Total}
		case "Verifying Checksum", "Download complete", "Extracting", "Pull complete", "Already exists": // the download is over; the numbers here are the unpacking's
			l.done, l.downloaded = l.total, true
			layers[m.ID] = l
		}
		report(figures(layers))
	}
}

func (d *dockerClient) Create(ctx context.Context, s Spec) error {
	env := []string{}
	for _, k := range slices.Sorted(maps.Keys(s.Env)) {
		env = append(env, k+"="+s.Env[k])
	}
	port := enginePort + "/tcp"
	mounts := []map[string]string{{"Type": "volume", "Source": d.volume, "Target": cacheTarget}}
	if s.Compiles {
		mounts = append(mounts, map[string]string{"Type": "volume", "Source": d.compiled(), "Target": compiledTarget})
		// vLLM writes an uploaded file over 1 MB to its temporary folder: in the shm it is held in memory and goes with the container.
		env = append(env, "TMPDIR=/dev/shm")
	}
	body := map[string]any{
		"Image":        s.Image,
		"Cmd":          s.Args,
		"Env":          env,
		"Labels":       map[string]string{labelEngine: s.ID, labelBody: s.Body, labelRepo: s.Repo},
		"ExposedPorts": map[string]struct{}{port: {}},
		"StopTimeout":  stopGrace,
		"Healthcheck":  map[string][]string{"Test": {"NONE"}}, // the image's own check (llama.cpp asks port 8080) is switched off for every engine
		"HostConfig": map[string]any{
			"DeviceRequests": []map[string]any{{"Driver": "nvidia", "Count": -1, "Capabilities": [][]string{{"gpu"}}}},
			"ShmSize":        int64(2+s.ShmExtraGiB) << 30,
			"Mounts":         mounts,
			"PortBindings":   map[string][]map[string]string{port: {{"HostIp": d.bind, "HostPort": enginePort}}},
			"RestartPolicy":  map[string]string{"Name": "no"},
			"SecurityOpt":    []string{"no-new-privileges"},
		},
	}
	return d.send(ctx, callTimeout, "POST", "/containers/create", url.Values{"name": {s.Name}}, body)
}

func (d *dockerClient) Start(ctx context.Context, name string) error {
	return d.send(ctx, callTimeout, "POST", "/containers/"+name+"/start", nil, nil)
}

// A container that is not running, or not there, is what a stop wants: neither is an error.
func (d *dockerClient) Stop(ctx context.Context, name string, graceSeconds int) error {
	err := d.send(ctx, time.Duration(graceSeconds+30)*time.Second, "POST", "/containers/"+name+"/stop", url.Values{"t": {strconv.Itoa(graceSeconds)}}, nil)
	if absent(err) {
		return nil
	}
	return err
}

func (d *dockerClient) Remove(ctx context.Context, name string) error {
	err := d.send(ctx, callTimeout, "DELETE", "/containers/"+name, url.Values{"force": {"1"}}, nil)
	if absent(err) {
		return nil
	}
	return err
}

func (d *dockerClient) RemoveCompiled(ctx context.Context) error {
	return nilIfAbsent(d.send(ctx, callTimeout, "DELETE", "/volumes/"+d.compiled(), nil, nil))
}

type inspected struct {
	State struct {
		Status   string
		ExitCode int
	}
	Config struct {
		Labels map[string]string
		Env    []string
	}
	Mounts []struct{ Name string }
}

func (d *dockerClient) inspect(ctx context.Context, name string) (c inspected, err error) {
	err = d.get(ctx, "/containers/"+name+"/json", nil, &c)
	return
}

// Find lists the containers with the label carmona.engine in any state, then reads the first one (the list has no exit code).
// ponytail: the first only; the agent makes one engine at a time, and a second one made by hand is not ours to manage.
func (d *dockerClient) Find(ctx context.Context) (*Container, error) {
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	var list []struct{ Id string }
	if err := d.get(ctx, "/containers/json", url.Values{"all": {"1"}, "filters": {`{"label":["` + labelEngine + `"]}`}}, &list); err != nil || len(list) == 0 {
		return nil, err
	}
	c, err := d.inspect(ctx, list[0].Id)
	if absent(err) { // removed between the two calls
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Container{ID: c.Config.Labels[labelEngine], Body: c.Config.Labels[labelBody], Repo: c.Config.Labels[labelRepo],
		State: c.State.Status, ExitCode: c.State.ExitCode, Compiles: slices.Contains(c.Mounts, struct{ Name string }{d.compiled()})}, nil
}

// Logs returns the last n lines. The engine key is read from the container's own Env and replaced by *** after the lines are
// put together, so a key that a frame boundary cut in two is replaced as well.
func (d *dockerClient) Logs(ctx context.Context, name string, n int) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	c, err := d.inspect(ctx, name)
	if err != nil {
		return nil, err
	}
	secret := ""
	for _, e := range c.Config.Env {
		for _, k := range kinds { // the container carries the one key of its kind
			if v, ok := strings.CutPrefix(e, k.keyEnv+"="); ok {
				secret = v
			}
		}
	}
	resp, err := d.do(ctx, "GET", "/containers/"+name+"/logs", url.Values{"stdout": {"1"}, "stderr": {"1"}, "tail": {strconv.Itoa(n)}}, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	lines, err := demux(io.LimitReader(resp.Body, 1<<20))
	if secret != "" {
		for i := range lines {
			lines[i] = strings.ReplaceAll(lines[i], secret, "***")
		}
	}
	return lines, err
}

// demux reads the framed log of a container without a tty: for each frame an 8-byte header (the stream, three zero bytes,
// the payload size as a big-endian uint32) and the payload. Each stream keeps its own unfinished line, so a line that was
// split over two frames is one line again. A stream that ends inside a frame ends the log there.
func demux(r io.Reader) ([]string, error) {
	var lines []string
	var rest [3]bytes.Buffer // by stream: stdin (never used), stdout, stderr
	var h [8]byte
	for {
		if _, err := io.ReadFull(r, h[:]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				break
			}
			return nil, err
		}
		if h[0] > 2 {
			return nil, errors.New("docker: the log is not a framed stream")
		}
		buf := &rest[h[0]]
		if _, err := io.CopyN(buf, r, int64(binary.BigEndian.Uint32(h[4:]))); err != nil && err != io.EOF {
			return nil, err
		}
		for i := bytes.IndexByte(buf.Bytes(), '\n'); i >= 0; i = bytes.IndexByte(buf.Bytes(), '\n') {
			lines = append(lines, strings.TrimSuffix(string(buf.Next(i + 1)[:i]), "\r"))
		}
	}
	for i := range rest {
		if rest[i].Len() > 0 {
			lines = append(lines, strings.TrimSuffix(rest[i].String(), "\r"))
		}
	}
	return lines, nil
}

var (
	errNotRunning  = errors.New("docker: the container is not running")
	errExecRunning = errors.New("docker: the exec still runs")
)

// gpuReadLimit caps what an exec's output is read to: the command is run in a container that runs a customer's model, so its output is untrusted.
const gpuReadLimit = 64 << 10

// dialFailed is true when the socket of the daemon could not be reached at all.
func dialFailed(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// Exec runs cmd in the container with standard output only and no tty, in the three calls of Docker's exec API: create, start (the stream is read
// to its end, 64 KiB at most) and inspect. The id comes back whenever the exec was created, whatever happened after, because a caller that gives up
// must find out later whether it still runs. Docker answering 404 or 409 to the create, or 409 to the start, is errNotRunning.
func (d *dockerClient) Exec(ctx context.Context, name string, cmd []string) (string, []string, int, error) {
	resp, err := d.do(ctx, "POST", "/containers/"+name+"/exec", nil, map[string]any{"AttachStdout": true, "AttachStderr": false, "Tty": false, "Cmd": cmd})
	if err != nil {
		return "", nil, 0, notRunning(err, 404, 409)
	}
	var made struct{ Id string }
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&made)
	resp.Body.Close()
	if err != nil || made.Id == "" {
		return "", nil, 0, errors.New("docker: the exec was not made")
	}
	id := made.Id
	resp, err = d.do(ctx, "POST", "/exec/"+id+"/start", nil, map[string]any{"Detach": false, "Tty": false})
	if err != nil {
		return id, nil, 0, notRunning(err, 409)
	}
	lines, err := demux(io.LimitReader(resp.Body, gpuReadLimit))
	resp.Body.Close()
	if err != nil {
		return id, nil, 0, err
	}
	var st struct {
		Running  bool
		ExitCode *int
	}
	if err := d.get(ctx, "/exec/"+id+"/json", nil, &st); err != nil {
		return id, nil, 0, errors.New("docker: the exec could not be inspected") // no apiError: this 404 is not "the container is not running"
	}
	if st.Running {
		return id, nil, 0, errExecRunning
	}
	if st.ExitCode == nil {
		return id, lines, -1, nil
	}
	return id, lines, *st.ExitCode, nil
}

// notRunning turns an answer of Docker with one of these statuses into errNotRunning; any other error is returned as it is.
func notRunning(err error, statuses ...int) error {
	var ae *apiError
	if errors.As(err, &ae) && slices.Contains(statuses, ae.status) {
		return errNotRunning
	}
	return err
}

// ExecRunning reads the exec's state; an exec that Docker does not know (its container is gone) is not running.
func (d *dockerClient) ExecRunning(ctx context.Context, id string) (bool, error) {
	var st struct{ Running bool }
	if err := d.get(ctx, "/exec/"+id+"/json", nil, &st); err != nil {
		return false, nilIfAbsent(err)
	}
	return st.Running, nil
}

func nilIfAbsent(err error) error {
	if absent(err) {
		return nil
	}
	return err
}
