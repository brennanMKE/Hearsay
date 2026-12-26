package signin_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Kolonnade/Portiko/rp/session"

	"github.com/brennanMKE/Hearsay/internal/signin"
)

const (
	testDatabase = "HEARSAY_TEST_DATABASE_URL" // an empty database that tests may change
	sessionKey   = "ffeeddccbbaa99887766554433221100ffeeddccbbaa99887766554433221100"
)

func TestSignInsOutliveARestart(t *testing.T) {
	address := os.Getenv(testDatabase)
	if address == "" {
		t.Skipf("%s is not set", testDatabase)
	}
	catchLogs(t)
	p := newProvider(t)
	file := people(t, owner, stranger)
	first := ready(t, p, file, nil)
	b := first.browser(p)
	b.signIn("/auth/login")
	b.wantAPI(200, "")
	var id string
	for _, c := range b.cookies() {
		if c.Name == session.CookieName {
			id = c.Value
		}
	}
	first.guard.Close()

	second := ready(t, p, file, nil)
	again := second.browser(p)
	again.setCookies(b.cookies())
	again.wantAPI(200, "")

	// Nothing in the table says who it is or could be used to get in.
	db, err := pgx.Connect(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(t.Context())
	var row string
	if err := db.QueryRow(t.Context(), `SELECT string_agg(s::text || encode(sealed, 'escape'), ' ') FROM portiko_rp_sessions s`).Scan(&row); err != nil {
		t.Fatal(err)
	}
	for _, private := range []string{id, email, "MARKERREFRESH", "MARKERNAME"} {
		if private == "" || strings.Contains(row, private) {
			t.Errorf("the database shows %q", private)
		}
	}

	// Signing out still ends it.
	again.do("POST", "/auth/logout", "", "")
	again.setCookies(b.cookies())
	again.wantAPI(401, "sign_in")

	// A database that is gone is not the person's fault.
	again.signIn("/auth/login")
	again.wantAPI(200, "")
	second.guard.Close()
	again.wantAPI(503, "down")
	if status, _, body := again.get("/"); status != 503 || !strings.Contains(body, "working right now") {
		t.Errorf("without a database the page got %d", status)
	}
	stranger := second.browser(p)
	stranger.wantAPI(401, "sign_in")
}

func TestNobodyGetsInBeforeTheDatabaseAnswers(t *testing.T) {
	logs := catchLogs(t)
	t.Setenv(testDatabase, "postgres://hearsay:MARKERPASSWORD@127.0.0.1:1/hearsay")
	p := newProvider(t)
	h := start(t, p, people(t, owner), nil)
	h.guard.Start(t.Context())
	h.browser(p).wantAPI(503, "down")
	for range 200 {
		if strings.Contains(logs.String(), "the database for sign-ins") {
			return
		}
		h.browser(p).wantAPI(503, "down")
	}
	t.Error("the log doesn't say why")
}

func TestDatabaseConfiguration(t *testing.T) {
	for _, c := range []struct {
		address, key string
		wrong        []string
	}{
		{"", "", nil},
		{"postgres://hearsay:MARKER@localhost/hearsay", sessionKey, nil},
		{"postgres://hearsay:MARKER@localhost/hearsay", "", []string{"SESSION_KEY"}},
		{"postgres://hearsay:MARKER@localhost/hearsay", sessionKey + "00", []string{"SESSION_KEY"}},
		{"", sessionKey, []string{"DATABASE_URL"}},
		{"postgres://hearsay:MARKER@localhost:x/hearsay", "MARKER", []string{"DATABASE_URL", "SESSION_KEY"}},
	} {
		values := complete()
		values["DATABASE_URL"], values["SESSION_KEY"] = c.address, c.key
		environment(t, values)
		config, err := signin.FromEnv(true)
		if len(c.wrong) == 0 {
			if err != nil || config.KeepsSignIns() != (c.address != "") {
				t.Errorf("%q: got %v", c.address, err)
			} else if strings.Contains(fmt.Sprintf("%v", config), "MARKER@") {
				t.Error("printing shows the password")
			}
			continue
		}
		if err == nil || strings.Contains(err.Error(), "MARKER") {
			t.Errorf("%q, %q: got %v", c.address, c.key, err)
			continue
		}
		for _, name := range c.wrong {
			if !strings.Contains(err.Error(), name+" must") {
				t.Errorf("%v does not name %s", err, name)
			}
		}
	}
	// They don't turn sign-in on: other programs use these names too.
	environment(t, map[string]string{"DATABASE_URL": "postgres://localhost/other"})
	if c, err := signin.FromEnv(false); c != nil || err != nil {
		t.Errorf("a database alone: got %v, %v", c, err)
	}
}
