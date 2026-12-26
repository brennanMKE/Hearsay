package speech

import (
	"slices"
	"strings"
	"unicode"
)

// In Latin letters. See size.
const (
	longestPiece  = 300 // about 20 seconds of speech
	shortestPiece = 25
)

// Sentences splits a text in a language, such as "de", into pieces to speak one
// at a time, each short enough for Speak. A very short sentence is joined to
// the next one, and a very long one is cut, at a comma if it can be. Joined
// with spaces, the pieces are the whole text, apart from its spacing.
//
// When it is not clear that a sentence ends, as after "Dr.", it goes on.
func Sentences(text, language string) []string {
	var out []string
	for line := range strings.FieldsFuncSeq(text, isLineEnd) {
		var pieces [][]rune
		r := []rune(line)
		for start := 0; start < len(r); {
			end := sentenceEnd(r, start, language)
			piece := trim(r[start:end])
			start = end
			if len(piece) > 0 {
				pieces = append(pieces, piece)
			}
		}
		for _, piece := range pieces {
			if n := len(out); n > 0 {
				last := []rune(out[n-1])
				if (size(last) < shortestPiece || !sayable(piece)) && size(last)+1+size(piece) <= longestPiece {
					out[n-1] += " " + string(piece)
					continue
				}
			}
			out = append(out, cut(piece)...)
		}
	}
	return out
}

func isLineEnd(c rune) bool {
	return c == '\n' || c == '\r' || c == '\u2028' || c == '\u2029'
}

// trim also makes each run of spaces one space.
func trim(r []rune) []rune {
	return []rune(strings.Join(strings.Fields(string(r)), " "))
}

// size is about how long a text takes to say, counted in Latin letters.
func size(text []rune) int {
	n := 0
	for _, c := range text {
		n += width(c)
	}
	return n
}

func width(c rune) int {
	switch {
	case unicode.Is(unicode.Han, c):
		return 3
	case unicode.Is(unicode.Hangul, c):
		return 2
	}
	return 1
}

func sayable(r []rune) bool {
	return slices.ContainsFunc(r, func(c rune) bool { return unicode.IsLetter(c) || unicode.IsNumber(c) })
}

const (
	// openMarks can also be inside a sentence, a number or a name.
	openMarks = ".!?…"
	// fullMarks always end a sentence, even with no space after them.
	fullMarks = "؟۔।॥。！？｡"
	closers   = `"'”’)]»›」』）】》`
)

// sentenceEnd returns where the sentence that starts at start ends.
func sentenceEnd(r []rune, start int, language string) int {
	for i := start; i < len(r); i++ {
		if !strings.ContainsRune(openMarks+fullMarks, r[i]) {
			continue
		}
		mark, full := i, false
		for i < len(r) && strings.ContainsRune(openMarks+fullMarks, r[i]) {
			full = full || strings.ContainsRune(fullMarks, r[i])
			i++
		}
		marks := r[mark:i]
		for i < len(r) && strings.ContainsRune(closers, r[i]) {
			i++
		}
		if !full && i < len(r) && strings.ContainsRune("“‘«", r[i]) && (i+1 == len(r) || unicode.IsSpace(r[i+1])) {
			i++ // these close a quotation in German and Czech
		} else if next := skipSpace(r, i); next < len(r) && r[next] == '»' {
			i = next + 1 // French has a space before it
		}
		if full || ends(r[start:mark], marks, r[i:], language) {
			return i
		}
		i--
	}
	return len(r)
}

func skipSpace(r []rune, i int) int {
	for i < len(r) && unicode.IsSpace(r[i]) {
		i++
	}
	return i
}

// ends reports whether marks such as "." end the sentence before them.
func ends(before, marks, after []rune, language string) bool {
	if len(after) == 0 {
		return true
	}
	if !unicode.IsSpace(after[0]) {
		// 2.5, example.com, or a missing space: "¡Hola!¿Qué tal?", "你好!我很好"
		return strings.ContainsRune("¿¡", after[0]) ||
			unicode.Is(unicode.Han, after[0]) && len(before) > 0 && unicode.Is(unicode.Han, before[len(before)-1])
	}
	next := rune(0) // the next letter or digit
	for _, c := range after {
		if unicode.IsLetter(c) || unicode.IsNumber(c) {
			next = c
			break
		}
	}
	if unicode.IsLower(next) {
		return false // "Stop!" she said
	}
	if string(marks) != "." {
		return true
	}

	whole := strings.TrimSpace(string(before))
	word := whole[strings.LastIndexFunc(whole, notInWord)+1:]
	letters := []rune(strings.ToLower(word))
	switch {
	case len(letters) == 0:
		return true
	case isDigits(letters):
		// "1. Take one", and in German and Czech "am 3. Mai", the third of May
		return word != whole && (language != "de" && language != "cs" || len(letters) > 2)
	case endingAbbreviations[string(letters)]:
		return unicode.IsUpper(next) || next == 0
	case beforeNumber[string(letters)]:
		return !unicode.IsNumber(next)
	case abbreviations[string(letters)] || isInitials(letters),
		language == "de" && strings.HasSuffix(string(letters), "str"): // Hauptstr. 5
		return next == 0
	}
	return true
}

// notInWord leaves full stops in, as in "p.m", and the marks that go with
// Hindi letters.
func notInWord(c rune) bool {
	return c != '.' && !unicode.IsLetter(c) && !unicode.IsNumber(c) && !unicode.IsMark(c)
}

func isDigits(r []rune) bool {
	return !slices.ContainsFunc(r, func(c rune) bool { return !unicode.IsDigit(c) })
}

// isInitials is true for "J", "z.B", "U.S" and "د", but not for a Chinese or
// Korean word, which can be one character: "네." is "Yes."
func isInitials(r []rune) bool {
	n := 0
	for _, c := range r {
		switch {
		case c == '.':
			n = 0
			continue
		case unicode.IsMark(c):
			continue
		case !unicode.IsLetter(c) || unicode.In(c, unicode.Han, unicode.Hangul):
			return false
		}
		if n++; n > 1 {
			return false
		}
	}
	return true
}

func set(words string) map[string]bool {
	m := map[string]bool{}
	for _, word := range strings.Fields(words) {
		m[word] = true
	}
	return m
}

// Without the last full stop, and in small letters. One letter at a time, as in
// "z.B.", needs no entry. Only words that rarely end a sentence are here.
var (
	abbreviations = set(`
		mr mrs ms dr prof st vs approx rev gen capt sgt lt mt
		sr sra srta sres dra dña ud uds vd vds avda pza
		mme mlle mm av bd
		hr fr nr str bzw ca evtl inkl ggf tel dipl ing
		sig sigg dott avv
		exmo exma eng
		mgr mudr judr phdr rndr bc tzv např tj resp ul nám
		проф ул им гр пр просп стр обл вул буд ім див напр акад
		डॉ डा प्रो श्री पं कु
	`)
	// beforeNumber only count before a number: "No. 5", but "No. I can't."
	beforeNumber = set(`no nos nº fig p pp pg pág pag art num núm nro n vol кв д стор`)
	// endingAbbreviations often end a sentence, and do if a capital follows.
	endingAbbreviations = set(`
		a.m p.m etc inc ltd jr co usw ecc atd apod min max std т.д т.п
		руб грн тыс млн
	`)
)

// cut returns a sentence in pieces of up to longestPiece.
func cut(r []rune) []string {
	var out []string
	for size(r) > longestPiece {
		limit, n := 0, 0
		for n+width(r[limit]) <= longestPiece {
			n += width(r[limit])
			limit++
		}
		at := 0
		for i := limit; i > limit/3 && at == 0; i-- {
			if clauseEnd(r, i) {
				at = i
			}
		}
		for i := limit; i > 0 && at == 0; i-- {
			if unicode.IsSpace(r[i]) {
				at = i
			}
		}
		for i := limit; i > 0 && at == 0; i-- {
			if !joined(r, i) {
				at = i
			}
		}
		if at == 0 {
			at = limit
		}
		out = append(out, string(trim(r[:at])))
		r = trim(r[at:])
	}
	if len(r) > 0 {
		out = append(out, string(r))
	}
	return out
}

// clauseEnd reports whether a comma or the like is just before i, and not in a
// number or a time such as 2,500 or 8:15.
func clauseEnd(r []rune, i int) bool {
	if strings.ContainsRune(",;:", r[i-1]) {
		return unicode.IsSpace(r[i])
	}
	return strings.ContainsRune("،؛，、；：", r[i-1]) && !unicode.IsNumber(r[i])
}

// joined reports whether the characters around i are written as one.
func joined(r []rune, i int) bool {
	const joiners = "\u200c\u200d"
	return unicode.IsMark(r[i]) || strings.ContainsRune(joiners, r[i]) || strings.ContainsRune(joiners, r[i-1])
}
