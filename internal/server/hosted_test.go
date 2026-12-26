package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/web"
)

// The page tells people who gets their words, also when no voice is known.
func TestLanguagesSayWhoTranslates(t *testing.T) {
	quiet := &fake{languages: func(context.Context) (map[string][]string, error) { return nil, context.DeadlineExceeded }}
	for _, hosted := range []string{settings.HostedNone, settings.HostedAnthropic, settings.HostedCompany, ""} {
		h, err := New(Config{Interpreter: quiet, Files: web.Files, Hosts: []string{"hearsay.example.com"}, Log: slog.New(slog.DiscardHandler), Hosted: hosted})
		if err != nil {
			t.Fatal(err)
		}
		w := do(h, request("GET", "/api/languages", "", ""))
		var got map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &got); w.Code != 200 || err != nil {
			t.Fatal(w.Code, err)
		}
		if got["hosted"] != hosted || len(got) != 3 {
			t.Errorf("want hosted %q and nothing new besides, got %s", hosted, w.Body)
		}
	}
}
