package main

// The agent's entry point and its configuration (PLAN 3.6). Everything comes from the environment. A missing or bad value
// stops the agent at start with the variable named and never its value: a value may be a path, and the key is in a file.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type config struct {
	listen, key, bind, volume, socket, cacheDir, engineTLS string   // bind: the address Docker publishes the engine's port on
	door                                                   string   // plain mode: where the agent serves the engine's port itself, or empty
	entries                                                []string // of AGENT_ALLOWED_IMAGES, then of AGENT_MORE_IMAGES
	tls, pullAtStart                                       bool
}

var (
	imageRe  = regexp.MustCompile(`^[^\s@,]+@sha256:[0-9a-f]{64}$`)
	volumeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$`) // a name: never a path, so never a bind mount
	secretRe = regexp.MustCompile(`^[\x21-\x7E]{32,}$`)
)

func loadConfig(getenv func(string) string) (config, error) {
	var c config
	fail := func(name, rule string) (config, error) { return config{}, fmt.Errorf("%s %s", name, rule) }

	const listenRule = "must be host:port with a host (an empty host or :: is refused) and a port from 1 to 65535"
	c.listen = getenv("AGENT_LISTEN")
	agentPort, ok := listenPort(c.listen)
	if !ok {
		return fail("AGENT_LISTEN", listenRule)
	}

	// the key: the file when AGENT_KEY_FILE is set, else AGENT_KEY, else the default file. A set file is never skipped for a good env key.
	if file, env := getenv("AGENT_KEY_FILE"), getenv("AGENT_KEY"); file == "" && env != "" {
		if c.key = env; !secretRe.MatchString(c.key) {
			return fail("AGENT_KEY", "must be a key of 32 characters or more, visible and without spaces")
		}
	} else {
		b, err := os.ReadFile(cmp.Or(file, "/run/secrets/agent_key"))
		c.key = strings.TrimRight(string(b), "\r\n")
		if err != nil || !secretRe.MatchString(c.key) {
			return fail("AGENT_KEY_FILE", "must name a readable file with a key of 32 characters or more, visible and without spaces")
		}
	}

	refs := map[string]bool{} // over both lists: a reference appears once
	add := func(list string) bool {
		for _, e := range strings.Split(list, ",") {
			e = strings.TrimSpace(e)
			kind, ref := parseEntry(e)
			_, known := kinds[kind]
			if !known || !imageRe.MatchString(ref) || refs[ref] {
				return false
			}
			refs[ref] = true
			c.entries = append(c.entries, e)
		}
		return true
	}
	const listRule = "must be a comma list of entries, each an image reference that ends in @sha256: and 64 hex, once in the two image lists, optionally after vllm=, basalt=, llamacpp= or omni="
	if !add(getenv("AGENT_ALLOWED_IMAGES")) {
		return fail("AGENT_ALLOWED_IMAGES", listRule)
	}
	allowed := len(c.entries) // the pull at start counts these only
	if more := getenv("AGENT_MORE_IMAGES"); more != "" && !add(more) {
		return fail("AGENT_MORE_IMAGES", listRule)
	}

	c.bind = getenv("AGENT_ENGINE_BIND")
	if a, err := netip.ParseAddr(c.bind); err != nil || a.IsUnspecified() {
		return fail("AGENT_ENGINE_BIND", "must be an IP address, never 0.0.0.0 or ::")
	}

	// TLS mode: the agent ends TLS for itself and for the engine, so the engine's own port must stay on loopback, next to its own door.
	// A half-set TLS (the engine door without TLS, TLS without the engine door) is a mistake, not a mode.
	c.engineTLS = getenv("AGENT_ENGINE_TLS_LISTEN")
	switch getenv("AGENT_TLS") {
	case "":
		if c.engineTLS != "" {
			return fail("AGENT_ENGINE_TLS_LISTEN", "is set without AGENT_TLS=1")
		}
		// vLLM asks no key on its control routes (/pause, /abort_requests). So when AGENT_ENGINE_BIND is an address the network reaches, the engine is
		// published on loopback only and the agent serves its port there, with the door of TLS mode in front and no TLS (runPlain). That takes the
		// host's network, where no -p keeps the API to one address: AGENT_LISTEN has to.
		if a, _ := netip.ParseAddr(c.bind); !a.IsLoopback() {
			host, _, _ := net.SplitHostPort(c.listen)
			if h, _ := netip.ParseAddr(host); h.IsUnspecified() {
				return fail("AGENT_LISTEN", "must be one address of this machine, never 0.0.0.0, unless AGENT_ENGINE_BIND is loopback: the agent is on the host's network")
			}
			c.door, c.bind = net.JoinHostPort(c.bind, enginePort), "127.0.0.1"
		}
	case "1":
		c.tls = true
		if p, ok := listenPort(c.engineTLS); !ok || p == agentPort {
			return fail("AGENT_ENGINE_TLS_LISTEN", listenRule+", other than the port of AGENT_LISTEN; it is required with AGENT_TLS=1")
		}
		if a, _ := netip.ParseAddr(c.bind); !a.IsLoopback() {
			return fail("AGENT_ENGINE_BIND", "must be 127.0.0.1 or ::1 with AGENT_TLS=1: the engine's port stays next to its own TLS door")
		}
	default:
		return fail("AGENT_TLS", "must be empty or 1")
	}

	switch getenv("AGENT_PULL_AT_START") {
	case "":
	case "1":
		if allowed != 1 {
			return fail("AGENT_PULL_AT_START", "needs exactly one entry in AGENT_ALLOWED_IMAGES")
		}
		c.pullAtStart = true
	default:
		return fail("AGENT_PULL_AT_START", "must be empty or 1")
	}

	c.volume = cmp.Or(getenv("AGENT_CACHE_VOLUME"), "carmona-hf-cache")
	if !volumeRe.MatchString(c.volume) {
		return fail("AGENT_CACHE_VOLUME", "must be a volume name of letters, digits, _ . - (a path is refused)")
	}

	c.socket = cmp.Or(getenv("AGENT_DOCKER_SOCKET"), "/var/run/docker.sock")
	if !strings.HasPrefix(c.socket, "/") {
		return fail("AGENT_DOCKER_SOCKET", "must be an absolute path")
	}

	c.cacheDir = cmp.Or(getenv("AGENT_CACHE_DIR"), "/cache")
	if !strings.HasPrefix(c.cacheDir, "/") {
		return fail("AGENT_CACHE_DIR", "must be an absolute path")
	}
	return c, nil
}

// listenPort reads host:port by the rule of AGENT_LISTEN: a host (not empty, not ::) and a port from 1 to 65535.
func listenPort(s string) (uint64, bool) {
	host, port, err := net.SplitHostPort(s)
	n, perr := strconv.ParseUint(port, 10, 16)
	a, aerr := netip.ParseAddr(host)
	return n, err == nil && host != "" && perr == nil && n != 0 && !(aerr == nil && a.Is6() && a.IsUnspecified())
}

func main() {
	l := log.New(os.Stderr, "machine-agent: ", log.LstdFlags)
	c, err := loadConfig(os.Getenv)
	if err != nil {
		l.Fatal(err)
	}
	os.Unsetenv("AGENT_KEY") // read once; the engine container and anything the agent starts must not inherit it
	a := newAgent(c.key, c.entries, newDocker(c.socket, c.bind, c.volume), l)
	a.cacheDir = c.cacheDir
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if c.pullAtStart {
		go a.bootPull(ctx)
	}
	if c.tls {
		if err := runTLS(ctx, c, a, l); err != nil {
			l.Fatal("TLS mode: a door ended") // not err: a Go network error text is never logged here
		}
		return
	}
	if err := runPlain(ctx, c, a, l); err != nil {
		l.Fatal(err)
	}
}

// runPlain serves the API over plain http, and the engine's door when there is one (c.door), until ctx ends.
func runPlain(ctx context.Context, c config, a *Agent, l *log.Logger) error {
	srv := &http.Server{
		Addr:              c.listen,
		Handler:           a,
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          l,
	}
	// no error log, as on the TLS doors: the server's own text holds a client address and a Go network error
	door := &http.Server{Handler: newEngineProxy(net.JoinHostPort(c.bind, enginePort)), ReadHeaderTimeout: 5 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	if c.door != "" {
		ln, err := net.Listen("tcp", c.door)
		if err != nil && !errors.Is(err, syscall.EADDRINUSE) { // no engine could be reached: better not start at all
			return errors.New("AGENT_ENGINE_BIND must be an address of this machine, and the agent must run with --network host")
		}
		go serveDoor(ctx, door, c.door, ln, l)
	}
	done := make(chan struct{})
	go func() { // docker stop sends SIGTERM: finish what is in flight, then leave
		defer close(done)
		<-ctx.Done()
		down, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(down)
		door.Shutdown(down)
	}()
	l.Printf("listening on %s", c.listen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-done
	return nil
}

// serveDoor serves the engine's door on ln, or, when addr was taken at start (ln is nil), as soon as it is free: an engine that an older agent
// started is published on that very address, and it serves on until it is stopped.
func serveDoor(ctx context.Context, door *http.Server, addr string, ln net.Listener, l *log.Logger) {
	if ln == nil {
		l.Printf("%s is taken: the engine's door waits until it is free", addr)
	}
	for ln == nil {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
		ln, _ = net.Listen("tcp", addr)
	}
	l.Printf("listening on %s (engine door)", addr)
	door.Serve(ln) // ends with door.Shutdown
}
