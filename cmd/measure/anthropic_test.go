package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

func TestAnthropicStopsAtTheFirstError(t *testing.T) {
	for status, kind := range map[int]error{401: translate.ErrKey, 429: translate.ErrLimit} {
		for _, good := range []int{0, 3} { // answers before the error
			count := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count++
				if r.URL.Path != "/v1/messages" || r.Header.Get("Authorization") != "Bearer made-up-key" {
					t.Errorf("wrong request to %s", r.URL.Path)
				}
				if count > good {
					w.WriteHeader(status)
					return
				}
				w.Write([]byte(`{"content":[{"type":"text","text":"Hello"}],"stop_reason":"end_turn"}`))
			}))
			t.Setenv("HEARSAY_MODEL_TOKEN", "made-up-key")
			err := run(server.URL+"/v1", "claude-haiku-5-5", "", "", false, true, false, 0, 1)
			server.Close()
			if !errors.Is(err, kind) || count != good+1 {
				t.Errorf("%d: got %v after %d requests", status, err, count)
			}
		}
	}
}

func TestAnthropicFlags(t *testing.T) {
	a, err := anthropic(&translate.Server{URL: localServer, Model: "m", Token: "made-up-key"})
	if err != nil || a.(*translate.Anthropic).URL != translate.AnthropicURL {
		t.Errorf("got %v", err)
	}
	if _, err := anthropic(&translate.Server{Model: "m"}); err == nil {
		t.Error("a missing key was accepted")
	}
	if _, err := anthropic(&translate.Server{Model: "m", Token: "made-up-key", SkipThinking: true}); err == nil {
		t.Error("-skip-thinking was accepted")
	}
}
