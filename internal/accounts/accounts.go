// Package accounts keeps who may use Hearsay, in one small file.
//
// The server and the setup-link command use the file at the same time, so
// nothing is kept in memory: every question reads the file, and every change
// reads it, changes it and replaces it while holding a lock. What can't be read
// lets nobody in and is never replaced.
//
// The file holds account IDs, roles, labels that somebody typed, dates, and
// hashes of codes. It never holds a code, an email address or anything that was
// said. Errors never repeat what is in the file.
package accounts

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Role is what an account may do.
type Role string

const (
	None   Role = ""       // it may not use Hearsay
	Member Role = "member" // it may use Hearsay and invite people
	Owner  Role = "owner"  // it may also see and remove people
)

// Kind is what a link does for whoever uses it.
type Kind string

const (
	Setup   Kind = "setup"   // makes the first account, the owner
	Recover Kind = "recover" // makes another owner, whoever is there already
	Invite  Kind = "invite"  // makes a member
)

// Account may use Hearsay.
type Account struct {
	ID    string    `json:"id"` // from the accounts server
	Role  Role      `json:"role"`
	Label string    `json:"label,omitempty"` // what the invite was called
	Added time.Time `json:"added"`
}

// Link is a link that nobody has used yet.
type Link struct {
	ID      string    `json:"id"` // to name the link without its code
	Hash    string    `json:"hash"`
	Kind    Kind      `json:"kind"`
	Label   string    `json:"label,omitempty"`
	By      string    `json:"by,omitempty"` // the account that made it
	Expires time.Time `json:"expires"`
}

const (
	// SetupLasts and InviteLasts are how long a link works.
	SetupLasts  = time.Hour
	InviteLasts = 7 * 24 * time.Hour

	// MaxLabel is in characters.
	MaxLabel   = 40
	maxInvites = 20 // open ones, for each account
)

var (
	ErrNoLink      = errors.New("this link does not work, or not any more")
	ErrNotOwner    = errors.New("only an owner can do this")
	ErrNoAccess    = errors.New("this account has no access")
	ErrLastOwner   = errors.New("the last owner can't be removed")
	ErrLabel       = errors.New("a label must have 1 to 40 characters, on one line")
	ErrTooMany     = errors.New("there are too many open invites")
	ErrHasAccounts = errors.New("there is an account already")
)

// data is the file.
type data struct {
	Version  int       `json:"version"`
	Accounts []Account `json:"accounts"`
	Links    []Link    `json:"links"`
}

const version = 1

func (d *data) sound() bool {
	if d.Version != version {
		return false
	}
	seen := map[string]bool{}
	for _, a := range d.Accounts {
		if a.ID == "" || seen[a.ID] || a.Role != Member && a.Role != Owner {
			return false
		}
		seen[a.ID] = true
	}
	for _, l := range d.Links {
		if l.ID == "" || len(l.Hash) != hex.EncodedLen(sha256.Size) || l.Kind != Setup && l.Kind != Recover && l.Kind != Invite {
			return false
		}
	}
	return true
}

func (d *data) account(id string) *Account {
	if i := slices.IndexFunc(d.Accounts, func(a Account) bool { return a.ID == id }); i >= 0 && id != "" {
		return &d.Accounts[i]
	}
	return nil
}

func (d *data) role(id string) Role {
	if a := d.account(id); a != nil {
		return a.Role
	}
	return None
}

func (d *data) works(l Link) bool {
	return time.Now().Before(l.Expires) && (l.Kind != Setup || len(d.Accounts) == 0)
}

func (d *data) link(code string) (Link, error) {
	hash := []byte(hashed(code))
	found, err := Link{}, ErrNoLink
	for _, l := range d.Links {
		if subtle.ConstantTimeCompare(hash, []byte(l.Hash)) == 1 && d.works(l) {
			found, err = l, nil
		}
	}
	return found, err
}

// drop removes the links that match.
func (d *data) drop(match func(Link) bool) int {
	before := len(d.Links)
	d.Links = slices.DeleteFunc(d.Links, match)
	return before - len(d.Links)
}

// add makes a link and returns its code, which has 130 random bits.
func (d *data) add(l Link, lasts time.Duration) string {
	code := rand.Text()
	l.ID, l.Hash, l.Expires = rand.Text()[:12], hashed(code), time.Now().Add(lasts).UTC().Truncate(time.Second)
	d.Links = append(d.Links, l)
	return code
}

func hashed(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

// IsCode reports whether something could be a code. It says nothing about
// whether it works.
func IsCode(s string) bool {
	return len(s) == 26 && !strings.ContainsFunc(s, func(r rune) bool { return !(r >= 'A' && r <= 'Z' || r >= '2' && r <= '7') })
}

// List is everything an owner may see.
type List struct {
	Accounts []Account
	Invites  []Link // only those that still work
}

// Owners is how many there are.
func (l List) Owners() int {
	n := 0
	for _, a := range l.Accounts {
		if a.Role == Owner {
			n++
		}
	}
	return n
}

// List returns who may use Hearsay and who is invited.
func (f *File) List() (List, error) {
	d, err := f.read()
	if err != nil {
		return List{}, err
	}
	l := List{Accounts: d.Accounts}
	for _, k := range d.Links {
		if k.Kind == Invite && d.works(k) {
			l.Invites = append(l.Invites, k)
		}
	}
	return l, nil
}

// Role returns what an account may do now.
func (f *File) Role(id string) (Role, error) {
	d, err := f.read()
	if err != nil {
		return None, err
	}
	return d.role(id), nil
}

// Find returns the link with this code while it works, and changes nothing.
func (f *File) Find(code string) (Link, error) {
	d, err := f.read()
	if err != nil {
		return Link{}, err
	}
	return d.link(code)
}

// SetupLink returns the code of a new link that makes its user an owner. It
// ends the one before. Without again, there must be no account yet.
func (f *File) SetupLink(again bool) (code string, err error) {
	err = f.change(func(d *data) error {
		kind := Setup
		if len(d.Accounts) > 0 {
			if !again {
				return ErrHasAccounts
			}
			kind = Recover
		}
		d.drop(func(l Link) bool { return l.Kind != Invite })
		code = d.add(Link{Kind: kind}, SetupLasts)
		return nil
	})
	return code, err
}

// Invite returns the code of a new invite. Everybody with access can make one.
func (f *File) Invite(by, label string) (code string, err error) {
	label = strings.TrimSpace(label)
	if n := utf8.RuneCountInString(label); n < 1 || n > MaxLabel || !utf8.ValidString(label) || strings.ContainsFunc(label, unicode.IsControl) {
		return "", ErrLabel
	}
	err = f.change(func(d *data) error {
		if d.role(by) == None {
			return ErrNoAccess
		}
		open := 0
		for _, l := range d.Links {
			if l.Kind == Invite && l.By == by {
				open++
			}
		}
		if open >= maxInvites {
			return ErrTooMany
		}
		code = d.add(Link{Kind: Invite, Label: label, By: by}, InviteLasts)
		return nil
	})
	return code, err
}

// Use gives an account what the link with this code is for, and uses the link
// up. An invite is not used up by somebody who has access already.
func (f *File) Use(code, account string) error {
	return f.change(func(d *data) error {
		l, err := d.link(code)
		if err != nil {
			return err
		}
		if account == "" {
			return errors.New("nobody is signed in")
		}
		role := Owner
		if l.Kind == Invite {
			role = Member
		}
		switch a := d.account(account); {
		case a == nil:
			d.Accounts = append(d.Accounts, Account{ID: account, Role: role, Label: l.Label, Added: time.Now().UTC().Truncate(time.Second)})
		case role == Member:
			return nil
		default:
			a.Role = Owner
		}
		d.drop(func(other Link) bool { return other.ID == l.ID })
		return nil
	})
}

// Cancel ends an invite. A member can end only their own. One that is gone
// already, or isn't theirs, is no error.
func (f *File) Cancel(by, invite string) error {
	return f.change(func(d *data) error {
		role := d.role(by)
		if role == None {
			return ErrNoAccess
		}
		d.drop(func(l Link) bool { return l.Kind == Invite && l.ID == invite && (role == Owner || l.By == by) })
		return nil
	})
}

// Remove takes away an account's access, and the open invites that it made. One
// that is gone already is no error.
func (f *File) Remove(by, account string) error {
	return f.change(func(d *data) error {
		if d.role(by) != Owner {
			return ErrNotOwner
		}
		if d.role(account) == Owner && (List{Accounts: d.Accounts}).Owners() == 1 {
			return ErrLastOwner
		}
		d.Accounts = slices.DeleteFunc(d.Accounts, func(a Account) bool { return a.ID == account })
		d.drop(func(l Link) bool { return l.By != "" && l.By == account })
		return nil
	})
}
