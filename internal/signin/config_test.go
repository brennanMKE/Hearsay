package signin_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/brennanMKE/Hearsay/internal/signin"
)

const cryptoKey = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

var names = []string{"PORTIKO_ISSUER", "PORTIKO_CLIENT_ID", "PORTIKO_CLIENT_SECRET", "PORTIKO_CRYPTO_KEY", "BASE_URL", "HEARSAY_ACCOUNTS"}

func complete() map[string]string {
	return map[string]string{
		"PORTIKO_ISSUER": "https://accounts.example.com/", "PORTIKO_CLIENT_ID": "hearsay", "PORTIKO_CLIENT_SECRET": "MARKERSECRET",
		"PORTIKO_CRYPTO_KEY": cryptoKey, "BASE_URL": "https://hearsay.example.com/", "HEARSAY_ACCOUNTS": "/var/lib/hearsay/accounts.json",
	}
}

// environment sets exactly these variables.
func environment(t *testing.T, values map[string]string) {
	t.Helper()
	for _, name := range append([]string{"HEARSAY_ALLOWED_ACCOUNTS", "DATABASE_URL", "SESSION_KEY", "PORTIKO_SMTP_HOST", "PORTIKO_SMTP_PORT", "PORTIKO_SMTP_USERNAME", "PORTIKO_SMTP_PASSWORD", "PORTIKO_EMAIL_FROM"}, names...) {
		t.Setenv(name, "") // so that the old value comes back afterwards
		if value, ok := values[name]; ok {
			os.Setenv(name, value)
		} else {
			os.Unsetenv(name)
		}
	}
}

func TestConfiguration(t *testing.T) {
	environment(t, nil)
	if c, err := signin.FromEnv(false); c != nil || err != nil {
		t.Errorf("nothing set: got %v, %v", c, err)
	}
	_, err := signin.FromEnv(true)
	for _, name := range names {
		if err == nil || !strings.Contains(err.Error(), name+" is missing") {
			t.Errorf("required and nothing set: %v does not name %s", err, name)
		}
	}

	environment(t, complete())
	c, err := signin.FromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	if c.Accounts != "/var/lib/hearsay/accounts.json" || c.OldList || c.Host() != "hearsay.example.com" || c.Issuer != "https://accounts.example.com" {
		t.Errorf("got %s, %s, %s", c.Accounts, c.Host(), c.Issuer)
	}
	if s := fmt.Sprintf("%v %+v %#v", c, *c, c); strings.Contains(s, "MARKER") {
		t.Errorf("printing shows the secret: %s", s)
	}
}

func TestOneMissingVariable(t *testing.T) {
	for _, name := range names {
		for _, how := range []string{"unset", "empty"} {
			values := complete()
			if delete(values, name); how == "empty" {
				values[name] = " "
			}
			environment(t, values)
			c, err := signin.FromEnv(false)
			if err == nil || c != nil || !strings.Contains(err.Error(), name+" is missing") || strings.Count(err.Error(), "\n") != 1 {
				t.Errorf("%s %s: got %v", name, how, err)
			}
		}
	}
	// A template that nobody filled in must not turn sign-in off.
	environment(t, map[string]string{"PORTIKO_ISSUER": ""})
	if _, err := signin.FromEnv(false); err == nil {
		t.Error("one empty variable turned sign-in off")
	}
	// Neither must an old configuration.
	environment(t, nil)
	os.Setenv("HEARSAY_ALLOWED_ACCOUNTS", "usr_one")
	if _, err := signin.FromEnv(false); err == nil || !strings.Contains(err.Error(), "HEARSAY_ACCOUNTS is missing") {
		t.Errorf("the old list alone: got %v", err)
	}
	environment(t, complete())
	os.Setenv("HEARSAY_ALLOWED_ACCOUNTS", "usr_one")
	if c, err := signin.FromEnv(false); err != nil || !c.OldList {
		t.Errorf("the old list too: got %v", err)
	}
}

func TestMalformedVariables(t *testing.T) {
	for name, values := range map[string][]string{
		"PORTIKO_ISSUER":     {"MARKER", "http://MARKER.example.com", "https://MARKER@example.com", "https://example.com?MARKER", "https://"},
		"BASE_URL":           {"MARKER", "http://MARKER.example.com", "https://example.com/MARKER", "https://*.MARKER.com", "https://example.com#MARKER"},
		"PORTIKO_CRYPTO_KEY": {"MARKER" + cryptoKey, cryptoKey[2:], "zz" + cryptoKey},
		"HEARSAY_ACCOUNTS":   {"MARKER", "MARKER/accounts.json", "./MARKER.json", "/MARKER/", "~/MARKER.json"},
	} {
		for _, value := range values {
			set := complete()
			set[name] = value
			environment(t, set)
			c, err := signin.FromEnv(false)
			if err == nil || c != nil || !strings.Contains(err.Error(), name) {
				t.Errorf("%s=%s: got %v", name, value, err)
				continue
			}
			if strings.Contains(err.Error(), "MARKER") || strings.Contains(err.Error(), cryptoKey[2:]) {
				t.Errorf("the error repeats the value: %v", err)
			}
		}
	}
}
