package translate

import "unicode"

var scripts = map[string]*unicode.RangeTable{
	"ar": unicode.Arabic, "fa": unicode.Arabic, "hi": unicode.Devanagari,
	"ko": unicode.Hangul, "ru": unicode.Cyrillic, "uk": unicode.Cyrillic,
	"zh": unicode.Han,
}

// RightScript reports whether most letters of text are in the alphabet that
// lang is written in. It can't tell languages that share an alphabet apart.
func RightScript(text, lang string) bool {
	want := scripts[lang]
	if want == nil {
		want = unicode.Latin
	}
	letters, right := 0, 0
	for _, r := range text {
		if unicode.IsLetter(r) {
			letters++
			if unicode.Is(want, r) {
				right++
			}
		}
	}
	return letters == 0 || right*2 > letters
}
