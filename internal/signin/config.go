package signin

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Kolonnade/Portiko/provider"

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
	accountsVariable = "HEARSAY_ACCOUNTS"

	// These two are only read when sign-in is on. Without them, sign-ins are kept
	// in memory.
	databaseVariable   = "DATABASE_URL"
	sessionKeyVariable = "SESSION_KEY"

	// With a mail server and no issuer, Hearsay keeps the accounts itself, and
	// emails people a code. It then needs the database too.
	mailHostVariable     = "PORTIKO_SMTP_HOST"
	mailPortVariable     = "PORTIKO_SMTP_PORT" // 587 without it
	mailUserVariable     = "PORTIKO_SMTP_USERNAME"
	mailPasswordVariable = "PORTIKO_SMTP_PASSWORD"
	mailFromVariable     = "PORTIKO_EMAIL_FROM"

	// oldVariable was a list of account IDs. It lets nobody in any more, but
	// whoever sets it still wants sign-in.
	oldVariable = "HEARSAY_ALLOWED_ACCOUNTS"
)

var variables = []string{issuerVariable, clientVariable, secretVariable, keyVariable, baseVariable, accountsVariable}

// embeddedVariables are all needed when Hearsay keeps the accounts itself.
var embeddedVariables = []string{mailHostVariable, mailUserVariable, mailPasswordVariable, mailFromVariable, keyVariable, baseVariable, accountsVariable, databaseVariable, sessionKeyVariable}

// Config is a complete and checked configuration.
type Config struct {
	Issuer   string // such as https://accounts.example.com
	BaseURL  string // such as https://hearsay.example.com, with nothing after it
	ClientID string
	Accounts string // the file that says who may use Hearsay
	OldList  bool   // the variable that no longer counts is set
	secret   settings.Token
	key      settings.Token // the bytes, not the hexadecimal digits

	database   *pgxpool.Config // nil keeps sign-ins in memory
	sessionKey settings.Token  // encrypts what is in the database; the bytes
	address    settings.Token  // of the database

	embedded bool // Hearsay runs the provider
	mail     mail
	mailer   provider.Mailer // for tests; nil sends real email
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
	mailHost, mails := os.LookupEnv(mailHostVariable)
	mailHost = strings.TrimSpace(mailHost)
	_, old := os.LookupEnv(oldVariable)
	if len(values) == 0 && !mails && !old && !required {
		return nil, nil
	}
	embedded := mailHost != "" && values[issuerVariable] == ""
	var wrong []error
	needed := variables
	if embedded {
		needed = embeddedVariables
	} else if mails {
		wrong = append(wrong, fmt.Errorf("%s is for keeping the accounts here, and %s for keeping them elsewhere: set one of them", mailHostVariable, issuerVariable))
	}
	for _, name := range needed {
		if strings.TrimSpace(os.Getenv(name)) == "" {
			wrong = append(wrong, fmt.Errorf("%s is missing", name))
		}
	}
	c := &Config{
		Issuer:   strings.TrimRight(values[issuerVariable], "/"),
		BaseURL:  strings.TrimRight(values[baseVariable], "/"),
		ClientID: values[clientVariable],
		Accounts: values[accountsVariable],
		OldList:  old,
		secret:   settings.NewToken(values[secretVariable]),
	}
	if embedded {
		wrong = append(wrong, c.embed(mailHost, values[keyVariable])...)
	}
	if c.Issuer != "" && !secure(c.Issuer) {
		wrong = append(wrong, fmt.Errorf("%s must look like https://accounts.example.com", issuerVariable))
	}
	wrong = append(wrong, c.place()...)
	if digits := values[keyVariable]; digits != "" {
		key, err := hex.DecodeString(digits) // its error repeats part of the value
		if err != nil || len(key) < 32 {
			wrong = append(wrong, fmt.Errorf("%s must be at least 64 hexadecimal digits, as from openssl rand -hex 32", keyVariable))
		}
		c.key = settings.NewToken(string(key))
	}
	wrong = append(wrong, c.keep(strings.TrimSpace(os.Getenv(databaseVariable)), strings.TrimSpace(os.Getenv(sessionKeyVariable)))...)
	if len(wrong) > 0 {
		return nil, fmt.Errorf("fix the environment variables for sign-in:\n%w", errors.Join(wrong...))
	}
	return c, nil
}

// keep reads where sign-ins are kept.
func (c *Config) keep(address, digits string) (wrong []error) {
	if address == "" && digits == "" {
		return nil
	}
	database, err := pgxpool.ParseConfig(address) // its error repeats part of the value
	if address == "" || err != nil {
		wrong = append(wrong, fmt.Errorf("%s must look like postgres://hearsay@localhost/hearsay, because %s is only for a database", databaseVariable, sessionKeyVariable))
	} else {
		database.MaxConns = 8
		database.ConnConfig.ConnectTimeout = 5 * time.Second
		c.database = database
		c.address = settings.NewToken(address)
	}
	key, err := hex.DecodeString(digits)
	if err != nil || len(key) != 32 {
		wrong = append(wrong, fmt.Errorf("%s must be 64 hexadecimal digits, as from openssl rand -hex 32", sessionKeyVariable))
	}
	c.sessionKey = settings.NewToken(string(key))
	return wrong
}

// embed sets up Hearsay's own provider.
func (c *Config) embed(host, digits string) (wrong []error) {
	get := func(name string) string { return strings.TrimSpace(os.Getenv(name)) }
	c.embedded = true
	c.mail = mail{host: host, port: 587, username: get(mailUserVariable), password: get(mailPasswordVariable), from: get(mailFromVariable)}
	if port := get(mailPortVariable); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			wrong = append(wrong, fmt.Errorf("%s must be a port, such as 587", mailPortVariable))
		}
		c.mail.port = n
	}
	if len(digits) != 64 && digits != "" {
		wrong = append(wrong, fmt.Errorf("%s must be exactly 64 hexadecimal digits when the accounts are here", keyVariable))
	}
	if c.BaseURL != "" {
		c.Issuer = c.BaseURL + providerPath
	}
	c.ClientID = "hearsay"
	// Both ends are in this program, so nobody has to choose a secret.
	secret := sha256.Sum256([]byte("hearsay sign-in client\x00" + digits))
	c.secret = settings.NewToken(hex.EncodeToString(secret[:]))
	if address := get(databaseVariable); address != "" {
		if _, _, err := withSchema(address); err != nil {
			wrong = append(wrong, err)
		}
	}
	return wrong
}

// KeepsAccounts reports whether Hearsay keeps the accounts itself.
func (c *Config) KeepsAccounts() bool { return c.embedded }

// KeepsSignIns reports whether sign-ins outlive a restart.
func (c *Config) KeepsSignIns() bool { return c.database != nil }

// place checks the part that the setup-link command needs too.
func (c *Config) place() (wrong []error) {
	if c.BaseURL != "" && (!secure(c.BaseURL) || strings.Count(c.BaseURL, "/") != 2) {
		wrong = append(wrong, fmt.Errorf("%s must look like https://hearsay.example.com, without a folder", baseVariable))
	}
	if c.Accounts != "" && (!filepath.IsAbs(c.Accounts) || strings.HasSuffix(c.Accounts, "/")) {
		wrong = append(wrong, fmt.Errorf("%s must be the whole path of a file, such as /var/lib/hearsay/accounts.json", accountsVariable))
	}
	return wrong
}

// PlaceVariables are the ones that Place needs.
var PlaceVariables = []string{baseVariable, accountsVariable}

// Place returns a configuration with only what people open and where the
// accounts are, for making a setup link.
func Place(variable func(name string) string) (*Config, error) {
	c := &Config{
		BaseURL:  strings.TrimRight(strings.TrimSpace(variable(baseVariable)), "/"),
		Accounts: strings.TrimSpace(variable(accountsVariable)),
	}
	var wrong []error
	for _, name := range PlaceVariables {
		if strings.TrimSpace(variable(name)) == "" {
			wrong = append(wrong, fmt.Errorf("%s is missing", name))
		}
	}
	if wrong = append(wrong, c.place()...); len(wrong) > 0 {
		return nil, errors.Join(wrong...)
	}
	return c, nil
}

// Environment is what Place read, for another program.
func (c *Config) Environment() []string {
	return []string{baseVariable + "=" + c.BaseURL, accountsVariable + "=" + c.Accounts}
}

// SetupAddress is the link that has this code.
func (c *Config) SetupAddress(code string) string { return c.BaseURL + setupPath + code }

func (c *Config) joinAddress(code string) string { return c.BaseURL + joinPath + code }

// Host is the name that people open.
func (c *Config) Host() string { return strings.TrimPrefix(c.BaseURL, "https://") }

func secure(address string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(address, "?#*, ")
}
