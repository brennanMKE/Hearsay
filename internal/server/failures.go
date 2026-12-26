package server

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
	"github.com/brennanMKE/Hearsay/internal/turn"
)

// code tells the page what went wrong. The page has the words for it, in each
// person's language. Don't change one without changing the page.
type code string

const (
	// Trying again later can help.
	busy code = "busy"
	down code = "down" // also a wrong token, or an account at its limit
	slow code = "slow"

	// The translator answered, but not with something to show or speak.
	wrongLanguage code = "wrong_language"
	notTranslated code = "not_translated" // it declined, or was cut off

	// Who is asking, and how often.
	signInFirst code = "sign_in"
	notAllowed  code = "not_allowed" // signed in, but not on the list
	limited     code = "limit"       // the header Retry-After has the seconds

	// The request is wrong.
	badRequest       code = "bad_request"
	sameLanguage     code = "same_language"
	tooLarge         code = "too_large"
	unsupportedMedia code = "unsupported_media"
	forbidden        code = "forbidden"  // from another website
	wrongHost        code = "wrong_host" // not a name in the configuration
	notFound         code = "not_found"

	internal code = "internal"
)

var statuses = map[code]int{
	busy:             http.StatusServiceUnavailable,
	down:             http.StatusServiceUnavailable,
	slow:             http.StatusGatewayTimeout,
	wrongLanguage:    http.StatusBadGateway,
	notTranslated:    http.StatusBadGateway,
	signInFirst:      http.StatusUnauthorized,
	notAllowed:       http.StatusForbidden,
	limited:          http.StatusTooManyRequests,
	badRequest:       http.StatusBadRequest,
	sameLanguage:     http.StatusBadRequest,
	tooLarge:         http.StatusRequestEntityTooLarge,
	unsupportedMedia: http.StatusUnsupportedMediaType,
	forbidden:        http.StatusForbidden,
	wrongHost:        http.StatusMisdirectedRequest,
	notFound:         http.StatusNotFound,
	internal:         http.StatusInternalServerError,
}

func because(c code, reason string) reply {
	a := failure(c)
	a.reason = reason
	return a
}

// failed turns the error of a step into an answer. A translation can fail for
// several reasons at once, one for each translator. What a translator said
// about the text itself comes first, because trying again won't change it.
func failed(err error) reply {
	var rejected *speech.Rejected
	switch {
	case errors.Is(err, turn.ErrSlow), errors.Is(err, context.DeadlineExceeded):
		return because(slow, "took too long")
	case errors.Is(err, translate.ErrLanguage):
		return because(wrongLanguage, "wrong language")
	case errors.Is(err, translate.ErrRefused):
		return because(notTranslated, "the model declined")
	case errors.Is(err, translate.ErrCutOff):
		return because(notTranslated, "cut off")
	case errors.Is(err, speech.ErrBusy):
		return because(busy, "busy")
	case errors.Is(err, translate.ErrOverloaded):
		return because(busy, "overloaded")
	case errors.Is(err, speech.ErrRefused), errors.Is(err, translate.ErrKey):
		return because(down, "the token was refused")
	case errors.Is(err, translate.ErrLimit):
		return because(down, "the account reached a limit")
	case errors.Is(err, speech.ErrDown), errors.Is(err, translate.ErrDown):
		return because(down, "no answer")
	case errors.As(err, &rejected):
		switch rejected.Status {
		case http.StatusRequestEntityTooLarge:
			return because(tooLarge, "rejected by the speech server")
		case http.StatusUnsupportedMediaType:
			return because(unsupportedMedia, "rejected by the speech server")
		}
		return because(badRequest, "rejected by the speech server")
	}
	return because(down, "an unusable answer")
}

// unread is for a request whose body did not arrive.
func unread(err error) reply {
	var large *http.MaxBytesError
	var timeout net.Error
	switch {
	case errors.As(err, &large):
		return because(tooLarge, "request")
	case errors.As(err, &timeout) && timeout.Timeout():
		return because(slow, "upload")
	}
	return because(badRequest, "incomplete upload")
}
