package translate

import (
	"context"
	"errors"
	"slices"
)

// Fallback tries translators in order, such as a cheap model and then better
// ones, until one gives a good answer. The context covers all of them together.
type Fallback struct {
	Translators []Translator
	// Check returns an error for an answer that must not be used. Its error
	// must not repeat what was said. Nil accepts every answer. After a rejected
	// answer one more is asked for, from the next translator, or from the same
	// one if no other can answer.
	Check func(Request, Result) error
}

// Translate returns the first good answer, or every translator's error. After
// a key error or a limit it skips the others on the same account, because they
// would fail too and could make it worse. A second rejected answer ends it.
func (f *Fallback) Translate(ctx context.Context, r Request) (Result, error) {
	var failed []error
	blocked := map[string]bool{}
	translators := slices.Clone(f.Translators)
	for i := 0; i < len(translators); i++ {
		t := translators[i]
		account := ""
		if a, ok := t.(interface{ account() string }); ok {
			account = a.account()
		}
		if blocked[account] {
			continue
		}
		out, err := t.Translate(ctx, r)
		if err == nil && f.Check != nil {
			if err = f.Check(r, out); err != nil {
				if r.Again {
					return Result{}, errors.Join(append(failed, err)...)
				}
				r.Again = true
				translators = append(translators, t)
			}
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
