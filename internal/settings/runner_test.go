package settings

import (
	"strings"
	"testing"
)

func TestRunner(t *testing.T) {
	hash := strings.Repeat("0a", 32)
	runner := `{"kind":"runner","key_sha256":"` + hash + `"}`
	s, err := load(t, file(goodSpeech, runner+","+goodTranslator))
	if err != nil {
		t.Fatal(err)
	}
	if s.Translator[0].Kind != Runner || s.Translator[0].RunnerKey[31] != 10 || s.Translator[1].Kind != "" || s.Hosted() != HostedNone {
		t.Errorf("got %+v", s.Translator)
	}
	for bad, want := range map[string]string{
		`{"kind":"runner"}`: "key_sha256 must be",
		`{"kind":"runner","key_sha256":"` + secret + `"}`:                         "key_sha256 must be",
		`{"kind":"runner","key_sha256":"` + hash + `","model":"m"}`:               "has only kind and key_sha256",
		`{"url":"http://127.0.0.1:1/v1","model":"m","key_sha256":"` + hash + `"}`: "only for the kind runner",
		runner + "," + runner: "only one runner",
	} {
		if _, err := load(t, file(goodSpeech, bad)); err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), secret) {
			t.Errorf("%s: got %v", bad, err)
		}
	}
}

func TestTogether(t *testing.T) {
	for _, c := range [][3]string{
		{HostedNone, HostedNone, HostedNone}, {HostedNone, HostedAnthropic, HostedAnthropic}, {HostedNone, "", ""},
		{HostedAnthropic, "", ""}, {HostedCompany, "", HostedCompany}, {HostedAnthropic, HostedCompany, HostedCompany},
	} {
		if a, b := Together(c[0], c[1]), Together(c[1], c[0]); a != c[2] || b != c[2] {
			t.Errorf("%q and %q: got %q and %q, want %q", c[0], c[1], a, b, c[2])
		}
	}
}
