package signin_test

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/brennanMKE/Hearsay/internal/accounts"
	"github.com/brennanMKE/Hearsay/internal/signin"
)

const (
	friend  = "usr_MARKERFRIEND"
	form    = "application/x-www-form-urlencoded"
	forMum  = "MARKERLABEL Mum’s <phone>"
	goodbye = "This link doesn’t work"
)

// command opens the accounts as another program does, such as setup-link.
func (h *hearsay) command() *accounts.File {
	h.t.Helper()
	f, err := accounts.Open(h.file)
	if err != nil {
		h.t.Fatal(err)
	}
	return f
}

func (h *hearsay) setupLink(again bool) string {
	h.t.Helper()
	code, err := h.command().SetupLink(again)
	if err != nil {
		h.t.Fatal(err)
	}
	return "/setup/" + code
}

// as returns a browser that is signed in with an account.
func (h *hearsay) as(p *provider, account string) *browser {
	h.t.Helper()
	b := h.browser(p)
	p.set(func() { p.account = account })
	b.signIn("/auth/login")
	return b
}

func (b *browser) post(address string, values url.Values) (int, http.Header, string) {
	b.t.Helper()
	b.sent.Set("Origin", b.home)
	defer b.sent.Del("Origin")
	return b.do("POST", address, form, values.Encode())
}

func (b *browser) wantPage(address string, status int, words ...string) string {
	b.t.Helper()
	got, h, body := b.get(address)
	if got != status || h.Get("Cache-Control") != "no-store" {
		b.t.Errorf("%s: got %d, want %d", address, got, status)
	}
	for _, w := range words {
		if !strings.Contains(html.UnescapeString(body), w) {
			b.t.Errorf("%s lacks %q: %s", address, w, body)
		}
	}
	return body
}

var hidden = regexp.MustCompile(`<input type="hidden" name="(\w+)" value="([^"]*)">`)

// open follows a link that works, and returns the form that agrees to it.
func (b *browser) open(link string) url.Values {
	b.t.Helper()
	_, h, _ := b.get(link)
	if h.Get("Location") != "/auth/link" || h.Get("Referrer-Policy") != "no-referrer" || h.Get("Cache-Control") != "no-store" {
		b.t.Fatalf("a link answered with %v", h)
	}
	values := url.Values{}
	body := b.wantPage("/auth/link", 200)
	for _, m := range hidden.FindAllStringSubmatch(body, -1) {
		values.Set(m[1], html.UnescapeString(m[2]))
	}
	if strings.Contains(body, link[strings.LastIndex(link, "/")+1:]) {
		b.t.Error("the page has the code")
	}
	return values
}

func (b *browser) accept(values url.Values) (int, string) {
	b.t.Helper()
	status, h, _ := b.post("/auth/link", values)
	return status, h.Get("Location")
}

func (b *browser) wantDead(link string) {
	b.t.Helper()
	if to := b.follow(link); to != "/auth/link" {
		b.t.Errorf("a dead link led to %s", to)
	}
	b.wantPage("/auth/link", 404, goodbye)
}

// invite makes an invite on the page, and returns its path.
func (b *browser) invite(label string) string {
	b.t.Helper()
	status, _, body := b.post("/accounts/invite", url.Values{"label": {label}})
	m := regexp.MustCompile(`href="` + regexp.QuoteMeta(b.home) + `(/join/[A-Z2-7]{26})"`).FindStringSubmatch(body)
	if status != 201 || m == nil {
		b.t.Fatalf("got %d %s", status, body)
	}
	return m[1]
}

func TestFirstAccountAndInvites(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t), nil)
	if h.guard.HasAccounts() {
		t.Error("there are accounts already")
	}
	link := h.setupLink(false) // while the server runs

	// Somebody without an account. Opening it often changes nothing.
	b := h.browser(p)
	for range 3 {
		b.open(link)
	}
	body := b.wantPage("/auth/link", 200, "Set up Hearsay", "/auth/login?return_to=%2Fauth%2Flink&prompt=create", "Create an account")
	if strings.Contains(body, "<form") {
		t.Error("somebody who isn't signed in can agree")
	}
	if to := b.follow("/auth/login?return_to=%2Fauth%2Flink&prompt=create"); !strings.Contains(to, "prompt=create") || strings.Contains(to, link[7:]) {
		t.Errorf("creating an account leads to %s", to)
	}
	if to := b.signIn("/auth/login?return_to=/auth/link"); to != "/auth/link" {
		t.Fatalf("signing in led to %s", to)
	}
	b.wantAPI(403, "not_allowed")
	b.wantPage("/auth/link", 200, "This account gets access", email, "prompt=select_account")
	values := b.open(link)

	// Another website can't agree for them, and neither can a GET.
	for name, value := range map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"} {
		b.sent.Set(name, value)
		if status, _, _ := b.do("POST", "/auth/link", form, values.Encode()); status != 403 {
			t.Errorf("with %s another website got %d", name, status)
		}
		b.sent.Del(name)
	}
	b.get("/auth/link?" + values.Encode())
	b.wantAPI(403, "not_allowed")

	if status, to := b.accept(values); status != 303 || to != "/accounts" {
		t.Fatalf("agreeing got %d %s", status, to)
	}
	b.wantAPI(200, "")
	b.wantPage("/accounts", 200, "Who can use Hearsay", "You", "Owner")
	if _, _, body := b.get("/api/languages"); !strings.Contains(body, `"accounts":"/accounts"`) {
		t.Errorf("the page can't know the owner: %s", body)
	}
	if _, err := h.command().SetupLink(false); err != accounts.ErrHasAccounts {
		t.Errorf("another setup link: %v", err)
	}
	h.as(p, stranger).wantDead(link)

	// An invite. The owner can open it without using it up.
	join := b.invite(forMum)
	b.wantPage("/accounts", 200, forMum, "Cancel the invite")
	b.open(join)
	b.wantPage("/auth/link", 200, "You can already use Hearsay")

	signedOut := h.browser(p)
	signedOut.open(join)
	signedOut.wantPage("/auth/link", 200, "You are invited", "A new account also needs a code", "Create an account")

	guest := h.as(p, friend)
	values = guest.open(join)
	body = guest.wantPage("/auth/link", 200, "You are invited")
	if strings.Contains(body, "MARKERLABEL") {
		t.Error("the guest sees the label")
	}
	if status, to := guest.accept(values); status != 303 || to != "/" {
		t.Fatalf("agreeing got %d %s", status, to)
	}
	guest.wantAPI(200, "")
	if status, to := guest.accept(values); status != 303 || to != "/" {
		t.Errorf("pressing twice got %d %s", status, to)
	}
	if _, _, body := guest.get("/api/languages"); !strings.Contains(body, `"accounts":"/accounts"`) {
		t.Errorf("a member can't find where to invite: %s", body)
	}
	guest.post("/accounts/remove", url.Values{"account": {owner}})
	b.wantAPI(200, "") // a member can't remove anybody
	h.as(p, stranger).wantDead(join)

	// A member invites somebody, and sees nothing else.
	mine := b.invite("MARKERLABEL the owner’s")
	theirs := guest.invite("MARKERLABEL the guest’s")
	body = guest.wantPage("/accounts", 200, "Invite somebody", "MARKERLABEL the guest’s", "Cancel the invite")
	for _, secret := range []string{"the owner’s", forMum, html.EscapeString(forMum), "Remove", "Who can use Hearsay", owner, friend} {
		if strings.Contains(body, secret) {
			t.Errorf("a member sees %q", secret)
		}
	}
	b.wantPage("/accounts", 200, "MARKERLABEL the owner’s", "MARKERLABEL the guest’s")
	l, err := h.command().List()
	if err != nil || len(l.Invites) != 2 {
		t.Fatal(l, err)
	}
	for _, i := range l.Invites {
		if strings.Contains(i.Label, "the owner’s") {
			guest.post("/accounts/cancel", url.Values{"invite": {i.ID}})
		}
	}
	another := h.as(p, stranger)
	values = another.open(theirs)
	if status, to := another.accept(values); status != 303 || to != "/" {
		t.Fatalf("a member's invite got %d %s", status, to)
	}
	another.wantAPI(200, "")
	b.post("/accounts/remove", url.Values{"account": {stranger}})
	h.as(p, stranger).open(mine) // a member can't cancel it

	// Removing counts at once, also for somebody who is signed in.
	b.wantPage("/accounts", 200, forMum, "Yes, remove now")
	b.sent.Set("Sec-Fetch-Site", "cross-site")
	if status, _, _ := b.do("POST", "/accounts/remove", form, url.Values{"account": {friend}}.Encode()); status != 403 {
		t.Errorf("another website got %d", status)
	}
	b.sent.Del("Sec-Fetch-Site")
	guest.wantAPI(200, "")
	if status, _, _ := b.post("/accounts/remove", url.Values{"account": {friend}}); status != 303 {
		t.Errorf("removing got %d", status)
	}
	guest.wantAPI(403, "not_allowed")
	if to := guest.follow("/"); to != "/auth/not-allowed" {
		t.Errorf("somebody who was removed is led to %s", to)
	}

	if status, _, body := b.post("/accounts/remove", url.Values{"account": {owner}}); status != 409 || !strings.Contains(body, "The last owner") {
		t.Errorf("removing the last owner got %d", status)
	}
	b.wantAPI(200, "")
}

// The drawing itself was read with real decoders; see issue 0052.
func TestANewInviteCanBeScannedAndCopied(t *testing.T) {
	logs := catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	b := h.as(p, owner)
	if body := b.wantPage("/accounts", 200); strings.Contains(body, "<script") || strings.Contains(body, `class="scan"`) {
		t.Error("there is something to scan or copy without a new invite")
	}
	status, header, body := b.post("/accounts/invite", url.Values{"label": {"x"}})
	if status != 201 {
		t.Fatalf("got %d", status)
	}
	for _, part := range []string{`<svg class="scan" viewBox="0 0 `, `<path d="M4 4h7v1h-7z`, `data-copied="Copied" hidden>`, `src="/auth/copy.js"`} {
		if !strings.Contains(body, part) {
			t.Errorf("the page lacks %s", part)
		}
	}
	if policy := header.Get("Content-Security-Policy"); !strings.Contains(policy, "; script-src 'self'") || strings.Contains(policy, "unsafe") {
		t.Errorf("the policy is %s", policy)
	}
	if status, header, _ := h.browser(p).get("/auth/copy.js"); status != 200 || header.Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Errorf("the script got %d %v", status, header)
	}
	code := regexp.MustCompile(`/join/([A-Z2-7]{26})`).FindStringSubmatch(body)
	if code == nil || strings.Contains(logs.String(), code[1]) {
		t.Error("there is no code, or it was logged")
	}
}

func TestWhoMayOpenThePageToInvite(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	if to := h.browser(p).follow("/accounts"); to != "/auth/sign-in?return_to=/accounts" {
		t.Errorf("somebody who isn't signed in is led to %s", to)
	}
	if to := h.as(p, stranger).follow("/accounts"); to != "/auth/not-allowed" {
		t.Errorf("a stranger is led to %s", to)
	}
	b := h.as(p, owner)
	for _, label := range []string{"", strings.Repeat("x", 41), strings.Repeat("x", 20000)} {
		if status, _, body := b.post("/accounts/invite", url.Values{"label": {label}}); status != 400 || strings.Contains(body, "/join/") {
			t.Errorf("a label of %d characters got %d", len(label), status)
		}
	}
	link := b.invite("cancelled")
	l, err := h.command().List()
	if err != nil || len(l.Invites) != 1 {
		t.Fatal(l, err)
	}
	if status, _, _ := b.post("/accounts/cancel", url.Values{"invite": {l.Invites[0].ID}}); status != 303 {
		t.Errorf("cancelling got %d", status)
	}
	h.as(p, stranger).wantDead(link)
}

func TestTheWrongAccount(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	link := h.as(p, owner).invite("x")
	b := h.as(p, stranger)
	old := b.open(link)
	// They switch in another tab, and press the button in the first one.
	p.set(func() { p.account = friend })
	if to := b.signIn("/auth/login?return_to=/auth/link&prompt=select_account"); to != "/auth/link" {
		t.Fatalf("switching led to %s", to)
	}
	if status, to := b.accept(old); status != 303 || to != "/auth/link" {
		t.Errorf("the old form got %d %s", status, to)
	}
	b.wantAPI(403, "not_allowed")
	// Or a form for another link.
	changed := b.open(link)
	changed.Set("link", "other")
	if _, to := b.accept(changed); to != "/auth/link" {
		t.Errorf("a form for another link led to %s", to)
	}
	b.wantAPI(403, "not_allowed")
	if _, to := b.accept(b.open(link)); to != "/" {
		t.Errorf("agreeing led to %s", to)
	}
	b.wantAPI(200, "")
	h.as(p, stranger).wantAPI(403, "not_allowed")
}

func TestTwoPeopleAtOnce(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t), nil)
	link := h.setupLink(false)
	all := []*browser{h.as(p, owner), h.as(p, friend), h.as(p, stranger)}
	forms := []url.Values{}
	for _, b := range all {
		forms = append(forms, b.open(link))
	}
	var group sync.WaitGroup
	for i, b := range all {
		group.Go(func() { b.accept(forms[i]) })
	}
	group.Wait()
	l, err := h.command().List()
	if err != nil || len(l.Accounts) != 1 || l.Owners() != 1 {
		t.Errorf("got %d accounts, %v", len(l.Accounts), err)
	}
}

func TestExpiredLinksAndRecovery(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t), nil)
	link := h.setupLink(false)
	b := h.as(p, owner)
	values := b.open(link)
	content, err := os.ReadFile(h.file)
	if err != nil {
		t.Fatal(err)
	}
	old := regexp.MustCompile(`"expires": "20\d\d`).ReplaceAll(content, []byte(`"expires": "2020`))
	if err := os.WriteFile(h.file, old, 0o600); err != nil {
		t.Fatal(err)
	}
	if status, _, body := b.post("/auth/link", values); status != 404 || !strings.Contains(body, goodbye) {
		t.Errorf("an expired link got %d", status)
	}
	b.wantDead(link)
	b.wantAPI(403, "not_allowed")

	h = ready(t, p, people(t, owner), nil)
	b = h.as(p, friend)
	if _, to := b.accept(b.open(h.setupLink(true))); to != "/accounts" {
		t.Errorf("a way back in led to %s", to)
	}
	b.wantPage("/accounts", 200)
	h.as(p, owner).wantPage("/accounts", 200)
}

func TestAccountsSurviveARestart(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t), nil)
	b := h.as(p, owner)
	b.accept(b.open(h.setupLink(false)))
	link := b.invite("x")
	h = ready(t, p, h.file, nil)
	h.as(p, owner).wantPage("/accounts", 200)
	b = h.as(p, friend)
	b.accept(b.open(link))
	b.wantAPI(200, "")
}

func TestDamagedAccounts(t *testing.T) {
	logs := catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	b := h.as(p, owner)
	link := b.invite("x")
	guest := h.as(p, friend)
	values := guest.open(link)
	good, err := os.ReadFile(h.file)
	if err != nil {
		t.Fatal(err)
	}
	const bad = `{"version":1,"accounts":[{"id":"MARKER`
	if err := os.WriteFile(h.file, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	b.wantAPI(503, "down")
	for _, path := range []string{"/", "/accounts", "/auth/sign-in"} {
		b.wantPage(path, 503)
	}
	for path, form := range map[string]url.Values{"/accounts/invite": {"label": {"x"}}, "/accounts/remove": {"account": {owner}}} {
		if status, _, _ := b.post(path, form); status != 503 {
			t.Errorf("%s got %d", path, status)
		}
	}
	if status, _, _ := guest.post("/auth/link", values); status != 503 {
		t.Errorf("a link got %d", status)
	}
	if now, _ := os.ReadFile(h.file); string(now) != bad {
		t.Error("the damaged file was replaced")
	}
	if n := strings.Count(logs.String(), "accounts file"); n != 1 {
		t.Errorf("it was logged %d times", n)
	}
	if err := os.WriteFile(h.file, good, 0o600); err != nil {
		t.Fatal(err)
	}
	b.wantAPI(200, "")

	environment(t, complete())
	os.Setenv("HEARSAY_ACCOUNTS", h.file)
	if err := os.WriteFile(h.file, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	config, err := signin.FromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := signin.New(config, nil); err == nil || strings.Contains(err.Error(), "MARKER") {
		t.Errorf("starting with a damaged file: %v", err)
	}
}

func TestGuessing(t *testing.T) {
	logs := catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner), nil)
	b := h.as(p, owner)
	link := b.invite("x")
	guesser := h.browser(p)
	for _, bad := range []string{"/join/MARKER", "/setup/" + strings.Repeat("a", 26), "/join/" + strings.Repeat("A", 25) + "1"} {
		guesser.wantPage(bad, 404, goodbye)
	}
	guesser.wantPage("/auth/link", 404, goodbye) // without a code
	limited := 0
	for range 80 {
		guesser.follow("/join/" + strings.Repeat("A", 26))
		if status, h, _ := guesser.get("/auth/link"); status == 429 && h.Get("Retry-After") != "" {
			limited++
		} else if status != 404 {
			t.Fatalf("a guess got %d", status)
		}
	}
	if limited < 5 {
		t.Errorf("only %d of 80 guesses were refused", limited)
	}
	if n := strings.Count(logs.String(), "too many wrong codes"); n != 1 {
		t.Errorf("it was logged %d times", n)
	}
	guest := h.as(p, friend)
	guesser.follow("/join/" + strings.Repeat("A", 26))
	guesser.wantPage("/auth/link", 429, "Please wait a minute")
	// Nobody else notices, or a stranger could keep every invited person out.
	b.wantAPI(200, "")
	if status, to := guest.accept(guest.open(link)); status != 303 || to != "/" {
		t.Errorf("during the guesses an invited person got %d, %s", status, to)
	}
	guest.wantAPI(200, "")
}

func TestLinksOpenedWithAnotherName(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t), nil)
	link := h.setupLink(false)
	r, _ := http.NewRequest("GET", h.url+link, nil)
	r.Host = "localhost"
	res, err := h.browser(p).http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if to := res.Header.Get("Location"); to != h.url+link || len(res.Cookies()) != 0 {
		t.Errorf("led to %s", to)
	}
}
