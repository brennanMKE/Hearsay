package signin

import (
	"bytes"
	"embed"
	"html/template"
	"net/http"
	"net/url"
	"strings"
)

// policy is for the pages here. They have no script, except the one that copies
// an invite. Those with a form say where it may lead, after redirects too.
const policy = "default-src 'none'; style-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func policyWithForm(to string) string {
	return strings.Replace(policy, "form-action 'none'", "form-action "+to, 1)
}

var (
	//go:embed page.html people.html
	pageSource embed.FS
	pages      = template.Must(template.ParseFS(pageSource, "*.html"))
	//go:embed style.css
	styleSource []byte
	//go:embed copy.js
	copySource []byte
)

// kind is one page.
type kind struct {
	status int
	symbol string // in page.html
	// words picks the title, a sentence and the button.
	words func(words) [3]string
	to    string // where the button leads
}

var (
	welcoming = kind{http.StatusOK, "key", func(w words) [3]string { return w.welcome }, loginPath}
	refusing  = kind{http.StatusForbidden, "closed", func(w words) [3]string { return w.notAllowed }, loginPath + "?prompt=select_account"}
	welcomed  = kind{http.StatusOK, "done", func(w words) [3]string { return w.signedIn }, "/"}
	leaving   = kind{http.StatusOK, "door", func(w words) [3]string { return w.signOut }, logoutPath}
	// Nothing here sends somebody on by itself, so a failure can't go round and
	// round.
	failed      = kind{http.StatusBadRequest, "again", func(w words) [3]string { return w.failed }, loginPath}
	unavailable = kind{http.StatusServiceUnavailable, "again", func(w words) [3]string { return w.unavailable }, "/"}
)

// view is what page.html shows.
type view struct {
	Language, Direction    string
	Title, Sentence, Label string
	Symbol, To             string
	Note                   string // a second sentence
	Post                   bool
	AccountLabel, Account  string
	Other, OtherTo         string  // a second choice, as a link
	Fields                 []field // in the form
}

type field struct{ Name, Value string }

func (g *Guard) show(w http.ResponseWriter, r *http.Request, k kind, v view) {
	said := wordsFor(r.Header.Get("Accept-Language"))
	texts := k.words(said)
	v.Language, v.Direction = said.language, said.direction
	v.Title, v.Sentence = texts[0], texts[1]
	if v.Label == "" {
		v.Label = texts[2]
	}
	v.Symbol = k.symbol
	if v.AccountLabel == "" {
		v.AccountLabel = said.account
	}
	if v.To == "" {
		v.To = k.to
	}
	allow := policy
	if v.Post {
		allow = policyWithForm("'self'")
		if u, err := url.Parse(g.config.Issuer); err == nil && k.to == logoutPath {
			// Signing out may go on to the provider, and browsers check that too.
			allow = policyWithForm("'self' " + u.Scheme + "://" + u.Host)
		}
	}
	write(w, k.status, allow, "page.html", v)
}

func write(w http.ResponseWriter, status int, allow, name string, v any) {
	var b bytes.Buffer
	if err := pages.ExecuteTemplate(&b, name, v); err != nil {
		panic("a sign-in page can't be written")
	}
	h := w.Header()
	h.Set("Content-Security-Policy", allow)
	h.Set("Cache-Control", "no-store")
	h.Set("Vary", "Accept-Language")
	h.Set("Content-Type", "text/html; charset=utf-8")
	if status == http.StatusServiceUnavailable {
		h.Set("Retry-After", "30")
	}
	w.WriteHeader(status)
	_, _ = w.Write(b.Bytes())
}

func style(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write(styleSource)
}

func copyScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(copySource)
}

func (g *Guard) welcome(w http.ResponseWriter, r *http.Request) {
	switch _, state := g.Check(w, r); state {
	case Allowed, Owner:
		redirect(w, r, "/")
	case NotAllowed:
		redirect(w, r, notAllowedPath)
	case SignedOut:
		var v view
		if to := r.URL.Query().Get("return_to"); to != "" {
			v.To = loginPath + "?return_to=" + url.QueryEscape(to)
		}
		g.show(w, r, welcoming, v)
	default:
		g.show(w, r, unavailable, view{})
	}
}

// notAllowed shows people which account they use, because they may have been
// invited with another one.
func (g *Guard) notAllowed(w http.ResponseWriter, r *http.Request) {
	switch p, state := g.who(w, r); state {
	case NotAllowed:
		g.show(w, r, refusing, view{Account: p.known()})
	case Unavailable:
		g.show(w, r, unavailable, view{})
	default:
		redirect(w, r, welcomePath)
	}
}

// signedIn is where to return to after signing in from another tab, so that the
// first tab keeps its conversation.
func (g *Guard) signedIn(w http.ResponseWriter, r *http.Request) {
	g.Page(func(w http.ResponseWriter, r *http.Request) { g.show(w, r, welcomed, view{}) })(w, r)
}

func (g *Guard) signOut(w http.ResponseWriter, r *http.Request) {
	g.show(w, r, leaving, view{Post: true})
}
