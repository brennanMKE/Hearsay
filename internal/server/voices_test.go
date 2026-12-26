package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

type offered struct {
	Languages []struct {
		Code   string
		Voices []string
	}
	VoicesKnown bool `json:"voices_known"`
}

func offers(t *testing.T, h http.Handler) offered {
	t.Helper()
	w := do(h, request("GET", "/api/languages", "", ""))
	var got offered
	if err := json.Unmarshal(w.Body.Bytes(), &got); w.Code != 200 || err != nil {
		t.Fatal(w.Code, err)
	}
	if len(got.Languages) != len(translate.Languages) {
		t.Errorf("%d languages", len(got.Languages))
	}
	return got
}

func (o offered) voices(code string) []string {
	for _, l := range o.Languages {
		if l.Code == code {
			return l.Voices
		}
	}
	return nil
}

func TestLanguagesDoNotWaitForAHangingVoiceServer(t *testing.T) {
	u, i := newUpstream(t)
	usual := u.info
	wake := make(chan struct{})
	var asked atomic.Int32
	u.info = func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		select {
		case <-wake:
			usual(w, r)
		case <-r.Context().Done():
		}
	}
	h := handler(t, i)

	start := time.Now()
	got := offers(t, h)
	if took := time.Since(start); took > voicesWait+time.Second {
		t.Errorf("it took %v", took)
	}
	if got.VoicesKnown || len(got.voices("en")) > 0 {
		t.Errorf("the voices can't be known yet: %+v", got)
	}

	// The first request is over, but its question to the server is not.
	close(wake)
	got = offers(t, h)
	if !got.VoicesKnown || len(got.voices("en")) != 1 {
		t.Errorf("the voices were not filled in: %+v", got)
	}
	if n := asked.Load(); n != 1 {
		t.Errorf("the voice server was asked %d times", n)
	}
}

func TestKnownVoicesHoldWhileAskingAgain(t *testing.T) {
	f := &fake{languages: func(context.Context) (map[string][]string, error) {
		return map[string][]string{"en": {"female"}}, nil
	}}
	h := handler(t, f)
	offers(t, h)
	finish := make(chan struct{})
	defer close(finish)
	f.languages = func(context.Context) (map[string][]string, error) { <-finish; return nil, nil }
	if got := offers(t, h); !got.VoicesKnown || len(got.voices("en")) != 1 {
		t.Errorf("the voices were forgotten: %+v", got)
	}
}

// It is outside a request, where a panic would end the program.
func TestPanicWhileAskingForVoices(t *testing.T) {
	logs, _ := catchLogs(t)
	h, err := New(Config{Interpreter: &fake{languages: func(context.Context) (map[string][]string, error) { panic(said) }}, Hosts: []string{"hearsay.example.com"}, Log: slog.Default()})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got := offers(t, h); got.VoicesKnown {
			t.Error("the voices can't be known")
		}
	}
	if s := logs.String(); strings.Count(s, "msg=panic") != 2 || !strings.Contains(s, "TestPanicWhileAskingForVoices") {
		t.Errorf("the log does not say where the panic was:\n%s", s)
	}
}

// Nothing in this reaches the interpreter: the fake would panic.
func TestHealthAsksNobody(t *testing.T) {
	h := handler(t, &fake{})
	for _, host := range []string{"hearsay.example.com", "localhost:8790", "127.0.0.1:8790"} {
		r := httptest.NewRequest("GET", "/healthz", nil)
		r.Host = host
		want(t, do(h, r), 200, `{"ok":true}`)
	}
	r := httptest.NewRequest("GET", "/healthz", nil)
	r.Host = "evil.example"
	wantCode(t, do(h, r), 421, wrongHost)
}
