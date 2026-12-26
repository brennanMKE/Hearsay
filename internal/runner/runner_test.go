package runner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

const testKey = "MARKERKEY-0123456789-0123456789-0123456789"

type model func(ctx context.Context, r translate.Request) (translate.Result, error)

func (m model) Translate(ctx context.Context, r translate.Request) (translate.Result, error) {
	return m(ctx, r)
}

type buffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *buffer) Write(p []byte) (int, error) { b.mu.Lock(); defer b.mu.Unlock(); return b.b.Write(p) }
func (b *buffer) String() string              { b.mu.Lock(); defer b.mu.Unlock(); return b.b.String() }

func newHub(t *testing.T) (*Hub, *httptest.Server) {
	h := NewHub(sha256.Sum256([]byte(testKey)))
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	t.Cleanup(h.Close)
	return h, s
}

// start runs a runner until the test ends, and waits until it is there.
func start(t *testing.T, h *Hub, server string, m model) *buffer {
	t.Helper()
	logs := &buffer{}
	c := &Client{Server: server, Key: testKey, Hosted: "none", Translator: m, Log: slog.New(slog.NewTextHandler(logs, nil)), Pause: time.Millisecond}
	ctx, stop := context.WithCancel(context.Background())
	ended := make(chan struct{})
	go func() { c.Run(ctx); close(ended) }()
	t.Cleanup(func() {
		stop()
		<-ended
		if strings.Contains(logs.String(), "MARKER") {
			t.Errorf("something private was logged:\n%s", logs)
		}
	})
	for range 500 {
		if h.isThere() {
			return logs
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("the runner did not come: %s", logs)
	return nil
}

func TestARunnerTranslates(t *testing.T) {
	h, s := newHub(t)
	request := translate.Request{Text: "MARKER 안녕하세요", From: "ko", To: "en", Earlier: []translate.Turn{{Text: "a", Translation: "b"}}, Again: true}
	if h.Hosted() != "" {
		t.Error("it is known who gets the words, before a runner came")
	}
	start(t, h, s.URL, func(_ context.Context, r translate.Request) (translate.Result, error) {
		if fmt.Sprint(r) != fmt.Sprint(request) {
			t.Errorf("got %v", r)
		}
		return translate.Result{Text: "MARKER Hello", Reasoned: true}, nil
	})
	for range 5 {
		out, err := h.Translate(t.Context(), request)
		if err != nil || out.Text != "MARKER Hello" || !out.Reasoned {
			t.Fatalf("got %v, %v", out, err)
		}
	}
	if h.Hosted() != "none" {
		t.Errorf("Hosted is %q", h.Hosted())
	}
}

func TestSeveralAtOnce(t *testing.T) {
	h, s := newHub(t)
	start(t, h, s.URL, func(_ context.Context, r translate.Request) (translate.Result, error) {
		time.Sleep(5 * time.Millisecond)
		return translate.Result{Text: "to " + r.Text}, nil
	})
	var all sync.WaitGroup
	for i := range 20 {
		all.Go(func() {
			text := fmt.Sprint(i)
			if out, err := h.Translate(t.Context(), translate.Request{Text: text}); err != nil || out.Text != "to "+text {
				t.Errorf("%s: got %v, %v", text, out, err)
			}
		})
	}
	all.Wait()
	if len(h.open) > 0 {
		t.Errorf("%d are left over", len(h.open))
	}
}

func TestErrorsKeepTheirKind(t *testing.T) {
	h, s := newHub(t)
	var fails error
	start(t, h, s.URL, func(context.Context, translate.Request) (translate.Result, error) {
		return translate.Result{Text: "MARKER half"}, fails
	})
	for _, k := range kinds {
		fails = errors.Join(errors.New("MARKER"), k.err)
		if out, err := h.Translate(t.Context(), translate.Request{}); !errors.Is(err, k.err) || out.Text != "" {
			t.Errorf("%s: got %v, %v", k.word, out, err)
		}
	}
	fails = errors.New("MARKER")
	if _, err := h.Translate(t.Context(), translate.Request{}); err == nil || strings.Contains(err.Error(), "MARKER") {
		t.Errorf("got %v", err)
	}
}

func TestWithoutARunnerItFailsAtOnce(t *testing.T) {
	h, _ := newHub(t)
	began := time.Now()
	if _, err := h.Translate(t.Context(), translate.Request{}); !errors.Is(err, translate.ErrDown) || time.Since(began) > time.Second {
		t.Errorf("got %v after %v", err, time.Since(began))
	}
}

func TestHangingUpLeavesNothing(t *testing.T) {
	h, s := newHub(t)
	begun, release := make(chan struct{}, 1), make(chan struct{})
	start(t, h, s.URL, func(context.Context, translate.Request) (translate.Result, error) {
		begun <- struct{}{}
		<-release
		return translate.Result{Text: "late"}, nil
	})
	ctx, cancel := context.WithCancel(t.Context())
	go func() { <-begun; cancel() }()
	if _, err := h.Translate(ctx, translate.Request{}); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	close(release)
	if out, err := h.Translate(t.Context(), translate.Request{}); err != nil || out.Text != "late" {
		t.Errorf("the next one got %v, %v", out, err)
	}
}

func TestOnlyTheRunnerGetsWork(t *testing.T) {
	_, s := newHub(t)
	ask := func(method, path, key, body string) int {
		r, _ := http.NewRequest(method, s.URL+path, strings.NewReader(body))
		if key != "" {
			r.Header.Set("Authorization", key)
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	good := "Bearer " + testKey
	for _, c := range []struct {
		method, path, key, body string
		want                    int
	}{
		{"POST", claimPath, "", `{}`, 401},
		{"POST", claimPath, "Bearer ", `{}`, 401},
		{"POST", claimPath, testKey, `{}`, 401},
		{"POST", claimPath, good + "x", `{}`, 401},
		{"POST", finishPath, "Bearer wrong", `{}`, 401},
		{"POST", "/runner/other", "", `{}`, 401},
		{"POST", "/runner/other", good, `{}`, 404},
		{"GET", claimPath, good, "", 405},
		{"POST", claimPath, good, `x`, 400},
		{"POST", claimPath, good, `{"version":0,"hosted":"none"}`, 426},
		{"POST", claimPath, good, `{"version":1,"hosted":"nobody"}`, 400},
		{"POST", finishPath, good, `{"id":"unknown"}`, 410},
		{"POST", finishPath, good, `{"id":"` + strings.Repeat("a", largest) + `"}`, 400},
	} {
		if got := ask(c.method, c.path, c.key, c.body); got != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, got, c.want)
		}
	}
}

// The two may start in either order, and the server may start again.
func TestTheRunnerTriesAgain(t *testing.T) {
	h, _ := newHub(t)
	var mu sync.Mutex
	fails := 6
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		fails--
		bad := fails >= 0
		mu.Unlock()
		if bad {
			w.WriteHeader(401)
			return
		}
		h.ServeHTTP(w, r)
	}))
	defer s.Close()
	defer h.Close()
	logs := start(t, h, s.URL, func(context.Context, translate.Request) (translate.Result, error) {
		return translate.Result{Text: "yes"}, nil
	})
	if out, err := h.Translate(t.Context(), translate.Request{}); err != nil || out.Text != "yes" {
		t.Errorf("got %v, %v", out, err)
	}
	if !strings.Contains(logs.String(), "doesn't accept this runner's key") {
		t.Errorf("the log doesn't say why: %s", logs)
	}
}

func TestCheckServer(t *testing.T) {
	for address, want := range map[string]string{
		"https://hearsay.example.com/": "https://hearsay.example.com", "http://localhost:8790": "http://localhost:8790",
		"http://hearsay.example.com": "", "": "", "hearsay.example.com": "", "https://a:b@hearsay.example.com": "", "https://hearsay.example.com/x": "",
	} {
		if got, err := CheckServer(address); got != want || (err == nil) != (want != "") {
			t.Errorf("%q: got %q, %v", address, got, err)
		}
	}
}

func TestWarm(t *testing.T) {
	h, s := newHub(t)
	h.Warm() // without a runner, nothing happens
	asked := make(chan string, 9)
	start(t, h, s.URL, func(_ context.Context, r translate.Request) (translate.Result, error) {
		asked <- r.Text
		return translate.Result{Text: "Hola"}, nil
	})
	h.Warm()
	h.Warm()
	if got := <-asked; got != "Hello" {
		t.Errorf("got %q", got)
	}
	if _, err := h.Translate(t.Context(), translate.Request{Text: "next"}); err != nil {
		t.Error(err)
	}
	if got := <-asked; got != "next" {
		t.Errorf("it was warmed twice: %q", got)
	}
}
