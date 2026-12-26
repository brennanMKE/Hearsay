package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

func TestRunServesThePageAndStops(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "settings.json")
	t.Setenv(settings.PathVariable, file)
	t.Setenv("MADE_UP_TOKEN", "made-up")
	// Nothing listens on port 1.
	const server = `[{"url":"http://127.0.0.1:1","token_env":"MADE_UP_TOKEN","model":"none"}]`
	const speech = `[{"url":"http://127.0.0.1:1","token_env":"MADE_UP_TOKEN"}]`
	if err := os.WriteFile(file, []byte(`{"earshot":`+speech+`,"mouthpiece":`+speech+`,"translator":`+server+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	read, write := io.Pipe()
	ended := make(chan error, 1)
	go func() {
		ended <- run(ctx, "127.0.0.1:0", names("a.example.com, b.example.com"), false, slog.New(slog.NewTextHandler(write, nil)))
		write.Close()
	}()
	line := make([]byte, 500)
	n, _ := read.Read(line)
	go func() { _, _ = io.Copy(io.Discard, read) }()
	address := regexp.MustCompile(`127\.0\.0\.1:\d+`).Find(line[:n])
	if address == nil {
		t.Fatalf("logged %q; %v", line[:n], <-ended)
	}
	res, err := http.Get("http://" + string(address) + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Errorf("got %d", res.StatusCode)
	}
	stop()
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(8 * time.Second):
		t.Error("it did not stop")
	}
}

func TestSignInConfiguration(t *testing.T) {
	for _, name := range []string{"PORTIKO_ISSUER", "PORTIKO_CLIENT_ID", "PORTIKO_CLIENT_SECRET", "PORTIKO_CRYPTO_KEY", "BASE_URL", "HEARSAY_ACCOUNTS", "HEARSAY_ALLOWED_ACCOUNTS", "DATABASE_URL", "SESSION_KEY"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
	refused := func(require bool) {
		t.Helper()
		err := run(t.Context(), "127.0.0.1:0", nil, require, slog.New(slog.DiscardHandler))
		if err == nil || !strings.Contains(err.Error(), "PORTIKO_CLIENT_SECRET is missing") || strings.Contains(err.Error(), "made-up") {
			t.Errorf("got %v", err)
		}
	}
	refused(true)
	t.Setenv("PORTIKO_CLIENT_ID", "made-up")
	refused(false)
}
