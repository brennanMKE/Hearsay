// Package runner lets another computer translate for Hearsay's server, such as
// a Mac at home with a local model. The runner calls the server and waits for
// work, so its computer needs no open port.
//
// What people say passes through memory only. Neither end logs or stores it.
package runner

import (
	"errors"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

// Version changes when an older runner or server could not work with this one.
const Version = 1

const (
	claimPath  = "/runner/claim"
	finishPath = "/runner/finish"
	// Prefix is what the server has to pass to the Hub.
	Prefix = "/runner/"
)

type claim struct {
	Version int    `json:"version"`
	Hosted  string `json:"hosted"` // see settings.Settings.Hosted
}

type job struct {
	ID      string            `json:"id"`
	Request translate.Request `json:"request"`
}

type answer struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Reasoned bool   `json:"reasoned"`
	Error    string `json:"error"` // one of the words in kinds, or ""
}

// kinds are the errors that mean something to the server, in the order that
// matters if there are several. Only the word crosses the network.
var kinds = []struct {
	word string
	err  error
}{
	{"language", translate.ErrLanguage},
	{"refused", translate.ErrRefused},
	{"cut_off", translate.ErrCutOff},
	{"overloaded", translate.ErrOverloaded},
	{"key", translate.ErrKey},
	{"limit", translate.ErrLimit},
	{"down", translate.ErrDown},
}

var errOther = errors.New("the runner could not translate")

func wordFor(err error) string {
	if err == nil {
		return ""
	}
	for _, k := range kinds {
		if errors.Is(err, k.err) {
			return k.word
		}
	}
	return "other"
}

func errorFor(word string) error {
	if word == "" {
		return nil
	}
	for _, k := range kinds {
		if word == k.word {
			return k.err
		}
	}
	return errOther
}
