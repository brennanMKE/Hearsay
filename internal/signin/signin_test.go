package signin_test

import (
	"bytes"
	"context"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Kolonnade/Portiko/rp/session"

	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

// words is an interpreter that always answers.
type words struct{}

func (words) Languages(context.Context) (map[string][]string, error) { return nil, nil }
func (words) Listen(context.Context, []byte, string) (speech.Heard, error) {
	return speech.Heard{Text: "MARKERSAID"}, nil
}
func (words) Translate(context.Context, translate.Request) (translate.Result, error) {
	return translate.Result{Text: "MARKERMEANT"}, nil
}
func (words) SpeakPiece(context.Context, string, string, string) (speech.Spoken, error) {
	return speech.Spoken{Sound: []byte("ID3"), Type: "audio/mpeg"}, nil
}

// browser keeps cookies, and stops at each redirect.
type browser struct {
	t    *testing.T
	home string
	http *http.Client
	sent http.Header // added to every request
}

func (h *hearsay) browser(p *provider) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{h.t, h.url, &http.Client{
		Jar: jar, Transport: p.server.Client().Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, http.Header{}}
}

func (b *browser) do(method, address, kind, body string) (int, http.Header, string) {
	b.t.Helper()
	if strings.HasPrefix(address, "/") {
		address = b.home + address
	}
	r, err := http.NewRequest(method, address, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	r.Header = b.sent.Clone()
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	res, err := b.http.Do(r)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return res.StatusCode, res.Header, string(answer)
}

func (b *browser) get(address string) (int, http.Header, string) {
	b.t.Helper()
	return b.do("GET", address, "", "")
}

// follow gets an address that must redirect, and returns where to.
func (b *browser) follow(address string) string {
	b.t.Helper()
	status, h, body := b.get(address)
	if status != 302 && status != 303 {
		b.t.Fatalf("%s: got %d %s, want a redirect", address, status, body)
	}
	if strings.HasPrefix(address, "/") && h.Get("Cache-Control") != "no-store" {
		b.t.Errorf("%s: the redirect may be stored", address)
	}
	return h.Get("Location")
}

// signIn goes through the provider, and returns where Hearsay leads then.
func (b *browser) signIn(path string) string {
	b.t.Helper()
	return b.follow(b.follow(b.follow(path)))
}

func (b *browser) wantAPI(status int, code string) {
	b.t.Helper()
	for _, r := range [][4]string{
		{"GET", "/api/languages"},
		{"POST", "/api/listen?language=es", "audio/wav", "sound"},
		{"POST", "/api/translate", "application/json", `{"text":"hola","from":"es","to":"en"}`},
		{"POST", "/api/speak", "application/json", `{"text":"hello","language":"en"}`},
	} {
		got, _, body := b.do(r[0], r[1], r[2], r[3])
		if got != status || code != "" && body != `{"error":{"code":"`+code+`"}}` {
			b.t.Errorf("%s: got %d %s, want %d %s", r[1], got, body, status, code)
		}
	}
}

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

// aCode is what the code of a setup link or an invite looks like.
var aCode = regexp.MustCompile(`[A-Z2-7]{26}`)

// catchLogs checks at the end that nothing private was logged. Every test uses
// it, so each path is also a test of that.
func catchLogs(t *testing.T) *buffer {
	t.Helper()
	logs := &buffer{}
	oldSlog, oldOutput := slog.Default(), log.Writer()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	log.SetOutput(logs)
	t.Cleanup(func() {
		slog.SetDefault(oldSlog)
		log.SetOutput(oldOutput)
		if s := logs.String(); strings.Contains(s, "MARKER") || aCode.MatchString(s) {
			t.Errorf("something private was logged:\n%s", s)
		}
	})
	return logs
}

func TestSigningInAndOut(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	b := h.browser(p)
	b.wantAPI(401, "sign_in")
	if status, _, body := b.get("/api/made-up"); status != 401 {
		t.Errorf("an unknown address got %d %s", status, body)
	}

	// The page leads to a page that says what to do, and keeps the languages.
	welcome := b.follow("/?languages=es-en")
	status, header, body := b.get(welcome)
	if status != 200 || !strings.Contains(body, "Sign in to use Hearsay") || header.Get("Cache-Control") != "no-store" {
		t.Errorf("got %d %s", status, body)
	}
	login := "/auth/login?return_to=" + url.QueryEscape("/?languages=es-en")
	if !strings.Contains(body, `href="`+strings.ReplaceAll(login, "&", "&amp;")+`"`) {
		t.Errorf("the page does not lead to %s: %s", login, body)
	}

	atProvider := b.follow(login)
	if !strings.HasPrefix(atProvider, p.server.URL+"/authorize?") {
		t.Fatalf("sign-in leads to %s", atProvider)
	}
	callback := b.follow(atProvider)
	if !strings.HasPrefix(callback, h.url+"/auth/callback?") {
		t.Fatalf("the provider leads to %s", callback)
	}
	// It comes from another website, as a navigation.
	b.sent.Set("Sec-Fetch-Site", "cross-site")
	status, header, body = b.get(callback)
	b.sent.Del("Sec-Fetch-Site")
	if status != 302 || header.Get("Location") != "/?languages=es-en" {
		t.Fatalf("the callback got %d %s %s", status, header.Get("Location"), body)
	}
	found := false
	for _, line := range header.Values("Set-Cookie") {
		c, err := http.ParseSetCookie(line)
		if err != nil {
			t.Fatal(err)
		}
		if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
			t.Errorf("a cookie lacks protection: %s", c.Name)
		}
		if c.Name == session.CookieName {
			found = true
			if left := time.Until(c.Expires); left < 29*24*time.Hour {
				t.Errorf("the sign-in lasts only %s", left)
			}
		}
		if strings.Contains(c.Value, "MARKER") {
			t.Error("a cookie holds something private")
		}
	}
	if !found {
		t.Fatal("no session cookie")
	}
	b.wantAPI(200, "")
	if status, header, _ := b.get("/"); status != 200 || strings.Contains(header.Get("Content-Security-Policy"), "form-action 'self'") {
		t.Errorf("the page got %d, or its policy changed", status)
	}
	if to := b.follow("/auth/sign-in"); to != "/" {
		t.Errorf("signing in again leads to %s", to)
	}
	if status, _, body := b.get("/auth/signed-in"); status != 200 || !strings.Contains(body, "You are signed in") {
		t.Errorf("got %d %s", status, body)
	}
	// The cookie is no help to another website.
	b.sent.Set("Sec-Fetch-Site", "cross-site")
	b.wantAPI(403, "forbidden")
	if status, _, _ := b.do("POST", "/auth/logout", "", ""); status != 403 {
		t.Errorf("another website signed somebody out: %d", status)
	}
	b.sent.Del("Sec-Fetch-Site")
	if status, _, _ := b.get("/auth/logout"); status != 405 {
		t.Errorf("a GET to sign out got %d", status)
	}
	b.wantAPI(200, "")

	// Signing out needs a form that the policy allows.
	status, header, body = b.get("/auth/sign-out")
	if status != 200 || !strings.Contains(body, `<form method="post" action="/auth/logout">`) ||
		!strings.Contains(header.Get("Content-Security-Policy"), "form-action 'self' "+p.server.URL+";") ||
		header.Get("Referrer-Policy") != "same-origin" {
		t.Errorf("got %d %v %s", status, header, body)
	}
	saved := b.cookies()
	b.sent.Set("Origin", h.url)
	status, header, _ = b.do("POST", "/auth/logout", "application/x-www-form-urlencoded", "")
	b.sent.Del("Origin")
	if status != 302 || header.Get("Location") != "/auth/sign-in" {
		t.Errorf("signing out got %d %s", status, header.Get("Location"))
	}
	if len(p.ended) != 1 || p.ended[0] == "" {
		t.Errorf("the provider heard %d sign-outs", len(p.ended))
	}
	b.wantAPI(401, "sign_in")
	// Even an old copy of the cookie is worth nothing.
	b.setCookies(saved)
	b.wantAPI(401, "sign_in")
}

func (b *browser) cookies() []*http.Cookie {
	home, _ := url.Parse(b.home)
	return b.http.Jar.Cookies(home)
}

func (b *browser) setCookies(all []*http.Cookie) {
	home, _ := url.Parse(b.home)
	for _, c := range all {
		c.Path = "/"
	}
	b.http.Jar.SetCookies(home, all)
}

func TestAccountWithoutAccess(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	p.account = stranger
	for name, file := range map[string]string{
		"another account": people(t, owner), "nobody": people(t), "no file": filepath.Join(t.TempDir(), "accounts.json"),
		"longer": people(t, stranger+"x"), "shorter": people(t, stranger[:len(stranger)-1]),
	} {
		h := ready(t, p, file, nil)
		b := h.browser(p)
		if to := b.signIn("/auth/login"); to != "/" {
			t.Fatalf("%s: sign-in led to %s", name, to)
		}
		b.wantAPI(403, "not_allowed")
		for _, path := range []string{"/", "/index.html", "/auth/sign-in", "/auth/signed-in"} {
			if to := b.follow(path); to != "/auth/not-allowed" {
				t.Errorf("%s: %s led to %s", name, path, to)
			}
		}
		status, _, body := b.get("/auth/not-allowed")
		if status != 403 || !strings.Contains(body, "can’t use Hearsay") || !strings.Contains(body, email) ||
			!strings.Contains(body, "prompt=select_account") {
			t.Errorf("%s: got %d %s", name, status, body)
		}
		if to := b.follow("/auth/login?prompt=select_account"); !strings.Contains(to, "prompt=select_account") {
			t.Errorf("choosing another account led to %s", to)
		}
	}
}

// A restart with other accounts, for people whose sign-in outlived it.
func TestTheAccountsCountForSomebodyAlreadySignedIn(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	before := ready(t, p, people(t, owner), nil)
	b := before.browser(p)
	b.signIn("/auth/login")
	b.wantAPI(200, "")
	cookies := b.cookies()

	after := ready(t, p, people(t, "usr_somebody-else"), before.guard.Store())
	b = after.browser(p)
	b.setCookies(cookies)
	b.wantAPI(403, "not_allowed")
}

func TestBrokenSignIns(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	failed := func(b *browser, name, callback string) {
		t.Helper()
		status, header, body := b.get(callback)
		if status != 400 || !strings.Contains(body, "Sign-in failed") || strings.Contains(body, "MARKER") ||
			!strings.HasPrefix(header.Get("Content-Type"), "text/html") {
			t.Errorf("%s: got %d %s", name, status, body)
		}
		b.wantAPI(401, "sign_in")
	}
	arrive := func(b *browser) *url.URL {
		t.Helper()
		u, err := url.Parse(b.follow(b.follow("/auth/login")))
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	change := func(u *url.URL, name, value string) string {
		q := u.Query()
		q.Set(name, value)
		return u.Path + "?" + q.Encode()
	}

	b := h.browser(p)
	failed(b, "wrong state", change(arrive(b), "state", "MARKER"))
	b = h.browser(p)
	failed(b, "no state", change(arrive(b), "state", ""))
	b = h.browser(p)
	failed(b, "wrong code", change(arrive(b), "code", "MARKER"))
	b = h.browser(p)
	failed(b, "error with words in the address", change(arrive(b), "error", "MARKER"))
	b = h.browser(p)
	failed(b, "nothing", "/auth/callback")
	failed(h.browser(p), "someone else's sign-in", arrive(h.browser(p)).String())

	b = h.browser(p)
	callback := arrive(b).String()
	flow := b.cookies()
	for _, c := range flow {
		c.Value = "A" + c.Value[1:len(c.Value)-1] + "A"
	}
	b.setCookies(flow)
	failed(b, "tampered cookies", callback)

	p.set(func() { p.nonce = "MARKERNONCE" })
	b = h.browser(p)
	failed(b, "wrong nonce", arrive(b).String())
	p.set(func() { p.nonce, p.broken = "", true })
	b = h.browser(p)
	failed(b, "the provider fails", arrive(b).String())
	p.set(func() { p.broken = false })

	b = h.browser(p)
	callback = arrive(b).String()
	if to := b.follow(callback); to != "/" {
		t.Errorf("a good sign-in led to %s", to)
	}
	b.wantAPI(200, "")
	if status, _, _ := b.get(callback); status != 400 {
		t.Errorf("a second use of the callback got %d", status)
	}
}

func TestExpiredAndTamperedSessions(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	signedIn := func() (*browser, *session.Session, func(change func(*session.Session))) {
		b := h.browser(p)
		b.signIn("/auth/login")
		b.wantAPI(200, "")
		var id string
		for _, c := range b.cookies() {
			if c.Name == session.CookieName {
				id = c.Value
			}
		}
		s, err := h.guard.Store().Get(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		return b, s, func(change func(*session.Session)) {
			change(s)
			if err := h.guard.Store().Put(t.Context(), s); err != nil {
				t.Fatal(err)
			}
		}
	}

	b, _, put := signedIn()
	put(func(s *session.Session) { s.ExpiresAt = time.Now().Add(-time.Second) })
	b.wantAPI(401, "sign_in")
	if to := b.follow("/"); !strings.HasPrefix(to, "/auth/sign-in") {
		t.Errorf("an expired session led to %s", to)
	}

	// The provider's token lasts minutes, and is renewed without anybody noticing.
	b, s, put := signedIn()
	put(func(s *session.Session) { s.AccessExpiry = time.Now() })
	b.wantAPI(200, "")
	if now, err := h.guard.Store().Get(t.Context(), s.ID); err != nil || now.AccessExpired() {
		t.Errorf("the sign-in was not renewed: %v", err)
	}
	// If the provider refuses, for example because the account was closed, the
	// sign-in ends.
	put(func(s *session.Session) { s.AccessExpiry = time.Now() })
	p.set(func() { p.broken = true })
	b.wantAPI(401, "sign_in")
	p.set(func() { p.broken = false })

	b, s, _ = signedIn()
	for _, value := range []string{s.ID[1:], s.ID + "x", strings.ToLower(s.ID), "x", ""} {
		b.setCookies([]*http.Cookie{{Name: session.CookieName, Value: value}})
		b.wantAPI(401, "sign_in")
	}
	b.setCookies([]*http.Cookie{{Name: session.CookieName, Value: s.ID}})
	b.wantAPI(200, "")
}

func TestReturnsOnlyToItself(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	for _, to := range []string{
		"https://evil.example", "//evil.example", `/\evil.example`, "/\t/evil.example", "javascript:alert(1)", "evil.example",
		"/" + strings.Repeat("a", 600),
	} {
		b := h.browser(p)
		if got := b.signIn("/auth/login?return_to=" + url.QueryEscape(to)); got != "/" {
			t.Errorf("%q led to %q", to, got)
		}
		_, _, body := h.browser(p).get("/auth/sign-in?return_to=" + url.QueryEscape(to))
		if !strings.Contains(body, `href="/auth/login?return_to=`) || strings.Contains(body, `href="`+to) {
			t.Errorf("%q: the page has a link that leads away: %s", to, body)
		}
	}
	_, _, body := h.browser(p).get("/auth/sign-in?return_to=" + url.QueryEscape(`"><script>`))
	if strings.Contains(body, "<script") {
		t.Error("the address can change the page")
	}
}

func TestSignOutWhenTheProviderFailsOrTheSessionIsGone(t *testing.T) {
	logs := catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	b := h.browser(p)
	b.signIn("/auth/login")
	p.set(func() { p.broken = true })
	if status, header, _ := b.do("POST", "/auth/logout", "", ""); status != 302 || header.Get("Location") != "/auth/sign-in" {
		t.Errorf("got %d %s", status, header.Get("Location"))
	}
	b.wantAPI(401, "sign_in")
	// Portiko's package logs this failure, with what the provider said.
	if !strings.Contains(logs.String(), "ending the provider session") {
		t.Errorf("the log lacks the failure, so this proves little:\n%s", logs)
	}
	// Without a session, only the provider can end its own.
	_, header, _ := b.do("POST", "/auth/logout", "", "")
	to, _ := url.Parse(header.Get("Location"))
	if !strings.HasPrefix(to.String(), p.server.URL+"/end?") || to.Query().Get("post_logout_redirect_uri") != h.url+"/auth/sign-in" {
		t.Errorf("signing out without a session led to %s", to)
	}
}

func TestNobodyGetsInBeforeTheProviderAnswers(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := start(t, p, people(t, owner), nil)
	b := h.browser(p)
	b.wantAPI(503, "down")
	for _, path := range []string{"/", "/auth/sign-in", "/auth/login", "/auth/callback", "/auth/not-allowed"} {
		status, header, body := b.get(path)
		if status != 503 || header.Get("Retry-After") == "" || !strings.Contains(body, "working right now") {
			t.Errorf("%s got %d %s", path, status, body)
		}
	}
	if status, _, _ := b.get("/style.css"); status != 200 {
		t.Errorf("the page's style got %d", status)
	}
}

func TestPagesAreInTheBrowsersLanguage(t *testing.T) {
	for header, want := range map[string]string{
		"": "en", "es": "es", "es-MX,es;q=0.9,en;q=0.8": "es", "ar-EG": "ar", "fr-FR,ar;q=0.5": "fr", "zh-Hant-TW": "zh", "sv,ar;q=0.5": "ar", "sv": "en",
		"en;q=0.1, es;q=0.7": "es", "es;q=0": "en", "AR": "ar", ";;q=,": "en", "es;q=x": "en",
	} {
		if got := signin.WordsFor(header); got != want {
			t.Errorf("%q: got %s, want %s", header, got, want)
		}
	}
	catchLogs(t)
	p := newProvider(t)
	b := ready(t, p, people(t, owner), nil).browser(p)
	b.sent.Set("Accept-Language", "ar")
	_, header, body := b.get("/auth/sign-in")
	if !strings.Contains(body, `<html lang="ar" dir="rtl">`) || !strings.Contains(body, "تسجيل الدخول") {
		t.Errorf("got %s", body)
	}
	if csp := header.Get("Content-Security-Policy"); !strings.Contains(csp, "form-action 'none'") || strings.Contains(csp, "script") {
		t.Errorf("the policy is %s", csp)
	}
}
