// Package signin lets only listed accounts use Hearsay. People sign in through
// Portiko, and no other package imports it.
//
// Being signed in is not enough: the account must be on the list, which is
// checked on every request. Whatever can't be checked is refused. Nothing here
// logs an account, a name, an address, a token or an answer from the provider.
package signin

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Kolonnade/Portiko/rp"
	"github.com/Kolonnade/Portiko/rp/session"
)

// State is what is known about who sent a request.
type State int

const (
	// Unavailable is the zero value, so what was forgotten is refused.
	Unavailable State = iota // the provider was not reached since the start
	SignedOut
	NotAllowed
	Allowed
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
)

// Guard knows who is signed in. Until Start reaches the provider, nobody is.
type Guard struct {
	config *Config
	log    *slog.Logger
	http   *http.Client
	store  session.Store
	client atomic.Pointer[rp.Client]
	mux    *http.ServeMux
}

// New returns a guard that lets nobody in until Start.
func New(c *Config, log *slog.Logger) *Guard {
	g := &Guard{
		config: c, log: log,
		http:  &http.Client{Timeout: 10 * time.Second, Transport: wordless{http.DefaultTransport}},
		store: session.NewMemoryStore(),
		mux:   http.NewServeMux(),
	}
	g.mux.HandleFunc("GET "+welcomePath, g.welcome)
	g.mux.HandleFunc("GET "+notAllowedPath, g.notAllowed)
	g.mux.HandleFunc("GET "+signedInPath, g.signedIn)
	g.mux.HandleFunc("GET "+signOutPath, g.signOut)
	g.mux.HandleFunc("GET "+stylePath, style)
	g.mux.HandleFunc("GET "+loginPath, g.login)
	g.mux.HandleFunc("GET "+callbackPath, g.with((*rp.Client).CallbackHandler))
	// The server refuses a POST from another website, so nobody can be signed
	// out by one.
	g.mux.HandleFunc("POST "+logoutPath, g.with(func(c *rp.Client) http.Handler { return c.EndSessionHandler(welcomePath) }))
	g.mux.HandleFunc("POST "+backchannelPath, g.backchannel)
	return g
}

// Start reaches the provider, and tries again until it can or ctx ends.
func (g *Guard) Start(ctx context.Context) {
	go func() {
		for wait := time.Second; ; wait = min(2*wait, time.Minute) {
			err := g.connect(ctx)
			if err == nil {
				g.log.Info("sign-in is ready")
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
	client := g.client.Load()
	if client == nil {
		return "", Unavailable
	}
	state = SignedOut
	client.OptionalUser(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		s, ok := rp.SessionFrom(r.Context())
		if !ok || s.Subject == "" {
			return
		}
		account, state = s.Subject, NotAllowed
		if g.config.allowed[account] {
			state = Allowed
		}
	})).ServeHTTP(w, r)
	return account, state
}

// Page runs next for somebody who may use Hearsay. Others get a page that says
// what to do.
func (g *Guard) Page(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch _, state := g.Check(w, r); state {
		case Allowed:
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

// ServeHTTP answers everything under Prefix.
func (g *Guard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", policy)
	// With no-referrer, a browser hides the origin of the sign-out form, and
	// the server would take it for another website's.
	h.Set("Referrer-Policy", "same-origin")
	g.mux.ServeHTTP(w, r)
}

func redirect(w http.ResponseWriter, r *http.Request, to string) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// login sends the browser to the provider.
func (g *Guard) login(w http.ResponseWriter, r *http.Request) {
	// The cookie that login sets must come back to the callback's name.
	if !strings.EqualFold(strings.TrimSuffix(r.Host, ":443"), strings.TrimSuffix(g.config.Host(), ":443")) {
		redirect(w, r, g.config.BaseURL+r.URL.RequestURI())
		return
	}
	// Only what Hearsay itself uses. Portiko's package checks that return_to is
	// a path here. A long one would not fit in the cookie.
	given, kept := r.URL.Query(), url.Values{}
	if to := given.Get("return_to"); len(to) <= 500 {
		kept.Set("return_to", to)
	}
	if given.Get("prompt") == "select_account" {
		kept.Set("prompt", "select_account")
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
