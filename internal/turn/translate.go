package turn

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/brennanMKE/Hearsay/internal/runner"
	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

const (
	// oneTranslator is how long each translator gets before the next is tried.
	// A sentence takes less than 2 s, and two minutes of speech several times
	// that.
	oneTranslator = 12 * time.Second
	// againTime is short, because there is already a translation to use.
	againTime = 5 * time.Second
	// connectTime is as for the speech servers.
	connectTime = 3 * time.Second
)

// newTranslator joins the translators in the settings. KeepTimes and
// KeepAmounts are outside Fallback, so every model gets times and amounts in
// digits, and the check compares an answer with what the model really got.
func newTranslator(list []settings.Translator) (translate.Translator, *runner.Hub) {
	models, hub := Models(list, oneTranslator)
	return translate.KeepTimes{Translator: translate.KeepAmounts{Translator: models}}, hub
}

// Models tries the translators in order. It is what a runner has of its own:
// times and amounts are the server's part. each is how long one may take. The
// hub is nil unless one of them is a runner.
func Models(list []settings.Translator, each time.Duration) (_ translate.Translator, hub *runner.Hub) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: connectTime}).DialContext
	transport.TLSHandshakeTimeout = connectTime
	transport.Proxy = nil // speech goes only to the servers in the settings
	client := &http.Client{
		Transport: transport,
		Timeout:   each,
		// Following one could take the speech somewhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	f := &translate.Fallback{Check: translate.CheckLanguage}
	for _, s := range list {
		var t translate.Translator
		switch s.Kind {
		case settings.Runner:
			hub = runner.NewHub(s.RunnerKey)
			t = hub
		case settings.Anthropic:
			t = &translate.Anthropic{URL: s.URL, Model: s.Model, Key: s.Token.Reveal(), Extra: s.Extra, Client: client}
		default:
			t = &translate.Server{URL: s.URL, Model: s.Model, Token: s.Token.Reveal(), Extra: s.Extra, SkipThinking: s.SkipThinking, Client: client}
		}
		f.Translators = append(f.Translators, t)
	}
	return f, hub
}

// Translate translates a text, such as what Listen heard or what someone
// typed. An answer in the wrong language is never returned.
//
// If a clock time or an amount is missing from the answer, it asks once more,
// and returns the answer that lacks fewer. Those still missing are in
// MissingTimes and MissingAmounts. That is no error: a translation with a
// warning is more use than none.
func (i *Interpreter) Translate(ctx context.Context, r translate.Request) (out translate.Result, err error) {
	err = i.step(ctx, Translating, i.limits.translate, func(ctx context.Context) (err error) {
		out, err = i.translator.Translate(ctx, r)
		if err != nil || lacks(out) == 0 {
			return err
		}
		again, cancel := context.WithTimeout(ctx, i.limits.again)
		defer cancel()
		r.Again = true // changes the prompt, or the answer would be the same
		second, err := i.translator.Translate(again, r)
		if err == nil && lacks(second) < lacks(out) {
			out = second
		}
		return nil
	})
	if err == nil {
		err = ctx.Err() // hung up while asking again
	}
	if err != nil {
		return translate.Result{}, err
	}
	if out.Text == "" {
		return translate.Result{}, &Error{Translating, errors.New("the translation was empty")}
	}
	return out, nil
}

func lacks(r translate.Result) int { return len(r.MissingTimes) + len(r.MissingAmounts) }
