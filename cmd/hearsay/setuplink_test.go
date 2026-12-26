package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/accounts"
	"github.com/brennanMKE/Hearsay/internal/settings"
)

// TestMain lets a test run this program itself, as another process.
func TestMain(m *testing.M) {
	if os.Getenv("HEARSAY_TEST_MAIN") != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// program runs hearsay with only these variables.
func program(t *testing.T, variables []string, args ...string) (string, error) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c := exec.CommandContext(t.Context(), exe, args...)
	c.Env = append(variables, "HEARSAY_TEST_MAIN=1")
	out, err := c.CombinedOutput()
	return string(out), err
}

var setupAddress = regexp.MustCompile(`https://hearsay\.example\.com/setup/([A-Z2-7]{26})\n`)

func code(t *testing.T, out string, err error) string {
	t.Helper()
	m := setupAddress.FindStringSubmatch(out)
	if err != nil || m == nil {
		t.Fatalf("got %q, %v", out, err)
	}
	return m[1]
}

func TestSetupLink(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "accounts.json")
	env := []string{"BASE_URL=https://hearsay.example.com/", "HEARSAY_ACCOUNTS=" + path}
	out, err := program(t, env, "setup-link")
	first := code(t, out, err)
	out, err = program(t, env, "setup-link", "-recover")
	second := code(t, out, err)
	f, err := accounts.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Use(first, "usr_a"); !errors.Is(err, accounts.ErrNoLink) {
		t.Errorf("the replaced link: %v", err)
	}
	if err := f.Use(second, "usr_a"); err != nil {
		t.Fatal(err)
	}
	if out, err := program(t, env, "setup-link"); err == nil || !strings.Contains(out, "has an account already") || strings.Contains(out, "/setup/") {
		t.Errorf("with an account: got %q, %v", out, err)
	}

	// The variables from the server's file, as systemd reads it.
	file := filepath.Join(folder, "hearsay.env")
	content := "# Hearsay\nPORTIKO_CLIENT_SECRET=MARKER\n\nBASE_URL=\"https://hearsay.example.com\"\nexport HEARSAY_ACCOUNTS='" + path + "'\n"
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err = program(t, nil, "setup-link", "-recover", "-env", file)
	if err := f.Use(code(t, out, err), "usr_b"); err != nil {
		t.Error(err)
	}
	if role, _ := f.Role("usr_b"); role != accounts.Owner {
		t.Errorf("after a way back in, the role is %q", role)
	}

	for name, c := range map[string]struct {
		env  []string
		args []string
		want string
	}{
		"no file":     {nil, []string{"-env", filepath.Join(folder, "none")}, "does not exist"},
		"no folder":   {[]string{env[0], env[1] + "/none/accounts.json"}, nil, "not a directory"},
		"no folders":  {[]string{env[0], "HEARSAY_ACCOUNTS=" + folder + "/none/accounts.json"}, nil, "start Hearsay's service once"},
		"relative":    {[]string{env[0], "HEARSAY_ACCOUNTS=accounts.json"}, nil, "the whole path"},
		"not a flag":  {env, []string{"x"}, "only flags"},
		"no such one": {env, []string{"-x"}, "not defined"},
	} {
		out, err := program(t, c.env, append([]string{"setup-link"}, c.args...)...)
		if err == nil || !strings.Contains(out, c.want) || strings.Contains(out, "/setup/") {
			t.Errorf("%s: got %q, %v", name, out, err)
		}
	}
	// Its flags are not the server's, and the server's still work.
	if out, err := program(t, nil, "-h"); err != nil || !strings.Contains(out, "-require-sign-in") || !strings.Contains(out, "setup-link") {
		t.Errorf("the help is %q, %v", out, err)
	}
}

func TestSetupLinksFromManyProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "accounts.json")
	env := []string{"BASE_URL=https://hearsay.example.com", "HEARSAY_ACCOUNTS=" + path}
	f, err := accounts.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := f.SetupLink(false)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Use(first, "usr_a"); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for range 3 {
		group.Go(func() {
			if out, err := program(t, env, "setup-link", "-recover"); err != nil {
				t.Errorf("got %q, %v", out, err)
			}
		})
	}
	for range 15 {
		if _, err := f.Invite("usr_a", "x"); err != nil {
			t.Error(err)
		}
	}
	group.Wait()
	if l, err := f.List(); err != nil || len(l.Invites) != 15 {
		t.Errorf("%d invites are left, %v", len(l.Invites), err)
	}
}

func TestFolderOwner(t *testing.T) {
	folder := t.TempDir()
	if uid, _, err := owner(folder); err != nil || int(uid) != os.Getuid() {
		t.Errorf("got %d, %v", uid, err)
	}
	if _, _, err := owner(filepath.Join(folder, "none")); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("got %v", err)
	}
}

// signInOn sets a complete configuration. Nothing listens on port 1.
func signInOn(t *testing.T, path string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "settings.json")
	const servers = `[{"url":"http://127.0.0.1:1","token_env":"MADE_UP_TOKEN","model":"none"}]`
	const speech = `[{"url":"http://127.0.0.1:1","token_env":"MADE_UP_TOKEN"}]`
	if err := os.WriteFile(file, []byte(`{"earshot":`+speech+`,"mouthpiece":`+speech+`,"translator":`+servers+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{
		settings.PathVariable: file, "MADE_UP_TOKEN": "made-up", "PORTIKO_ISSUER": "https://127.0.0.1:1", "PORTIKO_CLIENT_ID": "hearsay",
		"PORTIKO_CLIENT_SECRET": "made-up", "PORTIKO_CRYPTO_KEY": strings.Repeat("ab", 32), "BASE_URL": "https://hearsay.example.com",
		"HEARSAY_ACCOUNTS": path, "HEARSAY_ALLOWED_ACCOUNTS": "usr_MARKER",
	} {
		t.Setenv(name, value)
	}
}

func TestStartingWithSignIn(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "accounts.json")
	signInOn(t, path)
	// The attempts to reach the accounts server may go on a little after run.
	logs, err := os.Create(filepath.Join(t.TempDir(), "log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	ctx, stop := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer stop()
	if err := run(ctx, "127.0.0.1:0", nil, true, slog.New(slog.NewTextHandler(logs, nil))); err != nil {
		t.Fatal(err)
	}
	said, err := os.ReadFile(logs.Name())
	if err != nil {
		t.Fatal(err)
	}
	if s := string(said); !strings.Contains(s, "there is no account yet") || !strings.Contains(s, "HEARSAY_ALLOWED_ACCOUNTS no longer") || strings.Contains(s, "MARKER") {
		t.Errorf("logged %s", s)
	}

	refused := func(name string, want error) {
		t.Helper()
		err := run(t.Context(), "127.0.0.1:0", nil, true, slog.New(slog.DiscardHandler))
		if !errors.Is(err, want) || !strings.Contains(err.Error(), "HEARSAY_ACCOUNTS") {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if err := os.WriteFile(path, []byte("MARKER"), 0o600); err != nil {
		t.Fatal(err)
	}
	refused("damaged", accounts.ErrDamaged)
	os.Remove(path)
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	refused("a folder that can't be written", fs.ErrPermission)
	_ = os.Chmod(folder, 0o700)
	t.Setenv("HEARSAY_ACCOUNTS", filepath.Join(folder, "none", "accounts.json"))
	refused("no folder", fs.ErrNotExist)
}
