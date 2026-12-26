package server

import (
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
	// ServeHTTP answers everything under signin.Prefix.
	http.Handler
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
			case signin.Allowed:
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
		if wait, report := s.limits.take(account); wait > 0 {
			if report {
				s.Log.Warn("a request failed", "code", string(limited), "reason", "too many requests", "wait_s", wait)
			}
			w.Header().Set("Retry-After", strconv.Itoa(wait))
			refuse(w, r, limited)
			return
		}
		next.ServeHTTP(w, r)
	})
}
