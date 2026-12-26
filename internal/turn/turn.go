// Package turn does one turn of a conversation: it listens to a recording,
// translates what was said, and speaks the translation a sentence at a time.
//
// It logs and stores nothing. No error holds a token, an address, or anything
// that was said.
package turn

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/brennanMKE/Hearsay/internal/runner"
	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

// The longest that each step may take. Usually all three together take a few
// seconds. The first speech server gives up its place to the next after 25 s
// of listening or 10 s of speaking, so these leave time for one more.
const (
	listenTime    = 40 * time.Second
	translateTime = 30 * time.Second
	speakTime     = 20 * time.Second // for each piece
)

const (
	// busyTries is how often a step is tried while the servers are busy.
	busyTries = 3
	busyWait  = time.Second
)

// ErrSlow means that a step took too long.
var ErrSlow = errors.New("it took too long")

// Step is a part of a turn.
type Step string

const (
	Listening   Step = "listening"
	Translating Step = "translating"
	Speaking    Step = "speaking"
)

// Error says which step failed. The cause is ErrSlow, an error of the speech
// package, or one or more of the translate package: use errors.Is.
type Error struct {
	Step Step
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Step, e.Err) }
func (e *Error) Unwrap() error { return e.Err }

// Interpreter does turns with the servers in the settings. It is safe for
// concurrent use, but each server does one request at a time. Keep one: it
// remembers which servers are down and what they can speak.
type Interpreter struct {
	ear        *speech.Earshot
	mouth      *speech.Mouthpiece
	translator translate.Translator
	runner     *runner.Hub
	limits     limits
}

type limits struct{ listen, translate, again, speak, busyWait time.Duration }

// New returns an interpreter that tries the servers of each kind in order.
func New(s settings.Settings) *Interpreter {
	models, hub := newTranslator(s.Translator)
	return &Interpreter{
		runner:     hub,
		ear:        speech.NewEarshot(s.Earshot),
		mouth:      speech.NewMouthpiece(s.Mouthpiece),
		translator: models,
		limits:     limits{listenTime, translateTime, againTime, speakTime, busyWait},
	}
}

// Runner is what a runner calls, or nil if the settings have none.
func (i *Interpreter) Runner() *runner.Hub { return i.runner }

// Languages returns the voices of each language that can be spoken. Call it
// before the first turn, which is otherwise slower, because the servers are
// asked what they speak then. See speech.Mouthpiece.Languages.
func (i *Interpreter) Languages(ctx context.Context) (map[string][]string, error) {
	return i.mouth.Languages(ctx)
}

// Listen turns a recording into text. The language is a code, or "" to have it
// detected. That can find a language that translate.Languages does not have.
func (i *Interpreter) Listen(ctx context.Context, recording []byte, language string) (heard speech.Heard, err error) {
	err = i.step(ctx, Listening, i.limits.listen, func(ctx context.Context) (err error) {
		heard, err = i.ear.Listen(ctx, recording, language)
		return err
	})
	return heard, err
}

// Sound is one spoken piece of a translation.
type Sound struct {
	Text string // what it says
	Data []byte
	Type string // "audio/mpeg" or "audio/wav"
}

// Speak says a text one piece at a time, and calls each with every sound as
// soon as it is ready. It stops at the first piece that fails. Without a voice
// for the language, noVoice is true and there is no error. The voice is
// "female", "male" or "" for the usual one.
func (i *Interpreter) Speak(ctx context.Context, text, language, voice string, each func(Sound)) (noVoice bool, err error) {
	for _, piece := range speech.Sentences(text, language) {
		spoken, err := i.SpeakPiece(ctx, piece, language, voice)
		if err != nil {
			return false, err
		}
		if spoken.NoVoice {
			return true, nil
		}
		if !spoken.Nothing {
			each(Sound{Text: piece, Data: spoken.Sound, Type: spoken.Type})
		}
	}
	return false, nil
}

// SpeakPiece says one of the pieces that speech.Sentences returns, for someone
// who asks for them one at a time. The voice is as for Speak.
func (i *Interpreter) SpeakPiece(ctx context.Context, piece, language, voice string) (spoken speech.Spoken, err error) {
	err = i.step(ctx, Speaking, i.limits.speak, func(ctx context.Context) (err error) {
		spoken, err = i.mouth.Speak(ctx, piece, language, voice)
		return err
	})
	return spoken, err
}

// step runs do within a time limit, and again if the servers are busy. If ctx
// itself has ended, the error is the context's own.
func (i *Interpreter) step(ctx context.Context, name Step, limit time.Duration, do func(context.Context) error) error {
	inner, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	for try := 1; ; try++ {
		err := do(inner)
		if err == nil {
			return nil
		}
		if errors.Is(err, speech.ErrBusy) && try < busyTries {
			select {
			case <-time.After(i.limits.busyWait):
				continue
			case <-inner.Done():
			}
		}
		switch {
		case ctx.Err() != nil:
			return ctx.Err()
		case errors.Is(err, context.DeadlineExceeded):
			err = ErrSlow
		}
		return &Error{name, err}
	}
}

// Request is one turn to interpret.
type Request struct {
	Recording []byte           // see speech.Earshot.Listen
	From      string           // a language code, or "" to have it detected
	To        string           // a language code
	Voice     string           // "female", "male" or "" for the usual one
	Earlier   []translate.Turn // oldest first
}

// Progress is called as each part is ready, in this order, from the goroutine
// that called Run. Any of them may be nil.
type Progress struct {
	Heard      func(Result) // with Text and From, unless nothing was heard
	Translated func(Result) // with Translation and what is missing too
	Sound      func(Sound)
}

// Outcome says how far a turn could go. It is about what was said; a step that
// failed is an error instead.
type Outcome string

const (
	// Failed is with an error. Everything before the failed step is filled in.
	Failed Outcome = ""
	// Translated also covers a turn whose translation could not be spoken.
	Translated Outcome = "translated"
	// NothingHeard means there was no speech.
	NothingHeard Outcome = "nothing heard"
	// OtherLanguage means that the detected language, in From, is not one that
	// Hearsay translates.
	OtherLanguage Outcome = "other language"
	// SameLanguage means that the detected language is already To.
	SameLanguage Outcome = "same language"
)

// Result is what came of a turn.
type Result struct {
	Outcome     Outcome
	From        string // the language that was given or detected
	Text        string // what was said
	Translation string
	// MissingTimes lists clock times that were said, such as "8:45", but were
	// not found in the translation, even after asking again. Show a warning
	// beside the translation. It is also spoken.
	MissingTimes []string
	// MissingAmounts is the same for amounts, such as "15,000".
	MissingAmounts []string
	// NoVoice means that no server speaks To, so there is only text.
	NoVoice bool
	Times   Times
}

// Times says how long the steps took. A step that didn't happen has 0.
type Times struct {
	Listen    time.Duration
	Translate time.Duration
	Speak     time.Duration // all the pieces
	// FirstSound is from the start of Run until the first piece was ready.
	FirstSound time.Duration
	Total      time.Duration
}

// Run does a whole turn. The error is an *Error, or the context's own. If
// speaking fails, the result still has the translation: show it.
func (i *Interpreter) Run(ctx context.Context, r Request, p Progress) (out Result, err error) {
	if translate.Languages[r.To] == "" {
		return out, &Error{Translating, errors.New("the language to translate into is unknown")}
	}
	if r.From != "" && translate.Languages[r.From] == "" {
		return out, &Error{Listening, errors.New("the language that was given is unknown")}
	}
	start := time.Now()
	defer func() { out.Times.Total = time.Since(start) }()

	heard, err := i.Listen(ctx, r.Recording, r.From)
	out.Times.Listen = time.Since(start)
	if err != nil {
		return out, err
	}
	if heard.Nothing {
		out.Outcome = NothingHeard
		return out, nil
	}
	out.Text, out.From = heard.Text, r.From
	if out.From == "" {
		out.From = heard.Language
	}
	if p.Heard != nil {
		p.Heard(out)
	}
	switch {
	case translate.Languages[out.From] == "":
		out.Outcome = OtherLanguage
		return out, nil
	case out.From == r.To:
		out.Outcome = SameLanguage
		return out, nil
	}

	began := time.Now()
	t, err := i.Translate(ctx, translate.Request{Text: out.Text, From: out.From, To: r.To, Earlier: r.Earlier})
	out.Times.Translate = time.Since(began)
	if err != nil {
		return out, err
	}
	out.Translation, out.MissingTimes, out.MissingAmounts = t.Text, t.MissingTimes, t.MissingAmounts
	if p.Translated != nil {
		p.Translated(out)
	}

	began = time.Now()
	out.NoVoice, err = i.Speak(ctx, out.Translation, r.To, r.Voice, func(s Sound) {
		if out.Times.FirstSound == 0 {
			out.Times.FirstSound = time.Since(start)
		}
		if p.Sound != nil {
			p.Sound(s)
		}
	})
	out.Times.Speak = time.Since(began)
	if err != nil {
		return out, err
	}
	out.Outcome = Translated
	return out, nil
}
