// Package settings reads which servers Hearsay calls, and their tokens.
//
// The settings file names where each token is: a file or an environment
// variable. No error repeats a value from the file, because someone may have
// put a token in the wrong place.
package settings

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Server is one server to call.
type Server struct {
	URL   string // without a slash at the end; it may have a path
	Token Token
}

// Anthropic is the Kind of a translator that uses Anthropic's Messages API.
const Anthropic = "anthropic"

// Runner is the Kind of a translator on another computer, which calls this
// server for work. See the runner package.
const Runner = "runner"

// Translator is a server with a model.
type Translator struct {
	Kind         string // Anthropic, Runner, or "" for an OpenAI-compatible server
	Server              // the URL is up to and including /v1, and there may be no token
	Model        string
	Extra        map[string]any    // more request fields
	SkipThinking bool              // see translate.Server
	RunnerKey    [sha256.Size]byte // for a Runner, and nothing else is then set: the hash of its key
}

// Settings has at least one server of each kind. Try them in order.
type Settings struct {
	Earshot    []Server
	Mouthpiece []Server
	Translator []Translator
}

// PathVariable is the environment variable that names another settings file.
const PathVariable = "HEARSAY_SETTINGS"

// Path returns where the settings file is.
func Path() (string, error) {
	if path := os.Getenv(PathVariable); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("set %s to the path of the settings file", PathVariable)
	}
	return filepath.Join(dir, "Hearsay", "settings.json"), nil
}

// The entries are how the file writes a Server and a Translator.
type serverEntry struct {
	URL       string `json:"url"`
	TokenFile string `json:"token_file"`
	TokenEnv  string `json:"token_env"`
}

type translatorEntry struct {
	serverEntry
	Kind         string         `json:"kind"`
	Model        string         `json:"model"`
	Extra        map[string]any `json:"extra"`
	SkipThinking bool           `json:"skip_thinking"`
	KeySHA256    string         `json:"key_sha256"`
}

// Load reads the settings file at path and every token it names. The error
// lists everything that needs fixing.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Settings{}, fmt.Errorf("there is no settings file at %s: copy settings.example.json there and fill it in", path)
	}
	if err != nil {
		return Settings{}, fmt.Errorf("the settings file can't be read: %w", err)
	}
	s, err := parse(data, filepath.Dir(path))
	if err != nil {
		return Settings{}, fmt.Errorf("fix the settings file %s:\n%w", path, err)
	}
	return s, nil
}

// parse reads settings whose relative token files are in dir.
func parse(data []byte, dir string) (Settings, error) {
	var syntax *json.SyntaxError
	if err := json.Unmarshal(data, new(any)); errors.As(err, &syntax) {
		line := 1 + bytes.Count(data[:min(int(syntax.Offset), len(data))], []byte("\n"))
		return Settings{}, fmt.Errorf("it is not valid JSON at or just before line %d", line)
	}
	var file struct {
		Earshot    []json.RawMessage `json:"earshot"`
		Mouthpiece []json.RawMessage `json:"mouthpiece"`
		Translator []json.RawMessage `json:"translator"`
	}
	if err := decode(data, &file); err != nil {
		return Settings{}, fmt.Errorf("%w; it needs only the lists earshot, mouthpiece and translator", err)
	}
	var s Settings
	var wrong []error
	for _, kind := range []struct {
		name    string
		entries []json.RawMessage
		add     func(json.RawMessage) error
	}{
		{"earshot", file.Earshot, func(raw json.RawMessage) error {
			server, err := speech(raw, dir)
			s.Earshot = append(s.Earshot, server)
			return err
		}},
		{"mouthpiece", file.Mouthpiece, func(raw json.RawMessage) error {
			server, err := speech(raw, dir)
			s.Mouthpiece = append(s.Mouthpiece, server)
			return err
		}},
		{"translator", file.Translator, func(raw json.RawMessage) error {
			t, err := translator(raw, dir)
			s.Translator = append(s.Translator, t)
			return err
		}},
	} {
		if len(kind.entries) == 0 {
			wrong = append(wrong, fmt.Errorf("%s: add at least one server", kind.name))
		}
		for i, raw := range kind.entries {
			if err := kind.add(raw); err != nil {
				wrong = append(wrong, fmt.Errorf("%s server %d: %w", kind.name, i+1, err))
			}
		}
	}
	runners := 0
	for _, t := range s.Translator {
		if t.Kind == Runner {
			runners++
		}
	}
	if runners > 1 {
		wrong = append(wrong, errors.New("translator: there can be only one runner"))
	}
	if len(wrong) > 0 {
		return Settings{}, errors.Join(wrong...)
	}
	return s, nil
}

func speech(raw json.RawMessage, dir string) (Server, error) {
	var e serverEntry
	if err := decode(raw, &e); err != nil {
		return Server{}, fmt.Errorf("%w; it can have url, and token_file or token_env", err)
	}
	if e.TokenFile == "" && e.TokenEnv == "" {
		return Server{}, errors.New("add token_file, with the path of the file that holds the token")
	}
	return e.server(dir)
}

func translator(raw json.RawMessage, dir string) (Translator, error) {
	var e translatorEntry
	if err := decode(raw, &e); err != nil {
		return Translator{}, fmt.Errorf("%w; it can have kind, url, token_file or token_env, model, extra and skip_thinking, or kind and key_sha256 for a runner", err)
	}
	if e.Kind == Runner {
		return e.runner()
	}
	if e.KeySHA256 != "" {
		return Translator{}, errors.New("key_sha256 is only for the kind runner")
	}
	if err := e.checkKind(); err != nil {
		return Translator{}, err
	}
	if e.Model == "" {
		return Translator{}, errors.New("add model, with the name of the model")
	}
	// Hearsay sets these itself, and the model must never get tools.
	for _, field := range []string{"model", "messages", "prompt", "stream", "tools", "functions"} {
		if _, ok := e.Extra[field]; ok {
			return Translator{}, fmt.Errorf("extra can't have %s", field)
		}
	}
	server, err := e.server(dir)
	return Translator{Kind: e.Kind, Server: server, Model: e.Model, Extra: e.Extra, SkipThinking: e.SkipThinking}, err
}

func (e translatorEntry) runner() (Translator, error) {
	t := Translator{Kind: Runner}
	if e.URL+e.TokenFile+e.TokenEnv+e.Model != "" || e.Extra != nil || e.SkipThinking {
		return t, errors.New("a runner has only kind and key_sha256: its models are in the settings of its own computer")
	}
	hash, err := hex.DecodeString(e.KeySHA256)
	if err != nil || len(hash) != sha256.Size {
		return t, errors.New("key_sha256 must be the 64 digits that hearsay runner key prints on the runner's computer")
	}
	copy(t.RunnerKey[:], hash)
	return t, nil
}

func (e translatorEntry) checkKind() error {
	switch e.Kind {
	case "":
		return nil
	case Anthropic:
	default:
		return errors.New("kind can only be anthropic or runner; leave it out for an OpenAI-compatible server")
	}
	if e.TokenFile == "" && e.TokenEnv == "" {
		return errors.New("add token_file or token_env: this kind needs an API key")
	}
	if e.SkipThinking {
		return errors.New("skip_thinking doesn't work with this kind")
	}
	for _, field := range []string{"system", "tool_choice", "mcp_servers"} {
		if _, ok := e.Extra[field]; ok {
			return fmt.Errorf("extra can't have %s", field)
		}
	}
	return nil
}

func (e serverEntry) server(dir string) (Server, error) {
	if err := checkURL(e.URL); err != nil {
		return Server{}, err
	}
	var token Token
	var err error
	switch {
	case e.TokenFile != "" && e.TokenEnv != "":
		err = errors.New("use token_file or token_env, not both")
	case e.TokenEnv != "":
		token, err = envToken(e.TokenEnv)
	case e.TokenFile != "":
		path := e.TokenFile
		if rest, ok := strings.CutPrefix(path, "~/"); ok {
			home, err := os.UserHomeDir()
			if err != nil {
				return Server{}, errors.New("token_file can't start with ~ here: write the whole path")
			}
			path = filepath.Join(home, rest)
		} else if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		token, err = readToken(path)
	}
	if err != nil {
		return Server{}, err
	}
	return Server{URL: strings.TrimRight(e.URL, "/"), Token: token}, nil
}

// decode reads JSON and refuses names it doesn't know. Its errors repeat
// nothing from the file.
func decode(data []byte, to any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	err := d.Decode(to)
	var kind *json.UnmarshalTypeError
	switch {
	case err == nil || err == io.EOF:
		return err
	case errors.As(err, &kind) && kind.Field != "":
		return fmt.Errorf("%s has the wrong kind of value", kind.Field)
	case errors.As(err, &kind):
		return errors.New("a value is of the wrong kind")
	}
	return errors.New("there is a name Hearsay doesn't know")
}

// tailnet is the range of Tailscale's IPv4 addresses. Its IPv6 ones are in a
// private range.
var tailnet = netip.MustParsePrefix("100.64.0.0/10")

func checkURL(address string) error {
	if address == "" {
		return errors.New("add url, such as http://127.0.0.1:8090")
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" {
		return errors.New("url must look like http://127.0.0.1:8090 or https://speech.example.com")
	}
	if u.User != nil || strings.ContainsAny(address, "?#") {
		return errors.New("url can't have a user name, a password, a ? or a #")
	}
	if u.Scheme == "http" && !encryptedOrNear(u.Hostname()) {
		return errors.New("url must start with https://. Without it, other people could read the token and what is said. " +
			"http:// is only for localhost, a private network address such as 192.168.1.5, or a Tailscale name ending in .ts.net")
	}
	return nil
}

// encryptedOrNear reports whether plain HTTP to host stays on this computer,
// on a private network, or in Tailscale, which encrypts it. Other names are
// refused: anyone could answer to them, and they can lead anywhere.
func encryptedOrNear(host string) bool {
	host = strings.ToLower(host)
	if host == "localhost" || strings.HasSuffix(host, ".ts.net") {
		return true
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || tailnet.Contains(ip)
}
