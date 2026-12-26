package translate

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// KeepTimes wraps any Translator so that clock times survive. Models mix up
// phrases like "a quarter to nine", so it writes those in digits first. Then
// it checks that the same times are in the translation, and lists the ones it
// can't find in Result.MissingTimes.
type KeepTimes struct{ Translator }

func (k KeepTimes) Translate(ctx context.Context, r Request) (Result, error) {
	said := r.Text
	r.Text = WriteTimes(said, r.From)
	out, err := k.Translator.Translate(ctx, r)
	if err == nil {
		out.MissingTimes = MissingTimes(said, r.From, out.Text, r.To)
	}
	return out, err
}

// WriteTimes replaces spoken clock times with digits: "a quarter to nine"
// becomes "8:45". It never adds morning or evening. A phrase that is unknown,
// or that could mean something else, stays as it was.
func WriteTimes(text, lang string) string {
	var b strings.Builder
	end := 0
	for _, t := range findTimes(text, lang) {
		if t.digits {
			continue
		}
		b.WriteString(text[end:t.start])
		b.WriteString(t.String())
		end = t.end
	}
	return b.String() + text[end:]
}

// MissingTimes lists the clock times in text that are not in translation.
// It ignores morning and evening, so 17:40 matches 5:40. Whole hours, such as
// "at nine", are not checked.
func MissingTimes(text, from, translation, to string) []string {
	got := map[int]bool{}
	for _, t := range findTimes(translation, to) {
		got[t.minutes%(12*60)] = true
	}
	// A translation is read more generously than speech: a phrase that is only
	// probably a time will do, if it is the time we are looking for.
	for _, r := range slices.Concat(clocks[to].maybe, anyMaybe) {
		for _, t := range r.find(translation, to) {
			got[t.minutes%(12*60)] = true
		}
	}
	var missing []string
	for _, t := range findTimes(text, from) {
		if s := t.String(); !got[t.minutes%(12*60)] && !slices.Contains(missing, s) {
			missing = append(missing, s)
		}
	}
	return missing
}

// clockTime is a time found in a text, at text[start:end].
type clockTime struct {
	start, end, minutes int  // minutes since midnight or noon
	digits              bool // already written like 8:45
}

func (t clockTime) String() string {
	return fmt.Sprintf("%d:%02d", t.minutes/60, t.minutes%60)
}

// findTimes returns the times in text, in order. Where phrases overlap, the
// first and then the longest wins, so "fünf vor halb neun" is not "halb neun".
func findTimes(text, lang string) []clockTime {
	var all []clockTime
	for _, r := range clocks[lang].rules {
		all = append(all, r.find(text, lang)...)
	}
	for _, t := range written.find(text, lang) {
		t.digits = true
		all = append(all, t)
	}
	slices.SortStableFunc(all, func(a, b clockTime) int {
		return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(b.end, a.end))
	})
	var out []clockTime
	end := 0
	for _, t := range all {
		if t.start >= end {
			out = append(out, t)
			end = t.end
		}
	}
	return out
}

// numbers holds the ways to write each number, separated by "|".
type numbers map[int]string

func (n numbers) value(s string) int {
	if v, ok := digitsValue(s); ok {
		return v
	}
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '-' }), "_")
	s = apostrophes.Replace(s)
	for v, forms := range n {
		for form := range strings.SplitSeq(forms, "|") {
			if strings.EqualFold(form, s) {
				return v
			}
		}
	}
	return -1
}

var apostrophes = strings.NewReplacer("’", "'", "ʼ", "'")

// digitsValue reads European, Arabic, Persian and Hindi digits.
func digitsValue(s string) (int, bool) {
	v := 0
	for _, r := range s {
		d := -1
		for _, zero := range "0٠۰०" {
			if r >= zero && r <= zero+9 {
				d = int(r - zero)
			}
		}
		if d < 0 {
			return 0, false
		}
		v = v*10 + d
	}
	return v, s != ""
}

const digit = `[0-9٠-٩۰-۹०-९]`

// rule is one way to say a time. See newRule for how they are written.
type rule struct {
	pattern *regexp.Regexp
	hours   numbers
	mins    numbers
	offset  int            // minutes to add to the hour
	sign    int            // whether M is added or taken away
	not     *regexp.Regexp // words after it that show it is no time
}

func (r rule) find(text, lang string) []clockTime {
	var out []clockTime
	for pos := 0; pos < len(text); {
		m := r.pattern.FindStringSubmatchIndex(text[pos:])
		if m == nil {
			break
		}
		group := func(name string) (int, int) {
			i := r.pattern.SubexpIndex(name)
			if i < 0 || m[2*i] < 0 {
				return -1, -1
			}
			return pos + m[2*i], pos + m[2*i+1]
		}
		whole := pos + m[0]
		start, end := group("time")
		t := clockTime{start: start, end: end, minutes: r.offset}
		h := 0
		ok := separate(text, whole, start, end, lang) && (r.not == nil || !r.not.MatchString(text[end:]))
		if a, b := group("hour"); a >= 0 {
			h = r.hours.value(text[a:b])
			ok = ok && h >= 0 && h <= 24
			t.minutes += h * 60
		}
		if a, b := group("min"); a >= 0 {
			v := r.mins.value(text[a:b])
			ok = ok && v >= 0 && v < 60
			t.minutes += r.sign * v
		}
		if ok {
			if h > 0 && t.minutes < 60 {
				t.minutes += 12 * 60 // a quarter to one is 12:45
			}
			t.minutes = (t.minutes + 24*60) % (24 * 60)
			out = append(out, t)
			pos = end
			continue
		}
		_, size := utf8.DecodeRuneInString(text[whole:])
		pos = whole + size
	}
	return out
}

// separate reports whether a match starts and ends at the edge of a word.
// Go's \b only knows English letters.
func separate(text string, whole, start, end int, lang string) bool {
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }
	before, _ := utf8.DecodeLastRuneInString(text[:whole])
	first, _ := utf8.DecodeRuneInString(text[whole:])
	last, _ := utf8.DecodeLastRuneInString(text[:end])
	after, size := utf8.DecodeRuneInString(text[end:])
	next, _ := utf8.DecodeRuneInString(text[end+size:])
	if unicode.IsDigit(first) && (unicode.IsDigit(before) || strings.ContainsRune(".,:", before)) ||
		unicode.IsDigit(last) && (unicode.IsDigit(after) || strings.ContainsRune(".,:", after) && unicode.IsDigit(next)) {
		return false
	}
	switch lang {
	case "zh": // no spaces, but 二十一点 is not 一点
		return !strings.ContainsRune("一二两三四五六七八九十百零", before)
	case "ko": // particles follow without a space
		return !word(first) || !word(before)
	case "ar": // "and", "at" and "so" are joined to the next word
		if strings.ContainsRune("وبف", before) {
			before = ' '
		}
	}
	return !(word(first) && word(before)) && !(word(last) && word(after))
}
