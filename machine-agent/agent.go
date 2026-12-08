package main

// The machine agent runs one engine container from an allow list (PLAN 3.6). This file holds the allow list.

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const keyEnv = "VLLM_API_KEY"

// request is the body of PUT /v1/engine/{id}.
type request struct {
	Image string            `json:"image"`
	Args  []string          `json:"args"`
	Env   map[string]string `json:"env"`
}

// refusal is what validate answers when it says no: the HTTP status, the code, and the first offending flag or env name.
type refusal struct {
	status int
	code   string
	flag   string
}

var (
	idRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	repoRe = regexp.MustCompile(`^\w[\w.-]*/\w[\w.-]*$`)
	revRe  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	nameRe = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,128}$`)
	keyRe  = regexp.MustCompile(`^[\x21-\x7E]{16,256}$`)
	intRe  = regexp.MustCompile(`^[1-9][0-9]{0,6}$`)
	fracRe = regexp.MustCompile(`^0\.([0-9]{1,2})$`)
)

func validID(id string) bool { return idRe.MatchString(id) }

// A flag of the table of PLAN 3.6: ok checks its value; a flag without ok takes none.
type rule struct{ ok func(string) bool }

func exactly(want string) func(string) bool { return func(v string) bool { return v == want } }
func oneOf(want ...string) func(string) bool { return func(v string) bool { return slices.Contains(want, v) } }
func matches(re *regexp.Regexp) func(string) bool { return re.MatchString }
func between(lo, hi int) func(string) bool {
	return func(v string) bool {
		n, err := strconv.Atoi(v)
		return intRe.MatchString(v) && err == nil && n >= lo && n <= hi
	}
}

// memory is 0.N or 0.NN from 0.10 to 0.98.
func memory(v string) bool {
	m := fracRe.FindStringSubmatch(v)
	if m == nil {
		return false
	}
	n, _ := strconv.Atoi(m[1])
	if len(m[1]) == 1 {
		n *= 10
	}
	return n >= 10 && n <= 98
}

var flags = map[string]rule{
	"--revision":                    {matches(revRe)},
	"--served-model-name":           {matches(nameRe)},
	"--host":                        {exactly("0.0.0.0")},
	"--port":                        {exactly("8000")},
	"--max-model-len":               {between(256, 1048576)},
	"--max-num-seqs":                {between(1, 64)},
	"--max-num-queued-reqs":         {between(1, 64)},
	"--shutdown-timeout":            {exactly("600")},
	"--kv-cache-dtype":              {oneOf("auto", "fp8")},
	"--gpu-memory-utilization":      {memory},
	"--scheduling-policy":           {exactly("priority")},
	"--tool-call-parser":            {exactly("hermes")}, // a new parser is a new row here and in the recipe's map
	"--tensor-parallel-size":        {between(2, 8)},
	"--enable-prompt-tokens-details": {},
	"--enable-per-request-metrics":  {},
	"--enable-auto-tool-choice":     {},
}

var required = []string{"--revision", "--served-model-name", "--host", "--port"}

// clean keeps the characters of [A-Za-z0-9_-], at most 40: the only text the agent ever puts in an error about a request.
func clean(s string) string {
	b := make([]byte, 0, 40)
	for i := 0; i < len(s) && len(b) < 40; i++ {
		if c := s[i]; c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			b = append(b, c)
		}
	}
	return string(b)
}

func notAllowed(name string) *refusal { return &refusal{422, "argument_not_allowed", clean(name)} }

// validate is the allow list: a pure function, nil when the request may run. The order of the checks is the order of
// PLAN 3.6 (image, env, args), so the first offender is the same every time.
func validate(allowed []string, r request) *refusal {
	if !slices.Contains(allowed, r.Image) {
		return &refusal{422, "image_not_allowed", ""}
	}
	for _, name := range slices.Sorted(maps.Keys(r.Env)) {
		if name != keyEnv {
			return notAllowed(name)
		}
	}
	if !keyRe.MatchString(r.Env[keyEnv]) {
		return notAllowed(keyEnv)
	}
	a := r.Args
	if len(a) == 0 || len(a[0]) > 200 || !repoRe.MatchString(a[0]) {
		return notAllowed("repository")
	}
	seen := map[string]bool{}
	last := "repository" // a stray value is named by the flag before it, never by itself
	for i := 1; i < len(a); i++ {
		t := a[i]
		rl, known := flags[t]
		if !known {
			if strings.HasPrefix(t, "-") {
				return notAllowed(t)
			}
			return notAllowed(last)
		}
		last = t
		if seen[t] {
			return notAllowed(t)
		}
		seen[t] = true
		if rl.ok == nil {
			continue
		}
		i++
		if i >= len(a) || strings.HasPrefix(a[i], "-") || !rl.ok(a[i]) {
			return notAllowed(t)
		}
	}
	for _, f := range required {
		if !seen[f] {
			return notAllowed(f)
		}
	}
	return nil
}
