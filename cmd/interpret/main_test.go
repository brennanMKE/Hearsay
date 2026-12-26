package main

import (
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/turn"
)

func clip(seconds int) []byte {
	b := append([]byte("RIFF\x00\x00\x00\x00WAVEfmt "), 16, 0, 0, 0, 1, 0, 1, 0)
	b = binary.LittleEndian.AppendUint32(b, 16000)
	b = binary.LittleEndian.AppendUint32(b, 32000)
	b = append(b, 2, 0, 16, 0)
	b = append(b, "LIST\x03\x00\x00\x00abc\x00data"...) // an odd size gets a filler
	b = binary.LittleEndian.AppendUint32(b, uint32(seconds*32000))
	return append(b, make([]byte, seconds*32000)...)
}

func TestWAVLength(t *testing.T) {
	good := clip(2)
	for name, c := range map[string]struct {
		b    []byte
		want time.Duration
	}{
		"two seconds": {good, 2 * time.Second},
		"cut short":   {good[:len(good)-32000], time.Second},
		"no data":     {good[:40], 0},
		"not a WAV":   {[]byte("ID3 something else"), 0},
		"empty":       {nil, 0},
	} {
		if got := wavLength(c.b); got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

func TestSoundIsSavedOnlyWhereToldTo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, map[string]string{
			"/v1/transcribe":       `{"text":"Hola.","language":"es"}`,
			"/v1/chat/completions": `{"choices":[{"message":{"content":"Hello."}}]}`,
			"/v1/info":             `{"language_voices":{"en":["female"]},"formats":["mp3"]}`,
			"/v1/speak":            "ID3 a made-up clip",
		}[r.URL.Path])
	}))
	defer server.Close()
	here := settings.Server{URL: server.URL}
	s := settings.Settings{
		Earshot: []settings.Server{here}, Mouthpiece: []settings.Server{here},
		Translator: []settings.Translator{{Server: settings.Server{URL: server.URL + "/v1"}}},
	}
	in, out := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	file := filepath.Join(in, "hello.wav")
	if err := os.WriteFile(file, clip(1), 0o600); err != nil {
		t.Fatal(err)
	}
	files := func() (n int) {
		for _, dir := range []string{".", in, out} {
			list, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			n += len(list)
		}
		return n
	}
	var printed strings.Builder
	r := turn.Request{To: "en"}
	if err := run(t.Context(), &printed, s, r, "", []string{file}); err != nil || files() != 1 {
		t.Errorf("got %v and %d files, want only the recording", err, files())
	}
	for _, want := range []string{"Heard (es): Hola.", "Translation (en): Hello.", "| hello.wav | 1.00 s |"} {
		if !strings.Contains(printed.String(), want) {
			t.Errorf("%q is not in:\n%s", want, printed.String())
		}
	}
	if err := run(t.Context(), io.Discard, s, r, out, []string{file}); err != nil {
		t.Error(err)
	}
	if b, err := os.ReadFile(filepath.Join(out, "hello-spoken-1.mp3")); err != nil || string(b) != "ID3 a made-up clip" {
		t.Errorf("got %q, %v", b, err)
	}
	if err := run(t.Context(), io.Discard, s, r, out, []string{file}); err == nil {
		t.Error("a saved sound was replaced")
	}
	if err := run(t.Context(), io.Discard, s, r, "", []string{file + " that is not there"}); err == nil {
		t.Error("a missing file is no error")
	}
}
