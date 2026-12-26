package signin

import (
	"errors"
	"net/http"

	"github.com/brennanMKE/Hearsay/internal/accounts"
)

// maxForm is far more than the forms here send.
const maxForm = 8 << 10

var ownersOnly = kind{http.StatusForbidden, "closed", func(w words) [3]string { return w.ownersOnly }, "/"}

// forOwner is around the pages for owners.
func (g *Guard) forOwner(next func(http.ResponseWriter, *http.Request, person)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxForm)
		switch p, state := g.who(w, r); state {
		case Owner:
			next(w, r, p)
		case Allowed:
			g.show(w, r, ownersOnly, view{})
		case NotAllowed:
			redirect(w, r, notAllowedPath)
		case SignedOut:
			redirect(w, r, welcomePath+"?return_to="+AccountsPath)
		default:
			g.show(w, r, unavailable, view{})
		}
	}
}

// peopleView is what people.html shows.
type peopleView struct {
	Language, Direction, Title string
	Words                      listWords
	Problem                    string
	Link, For                  string // a new invite, which is shown only once
	Accounts                   []accountView
	Invites                    []inviteView
}

type accountView struct {
	ID, Label, Added      string
	You, Owner, CanRemove bool
}

type inviteView struct{ ID, Label, Until string }

func (g *Guard) list(w http.ResponseWriter, r *http.Request, p person) {
	g.showPeople(w, r, p, http.StatusOK, peopleView{})
}

func (g *Guard) showPeople(w http.ResponseWriter, r *http.Request, p person, status int, v peopleView) {
	l, err := g.people.List()
	if err != nil {
		g.unreadable()
		g.show(w, r, unavailable, view{})
		return
	}
	said := wordsFor(r.Header.Get("Accept-Language"))
	v.Language, v.Direction, v.Title, v.Words = said.language, said.direction, said.list.Title, said.list
	const day = "2006-01-02"
	for _, a := range l.Accounts {
		owner := a.Role == accounts.Owner
		v.Accounts = append(v.Accounts, accountView{
			ID: a.ID, Label: a.Label, Added: a.Added.Format(day),
			You: a.ID == p.account, Owner: owner, CanRemove: !owner || l.Owners() > 1,
		})
	}
	for _, i := range l.Invites {
		v.Invites = append(v.Invites, inviteView{i.ID, i.Label, i.Expires.Format(day)})
	}
	write(w, status, policyWithForm("'self'"), "people.html", v)
}

func (g *Guard) invite(w http.ResponseWriter, r *http.Request, p person) {
	said := wordsFor(r.Header.Get("Accept-Language"))
	label := r.PostFormValue("label")
	switch code, err := g.people.Invite(p.account, label); {
	case errors.Is(err, accounts.ErrLabel):
		g.showPeople(w, r, p, http.StatusBadRequest, peopleView{Problem: said.badLabel})
	case errors.Is(err, accounts.ErrTooMany):
		g.showPeople(w, r, p, http.StatusConflict, peopleView{Problem: said.tooManyOpen})
	case err != nil:
		g.changed(w, r, p, err)
	default:
		g.showPeople(w, r, p, http.StatusCreated, peopleView{Link: g.config.joinAddress(code), For: label})
	}
}

func (g *Guard) cancel(w http.ResponseWriter, r *http.Request, p person) {
	g.changed(w, r, p, g.people.Cancel(p.account, r.PostFormValue("invite")))
}

func (g *Guard) remove(w http.ResponseWriter, r *http.Request, p person) {
	g.changed(w, r, p, g.people.Remove(p.account, r.PostFormValue("account")))
}

// changed answers after a change, or after a failure to make it.
func (g *Guard) changed(w http.ResponseWriter, r *http.Request, p person, err error) {
	switch {
	case err == nil, errors.Is(err, accounts.ErrNotOwner): // not any more
		redirect(w, r, AccountsPath)
	case errors.Is(err, accounts.ErrLastOwner):
		g.showPeople(w, r, p, http.StatusConflict, peopleView{Problem: wordsFor(r.Header.Get("Accept-Language")).lastOne})
	default:
		g.unreadable()
		g.show(w, r, unavailable, view{})
	}
}
