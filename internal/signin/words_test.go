package signin

import (
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/brennanMKE/Hearsay/web"
)

// texts lists every text of a language with the name of its field.
func texts(w words) map[string]string {
	found := map[string]string{}
	var add func(name string, v reflect.Value)
	add = func(name string, v reflect.Value) {
		switch v.Kind() {
		case reflect.String:
			found[name] = v.String()
		case reflect.Array:
			for i := range v.Len() {
				add(name+string(rune('0'+i)), v.Index(i))
			}
		case reflect.Struct:
			for i := range v.NumField() {
				add(name+"."+v.Type().Field(i).Name, v.Field(i))
			}
		}
	}
	add("", reflect.ValueOf(w))
	return found
}

func TestEveryLanguageOfThePageSaysEverything(t *testing.T) {
	files, err := fs.Glob(web.Files, "strings/*.js")
	if err != nil || len(files) != 14 {
		t.Fatalf("the page has %d languages, %v", len(files), err)
	}
	if len(written) != len(files) || written[0].language != "en" {
		t.Errorf("the sign-in pages have %d languages, and %s is the first", len(written), written[0].language)
	}
	in := texts(english)
	for _, w := range written {
		if !slices.Contains(files, "strings/"+w.language+".js") {
			t.Errorf("the page is not in %s", w.language)
		}
		for name, text := range texts(w) {
			if text == "" || text != strings.TrimSpace(text) {
				t.Errorf("%s%s is %q", w.language, name, text)
			}
			if w.language != "en" && name != ".direction" && text == in[name] {
				t.Errorf("%s%s is still English: %s", w.language, name, text)
			}
		}
	}
}
