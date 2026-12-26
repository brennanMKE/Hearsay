package signin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"

	"github.com/Kolonnade/Portiko/provider"

	"github.com/brennanMKE/Hearsay/internal/accounts"
)

// Hearsay can run Portiko's provider itself, under providerPath. Then an open
// invite or setup link is all that somebody needs to make an account: Portiko
// emails them a code, and asks Hearsay whether the link still works.

const (
	providerPath = "/id"
	// schema keeps Portiko's tables apart from the sign-ins.
	schema = "portiko"
	// refusal is shown on Portiko's page, which is in English.
	refusal = "You need an invite to make an account. Open your invite link again, and then make the account."
)

// providerPolicy is for Portiko's pages, which have scripts of their own.
const providerPolicy = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"object-src 'none'; base-uri 'none'; frame-ancestors 'none'"

// mail is the server that sends the codes.
type mail struct {
	host               string
	port               int
	username, password string
	from               string
}

// loopback is where the web server in front of Hearsay connects from. Without
// its word on who a visitor is, all of them would share one limit.
var loopback = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128")}

type linkKey struct{}

// startProvider needs the database.
func (g *Guard) startProvider(ctx context.Context) (*provider.Provider, error) {
	c := g.config
	if _, err := g.kept.pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+schema); err != nil {
		return nil, err
	}
	single, pooled, err := withSchema(c.address.Reveal())
	if err != nil {
		return nil, err
	}
	if _, err := provider.Migrate(ctx, single); err != nil {
		return nil, err
	}
	settings := &provider.Config{
		Issuer: c.Issuer, DatabaseURL: pooled, ServiceName: "Hearsay",
		WebAuthnRPID: hostname(c.BaseURL), WebAuthnRPOrigins: []string{c.BaseURL},
		SMTPHost: c.mail.host, SMTPPort: c.mail.port, SMTPUsername: c.mail.username, SMTPPassword: c.mail.password, EmailFrom: c.mail.from,
		// For whoever can't use a passkey.
		Passwords:      "allow",
		Registration:   "closed", // the policy below decides instead
		TrustedProxies: loopback,
	}
	copy(settings.CryptoKey[:], c.key.Reveal())
	p, err := provider.New(ctx, settings, provider.Options{Mailer: c.mailer, RegistrationPolicy: g.mayRegister})
	if err != nil {
		return nil, err
	}
	err = p.RegisterClient(ctx, provider.Client{
		ID: c.ClientID, Secret: c.secret.Reveal(), Audience: c.BaseURL, DisplayName: "Hearsay",
		RedirectURIs:           []string{c.BaseURL + callbackPath},
		PostLogoutRedirectURIs: []string{c.BaseURL + welcomePath},
		Scopes:                 []string{"openid", "email", "offline_access"},
		FirstParty:             true,
		BackchannelLogoutURI:   c.BaseURL + backchannelPath,
	})
	if err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

// mayRegister lets somebody make an account while their browser has a link that
// works. Portiko asks before it emails a code, and again when the code is typed.
// An account alone gives no access: they still have to agree on the link's page.
func (g *Guard) mayRegister(ctx context.Context, _ string) (bool, string, error) {
	code, _ := ctx.Value(linkKey{}).(string)
	if !accounts.IsCode(code) {
		return false, refusal, nil
	}
	switch _, err := g.people.Find(code); {
	case errors.Is(err, accounts.ErrNoLink):
		return false, refusal, nil
	case err != nil:
		g.unreadable()
		return false, "", errors.New("the accounts file can't be read")
	}
	return true, "", nil
}

// provide answers everything under providerPath.
func (g *Guard) provide(w http.ResponseWriter, r *http.Request) {
	p := g.provider.Load()
	if p == nil {
		g.show(w, r, unavailable, view{})
		return
	}
	if g.elsewhere(w, r) {
		return
	}
	w.Header().Set("Content-Security-Policy", providerPolicy)
	if cookie, err := r.Cookie(linkCookie); err == nil {
		r = r.WithContext(context.WithValue(r.Context(), linkKey{}, cookie.Value))
	}
	p.Handler().ServeHTTP(w, r)
}

func hostname(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// withSchema points a database's address at Portiko's tables: for one
// connection, and for a few.
func withSchema(address string) (single, pooled string, err error) {
	u, err := url.Parse(address) // its error repeats the address
	if err != nil || u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return "", "", fmt.Errorf("%s must start with postgres://", databaseVariable)
	}
	q := u.Query()
	q.Set("search_path", schema)
	q.Del("pool_max_conns")
	u.RawQuery = q.Encode()
	single = u.String()
	q.Set("pool_max_conns", "4")
	u.RawQuery = q.Encode()
	return single, u.String(), nil
}

// inside answers requests to Hearsay's own provider without the network, so
// that signing in doesn't depend on the way to its public address.
type inside struct {
	issuer string
	guard  *Guard
	next   http.RoundTripper
}

func (t inside) RoundTrip(r *http.Request) (*http.Response, error) {
	p := t.guard.provider.Load()
	if p == nil || !strings.HasPrefix(r.URL.String(), t.issuer+"/") {
		return t.next.RoundTrip(r)
	}
	body := r.Body
	if body == nil {
		body = http.NoBody
	}
	defer body.Close()
	in := httptest.NewRequestWithContext(r.Context(), r.Method, r.URL.String(), body)
	in.Header, in.ContentLength, in.RemoteAddr = r.Header.Clone(), r.ContentLength, "127.0.0.1:0"
	answer := httptest.NewRecorder()
	p.Handler().ServeHTTP(answer, in)
	res := answer.Result()
	res.Request = r
	return res, nil
}
