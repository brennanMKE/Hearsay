package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const secret = "made-up-token-123"

func write(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil { // whatever the umask is
		t.Fatal(err)
	}
}

// load puts text in a settings file, next to a good token file.
func load(t *testing.T, text string) (Settings, error) {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "good.token"), secret+"\n", 0o600)
	path := filepath.Join(dir, "settings.json")
	write(t, path, text, 0o600)
	return Load(path)
}

const (
	goodSpeech     = `{"url":"http://127.0.0.1:8090","token_file":"good.token"}`
	goodTranslator = `{"url":"http://127.0.0.1:1234/v1","model":"m"}`
)

func file(earshot, translator string) string {
	return fmt.Sprintf(`{"earshot":[%s],"mouthpiece":[%s],"translator":[%s]}`, earshot, goodSpeech, translator)
}

func TestExampleFileLoadsInOrder(t *testing.T) {
	example, err := os.ReadFile("../../settings.example.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "settings.json"), string(example), 0o644)
	write(t, filepath.Join(dir, "earshot.token"), "listen\n", 0o600)
	write(t, filepath.Join(dir, "mouthpiece.token"), "speak", 0o600)
	t.Setenv("HEARSAY_MODEL_TOKEN", "model")
	s, err := Load(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Earshot) != 2 || len(s.Mouthpiece) != 2 || len(s.Translator) != 4 {
		t.Fatalf("got %+v", s)
	}
	if s.Earshot[0].URL != "http://primary.example.ts.net/earshot" || s.Earshot[1].URL != "http://backup.example.ts.net/earshot" {
		t.Errorf("wrong order: %+v", s.Earshot)
	}
	if s.Earshot[1].Token.Reveal() != "listen" || s.Mouthpiece[0].Token.Reveal() != "speak" {
		t.Error("wrong speech token")
	}
	hosted, local := s.Translator[0], s.Translator[3]
	if local.Kind != "" || local.Token.Reveal() != "" || local.Model != "example-model" || local.Extra["reasoning_effort"] != "none" {
		t.Errorf("wrong last translator: %+v", local)
	}
	if hosted.Token.Reveal() != "model" {
		t.Error("the token did not come from the environment")
	}
	for i, model := range []string{"claude-haiku-5-5", "claude-sonnet-5-6", "claude-opus-5-6"} {
		if c := s.Translator[i]; c.Kind != Anthropic || c.Model != model || c.URL != "https://api.anthropic.com/v1" {
			t.Errorf("wrong translator %d: %+v", i+1, c)
		}
	}
}

func TestPrintingHidesTokens(t *testing.T) {
	s, err := load(t, file(goodSpeech, goodTranslator))
	if err != nil {
		t.Fatal(err)
	}
	if s.Earshot[0].Token.Reveal() != secret {
		t.Fatal("the token was not read")
	}
	unexported := struct{ token Token }{s.Earshot[0].Token}
	var out bytes.Buffer
	for _, v := range []any{s, &s, s.Earshot[0], s.Earshot[0].Token, &s.Earshot[0].Token, unexported} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			fmt.Fprintf(&out, verb+"\n", v)
		}
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out.Write(data)
		slog.New(slog.NewTextHandler(&out, nil)).Info("x", "v", v)
		slog.New(slog.NewJSONHandler(&out, nil)).Info("x", "v", v)
	}
	if strings.Contains(out.String(), secret) || strings.Contains(out.String(), fmt.Sprintf("%x", secret)) {
		t.Errorf("the token was printed:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "[hidden]") {
		t.Error("nothing says a token is there")
	}
}

func TestMistakesArePlainAndHideValues(t *testing.T) {
	t.Setenv("HEARSAY_TEST_EMPTY", "")
	t.Setenv("HEARSAY_TEST_TWO", secret+" "+secret)
	for name, c := range map[string]struct{ text, want string }{
		"not JSON":         {"{\n\"earshot\": " + secret + "}", "line 2"},
		"cut short":        {"{\n\"earshot\": [", "line 2"},
		"empty file":       {"", "not valid JSON"},
		"text after":       {file(goodSpeech, goodTranslator) + secret, "not valid JSON"},
		"no servers":       {`{}`, "earshot: add at least one server\nmouthpiece: add at least one server\ntranslator: add at least one server"},
		"unknown list":     {`{"` + secret + `":[]}`, "earshot, mouthpiece and translator"},
		"not a list":       {`{"earshot":"` + secret + `"}`, "earshot has the wrong kind of value"},
		"entry not object": {file(`"`+secret+`"`, goodTranslator), "earshot server 1: a value is of the wrong kind"},
		"second is wrong":  {file(goodSpeech+`,{}`, goodTranslator), "earshot server 2: add token_file"},
		"token in file":    {file(`{"url":"http://localhost","token":"`+secret+`"}`, goodTranslator), "token_file or token_env"},
		"no url":           {file(`{"token_file":"good.token"}`, goodTranslator), "earshot server 1: add url"},
		"secret in url":    {file(`{"url":"https://u:`+secret+`@example.com","token_file":"good.token"}`, goodTranslator), "password"},
		"secret in query":  {file(`{"url":"https://example.com/?key=`+secret+`","token_file":"good.token"}`, goodTranslator), "a ?"},
		"token as path":    {file(`{"url":"http://localhost","token_file":"`+secret+`"}`, goodTranslator), "does not exist"},
		"token is number":  {file(`{"url":"http://localhost","token_file":123}`, goodTranslator), "token_file has the wrong kind"},
		"folder as token":  {file(`{"url":"http://localhost","token_file":"."}`, goodTranslator), "token_file"},
		"token as env":     {file(`{"url":"http://localhost","token_env":"`+secret+`"}`, goodTranslator), "token_env is not set"},
		"env empty":        {file(`{"url":"http://localhost","token_env":"HEARSAY_TEST_EMPTY"}`, goodTranslator), "token_env is not set"},
		"env holds two":    {file(`{"url":"http://localhost","token_env":"HEARSAY_TEST_TWO"}`, goodTranslator), "only the token"},
		"both tokens":      {file(`{"url":"http://localhost","token_file":"good.token","token_env":"X"}`, goodTranslator), "not both"},
		"no model":         {file(goodSpeech, `{"url":"http://localhost/v1"}`), "translator server 1: add model"},
		"url is number":    {file(goodSpeech, `{"url":123,"model":"m"}`), "translator server 1: url has the wrong kind"},
		"unknown kind":     {file(goodSpeech, `{"kind":"`+secret+`","url":"http://localhost/v1","model":"m"}`), "kind can only be anthropic"},
		"claude, no key":   {file(goodSpeech, `{"kind":"anthropic","url":"http://localhost/v1","model":"m"}`), "needs an API key"},
		"claude, skip":     {file(goodSpeech, `{"kind":"anthropic","url":"http://localhost/v1","model":"m","token_file":"good.token","skip_thinking":true}`), "skip_thinking"},
		"claude, MCP":      {file(goodSpeech, `{"kind":"anthropic","url":"http://localhost/v1","model":"m","token_file":"good.token","extra":{"mcp_servers":[]}}`), "extra can't have mcp_servers"},
		"tools":            {file(goodSpeech, `{"url":"http://localhost/v1","model":"m","extra":{"tools":[]}}`), "extra can't have tools"},
	} {
		t.Run(name, func(t *testing.T) {
			s, err := load(t, c.text)
			if err == nil {
				t.Fatal("no error")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %q, want %q in it", err, c.want)
			}
			if !strings.Contains(err.Error(), "settings.json") {
				t.Errorf("%q does not say which file", err)
			}
			if strings.Contains(err.Error(), secret) {
				t.Errorf("%q repeats the secret", err)
			}
			if s.Earshot != nil || s.Mouthpiece != nil || s.Translator != nil {
				t.Error("wrong settings were returned")
			}
		})
	}
}

func TestTokenFileMustBePrivateAndHoldOneToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t")
	for _, c := range []struct {
		text string
		mode os.FileMode
		want string // "" for no error
	}{
		{secret, 0o600, ""},
		{secret + "\r\n", 0o400, ""},
		{secret, 0o644, "chmod 600"},
		{secret, 0o640, "chmod 600"},
		{secret, 0o604, "chmod 600"},
		{secret, 0o620, "chmod 600"},
		{" \n", 0o600, "empty"},
		{secret + "\n" + secret, 0o600, "one line"},
		{strings.Repeat("a", maxToken+1), 0o600, "one line"},
	} {
		os.Remove(path)
		write(t, path, c.text, c.mode)
		token, err := readToken(path)
		if c.want == "" {
			if err != nil || token.Reveal() != secret {
				t.Errorf("mode %o: got %v", c.mode, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), secret) {
			t.Errorf("mode %o: got %v, want %q", c.mode, err, c.want)
		}
		if token.Reveal() != "" {
			t.Errorf("mode %o: a refused token was returned", c.mode)
		}
	}
}

func TestTokenFileInHomeFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	write(t, filepath.Join(home, "home.token"), "from-home", 0o600)
	s, err := load(t, file(`{"url":"http://localhost:8090/","token_file":"~/home.token"}`, goodTranslator))
	if err != nil {
		t.Fatal(err)
	}
	if s.Earshot[0].Token.Reveal() != "from-home" || s.Earshot[0].URL != "http://localhost:8090" {
		t.Errorf("got %+v", s.Earshot[0])
	}
}

func TestPlainHTTPOnlyWhereItIsSafe(t *testing.T) {
	for address, ok := range map[string]bool{
		"https://models.example.com/v1":      true,
		"https://8.8.8.8":                    true,
		"http://localhost:8090":              true,
		"http://127.0.0.1:8090":              true,
		"http://[::1]:8090":                  true,
		"http://10.1.2.3":                    true,
		"http://172.16.0.1":                  true,
		"http://192.168.1.5:8090/earshot":    true,
		"http://[fd00::1]":                   true,
		"http://100.100.1.2":                 true,
		"http://host.example.ts.net/earshot": true,
		"http://HOST.Example.TS.net":         true,
		"http://example.com":                 false,
		"http://8.8.8.8":                     false,
		"http://172.32.0.1":                  false,
		"http://100.128.0.1":                 false,
		"http://0.0.0.0:8090":                false,
		"http://[2001:db8::1]":               false,
		"http://[::ffff:8.8.8.8]":            false,
		"http://mac.local":                   false,
		"http://192.168.1.5.example.com":     false,
		"http://localhost.example.com":       false,
		"http://host.ts.net.example.com":     false,
		"http://evilts.net":                  false,
		"http://ts.net":                      false,
		"http://localhost@example.com":       false,
		"http://127.0.0.1:port":              false,
		"ftp://127.0.0.1":                    false,
		"127.0.0.1:8090":                     false,
		"http://":                            false,
	} {
		if err := checkURL(address); (err == nil) != ok {
			t.Errorf("%s: got %v", address, err)
		}
	}
}

func TestPathAndMissingFile(t *testing.T) {
	want := filepath.Join(t.TempDir(), "mine.json")
	t.Setenv(PathVariable, want)
	path, err := Path()
	if err != nil || path != want {
		t.Fatalf("got %q, %v", path, err)
	}
	if _, err = Load(path); err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "settings.example.json") {
		t.Errorf("got %v", err)
	}
	t.Setenv(PathVariable, "")
	if path, err = Path(); err != nil || filepath.Base(path) != "settings.json" || filepath.Base(filepath.Dir(path)) != "Hearsay" {
		t.Errorf("got %q, %v", path, err)
	}
}

func TestGitIgnoresRealSettings(t *testing.T) {
	if err := exec.Command("git", "-C", "../..", "rev-parse").Run(); err != nil {
		t.Skip("not a git checkout")
	}
	ignored := func(name string) bool {
		return exec.Command("git", "-C", "../..", "check-ignore", "-q", "--no-index", name).Run() == nil
	}
	for _, name := range []string{"settings.json", "earshot.token"} {
		if !ignored(name) {
			t.Errorf("git does not ignore %s", name)
		}
	}
	if ignored("settings.example.json") {
		t.Error("git ignores the example")
	}
}
