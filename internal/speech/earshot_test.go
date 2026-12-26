package speech

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

const (
	secret = "made-up-token"
	said   = "words from a private talk"
)

// standIn is a server that counts its requests.
type standIn struct {
	*httptest.Server
	asked  atomic.Int32
	answer atomic.Value // http.HandlerFunc
}

func start(t *testing.T, answer http.HandlerFunc) *standIn {
	t.Helper()
	s := &standIn{}
	s.answer.Store(answer)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.asked.Add(1)
		s.answer.Load().(http.HandlerFunc)(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func reply(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func problem(status int, code string) http.HandlerFunc {
	return reply(status, `{"error":{"code":"`+code+`","message":"`+said+`"}}`)
}

// hang waits until the client gives up.
func hang(_ http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	<-r.Context().Done()
}

var hello = reply(200, `{"text":" Hola. ","language":"es","language_probability":null,"segments":[]}`)

func client(servers ...*standIn) *Earshot {
	var list []settings.Server
	for _, s := range servers {
		list = append(list, settings.Server{URL: s.URL, Token: settings.NewToken(secret)})
	}
	return NewEarshot(list)
}

func wantAsked(t *testing.T, want int32, s *standIn) {
	t.Helper()
	if got := s.asked.Load(); got != want {
		t.Errorf("the server was asked %d times, want %d", got, want)
	}
}

func TestListenSendsWhatTheContractSays(t *testing.T) {
	for _, language := range []string{"es", ""} {
		s := start(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.URL.Path != "/earshot/v1/transcribe" {
				t.Errorf("got %s %s", r.Method, r.URL.Path)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer "+secret {
				t.Error("the token is wrong")
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
				return
			}
			values, sent := r.MultipartForm.Value["language"]
			if sent != (language != "") || sent && (len(values) != 1 || values[0] != language) {
				t.Errorf("sent language %q, want %q", values, language)
			}
			files := r.MultipartForm.File["file"]
			if len(files) != 1 {
				t.Errorf("sent %d files", len(files))
				return
			}
			if got := files[0].Header.Get("Content-Type"); got != "" {
				t.Errorf("sent Content-Type %q", got)
			}
			f, err := files[0].Open()
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			if got, _ := io.ReadAll(f); string(got) != "RIFF\x00\xff" {
				t.Errorf("sent recording %q", got)
			}
			hello(w, r)
		})
		e := NewEarshot([]settings.Server{{URL: s.URL + "/earshot", Token: settings.NewToken(secret)}})
		got, err := e.Listen(t.Context(), []byte("RIFF\x00\xff"), language)
		if err != nil || got != (Heard{Text: "Hola.", Language: "es"}) {
			t.Errorf("got %+v, %v", got, err)
		}
		wantAsked(t, 1, s)
	}
}

func TestNothingHeardIsNotAnError(t *testing.T) {
	for name, answer := range map[string]http.HandlerFunc{
		"no_speech": problem(422, "no_speech"),
		"no text":   reply(200, `{"text":" \n","language":"en"}`),
	} {
		first, second := start(t, answer), start(t, hello)
		got, err := client(first, second).Listen(t.Context(), []byte("x"), "")
		if err != nil || got != (Heard{Nothing: true}) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
		wantAsked(t, 0, second)
	}
}

func TestBusyServerIsPassedOverButDoesNotRest(t *testing.T) {
	first, second := start(t, problem(503, "busy")), start(t, hello)
	e := client(first, second)
	for range 2 {
		if got, err := e.Listen(t.Context(), []byte("x"), ""); err != nil || got.Text != "Hola." {
			t.Fatalf("got %+v, %v", got, err)
		}
	}
	wantAsked(t, 2, first)
	wantAsked(t, 2, second)
}

// Earshot can say that it is busy before it reads the recording.
func TestBusyIsHeardDuringALongUpload(t *testing.T) {
	s := start(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Connection", "close")
		w.WriteHeader(503)
		_, _ = io.WriteString(w, `{"error":{"code":"busy"}}`)
	})
	for range 10 {
		_, err := client(s).Listen(t.Context(), make([]byte, MaxRecording), "")
		if !errors.Is(err, ErrBusy) {
			t.Fatalf("got %v, want busy", err)
		}
	}
}

func TestDownServerRests(t *testing.T) {
	for name, answer := range map[string]http.HandlerFunc{
		"unavailable":      problem(503, "unavailable"),
		"proxy":            reply(502, "Bad Gateway"),
		"bare 503":         reply(503, ""),
		"redirect":         func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/other", 307) },
		"another server":   reply(200, "<html>"+said),
		"other JSON":       reply(200, `{"message":"hi"}`),
		"too long a reply": reply(200, `{"text":"`+strings.Repeat("x", maxTranscript)+`"}`),
		"cut off": func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		},
		"silent": hang,
	} {
		t.Run(name, func(t *testing.T) {
			first, second := start(t, answer), start(t, hello)
			e := client(first, second)
			now := time.Now()
			e.pool.now = func() time.Time { return now }
			e.pool.client.Timeout = 300 * time.Millisecond
			listen := func() {
				t.Helper()
				if got, err := e.Listen(t.Context(), []byte("x"), ""); err != nil || got.Text != "Hola." {
					t.Fatalf("got %+v, %v", got, err)
				}
			}
			listen()
			wantAsked(t, 1, first)
			listen()
			wantAsked(t, 1, first)
			first.answer.Store(hello)
			now = now.Add(restTime)
			listen()
			wantAsked(t, 2, first)
			wantAsked(t, 2, second)
		})
	}
}

func TestRestingServersAreTheLastResort(t *testing.T) {
	first, second := start(t, problem(503, "unavailable")), start(t, hello)
	e := client(first, second)
	if _, err := e.Listen(t.Context(), []byte("x"), ""); err != nil {
		t.Fatal(err)
	}
	// The second is busy, so there is no need to try the first yet.
	second.answer.Store(problem(503, "busy"))
	if _, err := e.Listen(t.Context(), []byte("x"), ""); !errors.Is(err, ErrBusy) {
		t.Errorf("got %v, want busy", err)
	}
	wantAsked(t, 1, first)
	// The second is down, and the first is back.
	second.Close()
	first.answer.Store(hello)
	if _, err := e.Listen(t.Context(), []byte("x"), ""); err != nil {
		t.Error(err)
	}
	wantAsked(t, 2, first)
}

func TestErrorsCanBeToldApart(t *testing.T) {
	down, busy := problem(503, "unavailable"), problem(503, "busy")
	for _, c := range []struct {
		name          string
		first, second http.HandlerFunc
		want          error
	}{
		{"all busy", busy, busy, ErrBusy},
		{"one busy, one down", busy, down, ErrBusy},
		{"one down, one busy", down, busy, ErrBusy},
		{"all down", down, down, ErrDown},
		{"token refused", problem(401, "unauthorized"), hello, ErrRefused},
	} {
		first, second := start(t, c.first), start(t, c.second)
		got, err := client(first, second).Listen(t.Context(), []byte("x"), "")
		if got != (Heard{}) {
			t.Errorf("%s: got %+v with an error", c.name, got)
		}
		for _, kind := range []error{ErrBusy, ErrDown, ErrRefused} {
			if errors.Is(err, kind) != (kind == c.want) {
				t.Errorf("%s: got %v, want %v", c.name, err, c.want)
			}
		}
	}
	if _, err := NewEarshot(nil).Listen(t.Context(), []byte("x"), ""); !errors.Is(err, ErrDown) {
		t.Errorf("no servers: got %v", err)
	}
}

func TestBadRequestIsNotSentAgain(t *testing.T) {
	for status, code := range map[int]string{400: "bad_request", 413: "too_large", 415: "unsupported_media"} {
		first, second := start(t, problem(status, code)), start(t, hello)
		_, err := client(first, second).Listen(t.Context(), []byte("x"), "")
		var rejected *Rejected
		if !errors.As(err, &rejected) || rejected.Status != status || rejected.Code != code {
			t.Errorf("got %v, want %s", err, code)
		}
		wantAsked(t, 1, first)
		wantAsked(t, 0, second)
	}
}

func TestTooLargeARecordingIsNotSent(t *testing.T) {
	s := start(t, hello)
	_, err := client(s).Listen(t.Context(), make([]byte, MaxRecording+1), "")
	var rejected *Rejected
	if !errors.As(err, &rejected) || rejected.Code != "too_large" {
		t.Errorf("got %v", err)
	}
	wantAsked(t, 0, s)
}

func TestGivingUpStopsAndBlamesNoServer(t *testing.T) {
	first, second := start(t, hang), start(t, hello)
	e := client(first, second)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := e.Listen(ctx, []byte("x"), ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
	wantAsked(t, 0, second)
	if _, resting := e.pool.order(); len(resting) > 0 {
		t.Error("the server rests")
	}
}

func TestLastServerGetsMoreTime(t *testing.T) {
	slowly := func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-time.After(400 * time.Millisecond):
			_, _ = io.WriteString(w, "ok")
		case <-r.Context().Done():
		}
	}
	first, second := start(t, slowly), start(t, slowly)
	p := client(first, second).pool
	c := call{method: "GET", path: "/", maxReply: 10, quick: 100 * time.Millisecond, slow: 10 * time.Second,
		read: func(body []byte) bool { return bytes.Equal(body, []byte("ok")) }}
	// The second time, the first server rests and the second is the last one awake.
	for range 2 {
		if err := p.do(t.Context(), c); err != nil {
			t.Fatal(err)
		}
	}
	wantAsked(t, 1, first)
	wantAsked(t, 2, second)
}

func TestErrorsHoldNoSecrets(t *testing.T) {
	leak := secret + " " + said
	garbled := func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_, _ = io.WriteString(conn, leak+"\r\n\r\n") // Go's error repeats this
		_ = conn.Close()
	}
	for name, answer := range map[string]http.HandlerFunc{
		"unknown code": problem(400, leak),
		"refused":      problem(401, leak),
		"unavailable":  problem(503, leak),
		"not JSON":     reply(200, leak),
		"garbled":      garbled,
		"redirect":     func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "http://"+secret+".invalid/", 302) },
	} {
		s := start(t, answer)
		_, err := client(s).Listen(t.Context(), []byte("x"), "")
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		for _, hidden := range []string{secret, said, strings.TrimPrefix(s.URL, "http://")} {
			if strings.Contains(err.Error(), hidden) {
				t.Errorf("%s: the error holds %q", name, hidden)
			}
		}
	}
}
