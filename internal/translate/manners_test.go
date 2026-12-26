package translate

import (
	"strings"
	"testing"
)

func TestMannersAreForTheTargetLanguageOnly(t *testing.T) {
	for to := range Languages {
		if manners[to] == "" && to != "en" {
			t.Errorf("%s does not say how to address a stranger", to)
		}
		from := "en"
		if to == "en" {
			from = "ko"
		}
		got, err := prompt(Request{Text: "x", From: from, To: to})
		if err != nil {
			t.Fatal(err)
		}
		for lang, how := range manners {
			if strings.Contains(got, "say "+how) != (lang == to) {
				t.Errorf("to %s: wrong use of the line for %s", to, lang)
			}
		}
		if strings.Contains(got, "strangers") != (to != "en") {
			t.Errorf("to %s: %s", to, got)
		}
	}
}
