package translate

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

func flagged(r Request, text string) bool {
	return errors.Is(CheckLanguage(r, Result{Text: text}), ErrLanguage)
}

// caught gives every sentence as an answer in every other language, and
// returns the part that was noticed: of all, of the pairs that share an
// alphabet, and of all when the answer is exactly what was said.
func caught(t *testing.T, list map[string][]string) (all, close, untranslated float64) {
	t.Helper()
	var n, found, nClose, foundClose, foundSame float64
	for _, from := range slices.Sorted(maps.Keys(list)) {
		for _, to := range slices.Sorted(maps.Keys(Languages)) {
			if from == to {
				continue
			}
			var missed []string
			for _, s := range list[from] {
				n++
				if flagged(Request{Text: s, From: from, To: to}, s) {
					foundSame++
				}
				// With nothing said, there is nothing to compare with.
				if flagged(Request{From: from, To: to}, s) {
					found++
				} else {
					missed = append(missed, s)
				}
			}
			if scriptOf(from) == scriptOf(to) {
				nClose += float64(len(list[from]))
				foundClose += float64(len(list[from]) - len(missed))
			}
			if len(missed) > 0 {
				t.Logf("%s taken for %s: %d of %d: %s", from, to, len(missed), len(list[from]), strings.Join(missed, " | "))
			}
		}
	}
	t.Logf("noticed %.0f of %.0f; %.0f of %.0f in pairs that share an alphabet; %.0f of %.0f left untranslated",
		found, n, foundClose, nClose, foundSame, n)
	return found / n, foundClose / nClose, foundSame / n
}

func falseAlarms(t *testing.T, list map[string][]string, more []answer) {
	t.Helper()
	total := len(more)
	for to, sentences := range list {
		for _, s := range sentences {
			total++
			if flagged(Request{From: "en", To: to}, s) {
				t.Errorf("false alarm in %s: %s", to, s)
			}
		}
	}
	for _, c := range more {
		if flagged(Request{Text: c.said, From: c.from, To: c.to}, c.text) {
			t.Errorf("false alarm %s→%s: %s", c.from, c.to, c.text)
		}
	}
	t.Logf("%d right translations", total)
}

func TestLanguageOnTunedSentences(t *testing.T) {
	all, close, same := caught(t, tunedSentences)
	if all < 0.98 || close < 0.95 || same < 0.99 {
		t.Error("fewer wrong languages were noticed than before")
	}
	falseAlarms(t, tunedSentences, tunedRight)
}

func TestLanguageOnHeldBackSentences(t *testing.T) {
	all, close, same := caught(t, heldBackSentences)
	if all < 0.96 || close < 0.90 || same < 0.98 {
		t.Error("fewer wrong languages were noticed than before")
	}
	falseAlarms(t, heldBackSentences, heldBackRight)
}

func TestLanguageOfShortAnswers(t *testing.T) {
	for _, c := range wrongShort {
		if !flagged(Request{Text: c.said, From: c.from, To: c.to}, c.text) {
			t.Errorf("%s→%s was not noticed: %s", c.from, c.to, c.text)
		}
	}
}

// The words must be written as fold leaves them, or they never match.
func TestLanguageWordsCanMatch(t *testing.T) {
	for lang, list := range commonWords {
		for w := range list {
			if got := fold.Replace(strings.ToLower(w)); got != w {
				t.Errorf("%s: %s should be %s", lang, w, got)
			}
		}
		for w := range clearWords[lang] {
			if !list[w] {
				t.Errorf("%s: the clear word %s is not a common word", lang, w)
			}
		}
	}
}

func TestLanguageErrorHoldsNoSpeech(t *testing.T) {
	err := CheckLanguage(Request{Text: "Necesito un secreto.", From: "es", To: "en"}, Result{Text: "Necesito un secreto."})
	if !errors.Is(err, ErrLanguage) || strings.Contains(err.Error(), "secreto") {
		t.Errorf("got %v", err)
	}
}

// answers gives one text after the other, and the last one from then on.
type answers struct {
	texts []string
	got   []Request
}

func (a *answers) Translate(_ context.Context, r Request) (Result, error) {
	a.got = append(a.got, r)
	return Result{Text: a.texts[min(len(a.got), len(a.texts))-1]}, nil
}

type broken struct{}

func (broken) Translate(context.Context, Request) (Result, error) {
	return Result{}, errors.New("down")
}

func TestWrongLanguageIsTriedOnceMore(t *testing.T) {
	r := Request{Text: "¿Dónde le duele?", From: "es", To: "fr"}
	const good, bad = "Où avez-vous mal ?", "Wo tut es Ihnen weh?"
	for _, c := range []struct {
		name          string
		first, second *answers // second may be nil
		want          string
		asked         [2]int
	}{
		{"one translator, then right", &answers{texts: []string{bad, good}}, nil, good, [2]int{2, 0}},
		{"one translator, wrong again", &answers{texts: []string{bad}}, nil, "", [2]int{2, 0}},
		{"the next is right", &answers{texts: []string{bad}}, &answers{texts: []string{good}}, good, [2]int{1, 1}},
		{"both are wrong", &answers{texts: []string{bad}}, &answers{texts: []string{bad}}, "", [2]int{1, 1}},
		{"right at once", &answers{texts: []string{good}}, &answers{texts: []string{good}}, good, [2]int{1, 0}},
	} {
		f := &Fallback{Translators: []Translator{c.first}, Check: CheckLanguage}
		second := &answers{}
		if c.second != nil {
			second = c.second
			f.Translators = append(f.Translators, second)
		}
		out, err := f.Translate(context.Background(), r)
		if out.Text != c.want || errors.Is(err, ErrLanguage) != (c.want == "") {
			t.Errorf("%s: got %+v, %v", c.name, out, err)
		}
		if asked := [2]int{len(c.first.got), len(second.got)}; asked != c.asked {
			t.Errorf("%s: asked %v times", c.name, asked)
		}
		if c.first.got[0].Again || len(c.first.got) > 1 && !c.first.got[1].Again {
			t.Errorf("%s: only the second request should say it is one", c.name)
		}
	}

	first := &answers{texts: []string{bad, good}}
	f := &Fallback{Translators: []Translator{first, broken{}}, Check: CheckLanguage}
	if out, err := f.Translate(context.Background(), r); err != nil || out.Text != good || len(first.got) != 2 {
		t.Errorf("the next one is down: got %+v, %v after %d", out, err, len(first.got))
	}
	if len(f.Translators) != 2 {
		t.Error("the list of translators was changed")
	}
}

func TestSecondRequestAsksMoreFirmly(t *testing.T) {
	r := Request{Text: "Hola", From: "es", To: "fr"}
	once, _ := prompt(r)
	r.Again = true
	again, _ := prompt(r)
	if once == again || !strings.HasPrefix(again, once) || !strings.HasSuffix(again, "written only in French.") {
		t.Errorf("prompt: %s", again)
	}
}
