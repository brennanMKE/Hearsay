package translate

import (
	"context"
	"errors"
)

// Fallback tries translators in order, such as a cheap model and then better
// ones, until one gives a good answer. The context covers all of them together.
type Fallback struct {
	Translators []Translator
	// Check returns an error for an answer that must not be used. Its error
	// must not repeat what was said. Nil accepts every answer.
	Check func(Request, Result) error
}

// Translate returns the first good answer, or every translator's error. After
// a key error or a limit it skips the others on the same account, because they
// would fail too and could make it worse.
func (f *Fallback) Translate(ctx context.Context, r Request) (Result, error) {
	var failed []error
	blocked := map[string]bool{}
	for _, t := range f.Translators {
		account := ""
		if a, ok := t.(interface{ account() string }); ok {
			account = a.account()
		}
		if blocked[account] {
			continue
		}
		out, err := t.Translate(ctx, r)
		if err == nil && f.Check != nil {
			err = f.Check(r, out)
		}
		if err == nil {
			return out, nil
		}
		failed = append(failed, err)
		if ctx.Err() != nil {
			break
		}
		if account != "" && (errors.Is(err, ErrKey) || errors.Is(err, ErrLimit)) {
			blocked[account] = true
		}
	}
	if len(failed) == 0 {
		return Result{}, errors.New("there is no translator")
	}
	return Result{}, errors.Join(failed...)
}
