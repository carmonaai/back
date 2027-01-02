package main

// A transcription engine answers with the words of a sound file: the engine's door passes its one call as it arrives, and the vllm table takes
// --dtype float16.

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"testing"
	"time"
)

func TestTheDoorPassesASoundFileAsItCame(t *testing.T) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("model", "org-1/example")
	file, err := form.CreateFormFile("file", "sound.wav")
	if err != nil {
		t.Fatal(err)
	}
	file.Write(bytes.Repeat([]byte("sound"), 5_000_000)) // 25,000,000 bytes
	form.Close()

	type arrived struct {
		contentType string
		length      int64
		sum         [sha256.Size]byte
	}
	engine := make(chan arrived, 1)
	u := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		engine <- arrived{r.Header.Get("Content-Type"), r.ContentLength, sha256.Sum256(b)}
	})
	res, err := http.Post(u.proxy(t).URL+"/v1/audio/transcriptions", form.FormDataContentType(), bytes.NewReader(body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("got %d, want the engine's 200", res.StatusCode)
	}
	want := arrived{form.FormDataContentType(), int64(body.Len()), sha256.Sum256(body.Bytes())}
	if got := <-engine; got != want {
		t.Errorf("the engine got %q, %d bytes, sha256 %x; want %q, %d bytes, sha256 %x", got.contentType, got.length, got.sum, want.contentType, want.length, want.sum)
	}
}

// The engine must have the first bytes while the caller is still sending: a door that read the whole file first would hold it all in memory.
func TestTheDoorDoesNotHoldASoundFileBack(t *testing.T) {
	started := make(chan struct{})
	u := newUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadFull(r.Body, make([]byte, 64<<10)); err == nil {
			close(started)
		}
		io.Copy(io.Discard, r.Body)
	})
	url := u.proxy(t).URL + "/v1/audio/transcriptions"
	body, caller := io.Pipe() // no length is declared
	answered := make(chan int, 1)
	go func() {
		status := 0
		if res, err := http.Post(url, "multipart/form-data; boundary=sound", body); err == nil {
			res.Body.Close()
			status = res.StatusCode
		}
		answered <- status
	}()
	go caller.Write(make([]byte, 1<<20))
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		caller.CloseWithError(errors.New("the engine got nothing"))
		t.Fatal("the engine has no byte of the file while the caller is still sending: the door holds it back, or refuses the call")
	}
	caller.Write(make([]byte, 1<<20)) // the rest
	caller.Close()
	if status := <-answered; status != 200 {
		t.Errorf("got %d, want the engine's 200", status)
	}
}

func TestNoOtherSoundPathPassesTheDoor(t *testing.T) {
	u := newUpstream(t, nil)
	p := u.proxy(t)
	for _, c := range []struct{ method, path string }{
		{"GET", "/v1/audio/transcriptions"}, {"POST", "/v1/audio/transcriptions/"}, {"POST", "/v1/audio/translations"}, {"POST", "/v1/audio/speech"},
	} {
		if code, body := ask(c.method, p.URL+c.path, ""); code != 404 || body != "" {
			t.Errorf("%s %s: %d %q, want 404 with no body", c.method, c.path, code, body)
		}
	}
	if n := u.hits.Load(); n != 0 {
		t.Errorf("%d refused requests reached the engine", n)
	}
}

// The engine is started with its window of 448 and the shutdown time of a chat engine, and without a runner.
func TestTheStartOfATranscriptionEngine(t *testing.T) {
	start := goodWith("--max-model-len", "448", "--shutdown-timeout", "600")
	if got := goodValidate(start); got != nil {
		t.Errorf("the start: refused: %+v", *got)
	}
	if got := goodValidate(append(slices.Clone(start), "--dtype", "float16")); got != nil {
		t.Errorf("files stored in float16: refused: %+v", *got)
	}
}

func TestVllmTakesOnlyFloat16AsDtype(t *testing.T) {
	for _, c := range []struct {
		name  string
		extra []string
	}{
		{"another width", []string{"--dtype", "bfloat16"}},
		{"the full width", []string{"--dtype", "float32"}},
		{"left to the engine", []string{"--dtype", "auto"}},
		{"no value", []string{"--dtype"}},
		{"twice", []string{"--dtype", "float16", "--dtype", "float16"}},
		{"flag and value in one word", []string{"--dtype=float16"}},
	} {
		if got := goodValidate(goodWith(c.extra...)); got == nil || got.status != 422 || got.code != "argument_not_allowed" || got.flag != "--dtype" {
			t.Errorf("%s: got %+v, want 422 argument_not_allowed --dtype", c.name, got)
		}
	}
	for kind, names := range acceptedFlags() {
		if got := slices.Contains(names, "--dtype"); got != (kind == "vllm" || kind == "omni") {
			t.Errorf("%s: takes --dtype: %v", kind, got)
		}
	}
}
