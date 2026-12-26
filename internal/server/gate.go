package server

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/speech"
)

// SignIn decides who may use Hearsay. It is a *signin.Guard, except in tests.
type SignIn interface {
	// Check is called for every request under /api/.
	Check(w http.ResponseWriter, r *http.Request) (account string, state signin.State)
	// Page is around the page itself.
	Page(next http.HandlerFunc) http.HandlerFunc
	// ServeHTTP answers everything in signin.Addresses.
	http.Handler
}

// personKey marks the requests of somebody who signed in.
type personKey struct{}

// accountsPage is where people invite others. It is empty if sign-in is off.
func accountsPage(r *http.Request) string {
	if person, _ := r.Context().Value(personKey{}).(bool); person {
		return signin.AccountsPath
	}
	return ""
}

// gate is around everything under /api/. It lets a request through only if
// sign-in is off or the account may use Hearsay, and if it is within the limits.
// Strangers don't use up the limits, or they could keep people out.
func (s *server) gate(next http.Handler) http.Handler {
	refuse := func(w http.ResponseWriter, r *http.Request, c code) {
		// A phone sees the answer only after its recording is sent.
		_, _ = io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, speech.MaxRecording))
		failure(c).write(w)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account := ""
		if s.SignIn != nil {
			var state signin.State
			switch account, state = s.SignIn.Check(w, r); state {
			case signin.Allowed, signin.Owner:
				r = r.WithContext(context.WithValue(r.Context(), personKey{}, true))
			case signin.SignedOut:
				refuse(w, r, signInFirst)
				return
			case signin.NotAllowed:
				refuse(w, r, notAllowed)
				return
			default:
				refuse(w, r, down)
				return
			}
		}
		wait, report := s.limits.take(account)
		if wait == 0 && r.URL.Path == "/api/translate" {
			wait, report = s.daily.take(account)
		}
		if wait > 0 {
			if report {
				s.Log.Warn("a request failed", "code", string(limited), "reason", "too many requests", "wait_s", wait)
			}
			w.Header().Set("Retry-After", strconv.Itoa(wait))
			refuse(w, r, limited)
			return
		}
		leave, ok := s.limits.enter(account)
		if !ok {
			refuse(w, r, busy)
			return
		}
		defer leave()
		next.ServeHTTP(w, r)
	})
}
