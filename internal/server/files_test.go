package server

import (
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/brennanMKE/Hearsay/web"
)

// Safari asks for the first two bytes of a sound, and does not play it unless
// it gets just those.
func TestPartOfASound(t *testing.T) {
	h, err := New(Config{
		Files: fstest.MapFS{"clip.wav": {Data: []byte("RIFF1234")}},
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "http://localhost/clip.wav", nil)
	r.Header.Set("Range", "bytes=0-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusPartialContent || w.Body.String() != "RI" {
		t.Errorf("got %d %q, want 206 %q", w.Code, w.Body, "RI")
	}
	if got := w.Header().Get("Content-Range"); got != "bytes 0-1/8" {
		t.Errorf("Content-Range is %q", got)
	}
	if got := w.Header().Get("Content-Type"); got != "audio/wav" {
		t.Errorf("Content-Type is %q", got)
	}
}

func TestVersionOfThePage(t *testing.T) {
	version := func(files fstest.MapFS) string {
		t.Helper()
		h, err := New(Config{Log: slog.New(slog.DiscardHandler), Files: files})
		if err != nil {
			t.Fatal(err)
		}
		var said struct{ Version string }
		w := do(h, httptest.NewRequest("GET", "http://localhost/version", nil))
		if err := json.Unmarshal(w.Body.Bytes(), &said); err != nil || said.Version == "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("got %d %q %v", w.Code, w.Body, w.Header())
		}
		page := do(h, httptest.NewRequest("GET", "http://localhost/", nil)).Body.String()
		if want := `<meta name="version" content="` + said.Version + `">`; !strings.Contains(page, want) {
			t.Errorf("the page is %q, without %s", page, want)
		}
		return said.Version
	}
	files := func(script, code string) fstest.MapFS {
		return fstest.MapFS{"index.html": {Data: []byte("<title>x</title>" + noVersion)}, "a/b.js": {Data: []byte(script)}, "web.go": {Data: []byte(code)}}
	}
	first := version(files("one", "one"))
	if again := version(files("one", "two")); again != first {
		t.Error("the same page has another version")
	}
	if next := version(files("two", "one")); next == first {
		t.Error("another page has the same version")
	}
	if data, err := fs.ReadFile(web.Files, "index.html"); err != nil || strings.Count(string(data), noVersion) != 1 {
		t.Error("the real page has no place for its version")
	}
}
