package server

import (
	"context"
	"crypto/sha256"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/runner"
	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/translate"
	"github.com/brennanMKE/Hearsay/web"
)

type fixed string

func (f fixed) Translate(context.Context, translate.Request) (translate.Result, error) {
	return translate.Result{Text: string(f)}, nil
}

// A runner has no account, only its key, and says who gets the words.
func TestRunnerBehindSignIn(t *testing.T) {
	quiet := &fake{languages: func(context.Context) (map[string][]string, error) { return nil, context.DeadlineExceeded }}
	const key = "a key made up for this test, long enough"
	hub := runner.NewHub(sha256.Sum256([]byte(key)))
	defer hub.Close()
	h, err := New(Config{Interpreter: quiet, Files: web.Files, Hosts: []string{"hearsay.example.com"}, SignIn: door{signin.SignedOut}, Log: slog.New(slog.DiscardHandler), Hosted: settings.HostedNone, Runner: hub})
	if err != nil {
		t.Fatal(err)
	}
	if w := do(h, request("POST", "/runner/claim", "application/json", "{}")); w.Code != 401 {
		t.Errorf("without a key: got %d", w.Code)
	}
	if w := do(h, request("POST", "/api/translate", "application/json", `{"text":"a","from":"es","to":"en"}`)); w.Code != 401 {
		t.Errorf("translating without signing in: got %d", w.Code)
	}
	s := httptest.NewServer(h)
	defer s.Close()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go (&runner.Client{Server: s.URL, Key: key, Hosted: settings.HostedAnthropic, Translator: fixed("yes"), Log: slog.New(slog.DiscardHandler)}).Run(ctx)
	for range 200 {
		if hub.Hosted() != "" {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	out, err := hub.Translate(ctx, translate.Request{Text: "a", From: "es", To: "en"})
	if err != nil || out.Text != "yes" {
		t.Errorf("got %v, %v", out, err)
	}
	open, err := New(Config{Interpreter: quiet, Files: web.Files, Hosts: []string{"hearsay.example.com"}, Log: slog.New(slog.DiscardHandler), Hosted: settings.HostedNone, Runner: hub})
	if err != nil {
		t.Fatal(err)
	}
	if body := do(open, request("GET", "/api/languages", "", "")).Body.String(); !strings.Contains(body, `"hosted":"anthropic"`) {
		t.Errorf("the page isn't told who gets the words: %s", body)
	}
}
