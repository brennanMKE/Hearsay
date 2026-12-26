package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
	"github.com/brennanMKE/Hearsay/internal/turn"
	"github.com/brennanMKE/Hearsay/web"
)

// The markers stand for what must never be logged, and for a token, which must
// not reach the page either.
const (
	said   = "MARKERSAID"
	meant  = "MARKERMEANT"
	sound  = "MARKERSOUND"
	secret = "MARKERTOKEN"
)

// buffer is safe for concurrent use.
type buffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

// upstream stands in for all three servers behind the real interpreter.
type upstream struct {
	listen, translate, speak, info http.HandlerFunc
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func chat(text string) http.HandlerFunc {
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": text}}}})
	return answer(200, string(body))
}

func newUpstream(t *testing.T) (*upstream, *turn.Interpreter) {
	t.Helper()
	u := &upstream{info: answer(200, `{"language_voices":{"en":["female"]},"formats":["mp3"]}`)}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+secret {
			t.Error("the token is wrong")
		}
		// Reading it all lets this server notice a hang-up.
		_, _ = io.Copy(io.Discard, r.Body)
		switch r.URL.Path {
		case "/ear/v1/transcribe":
			u.listen(w, r)
		case "/model/v1/chat/completions":
			u.translate(w, r)
		case "/mouth/v1/speak":
			u.speak(w, r)
		case "/mouth/v1/info":
			u.info(w, r)
		}
	}))
	t.Cleanup(s.Close)
	token := settings.NewToken(secret)
	return u, turn.New(settings.Settings{
		Earshot:    []settings.Server{{URL: s.URL + "/ear", Token: token}},
		Mouthpiece: []settings.Server{{URL: s.URL + "/mouth", Token: token}},
		Translator: []settings.Translator{{Server: settings.Server{URL: s.URL + "/model/v1", Token: token}, Model: "stand-in"}},
	})
}

// catchLogs sends everything that could be logged to one place, and moves to
// an empty folder, which is also the one for temporary files.
func catchLogs(t *testing.T) (logs *buffer, folder string) {
	t.Helper()
	logs = &buffer{}
	oldOutput, oldSlog := log.Writer(), slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	log.SetOutput(logs)
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = write, write
	copied := make(chan struct{})
	go func() {
		defer close(copied)
		_, _ = io.Copy(logs, read)
	}()
	folder = t.TempDir()
	t.Chdir(folder)
	t.Setenv("TMPDIR", folder)
	t.Cleanup(func() {
		os.Stdout, os.Stderr = stdout, stderr
		write.Close()
		<-copied
		slog.SetDefault(oldSlog)
		log.SetOutput(oldOutput)
		if s := logs.String(); strings.Contains(s, "MARKER") {
			t.Errorf("something private was logged:\n%s", s)
		}
	})
	return logs, folder
}

type exchange struct{ path, kind, body string }

var (
	listening   = exchange{"/api/listen?language=es", "audio/wav", sound}
	translating = exchange{"/api/translate", "application/json", `{"text":"` + said + `","from":"es","to":"en","earlier":[{"text":"` + said + `","translation":"` + meant + `"}]}`}
	speaking    = exchange{"/api/speak", "application/json", `{"text":"` + meant + `","language":"en"}`}
)

func (e exchange) send(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Post(url+e.path, e.kind, strings.NewReader(e.body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

func serveLogged(t *testing.T, i Interpreter) string {
	t.Helper()
	h, err := New(Config{Interpreter: i, Files: web.Files, Log: slog.Default()})
	if err != nil {
		t.Fatal(err)
	}
	return serve(t, h, func(s *http.Server) { s.ErrorLog = HTTPServer("", h, slog.Default()).ErrorLog })
}

func TestNothingPrivateIsLoggedOrStored(t *testing.T) {
	logs, folder := catchLogs(t)
	u, i := newUpstream(t)
	url := serveLogged(t, i)
	// What a server says about a failure can repeat anything.
	all := said + " " + meant + " " + sound + " " + secret
	broken := func(code string) string {
		return `{"error":{"code":"` + code + `","type":"` + all + `","message":"` + all + `"}}`
	}

	step := func(name string, e exchange, set *http.HandlerFunc, with http.HandlerFunc, status int, holds string) {
		t.Helper()
		*set = with
		got, body := e.send(t, url)
		if got != status || !strings.Contains(body, holds) {
			t.Errorf("%s: got %d %s, want %d with %s", name, got, body, status, holds)
		}
		if strings.Contains(body, secret) || got != 200 && strings.Contains(body, "MARKER") {
			t.Errorf("%s: the page got something private: %s", name, body)
		}
	}
	step("heard", listening, &u.listen, answer(200, `{"text":"`+said+`","language":"es"}`), 200, said)
	step("translated", translating, &u.translate, chat(meant), 200, meant)
	step("spoken", speaking, &u.speak, answer(200, "ID3 "+sound), 200, sound)

	for _, s := range []struct {
		name string
		exchange
		set *http.HandlerFunc
	}{{"listen", listening, &u.listen}, {"translate", translating, &u.translate}, {"speak", speaking, &u.speak}} {
		step(s.name+" fails", s.exchange, s.set, answer(500, broken(all)), 503, `"down"`)
		step(s.name+" refuses the token", s.exchange, s.set, answer(401, broken("unauthorized")), 503, `"down"`)
		step(s.name+" sends nonsense", s.exchange, s.set, answer(200, all), 503, `"down"`)
	}
	step("listen rejects", listening, &u.listen, answer(400, broken(all)), 400, `"bad_request"`)
	step("speak rejects", speaking, &u.speak, answer(400, broken(all)), 400, `"bad_request"`)
	step("nothing heard", listening, &u.listen, answer(422, broken("no_speech")), 200, `"nothing_heard"`)
	step("listen is busy", listening, &u.listen, answer(503, broken("busy")), 503, `"busy"`)
	step("wrong language", translating, &u.translate, chat("Мы встретимся завтра утром на вокзале "+meant), 502, `"wrong_language"`)
	step("bad JSON", exchange{translating.path, translating.kind, `{"` + all + `":1}`}, &u.translate, nil, 400, `"bad_request"`)
	step("bad language", exchange{"/api/listen?language=" + said, listening.kind, sound}, &u.listen, nil, 400, `"bad_request"`)
	step("bad type", exchange{listening.path, said, sound}, &u.listen, nil, 415, `"unsupported_media"`)
	step("bad path", exchange{"/api/" + said, listening.kind, sound}, &u.listen, nil, 404, `"not_found"`)

	for _, want := range []string{"code=busy", "code=down", "code=wrong_language", "code=bad_request", `reason="the token was refused"`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("the log lacks %s, so this proves little:\n%s", want, logs)
		}
	}
	if files, err := os.ReadDir(folder); err != nil || len(files) > 0 {
		t.Errorf("files were left: %v %v", files, err)
	}
}

func TestPanicsAndErrorsRepeatNothing(t *testing.T) {
	logs, _ := catchLogs(t)
	url := serveLogged(t, &fake{
		listen:    func(_ context.Context, b []byte, _ string) (speech.Heard, error) { panic(string(b)) },
		translate: func(_ context.Context, r translate.Request) (translate.Result, error) { panic(errors.New(r.Text)) },
		// Even an error that breaks its promise is not repeated.
		speak: func(_ context.Context, text, _, _ string) (speech.Spoken, error) {
			return speech.Spoken{}, errors.New(text + secret)
		},
	})
	for e, want := range map[exchange]string{
		listening:   `{"error":{"code":"internal"}}`,
		translating: `{"error":{"code":"internal"}}`,
		speaking:    `{"error":{"code":"down"}}`,
	} {
		if _, body := e.send(t, url); body != want {
			t.Errorf("%s got %s", e.path, body)
		}
	}
	if s := logs.String(); strings.Count(s, "msg=panic") != 2 || !strings.Contains(s, "TestPanicsAndErrorsRepeatNothing") {
		t.Errorf("the log does not say where the panics were:\n%s", s)
	}
}

func TestHangingUpStopsTheWork(t *testing.T) {
	logs, _ := catchLogs(t)
	u, i := newUpstream(t)
	url := serveLogged(t, i)
	started, stopped := make(chan struct{}), make(chan struct{})
	hang := func(_ http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			stopped <- struct{}{}
		case <-time.After(5 * time.Second):
		}
	}
	u.listen, u.translate, u.speak = hang, hang, hang
	for _, e := range []exchange{listening, translating, speaking} {
		ctx, hangUp := context.WithCancel(context.Background())
		r, err := http.NewRequestWithContext(ctx, "POST", url+e.path, strings.NewReader(e.body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Content-Type", e.kind)
		ended := make(chan error, 1)
		go func() {
			res, err := http.DefaultClient.Do(r)
			if err == nil {
				res.Body.Close()
			}
			ended <- err
		}()
		wait(t, started, e.path+" did not start")
		hangUp()
		wait(t, stopped, e.path+" went on after hanging up")
		if err := <-ended; !errors.Is(err, context.Canceled) {
			t.Errorf("%s: %v", e.path, err)
		}
	}
	if s := logs.String(); s != "" {
		t.Errorf("hanging up is no failure, but was logged:\n%s", s)
	}
}

func wait(t *testing.T, c <-chan struct{}, or string) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(4 * time.Second):
		t.Fatal(or)
	}
}
