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
	listen, key, bind, volume, socket, cacheDir string
	entries                                     []string
}

var (
	imageRe  = regexp.MustCompile(`^[^\s@,]+@sha256:[0-9a-f]{64}$`)
	volumeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$`) // a name: never a path, so never a bind mount
	secretRe = regexp.MustCompile(`^[\x21-\x7E]{32,}$`)
)

func loadConfig(getenv func(string) string) (config, error) {
	var c config
	fail := func(name, rule string) (config, error) { return config{}, fmt.Errorf("%s %s", name, rule) }

	c.listen = getenv("AGENT_LISTEN")
	host, port, err := net.SplitHostPort(c.listen)
	n, perr := strconv.ParseUint(port, 10, 16)
	if a, aerr := netip.ParseAddr(host); err != nil || host == "" || perr != nil || n == 0 || aerr == nil && a.Is6() && a.IsUnspecified() {
		return fail("AGENT_LISTEN", "must be host:port with a host (an empty host or :: is refused) and a port from 1 to 65535")
	}

	b, err := os.ReadFile(cmp.Or(getenv("AGENT_KEY_FILE"), "/run/secrets/agent_key"))
	c.key = strings.TrimRight(string(b), "\r\n")
	if err != nil || !secretRe.MatchString(c.key) {
		return fail("AGENT_KEY_FILE", "must name a readable file with a key of 32 characters or more, visible and without spaces")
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

func main() {
	l := log.New(os.Stderr, "machine-agent: ", log.LstdFlags)
	c, err := loadConfig(os.Getenv)
	if err != nil {
		l.Fatal(err)
	}
	a := newAgent(c.key, c.entries, newDocker(c.socket, c.bind, c.volume), l)
	a.cacheDir = c.cacheDir
	srv := &http.Server{
		Addr:              c.listen,
		Handler:           a,
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          l,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
		l.Fatal(err)
	}
	<-done
}
