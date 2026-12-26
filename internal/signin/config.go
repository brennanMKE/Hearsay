package signin

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/Kolonnade/Portiko/protocol"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

// The environment variables. Sign-in is on if any of them is set, even to
// nothing, so that a half-filled configuration never runs without it.
const (
	issuerVariable   = "PORTIKO_ISSUER"
	clientVariable   = "PORTIKO_CLIENT_ID"
	secretVariable   = "PORTIKO_CLIENT_SECRET"
	keyVariable      = "PORTIKO_CRYPTO_KEY"
	baseVariable     = "BASE_URL"
	accountsVariable = "HEARSAY_ALLOWED_ACCOUNTS"
)

var variables = []string{issuerVariable, clientVariable, secretVariable, keyVariable, baseVariable, accountsVariable}

// Config is a complete and checked configuration.
type Config struct {
	Issuer   string // such as https://accounts.example.com
	BaseURL  string // such as https://hearsay.example.com, with nothing after it
	ClientID string
	secret   settings.Token
	key      settings.Token  // the bytes, not the hexadecimal digits
	allowed  map[string]bool // account IDs
}

// FromEnv reads the configuration. It returns nil if sign-in is off, which is
// an error if it is required. Errors name variables and never repeat a value.
func FromEnv(required bool) (*Config, error) {
	values := map[string]string{}
	for _, name := range variables {
		if value, ok := os.LookupEnv(name); ok {
			values[name] = strings.TrimSpace(value)
		}
	}
	if len(values) == 0 && !required {
		return nil, nil
	}
	var wrong []error
	for _, name := range variables {
		// The list may be empty, which means nobody. Forgetting it is an error.
		if value, ok := values[name]; !ok || value == "" && name != accountsVariable {
			wrong = append(wrong, fmt.Errorf("%s is missing", name))
		}
	}
	c := &Config{
		Issuer:   strings.TrimRight(values[issuerVariable], "/"),
		BaseURL:  strings.TrimRight(values[baseVariable], "/"),
		ClientID: values[clientVariable],
		secret:   settings.NewToken(values[secretVariable]),
		allowed:  map[string]bool{},
	}
	if c.Issuer != "" && !secure(c.Issuer) {
		wrong = append(wrong, fmt.Errorf("%s must look like https://accounts.example.com", issuerVariable))
	}
	if c.BaseURL != "" && (!secure(c.BaseURL) || strings.Count(c.BaseURL, "/") != 2) {
		wrong = append(wrong, fmt.Errorf("%s must look like https://hearsay.example.com, without a folder", baseVariable))
	}
	if digits := values[keyVariable]; digits != "" {
		key, err := hex.DecodeString(digits) // its error repeats part of the value
		if err != nil || len(key) < 32 {
			wrong = append(wrong, fmt.Errorf("%s must be at least 64 hexadecimal digits, as from openssl rand -hex 32", keyVariable))
		}
		c.key = settings.NewToken(string(key))
	}
	for i, id := range strings.FieldsFunc(values[accountsVariable], func(r rune) bool { return r == ',' || r <= ' ' }) {
		if !accountID(id) {
			wrong = append(wrong, fmt.Errorf("%s: number %d is not an account ID, which starts with %s", accountsVariable, i+1, protocol.SubjectPrefix))
		}
		c.allowed[id] = true
	}
	if len(wrong) > 0 {
		return nil, fmt.Errorf("fix the environment variables for sign-in:\n%w", errors.Join(wrong...))
	}
	return c, nil
}

// Host is the name that people open.
func (c *Config) Host() string { return strings.TrimPrefix(c.BaseURL, "https://") }

// Accounts is how many accounts may use Hearsay.
func (c *Config) Accounts() int { return len(c.allowed) }

func secure(address string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(address, "?#*, ")
}

func accountID(id string) bool {
	rest, ok := strings.CutPrefix(id, protocol.SubjectPrefix)
	return ok && rest != "" && !strings.ContainsFunc(rest, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	})
}
