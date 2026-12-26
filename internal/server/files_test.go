package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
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
