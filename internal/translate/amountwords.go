package translate

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// run is a row of words and digits that make up one number.
type run struct {
	start, end int
	value      int64
	ok         bool // whether it can be read
	plain      bool // only digits
	scaled     bool // has a word like "thousand"
	joined     bool // has a word like "and"
	bare       bool // only "a thousand", which often just means "many"
}

type kind int

const (
	small    kind = iota // 1 to 99
	hundreds             // a word for 200, or several joined ones
	scale                // hundred, thousand and so on, which may stand alone
	many                 // the same, but needs a number before it: "millions"
	dual                 // two of a scale, in Arabic
	part                 // 1.5 or 2.5 of a scale
	halfWord             // "and a half"
	and
	article // "a", which counts only before a scale
	figures // digits
	joint   // a comma between two numbers
)

type numeral struct {
	kind  kind
	value int64
}

// numberToken is a numeral in a text. Digits can have several values.
type numberToken struct {
	numeral
	start, end int
	values     []int64
}

// numeralWords is how one language writes numbers in words.
type numeralWords struct {
	lang    string
	words   map[string]numeral
	longest int
	// compound reads joined words, such as "fünfzehntausend".
	compound func(string) (int64, bool)
	// before and after are words that show a number is not what it seems. A
	// "*" at the end stands for any ending.
	before, after []string
	between       string // after this word, "and" joins two numbers
}

// plainLetters makes spellings the same: small letters, without most accents.
func plainLetters(s string) string {
	s = letters.Replace(strings.ToLower(s))
	return strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f || r >= 0x64b && r <= 0x652 || r == 0x640 || r == 0x93c {
			return -1 // accents, Arabic vowels and the Hindi dot
		}
		return r
	}, s)
}

var letters = func() *strings.Replacer {
	var pairs []string
	for to, from := range map[string]string{
		"a": "áàâãäå", "e": "éèêëě", "i": "íìîï", "o": "óòôõö", "u": "úùûüů", "c": "çč", "d": "ď", "n": "ñň",
		"r": "ř", "s": "š", "t": "ť", "y": "ý", "z": "ž", "ss": "ß", "е": "ё", "'": "’ʼ",
		"ا": "أإآٱ", "ه": "ةۀ", "ی": "يى", "ک": "ك",
		"क": "\u0958", "ख": "\u0959", "ग": "\u095a", "ज": "\u095b", "ड": "\u095c", "ढ": "\u095d", "फ": "\u095e", "\u0902": "\u0901",
	} {
		for _, r := range from {
			pairs = append(pairs, string(r), to)
		}
	}
	return strings.NewReplacer(pairs...)
}()

// word is a word or a number in digits, or a single other character.
type word struct {
	start, end int
	plain      string // for words
	digits     bool
	other      bool
}

func (l *numeralWords) split(text string, loose bool) []word {
	var out []word
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		letter := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) }
		switch {
		case unicode.IsDigit(r) && isDigit(r):
			end := figureAt(text, i, l.lang, loose)
			out = append(out, word{start: i, end: end, digits: true})
			i = end
		case letter(r):
			end := i + size
			for end < len(text) {
				r, size := utf8.DecodeRuneInString(text[end:])
				if !letter(r) {
					next, _ := utf8.DecodeRuneInString(text[end+size:])
					if l.lang != "uk" || !strings.ContainsRune("'’ʼ", r) || !letter(next) {
						break
					}
				}
				end += size
			}
			out = append(out, word{start: i, end: end, plain: plainLetters(text[i:end])})
			i = end
		default:
			if !unicode.IsSpace(r) {
				out = append(out, word{start: i, end: i + size, plain: string(r), other: true})
			}
			i += size
		}
	}
	return out
}

func isDigit(r rune) bool { _, ok := digitsValue(string(r)); return ok }

// match reads the longest numeral at words[i:], and returns how many words it
// has, or 0.
func (l *numeralWords) match(text string, words []word, i int, loose bool) (numberToken, int) {
	w := words[i]
	if w.digits {
		before, after := around(text, w.start, w.end)
		next := i+1 < len(words) && !words[i+1].other && l.words[words[i+1].plain].kind == many
		unit := next || unitAfter.MatchString(after) || symbolAfter.MatchString(after) || currencyBefore.MatchString(before)
		return numberToken{numeral{kind: figures}, w.start, w.end, figureValues(text[w.start:w.end], l.lang, loose, unit)}, 1
	}
	if w.other {
		return numberToken{}, 0
	}
	key, best, found := "", numeral{}, 0
	for n := 0; n < l.longest && i+n < len(words); n++ {
		next := words[i+n]
		if next.digits || next.other && next.plain != "-" && next.plain != "\u200c" || n > 0 && !near(text, words[i+n-1], next) {
			break
		}
		if next.other {
			continue
		}
		if key != "" {
			key += " "
		}
		key += next.plain
		if v, ok := l.words[key]; ok {
			best, found = v, n+1
		}
	}
	if found == 0 && l.compound != nil {
		if v, ok := l.compound(w.plain); ok {
			best, found = numeral{hundreds, v * one}, 1
		}
	}
	if found == 0 {
		return numberToken{}, 0
	}
	return numberToken{best, w.start, words[i+found-1].end, []int64{best.value}}, found
}

// No number has more words than longestRow, or more groups of digits than
// mostFigures. Without limits, a long list of numbers would take forever.
const (
	longestRow  = 24
	mostFigures = 3
)

// near reports whether only a space, or nothing, is between two words.
func near(text string, a, b word) bool {
	return strings.TrimSpace(text[a.end:b.start]) == "" && !strings.Contains(text[a.end:b.start], "\n")
}

// runs returns the numbers in a text, in order. If loose is true, it returns
// every way to read them, for a translation.
func (l *numeralWords) runs(text string, loose bool) []run {
	if l == nil {
		return nil
	}
	if l.lang == "zh" || l.lang == "ko" {
		return characterRuns(text, l.lang, loose)
	}
	words := l.split(text, loose)
	var all []run
	for i := 0; i < len(words); {
		var tokens []numberToken
		for i < len(words) && len(tokens) < longestRow {
			if w := words[i]; len(tokens) > 0 {
				if !near(text, words[i-1], w) {
					break
				}
				if w.other && i+1 < len(words) && near(text, w, words[i+1]) {
					if t, n := l.match(text, words, i+1, loose); n > 0 {
						last := tokens[len(tokens)-1].kind
						if w.plain == "-" && last != figures && t.kind != figures || w.plain == "\u200c" {
							i++
							continue
						}
						if w.plain == "," && last != and && t.kind != and && text[w.end:words[i+1].start] != "" {
							tokens = append(tokens, numberToken{numeral: numeral{kind: joint}, start: w.start, end: w.end, values: []int64{0}})
							i++
							continue
						}
					}
				}
			}
			t, n := l.match(text, words, i, loose)
			if n == 0 && l.lang == "ar" && !words[i].digits && !words[i].other {
				// "and", "for" and others are joined to the next word.
				if p, size := utf8.DecodeRuneInString(words[i].plain); p == 'و' || len(tokens) == 0 && strings.ContainsRune("فبلک", p) {
					rest := slices.Clone(words)
					_, width := utf8.DecodeRuneInString(text[words[i].start:])
					rest[i].start += width
					rest[i].plain = rest[i].plain[size:]
					if t, n = l.match(text, rest, i, loose); n > 0 && len(tokens) > 0 {
						tokens = append(tokens, numberToken{numeral: numeral{kind: and}, start: words[i].start, end: words[i].start + width, values: []int64{0}})
					}
				}
			}
			if n == 0 {
				break
			}
			tokens = append(tokens, t)
			i += n
		}
		if len(tokens) == 0 {
			i++
			continue
		}
		all = append(all, l.read(tokens, loose)...)
	}
	return all
}

// read turns a row of numerals into numbers.
func (l *numeralWords) read(tokens []numberToken, loose bool) []run {
	// An "and" or "a" at an end belongs to the words around it.
	for len(tokens) > 0 && slices.Contains([]kind{and, joint, halfWord}, tokens[0].kind) {
		tokens = tokens[1:]
	}
	if len(tokens) > 1 && tokens[0].kind == article && tokens[1].kind != scale && tokens[1].kind != many {
		tokens = tokens[1:]
	}
	for len(tokens) > 0 && slices.Contains([]kind{and, joint, article}, tokens[len(tokens)-1].kind) {
		tokens = tokens[:len(tokens)-1]
	}
	if len(tokens) == 0 {
		return nil
	}
	is := func(k kind) func(numberToken) bool { return func(t numberToken) bool { return t.kind == k } }
	out := l.whole(tokens, loose)
	comma := slices.IndexFunc(tokens, is(joint))
	if out != nil && (comma < 0 || !loose) {
		return out
	}
	if comma >= 0 {
		out = append(out, l.read(tokens[:comma], loose)...)
		return append(out, l.read(tokens[comma+1:], loose)...)
	}
	// "between a hundred and two hundred" is two numbers.
	if i := slices.IndexFunc(tokens, is(and)); i > 0 && !slices.ContainsFunc(tokens[i+1:], is(and)) {
		a, b := l.whole(tokens[:i], loose), l.whole(tokens[i+1:], loose)
		if a != nil && b != nil {
			return append(a, b...)
		}
	}
	if loose {
		// Read as much as makes sense, then the rest.
		for n := len(tokens) - 1; n > 0; n-- {
			if out := l.whole(tokens[:n], loose); out != nil {
				return append(out, l.read(tokens[n:], loose)...)
			}
		}
		if len(tokens) > 1 {
			return l.read(tokens[1:], loose)
		}
	}
	return []run{{start: tokens[0].start, end: tokens[len(tokens)-1].end}}
}

// whole reads all the tokens as one number, in each way that is possible.
func (l *numeralWords) whole(tokens []numberToken, loose bool) []run {
	r := run{start: tokens[0].start, end: tokens[len(tokens)-1].end, ok: true, plain: len(tokens) == 1 && tokens[0].kind == figures}
	scales, others, withDigits, commas := 0, 0, 0, false
	for _, t := range tokens {
		switch {
		case t.kind == scale || t.kind == many || t.kind == hundreds && t.value == 100*one:
			scales++
		case t.kind == small && t.value == one && l.lang != "en" || t.kind == article:
		case t.kind == joint:
			commas = true
		case t.kind == and:
			r.joined = true
		default:
			others++
		}
		if t.kind == figures {
			withDigits++
		}
		r.scaled = r.scaled || t.kind != small && t.kind != figures && t.kind != article
	}
	if withDigits > mostFigures {
		return nil
	}
	r.bare = scales == 1 && others == 0
	var out []run
	var try func(i int, values []int64)
	try = func(i int, values []int64) {
		if i < len(tokens) {
			for _, v := range tokens[i].values {
				try(i+1, append(slices.Clip(values), v))
			}
			return
		}
		if v, ok := l.sum(tokens, values, loose); ok {
			r := r
			r.value = v
			out = append(out, r)
		}
	}
	try(0, nil)
	if commas && !loose && out != nil {
		// "One million, two hundred thousand" can be one number or two.
		out[0].ok = false
		return out[:1]
	}
	return out
}

// sum adds and multiplies the values of the tokens.
func (l *numeralWords) sum(tokens []numberToken, values []int64, loose bool) (int64, bool) {
	const none = int64(1) << 62
	var total, section int64
	after := false // whether there was a comma
	have := false  // whether section has anything
	room := none   // what can be added to section must be less
	last := none   // the last scale
	limit := float64(one) * 1e12
	for i, t := range tokens {
		v := values[i]
		next := kind(-1)
		if i+1 < len(tokens) {
			next = tokens[i+1].kind
		}
		switch t.kind {
		case joint:
			if last == none || have {
				return 0, false
			}
			after = true
		case and:
			if next == scale || next == many || next == article || i == 0 {
				return 0, false
			}
		case article:
			if next != scale && next != many {
				return 0, false
			}
			section, have, room = one, true, 0
		case halfWord:
			switch {
			case have && room == 0 && (next == scale || next == many || loose && next < 0):
				section += one / 2
			case !have && next < 0 && last != none && last >= 1000*one:
				total += last / 2
			default:
				return 0, false
			}
		case small, figures, hundreds, part:
			if v >= room || t.kind == figures && have || t.kind == part && next != scale && next != many {
				return 0, false
			}
			section += v
			have = true
			room = 0
			if t.kind == hundreds && v%(1000*one) == 0 {
				room = 1000 * one
			} else if t.kind == hundreds && v%(100*one) == 0 {
				room = 100 * one
			}
		case dual:
			if have || v/2 >= last {
				return 0, false
			}
			total += v
			last = v / 2
		case scale, many:
			if !have && t.kind == many && !(last == 1000*one && v > last) {
				return 0, false
			}
			if v == 100*one {
				// In French, "vingt-cinq cents" is money.
				if have && (room != 0 || section >= 100*one || l.lang == "fr" && section >= 10*one) {
					return 0, false
				}
				if !have {
					section = one
				}
				section, have, room = section*100, true, 100*one
				continue
			}
			before := total
			switch {
			case v < last:
				if !have {
					section = one
				}
				before = section
			case last == 1000*one && v > last && !after: // "mil millones"
				before, total = total+section, 0
			default:
				return 0, false
			}
			if float64(before)*float64(v/one) > limit {
				return 0, false
			}
			total += before * (v / one)
			section, have, room, last = 0, false, none, v
		}
	}
	if section >= last || total+section == 0 {
		return 0, false
	}
	return total + section, true
}

// unsure reports whether the words around a number show that it may not be an
// amount, or not the whole of it.
func (l *numeralWords) unsure(r run, before, after string) bool {
	if r.plain && code(r.value, before, after) {
		return true
	}
	if l.lang == "zh" || l.lang == "ko" {
		return characterUnsure(r, before, after, l.lang)
	}
	if strings.HasPrefix(after, "\u200c") || strings.HasSuffix(before, "\u200c") {
		return true
	}
	if r.bare && (!unitAfter.MatchString(after) || strings.Contains("ar hi", l.lang)) {
		return true
	}
	// Only words with nothing but spaces and hyphens between count.
	if gap := strings.LastIndexFunc(before, inWord); gap >= 0 && joins(before[gap:]) {
		words := strings.FieldsFunc(plainLetters(before), notInWord)
		w := words[len(words)-1]
		if bare, ok := strings.CutPrefix(w, "ال"); ok && l.words[bare].value > 0 {
			return true // "the fifteen thousand", of which only a part was read
		}
		if anyWord(l.before, w) || r.joined && w == l.between || !r.plain && currencies.MatchString(w) {
			return true
		}
	}
	if gap := strings.IndexFunc(after, inWord); gap >= 0 && joins(after[:gap]) {
		words := strings.FieldsFunc(plainLetters(after), notInWord)
		if len(words) > 1 && l.words[words[0]].kind == and {
			words = words[1:]
		}
		return anyWord(l.after, words[0])
	}
	return false
}

func inWord(r rune) bool    { return unicode.IsLetter(r) || unicode.IsMark(r) }
func notInWord(r rune) bool { return !inWord(r) && r != '\'' }

// joins reports whether text, apart from a letter at its start, is only spaces
// and hyphens.
func joins(text string) bool {
	if r, size := utf8.DecodeRuneInString(text); inWord(r) {
		text = text[size:]
	}
	return strings.Trim(text, " \u00a0-") == ""
}

func anyWord(list []string, w string) bool {
	return slices.ContainsFunc(list, func(s string) bool {
		if start, ok := strings.CutSuffix(s, "*"); ok {
			return strings.HasPrefix(w, start)
		}
		if end, ok := strings.CutPrefix(s, "*"); ok {
			return strings.HasSuffix(w, end)
		}
		return s == w
	})
}

var (
	// currencies before a number, as in "five euros fifty", make it cents.
	currencies = regexp.MustCompile(`^(?:dollars?|dollari|dolares|euros?|pounds?|pfund|pesos?|reais|доллар.*|долар.*|рубл.*|гривн.*|евро|євро|دولار|یورو|يورو|تومان|रुपये)$`)
	codeBefore = regexp.MustCompile(`(?:\p{Latin}[-–]|` + digit + `\s|` + digit + `[-–]` + digit + `+[-–])$`)
	codeAfter  = regexp.MustCompile(`^(?:\s` + digit + `|[-–]` + digit + `+[-–]` + digit + `)`)
	rangeFrom  = regexp.MustCompile(`(` + digit + `+)[-–]$`)
	rangeTo    = regexp.MustCompile(`^[-–](` + digit + `+)`)
	ordinals   = regexp.MustCompile(`(?i)^(?:st|nd|rd|th|er|ère|e|ème|[-‑][\p{Cyrillic}]{1,3}|\. \p{Ll}|\. (?:jan|feb|mär|mar|apr|mai|jun|jul|aug|sep|okt|nov|dez|jahrh)\p{L}*)(?:[^\p{L}]|$)`)
)

// code reports whether digits are part of a phone number, a date, an ordinal
// such as 21st, or a name such as A4.
func code(value int64, before, after string) bool {
	previous, _ := utf8.DecodeLastRuneInString(before)
	next, size := utf8.DecodeRuneInString(after)
	afterNext, _ := utf8.DecodeRuneInString(after[size:])
	if strings.ContainsRune("+#№/:_", previous) || unicode.Is(unicode.Latin, previous) || strings.ContainsRune("ºª_", next) ||
		strings.ContainsRune("/:", next) && unicode.IsDigit(afterNext) ||
		codeBefore.MatchString(before) || codeAfter.MatchString(after) || ordinals.MatchString(after) {
		return true
	}
	// "15-20" is two amounts, but "555-0137" is a phone number.
	if rangeFrom.MatchString(before) && rangeTo.MatchString(after) {
		return true
	}
	if m := rangeFrom.FindStringSubmatch(before); m != nil {
		v, _ := digitsValue(m[1])
		return m[1][0] == '0' || int64(v)*one >= value
	}
	if m := rangeTo.FindStringSubmatch(after); m != nil {
		v, _ := digitsValue(m[1])
		return m[1][0] == '0' || int64(v)*one <= value
	}
	return false
}
