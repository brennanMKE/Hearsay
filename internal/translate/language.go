package translate

import (
	"errors"
	"strings"
	"unicode"
)

// ErrLanguage means the answer is in the wrong language, or is what was said
// with no translation. Never show or speak that answer.
var ErrLanguage = errors.New("the translation came back in the wrong language")

// CheckLanguage returns ErrLanguage if out is clearly not in r.To. It is made
// for Fallback.Check. A wrong alarm holds up a right translation, so anything
// doubtful passes: names, numbers, loan words and most texts of one or two
// words. It judges the whole text, so one foreign sentence in a long answer
// can pass too.
func CheckLanguage(r Request, out Result) error {
	if Languages[r.To] == "" {
		return nil
	}
	tokens := tokenize(out.Text)
	switch group := groupOf(out.Text, r.To); group {
	case "":
		return nil
	case scriptOf(r.To):
		same := r.From != r.To && strings.EqualFold(strings.TrimSpace(r.Text), strings.TrimSpace(out.Text))
		for lang := range commonWords {
			if lang != r.To && scriptOf(lang) == group && speaksFor(tokens, lang, r.To, same && lang == r.From) {
				return ErrLanguage
			}
		}
		return nil
	case "Latin":
		// A name or a brand may stay in the Latin alphabet, but prose may not.
		lower := 0
		for _, t := range tokens {
			if !t.capital {
				lower++
			}
		}
		if lower >= 4 {
			return ErrLanguage
		}
		for lang := range commonWords {
			if scriptOf(lang) == group && speaksFor(tokens, lang, r.To, false) {
				return ErrLanguage
			}
		}
		return nil
	}
	return ErrLanguage
}

func scriptOf(lang string) string {
	switch lang {
	case "ar", "fa":
		return "Arabic"
	case "ru", "uk":
		return "Cyrillic"
	case "hi":
		return "Devanagari"
	case "ko":
		return "Hangul"
	case "zh":
		return "Han"
	}
	return "Latin"
}

// groupOf names the script of text, or "" if it has no letters. It is the
// script of lang if that is at least a third of the text, because a right
// translation can hold long foreign names.
func groupOf(text, lang string) string {
	size := map[string]int{}
	total := 0
	for _, r := range text {
		if !unicode.IsLetter(r) {
			continue
		}
		script, weight := "other", 1
		for _, s := range []string{"Latin", "Cyrillic", "Arabic", "Devanagari", "Hangul", "Han"} {
			if unicode.Is(unicode.Scripts[s], r) {
				script = s
			}
		}
		switch script { // these say more with each letter
		case "Han":
			weight = 3
		case "Hangul":
			weight = 2
		}
		size[script] += weight
		total += weight
	}
	if total == 0 {
		return ""
	}
	if size[scriptOf(lang)]*3 >= total {
		return scriptOf(lang)
	}
	most := "other"
	for s, n := range size {
		if n > size[most] {
			most = s
		}
	}
	return most
}

// speaksFor reports whether the words are clearly in lang and not in target.
// The sure parameter is for text that is exactly what was said in lang.
func speaksFor(tokens []token, lang, target string, sure bool) bool {
	const word, letter = 2, 1
	own := word // a letter can come with a loan word, but not in these scripts
	if scriptOf(lang) == "Latin" {
		own = letter
	}
	yes, no, lower, known := 0, 0, 0, 0
	long, clear, allKnown := false, false, true
	seen := map[string]bool{}
	for _, t := range tokens {
		if !t.capital && !t.name {
			lower++
		}
		inLang, inTarget := commonWords[lang][t.text], commonWords[target][t.text]
		allKnown = allKnown && inLang
		if t.name || seen[t.text] {
			continue
		}
		seen[t.text] = true
		// One letter may be a unit, as in "5 s", but not in these words.
		more := len([]rune(t.text)) > 1 || strings.Contains("иікй", t.text)
		if inTarget {
			known++
		}
		switch {
		case inLang && !inTarget:
			yes += word
			long = long || more
			clear = clear || clearWords[lang][t.text]
		case inTarget && !inLang:
			no += word
		case !inLang && !t.capital:
			if hasOwnLetter(t, lang, target) {
				yes += own
				long = long || more
			} else if hasOwnLetter(t, target, lang) {
				no += own
			}
		}
	}
	switch {
	case yes >= 2*word && yes >= 2*no:
		return true
	case long && yes > word && no == 0 && known <= 1 && lower >= 3:
		return true
	case long && yes == word && known == 0 && lower >= 3:
		// Hardly a sentence is without one common word of its own language.
		return true
	case scriptOf(lang) == "Cyrillic" && long && len(tokens) >= 3 && yes >= word && no == 0:
		// Russian and Ukrainian spell nearly every common word differently,
		// so one is enough in a sentence.
		return true
	case clear && allKnown && no == 0: // a short answer
		return true
	}
	return sure && yes >= word && no == 0 && lower > 0
}

// hasOwnLetter reports whether t has a letter that lang uses and other lacks.
func hasOwnLetter(t token, lang, other string) bool {
	if lang == "ar" && t.article {
		return true
	}
	return strings.ContainsFunc(t.raw, func(r rune) bool {
		return strings.ContainsRune(ownLetters[lang], r) && !strings.ContainsRune(ownLetters[other], r)
	})
}

type token struct {
	raw, text string // in small letters; text is also folded
	capital   bool
	name      bool // probably part of a name, so it says nothing
	article   bool // starts with the Arabic article
}

var fold = strings.NewReplacer("ي", "ی", "ى", "ی", "ك", "ک", "أ", "ا", "إ", "ا", "آ", "ا", "ٱ", "ا", "ة", "ه", "ـ", "")

func tokenize(s string) []token {
	s = strings.NewReplacer("’", "'", "ʼ", "'", "‘", "'", "\u200c", " ").Replace(s)
	var tokens []token
	add := func(w string) {
		w = strings.Map(func(r rune) rune {
			if r >= 0x64B && r <= 0x65F || r == 0x670 { // Arabic vowel marks
				return -1
			}
			return r
		}, w)
		if w == "" {
			return
		}
		raw := strings.ToLower(w)
		t := token{raw: raw, text: fold.Replace(raw), capital: raw != w}
		letters := []rune(w)
		t.name = len(letters) > 1 && strings.ToUpper(w) == w && raw != w // such as SIM
		t.article = len(letters) > 4 && strings.HasPrefix(t.text, "ال")
		tokens = append(tokens, t)
	}
	if strings.ContainsAny(s, "¿¡") {
		tokens = append(tokens, token{raw: "¿", text: "¿"})
	}
	for _, chunk := range strings.Fields(s) {
		if isAddress(chunk) {
			continue
		}
		for _, w := range strings.FieldsFunc(chunk, func(r rune) bool {
			return r != '\'' && !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
		}) {
			w = strings.Trim(w, "'")
			if strings.ContainsFunc(w, unicode.IsDigit) {
				continue
			}
			before, after, cut := strings.Cut(w, "'")
			if cut && !isCommon(strings.ToLower(w)) && !unicode.Is(unicode.Cyrillic, []rune(w)[0]) {
				add(before + "'")
				add(after)
			} else {
				add(w)
			}
		}
	}
	shouting := len(tokens) > 2
	for _, t := range tokens {
		shouting = shouting && (t.name || len(t.raw) == 1)
	}
	if shouting {
		for i := range tokens {
			tokens[i].name = false
		}
		return tokens
	}
	// The small words in "Rio de Janeiro" and "The New York Times".
	for i := 0; i < len(tokens); i++ {
		end := i
		for end < len(tokens) && nameParts[tokens[end].text] {
			end++
		}
		if end > i && end < len(tokens) && tokens[end].capital && (tokens[i].capital || i > 0 && tokens[i-1].capital) {
			for j := i; j < end; j++ {
				tokens[j].name = true
			}
		}
		i = max(i, end-1)
	}
	return tokens
}

func isCommon(w string) bool {
	for _, list := range commonWords {
		if list[w] {
			return true
		}
	}
	return false
}

// isAddress reports whether s is a web or email address.
func isAddress(s string) bool {
	if strings.Contains(s, "@") || strings.Contains(s, "://") {
		return true
	}
	runes := []rune(s)
	for i := 1; i+1 < len(runes); i++ {
		if runes[i] == '.' && unicode.IsLetter(runes[i-1]) && unicode.IsLetter(runes[i+1]) {
			return true
		}
	}
	return false
}
