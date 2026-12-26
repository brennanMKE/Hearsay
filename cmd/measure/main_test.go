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
