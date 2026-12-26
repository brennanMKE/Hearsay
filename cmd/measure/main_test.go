package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

func TestSentences(t *testing.T) {
	var list []sentence
	if err := json.Unmarshal(sentences, &list); err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		if translate.Languages[c.From] == "" || translate.Languages[c.To] == "" || !translate.RightScript(c.Text, c.From) {
			t.Errorf("%s %s→%s is wrong", c.Name, c.From, c.To)
		}
		if c.Name == "no subject" && (len(c.Earlier) != 1 || c.Earlier[0].Translation == "") {
			t.Error("the earlier turn was not read")
		}
	}
}

func TestMissing(t *testing.T) {
	got := missing("Take Two pills", [][]string{{"2", "two"}, {"500"}})
	if len(got) != 1 || got[0] != "500" {
		t.Errorf("got %v", got)
	}
	if got := missing("At 12:30", [][]string{{"2:30"}, {"12:30"}}); len(got) != 1 || got[0] != "2:30" {
		t.Errorf("got %v", got)
	}
}

func TestAt(t *testing.T) {
	times := []time.Duration{3, 1, 2}
	if at(times, 0.5) != 2 || at(times, 1) != 3 || at(nil, 0.5) != 0 {
		t.Error("wrong order")
	}
}

func TestOffending(t *testing.T) {
	for _, c := range []struct {
		text, to, word string
		want           bool
	}{
		{"Kannst du warten?", "de", "du", true},
		{"Du auch?", "de", "du", true},
		{"Sie gehen durch die Tür.", "de", "du", false},
		{"Wo ist sie?", "de", "Sie", false},
		{"Können Sie warten?", "de", "Sie", true},
		{"durch du", "de", "du", true},
		{"क्या तुम ठीक हो?", "hi", "तुम", true},
		{"तुम्हें", "hi", "तुम", false},
		{"چای می‌خواهی؟", "fa", "خواهی", true},
		{"چای می‌خواهید؟", "fa", "خواهی", false},
		{"아가씨께서", "ko", "아가씨", true},
		{"你好", "zh", "你", true},
	} {
		if got := len(offending(c.text, c.to, []string{c.word})) == 1; got != c.want {
			t.Errorf("%q in %q: got %v", c.word, c.text, got)
		}
	}
}

func TestAvoidWordsAreSpelledForTheLanguage(t *testing.T) {
	var list []sentence
	if err := json.Unmarshal(sentences, &list); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range list {
		for _, w := range c.Avoid {
			n++
			if !translate.RightScript(w, c.To) {
				t.Errorf("%s %s→%s: %q", c.Name, c.From, c.To, w)
			}
		}
	}
	if n == 0 {
		t.Error("no words to avoid were read")
	}
}
