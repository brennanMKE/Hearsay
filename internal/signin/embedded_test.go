package signin_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	portiko "github.com/Kolonnade/Portiko/provider"

	"github.com/brennanMKE/Hearsay/internal/server"
	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/web"
)

// box is where codes arrive.
type box struct {
	portiko.Mailer
	mu    sync.Mutex
	codes map[string]string
}

func (b *box) SendCode(to, code string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.codes[to] = code
	return nil
}

// code waits, because codes are sent in the background.
func (b *box) code(to string) string {
	for range 100 {
		b.mu.Lock()
		code := b.codes[to]
		delete(b.codes, to)
		b.mu.Unlock()
		if code != "" {
			return code
		}
		time.Sleep(10 * time.Millisecond)
	}
	return ""
}

func embedded() map[string]string {
	return map[string]string{
		"PORTIKO_SMTP_HOST": "smtp.example.com", "PORTIKO_SMTP_USERNAME": "user", "PORTIKO_SMTP_PASSWORD": "MARKERPASSWORD",
		"PORTIKO_EMAIL_FROM": "Hearsay <hearsay@example.com>", "PORTIKO_CRYPTO_KEY": cryptoKey, "SESSION_KEY": sessionKey,
		"BASE_URL": "https://hearsay.example.com", "HEARSAY_ACCOUNTS": "/var/lib/hearsay/accounts.json",
		"DATABASE_URL": "postgres://hearsay:MARKERPASSWORD@localhost/hearsay",
	}
}

func TestEmbeddedConfiguration(t *testing.T) {
	for _, c := range []struct {
		name, value string // "-" takes it away
		wrong       string
	}{
		{"PORTIKO_SMTP_PORT", "2587", ""},
		{"PORTIKO_CLIENT_ID", "left over", ""},
		{"PORTIKO_SMTP_PORT", "MARKER", "PORTIKO_SMTP_PORT"},
		{"PORTIKO_SMTP_USERNAME", "-", "PORTIKO_SMTP_USERNAME is missing"},
		{"PORTIKO_SMTP_PASSWORD", "-", "PORTIKO_SMTP_PASSWORD is missing"},
		{"PORTIKO_EMAIL_FROM", "-", "PORTIKO_EMAIL_FROM is missing"},
		{"DATABASE_URL", "-", "DATABASE_URL is missing"},
		{"DATABASE_URL", "host=/run/MARKER dbname=hearsay", "DATABASE_URL must start with postgres://"},
		{"SESSION_KEY", "-", "SESSION_KEY is missing"},
		{"PORTIKO_CRYPTO_KEY", cryptoKey + "00", "PORTIKO_CRYPTO_KEY must be exactly 64"},
		{"PORTIKO_ISSUER", "https://accounts.example.com", "set one of them"},
		{"PORTIKO_SMTP_HOST", "-", "PORTIKO_ISSUER is missing"},
		{"PORTIKO_SMTP_HOST", "", "PORTIKO_ISSUER is missing"},
	} {
		values := embedded()
		if values[c.name] = c.value; c.value == "-" {
			delete(values, c.name)
		}
		environment(t, values)
		config, err := signin.FromEnv(false)
		if c.wrong == "" {
			if err != nil || !config.KeepsAccounts() || config.Issuer != "https://hearsay.example.com/id" {
				t.Errorf("%s=%s: got %v, %v", c.name, c.value, config, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), c.wrong) || strings.Contains(err.Error(), "MARKER") {
			t.Errorf("%s=%s: got %v", c.name, c.value, err)
		}
	}
}

// startEmbedded runs Hearsay with accounts of its own.
func startEmbedded(t *testing.T, address, file string) (*hearsay, *httptest.Server, *box) {
	t.Helper()
	s := httptest.NewUnstartedServer(nil)
	_, port, _ := strings.Cut(s.Listener.Addr().String(), ":")
	base := "https://localhost:" + port
	values := embedded()
	values["BASE_URL"], values["HEARSAY_ACCOUNTS"], values["DATABASE_URL"] = base, file, address
	environment(t, values)
	config, err := signin.FromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	mail := &box{codes: map[string]string{}}
	config.SetMailer(mail)
	guard, err := signin.New(config, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.Close)
	handler, err := server.New(server.Config{Interpreter: words{}, Files: web.Files, Hosts: []string{config.Host()}, SignIn: guard, Log: slog.Default()})
	if err != nil {
		t.Fatal(err)
	}
	s.Config = server.HTTPServer("", handler, slog.Default())
	s.StartTLS()
	// Passkeys need a name, and the certificate is not for localhost.
	s.Client().Transport.(*http.Transport).TLSClientConfig.ServerName = "example.com"
	t.Cleanup(s.Close)
	return &hearsay{t, base, guard, file}, s, mail
}

// register makes an account on Portiko's page, as its script would, and returns
// where that leads.
func (b *browser) register(mail *box, address string) (to string, status int) {
	b.t.Helper()
	page := b.follow(b.follow("/auth/login?return_to=%2Fauth%2Flink&prompt=create"))
	if strings.Contains(page, "/login?") { // Portiko's first step
		page = b.follow(page)
	}
	if strings.HasPrefix(page, "/") {
		page = b.home + page
	}
	status, h, _ := b.get(page)
	if status != 200 || !strings.Contains(h.Get("Content-Security-Policy"), "script-src 'self' 'unsafe-inline'") {
		b.t.Fatalf("Portiko's page got %d", status)
	}
	u, err := url.Parse(page)
	if err != nil {
		b.t.Fatal(err)
	}
	flow := "?" + u.RawQuery
	step := func(path string, body map[string]string) (int, map[string]any) {
		data, _ := json.Marshal(body)
		b.sent.Set("Origin", b.home)
		defer b.sent.Del("Origin")
		status, _, answer := b.do("POST", "/id/accounts/v1/"+path+flow, "application/json", string(data))
		var out map[string]any
		_ = json.Unmarshal([]byte(answer), &out)
		return status, out
	}
	status, out := step("register/start", map[string]string{"email": address})
	if status != 202 {
		if said, _ := out["error_description"].(string); !strings.Contains(said, "You need an invite") {
			b.t.Errorf("the page says %q", said)
		}
		return "", status
	}
	code := mail.code(address)
	if code == "" {
		b.t.Fatal("no code came")
	}
	status, out = step("register/verify", map[string]string{"email": address, "code": code})
	token, _ := out["password_token"].(string)
	if status != 200 || token == "" {
		b.t.Fatalf("the code got %d", status)
	}
	status, out = step("register/password", map[string]string{"token": token, "password": "a long password of this test"})
	to, _ = out["redirect"].(string)
	if status != 200 && status != 201 || to == "" {
		b.t.Fatalf("the password got %d %v", status, out["error"])
	}
	return to, status
}

// arrive follows redirects until Hearsay's own page of the link.
func (b *browser) arrive(to string) {
	b.t.Helper()
	for range 8 {
		if to == "/auth/link" || to == b.home+"/auth/link" {
			return
		}
		to = b.follow(to)
	}
	b.t.Fatalf("it ended at another place")
}

func TestAnInviteIsEnoughForAnAccount(t *testing.T) {
	address := os.Getenv(testDatabase)
	if address == "" {
		t.Skipf("%s is not set", testDatabase)
	}
	db, err := pgx.Connect(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(t.Context())
	if _, err := db.Exec(t.Context(), "DROP SCHEMA IF EXISTS portiko CASCADE"); err != nil {
		t.Fatal(err)
	}
	catchLogs(t)
	h, s, mail := startEmbedded(t, address, people(t))
	newBrowser := func() *browser { return h.browser(&provider{server: s}) }
	newBrowser().wantAPI(503, "down")
	h.guard.Start(t.Context())
	b := newBrowser()
	for range 300 {
		if status, _, _ := b.get("/auth/sign-in"); status == 200 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// A stranger can't make an account.
	if _, status := newBrowser().register(mail, "stranger@example.com"); status != 403 {
		t.Errorf("a stranger got %d", status)
	}

	// The setup link makes the owner.
	b.open(h.setupLink(false))
	to, _ := b.register(mail, "owner@example.com")
	b.arrive(to)
	values := b.formOf("owner@example.com")
	if status, to := b.accept(values); status != 303 || to != "/accounts" {
		t.Fatalf("agreeing got %d %s", status, to)
	}
	b.wantAPI(200, "")

	// An invite is enough, and its page asks for no other code.
	join := b.invite("Mum")
	guest := newBrowser()
	guest.open(join)
	if body := guest.wantPage("/auth/link", 200, "You are invited", `prompt=create">Create an account</a>`, ">Sign in</a>"); strings.Contains(body, "needs a code") {
		t.Error("the page asks for a code that isn't needed")
	}
	to, _ = guest.register(mail, "mum@example.com")
	guest.arrive(to)
	guest.wantAPI(403, "not_allowed") // an account alone is not enough
	if status, to := guest.accept(guest.formOf("mum@example.com")); status != 303 || to != "/" {
		t.Fatalf("agreeing got %d %s", status, to)
	}
	guest.wantAPI(200, "")

	// A used link makes no more accounts, and nor does a cancelled one.
	late := newBrowser()
	if to := late.follow(join); to != "/auth/link" {
		t.Errorf("a used link led to %s", to)
	}
	if _, status := late.register(mail, "late@example.com"); status != 403 {
		t.Errorf("with a used link: got %d", status)
	}
}

func (b *browser) formOf(address string) url.Values {
	b.t.Helper()
	values := url.Values{}
	for _, m := range hidden.FindAllStringSubmatch(b.wantPage("/auth/link", 200, address), -1) {
		values.Set(m[1], m[2])
	}
	return values
}

// Whoever signed in through another server, before Hearsay kept the accounts,
// must not be stuck: they stay signed in for a while, or can sign in again.
func TestMovingTheAccountsHere(t *testing.T) {
	address := os.Getenv(testDatabase)
	if address == "" {
		t.Skipf("%s is not set", testDatabase)
	}
	catchLogs(t)
	p := newProvider(t)
	file := people(t, owner)
	before := ready(t, p, file, nil)
	b := before.browser(p)
	b.signIn("/auth/login")
	b.wantAPI(200, "")
	before.guard.Close()

	h, s, _ := startEmbedded(t, address, file)
	h.guard.Start(t.Context())
	moved := h.browser(&provider{server: s})
	moved.setCookies(b.cookies())
	for range 300 {
		if status, _, _ := moved.get("/healthz"); status == 200 {
			if status, _, _ := moved.get("/api/languages"); status != 503 {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	moved.wantAPI(200, "")
	// The way to a new account that owns Hearsay.
	fresh := h.browser(&provider{server: s})
	fresh.open(h.setupLink(true))
	fresh.wantPage("/auth/link", 200, "Get back into Hearsay", "Create an account")

	// Going back to the server before.
	h.guard.Close()
	back := ready(t, p, file, nil)
	again := back.browser(p)
	again.setCookies(b.cookies())
	again.wantAPI(200, "")
}
