package main

// The agent's entry point and its configuration (PLAN 3.6). Everything comes from the environment. A missing or bad value
// stops the agent at start with the variable named and never its value: a value may be a path, and the key is in a file.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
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
	listen, key, bind, volume, socket, cacheDir, engineTLS, door string
	entries                                                []string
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

	refs := map[string]bool{}
	for _, e := range strings.Split(getenv("AGENT_ALLOWED_IMAGES"), ",") {
		e = strings.TrimSpace(e)
		kind, ref := parseEntry(e)
		_, known := kinds[kind]
		if !known || !imageRe.MatchString(ref) || refs[ref] {
			return fail("AGENT_ALLOWED_IMAGES", "must be a comma list of entries, each an image reference that ends in @sha256: and 64 hex, once, optionally after vllm=, basalt= or llamacpp=")
		}
		refs[ref] = true
		c.entries = append(c.entries, e)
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
		if len(c.entries) != 1 {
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

// runPlain serves the API over plain http until ctx ends.
func runPlain(ctx context.Context, c config, a *Agent, l *log.Logger) error {
	srv := &http.Server{
		Addr:              c.listen,
		Handler:           a,
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          l,
	}
	done := make(chan struct{})
	go func() { // docker stop sends SIGTERM: finish what is in flight, then leave
		defer close(done)
		<-ctx.Done()
		down, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(down)
	}()
	l.Printf("listening on %s", c.listen)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-done
	return nil
}
