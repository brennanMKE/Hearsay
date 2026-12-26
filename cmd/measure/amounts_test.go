package main

import (
	"slices"
	"testing"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

func TestReadAmounts(t *testing.T) {
	list, err := readAmounts(amounts)
	if err != nil {
		t.Fatal(err)
	}
	held := 0
	for _, c := range list {
		if translate.Languages[c.From] == "" || translate.Languages[c.To] == "" || !translate.RightScript(c.Text, c.From) || c.Name == "" {
			t.Errorf("%q %s→%s is wrong: %q", c.Name, c.From, c.To, c.Text)
		}
		if c.Name == "amount, "+heldBack || c.Name == "no amount, "+heldBack {
			held++
		}
	}
	if held < 100 || len(list) < 2*held {
		t.Errorf("read %d sentences, %d of them held back", len(list), held)
	}
}

func TestSpellings(t *testing.T) {
	for lang, want := range map[string][]string{
		"en": {"15000", "15,000"}, "de": {"15.000"}, "fr": {"15 000", "15\u202f000"}, "ar": {"١٥,٠٠٠"},
		"hi": {"15,000", "15 हज़ार"}, "ko": {"1.5만", "1만 5천", "1만 5,000"}, "zh": {"1.5万", "1万5千"},
	} {
		got := spellings(15000, lang)
		for _, w := range want {
			if !slices.Contains(got, w) {
				t.Errorf("%s: %q is not in %q", lang, w, got)
			}
		}
	}
	if !slices.Contains(spellings(1250000, "hi"), "12,50,000") {
		t.Error("lakhs are not grouped")
	}
}
