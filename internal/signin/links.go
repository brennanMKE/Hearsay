package signin

import (
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/brennanMKE/Hearsay/internal/accounts"
)

// A setup link or an invite has a code in its address. Opening one only moves
// the code to a cookie, and leads to linkPath. So the code is in one address,
// once per opening, and not in those of signing in. Messengers open links by
// themselves, so nothing is used up until somebody who is signed in agrees.

const (
	// linkCookie holds the code. Browsers send a __Host- cookie only to the
	// name that set it, and only over HTTPS.
	linkCookie = "__Host-hearsay-link"
	// linkTime is enough to create an account. Opening the link again starts
	// over.
	linkTime = 2 * time.Hour
)

func setLink(w http.ResponseWriter, code string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: linkCookie, Value: code, Path: "/", MaxAge: seconds, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

var (
	settingUp  = kind{http.StatusOK, "key", func(w words) [3]string { return [3]string{w.setUp[0], w.setUp[1], w.welcome[2]} }, signInToLink}
	recovering = kind{http.StatusOK, "key", func(w words) [3]string { return [3]string{w.recover[0], w.recover[1], w.welcome[2]} }, signInToLink}
	inviting   = kind{http.StatusOK, "invited", func(w words) [3]string { return [3]string{w.invited[0], w.invited[1], w.welcome[2]} }, signInToLink}

	setUp     = kind{http.StatusOK, "key", func(w words) [3]string { return [3]string{w.setUp[0], w.setUp[2], w.beOwner} }, linkPath}
	recovered = kind{http.StatusOK, "key", func(w words) [3]string { return [3]string{w.recover[0], w.recover[2], w.beOwner} }, linkPath}
	invited   = kind{http.StatusOK, "invited", func(w words) [3]string { return [3]string{w.invited[0], w.invited[2], w.beMember} }, linkPath}

	hasAccess = kind{http.StatusOK, "done", func(w words) [3]string { return w.hasAccess }, "/"}
	badLink   = kind{http.StatusNotFound, "closed", func(w words) [3]string { return w.badLink }, "/"}
	tooMany   = kind{http.StatusTooManyRequests, "again", func(w words) [3]string { return w.tooMany }, linkPath}
)

var signInToLink = loginPath + "?return_to=" + url.QueryEscape(linkPath)

// open answers the address with the code.
func (g *Guard) open(w http.ResponseWriter, r *http.Request) {
	if g.elsewhere(w, r) {
		return
	}
	code := r.PathValue("code")
	if !accounts.IsCode(code) {
		g.show(w, r, badLink, view{})
		return
	}
	setLink(w, code, int(linkTime/time.Second))
	redirect(w, r, linkPath)
}

// given finds the link whose code is in the cookie. Otherwise it answers.
func (g *Guard) given(w http.ResponseWriter, r *http.Request, p person) (code string, l accounts.Link, ok bool) {
	cookie, err := r.Cookie(linkCookie)
	if err != nil || !accounts.IsCode(cookie.Value) {
		g.dead(w, r, p)
		return "", l, false
	}
	switch l, err = g.people.Find(cookie.Value); {
	case errors.Is(err, accounts.ErrNoLink):
		if !g.wrong.allow() {
			w.Header().Set("Retry-After", "60")
			g.show(w, r, tooMany, view{})
			return "", l, false
		}
		if g.wrong.count() && seldom(&g.saidWrong) {
			g.log.Warn("too many wrong codes for setup links and invites: more of them have to wait")
		}
		g.dead(w, r, p)
		return "", l, false
	case err != nil:
		g.unreadable()
		g.show(w, r, unavailable, view{})
		return "", l, false
	}
	return cookie.Value, l, true
}

// dead answers somebody whose link doesn't work. If they have access, it was
// probably their own link, and they pressed twice or went back.
func (g *Guard) dead(w http.ResponseWriter, r *http.Request, p person) {
	setLink(w, "", -1)
	if role, err := g.people.Role(p.account); err == nil && role != accounts.None {
		redirect(w, r, "/")
		return
	}
	g.show(w, r, badLink, view{})
}

// offer says what the link is for, and to whom it would give access.
func (g *Guard) offer(w http.ResponseWriter, r *http.Request) {
	p, state := g.who(w, r)
	if state == Unavailable {
		g.show(w, r, unavailable, view{})
		return
	}
	_, l, ok := g.given(w, r, p)
	if !ok {
		return
	}
	said := wordsFor(r.Header.Get("Accept-Language"))
	if state == SignedOut {
		k := inviting
		v := view{Other: said.create, OtherTo: signInToLink + "&prompt=create"}
		switch {
		case g.config.embedded: // most people are new here
			v.Label, v.To, v.Other, v.OtherTo = v.Other, v.OtherTo, said.welcome[2], signInToLink
		case l.Kind == accounts.Invite:
			v.Note = said.needsCode
		}
		switch l.Kind {
		case accounts.Setup:
			k = settingUp
		case accounts.Recover:
			k = recovering
		}
		g.show(w, r, k, v)
		return
	}
	v := view{Account: p.known(), Other: said.another, OtherTo: signInToLink + "&prompt=select_account"}
	if state == Owner || state == Allowed && l.Kind == accounts.Invite {
		g.show(w, r, hasAccess, v)
		return
	}
	v.Post, v.AccountLabel = true, said.getsAccess
	// Another tab may have changed the account or the link since.
	v.Fields = []field{{"account", p.account}, {"link", l.ID}}
	k := invited
	switch l.Kind {
	case accounts.Setup:
		k = setUp
	case accounts.Recover:
		k = recovered
	}
	g.show(w, r, k, v)
}

// accept uses the link for the account that offer showed. The server has
// refused other websites already.
func (g *Guard) accept(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxForm)
	p, state := g.who(w, r)
	switch state {
	case Unavailable:
		g.show(w, r, unavailable, view{})
		return
	case SignedOut:
		redirect(w, r, linkPath)
		return
	}
	code, l, ok := g.given(w, r, p)
	if !ok {
		return
	}
	if r.PostFormValue("account") != p.account || r.PostFormValue("link") != l.ID {
		redirect(w, r, linkPath)
		return
	}
	switch err := g.people.Use(code, p.account); {
	case errors.Is(err, accounts.ErrNoLink): // somebody else was faster
		g.dead(w, r, p)
		return
	case err != nil:
		g.unreadable()
		g.show(w, r, unavailable, view{})
		return
	}
	setLink(w, "", -1)
	if l.Kind == accounts.Invite {
		redirect(w, r, "/")
		return
	}
	redirect(w, r, AccountsPath)
}

// guesses limits wrong codes, from everybody together: behind a proxy, all
// requests come from the same address. The right ones never wait, or a stranger
// could keep every invited person out. That helps nobody to guess: a code has
// 130 random bits.
type guesses struct {
	mu   sync.Mutex
	used float64 // of maxWrong
	at   time.Time
}

const (
	maxWrong       = 60
	wrongPerSecond = 1
)

func (g *guesses) allow() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	g.used = max(0, g.used-now.Sub(g.at).Seconds()*wrongPerSecond)
	g.at = now
	return g.used <= maxWrong-1
}

// count adds a wrong code, and reports whether the next one has to wait.
func (g *guesses) count() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.used++
	return g.used > maxWrong-1
}
