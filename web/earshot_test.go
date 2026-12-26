package web

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// The copy of Earshot's modules must be what scripts/update-earshot.sh took.
func TestEarshotIsUnedited(t *testing.T) {
	read := func(name string) string {
		data, err := fs.ReadFile(Files, "earshot/"+name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if !regexp.MustCompile("commit\\s`[0-9a-f]{40}`").MatchString(read("README.md")) {
		t.Error("README.md does not name the commit")
	}
	want := map[string]string{}
	for line := range strings.Lines(read("SHA256SUMS")) {
		sum, name, _ := strings.Cut(strings.TrimSpace(line), "  ")
		want[name] = sum
	}
	for _, name := range []string{"LICENSE", "capture.mjs", "capture-worklet.js", "controller.mjs"} {
		if want[name] == "" {
			t.Errorf("%s is not in SHA256SUMS", name)
		}
	}
	entries, err := fs.ReadDir(Files, "earshot")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == "README.md" || name == "SHA256SUMS" {
			continue
		}
		sum := sha256.Sum256([]byte(read(name)))
		if got := hex.EncodeToString(sum[:]); got != want[name] {
			t.Errorf("%s was edited or added here: change it in Earshot, and run scripts/update-earshot.sh", name)
		}
		delete(want, name)
	}
	for name := range want {
		t.Errorf("%s is missing", name)
	}
}
