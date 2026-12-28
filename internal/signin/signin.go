// Package signin lets only people with access use Hearsay. They sign in through
// Portiko, and no other package imports it.
//
// Being signed in is not enough: the account must have been let in, with a
// setup link or an invite, which is checked on every request. Whatever can't be
// checked is refused. Nothing here logs an account, a name, a label, a code, an
// address, a token or an answer from the provider.
package signin

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Kolonnade/Portiko/provider"
	"github.com/Kolonnade/Portiko/rp"
	"github.com/Kolonnade/Portiko/rp/session"

	"github.com/brennanMKE/Hearsay/internal/accounts"
)

// State is what is known about who sent a request.
type State int

const (
	// Unavailable is the zero value, so what was forgotten is refused.
	Unavailable State = iota // the provider was not reached since the start, or the accounts can't be read
	SignedOut
	NotAllowed
	Allowed
	Owner // allowed, and may see and remove people
)

// The addresses. Portiko's package decides loginPath. The provider must know
// callbackPath, and welcomePath as the place to return to after signing out.
const (
	Prefix          = "/auth/"
	welcomePath     = "/auth/sign-in"
	loginPath       = "/auth/login"
	callbackPath    = "/auth/callback"
	notAllowedPath  = "/auth/not-allowed"
	signedInPath    = "/auth/signed-in"
	signOutPath     = "/auth/sign-out"
	logoutPath      = "/auth/logout"
	backchannelPath = "/auth/backchannel"
	stylePath       = "/auth/style.css"
	copyPath        = "/auth/copy.js"
	linkPath        = "/auth/link"
	setupPath       = "/setup/"
	joinPath        = "/join/"

	// AccountsPath is where people invite others, and an owner removes them.
	AccountsPath = "/accounts"
	invitePath   = AccountsPath + "/invite"
	cancelPath   = AccountsPath + "/cancel"
	removePath   = AccountsPath + "/remove"
)

// Addresses are everything that a Guard answers, as patterns for http.ServeMux.
var Addresses = []string{Prefix, providerPath + "/", setupPath, joinPath, AccountsPath, AccountsPath + "/"}

// Guard knows who is signed in. Until Start reaches the provider, nobody is.
type Guard struct {
	config *Config
	people *accounts.File
	wrong  guesses
	// When these were last logged.
	saidUnreadable, saidWrong, saidDown atomic.Int64
	log                                 *slog.Logger
	http                                *http.Client
	store                               session.Store
	kept                                *kept // the same store, or nil if it is in memory
	client                              atomic.Pointer[rp.Client]
	provider                            atomic.Pointer[provider.Provider] // nil if it is elsewhere, or not running yet
	mux                                 *http.ServeMux
}

// New returns a guard that lets nobody in until Start. It fails if the accounts
// can't be read or changed.
func New(c *Config, log *slog.Logger) (*Guard, error) {
	people, err := accounts.Open(c.Accounts)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", accountsVariable, err)
	}
	g := &Guard{
		config: c, people: people, log: log,
		http:  &http.Client{Timeout: 10 * time.Second, Transport: wordless{http.DefaultTransport}},
		store: session.NewMemoryStore(),
		mux:   http.NewServeMux(),
	}
	if c.database != nil {
		if g.kept, err = openKept(c); err != nil {
			return nil, fmt.Errorf("%s: %w", databaseVariable, err)
		}
		g.store = g.kept
	}
	if c.embedded {
		g.http.Transport = wordless{inside{c.Issuer, g, http.DefaultTransport}}
		g.mux.HandleFunc(providerPath+"/", g.provide)
	}
	g.mux.HandleFunc("GET "+welcomePath, g.welcome)
	g.mux.HandleFunc("GET "+notAllowedPath, g.notAllowed)
	g.mux.HandleFunc("GET "+signedInPath, g.signedIn)
	g.mux.HandleFunc("GET "+signOutPath, g.signOut)
	g.mux.HandleFunc("GET "+stylePath, style)
	g.mux.HandleFunc("GET "+copyPath, copyScript)
	g.mux.HandleFunc("GET "+loginPath, g.login)
	g.mux.HandleFunc("GET "+callbackPath, g.with((*rp.Client).CallbackHandler))
	// The server refuses a POST from another website, so nobody can be signed
	// out by one.
	g.mux.HandleFunc("POST "+logoutPath, g.with(func(c *rp.Client) http.Handler { return c.EndSessionHandler(welcomePath) }))
	g.mux.HandleFunc("POST "+backchannelPath, g.backchannel)
	g.mux.HandleFunc("GET "+setupPath+"{code}", g.open)
	g.mux.HandleFunc("GET "+joinPath+"{code}", g.open)
	g.mux.HandleFunc("GET "+linkPath, g.offer)
	g.mux.HandleFunc("POST "+linkPath, g.accept)
	g.mux.HandleFunc("GET "+AccountsPath, g.forPeople(g.list))
	g.mux.HandleFunc("POST "+invitePath, g.forPeople(g.invite))
	g.mux.HandleFunc("POST "+cancelPath, g.forPeople(g.cancel))
	g.mux.HandleFunc("POST "+removePath, g.forPeople(g.remove))
	return g, nil
}

// HasAccounts reports whether anybody may use Hearsay yet.
func (g *Guard) HasAccounts() bool {
	l, err := g.people.List()
	return err != nil || len(l.Accounts) > 0
}

// Close ends the connections to the database.
func (g *Guard) Close() {
	if p := g.provider.Load(); p != nil {
		p.Close()
	}
	if g.kept != nil {
		g.kept.pool.Close()
	}
}

// Start reaches the database and the provider, and tries again until it can or ctx ends.
func (g *Guard) Start(ctx context.Context) {
	go func() {
		for wait := time.Second; ; wait = min(2*wait, time.Minute) {
			err := g.connect(ctx)
			if err == nil {
				g.log.Info("sign-in is ready")
				if p := g.provider.Load(); p != nil {
					go p.Sweep(ctx)
				}
				if g.kept != nil {
					g.kept.RunPruner(ctx, time.Hour)
				}
				return
			}
			// Nobody has signed in yet, so this error is only about servers.
			g.log.Warn("sign-in is unavailable, so nobody can use Hearsay", "trying_again_in", wait.String(), "error", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
	}()
}

func (g *Guard) connect(ctx context.Context) error {
	if g.kept != nil {
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		if err := g.kept.Migrate(ctx); err != nil {
			return fmt.Errorf("the database for sign-ins: %w", err)
		}
		if g.config.embedded && g.provider.Load() == nil {
			p, err := g.startProvider(ctx)
			if err != nil {
				return fmt.Errorf("the accounts: %w", err)
			}
			g.provider.Store(p)
		}
	}
	// The key may be used for something else too, now or later.
	key := sha256.Sum256([]byte("hearsay sign-in cookies\x00" + g.config.key.Reveal()))
	client, err := rp.New(ctx, rp.Config{
		Issuer:       g.config.Issuer,
		ClientID:     g.config.ClientID,
		ClientSecret: g.config.secret.Reveal(),
		RedirectURL:  g.config.BaseURL + callbackPath,
		Sessions:     g.store,
		HTTPClient:   g.http,
		CookieKey:    key[:],
		// To show people which account is about to get access. It stays with the
		// session, in memory or encrypted in the database. The provider leaves it out if Hearsay is
		// not registered for it.
		Scopes: []string{"email"},
	})
	if err != nil {
		return err
	}
	g.client.Store(client)
	return nil
}

// Check says who sent a request. Call it for every request, before writing: it
// may renew the sign-in and its cookie. The account is empty unless the person
// is signed in; use it only to tell accounts apart.
func (g *Guard) Check(w http.ResponseWriter, r *http.Request) (account string, state State) {
	p, state := g.who(w, r)
	return p.account, state
}

// person is who is signed in.
type person struct{ account, email string }

// known is how to show people their own account.
func (p person) known() string {
	if p.email != "" {
		return p.email
	}
	return p.account
}

func (g *Guard) who(w http.ResponseWriter, r *http.Request) (p person, state State) {
	client := g.client.Load()
	if client == nil {
		return p, Unavailable
	}
	ctx, down := noticing(r.Context())
	client.OptionalUser(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if s, ok := rp.SessionFrom(r.Context()); ok {
			p = person{s.Subject, s.Email}
		}
	})).ServeHTTP(w, r.WithContext(ctx))
	if p.account == "" && down.Load() {
		if seldom(&g.saidDown) {
			g.log.Error("the database for sign-ins can't be read, so nobody can use Hearsay")
		}
		return person{}, Unavailable
	}
	if p.account == "" {
		return person{}, SignedOut
	}
	role, err := g.people.Role(p.account)
	switch {
	case err != nil:
		g.unreadable()
		return p, Unavailable
	case role == accounts.Owner:
		return p, Owner
	case role == accounts.Member:
		return p, Allowed
	}
	return p, NotAllowed
}

// unreadable logs that the accounts can't be read or changed, and not why:
// starting Hearsay again says more.
func (g *Guard) unreadable() {
	if seldom(&g.saidUnreadable) {
		g.log.Error("the accounts file can't be read or changed: who is on it can't be checked, or was not changed")
	}
}

// seldom is true at most every 10 seconds, so that nobody can fill the log.
func seldom(last *atomic.Int64) bool {
	now, before := time.Now().Unix(), last.Load()
	return now-before >= 10 && last.CompareAndSwap(before, now)
}

// Page runs next for somebody who may use Hearsay. Others get a page that says
// what to do.
func (g *Guard) Page(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch _, state := g.Check(w, r); state {
		case Allowed, Owner:
			next(w, r)
		case NotAllowed:
			redirect(w, r, notAllowedPath)
		case SignedOut:
			redirect(w, r, welcomePath+"?return_to="+url.QueryEscape(r.URL.RequestURI()))
		default:
			g.show(w, r, unavailable, view{})
		}
	}
}

// ServeHTTP answers everything in Addresses.
func (g *Guard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", policy)
	// With no-referrer, a browser hides the origin of the sign-out form, and
	// the server would take it for another website's.
	// Links with a code have no form, and must not be passed on.
	h.Set("Referrer-Policy", "same-origin")
	if strings.HasPrefix(r.URL.Path, setupPath) || strings.HasPrefix(r.URL.Path, joinPath) {
		h.Set("Referrer-Policy", "no-referrer")
	}
	g.mux.ServeHTTP(w, r)
}

func redirect(w http.ResponseWriter, r *http.Request, to string) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// elsewhere leads somebody who used another name of this server to the right
// one, because cookies that are set here must come back to it.
func (g *Guard) elsewhere(w http.ResponseWriter, r *http.Request) bool {
	if strings.EqualFold(strings.TrimSuffix(r.Host, ":443"), strings.TrimSuffix(g.config.Host(), ":443")) {
		return false
	}
	redirect(w, r, g.config.BaseURL+r.URL.RequestURI())
	return true
}

// login sends the browser to the provider.
func (g *Guard) login(w http.ResponseWriter, r *http.Request) {
	if g.elsewhere(w, r) {
		return
	}
	// Only what Hearsay itself uses. Portiko's package checks that return_to is
	// a path here. A long one would not fit in the cookie.
	given, kept := r.URL.Query(), url.Values{}
	if to := given.Get("return_to"); len(to) <= 500 {
		kept.Set("return_to", to)
	}
	if prompt := given.Get("prompt"); prompt == "select_account" || prompt == "create" {
		kept.Set("prompt", prompt)
	}
	r = r.Clone(r.Context())
	r.URL.RawQuery = kept.Encode()
	g.with((*rp.Client).LoginHandler)(w, r)
}

// with runs a handler of Portiko's package, and shows Hearsay's own page if it
// fails: the package's words are English, and some come from the address.
func (g *Guard) with(handler func(*rp.Client) http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		client := g.client.Load()
		if client == nil {
			g.show(w, r, unavailable, view{})
			return
		}
		caught := &catcher{ResponseWriter: w}
		handler(client).ServeHTTP(caught, r)
		if caught.status != 0 {
			g.show(w, r, failed, view{})
		}
	}
}

// backchannel is how the provider says that an account signed out there.
func (g *Guard) backchannel(w http.ResponseWriter, r *http.Request) {
	client := g.client.Load()
	if client == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	client.BackchannelLogoutHandler().ServeHTTP(w, r)
}

// catcher holds back an answer that reports a failure.
type catcher struct {
	http.ResponseWriter
	status int // of the failure
}

func (c *catcher) WriteHeader(status int) {
	if status >= 400 {
		c.status = status
		return
	}
	c.ResponseWriter.WriteHeader(status)
}

func (c *catcher) Write(p []byte) (int, error) {
	if c.status != 0 {
		return len(p), nil
	}
	return c.ResponseWriter.Write(p)
}

// wordless drops what the provider says about a failure. Portiko's package
// logs it, and it could name the account.
type wordless struct{ next http.RoundTripper }

func (t wordless) RoundTrip(r *http.Request) (*http.Response, error) {
	res, err := t.next.RoundTrip(r)
	if err == nil && res.StatusCode >= 400 {
		res.Body.Close()
		res.Body, res.ContentLength = io.NopCloser(bytes.NewReader(nil)), 0
	}
	return res, err
}
