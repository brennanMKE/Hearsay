package signin_test

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Kolonnade/Portiko/protocol"
	"github.com/Kolonnade/Portiko/rp/session"
	"github.com/Kolonnade/Portiko/verify/verifytest"

	"github.com/brennanMKE/Hearsay/internal/server"
	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/web"
)

// What must never be logged.
const (
	owner    = "usr_MARKEROWNER"
	stranger = "usr_MARKERSTRANGER"
	client   = "hearsay"
	secret   = "MARKERSECRET"
	email    = "MARKEREMAIL@example.com"
	private  = email + " MARKERNAME"
)

// provider stands in for Portiko's accounts server. Like that, it signs with
// ES256, and it refuses a sign-in without PKCE.
type provider struct {
	t      *testing.T
	server *httptest.Server
	signer *verifytest.Provider

	mu      sync.Mutex
	account string // who signs in
	nonce   string // if set, sent in place of the right one
	broken  bool   // every token request fails, and says too much
	codes   map[string]url.Values
	ended   []string // hints of the sessions that were ended
}

func newProvider(t *testing.T) *provider {
	p := &provider{t: t, signer: verifytest.NewProvider(t), account: owner, codes: map[string]url.Values{}}
	p.server = httptest.NewTLSServer(http.HandlerFunc(p.serve))
	t.Cleanup(p.server.Close)
	return p
}

func (p *provider) set(change func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	change()
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (p *provider) serve(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	issuer := p.server.URL
	_ = r.ParseForm()
	switch r.URL.Path {
	case "/.well-known/openid-configuration":
		reply(w, map[string]any{
			"issuer": issuer, "authorization_endpoint": issuer + "/authorize", "token_endpoint": issuer + "/token",
			"jwks_uri": issuer + "/jwks", "end_session_endpoint": issuer + "/end",
			"id_token_signing_alg_values_supported": []string{protocol.SigningAlg},
		})
	case protocol.WellKnownPath:
		v := protocol.VersionMax.String()
		reply(w, protocol.Configuration{Protocol: protocol.Name, Issuer: issuer, VersionsSupported: []string{v}, VersionMinimum: v, VersionPreferred: v})
	case "/jwks":
		res, err := http.Get(p.signer.JWKSURL())
		if err != nil {
			p.t.Error(err)
			return
		}
		defer res.Body.Close()
		_, _ = io.Copy(w, res.Body)
	case "/authorize":
		q := r.URL.Query()
		if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("nonce") == "" || q.Get("state") == "" {
			p.t.Errorf("a sign-in without PKCE, nonce or state: %v", q)
		}
		code := rand.Text()
		q.Set("account", p.account)
		p.codes[code] = q
		http.Redirect(w, r, q.Get("redirect_uri")+"?"+url.Values{"code": {code}, "state": {q.Get("state")}}.Encode(), http.StatusFound)
	case "/token":
		id, given, _ := r.BasicAuth()
		if id == "" {
			id, given = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
		}
		if p.broken || id != client || given != secret {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"`+private+" "+p.account+`"}`)
			return
		}
		account, nonce := p.account, ""
		if r.PostForm.Get("grant_type") == "authorization_code" {
			q := p.codes[r.PostForm.Get("code")]
			delete(p.codes, r.PostForm.Get("code"))
			sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
			if q == nil || q.Get("code_challenge") != base64.RawURLEncoding.EncodeToString(sum[:]) {
				http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
				return
			}
			account, nonce = q.Get("account"), q.Get("nonce")
		}
		if p.nonce != "" {
			nonce = p.nonce
		}
		now := time.Now()
		reply(w, map[string]any{
			"token_type": "Bearer", "expires_in": 900, "refresh_token": "MARKERREFRESH" + rand.Text(),
			"access_token": p.signer.AccessToken(p.t, account, func(c map[string]any) {
				c["iss"], c["aud"], c["client_id"], c["email"], c["name"] = issuer, []any{client}, client, email, private
			}),
			"id_token": p.signer.Sign(p.t, "JWT", verifytest.KeyID, map[string]any{
				"iss": issuer, "sub": account, "aud": []any{client}, "azp": client, "nonce": nonce,
				"iat": now.Unix(), "auth_time": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "email": private,
			}),
		})
	case "/end":
		p.ended = append(p.ended, r.Form.Get("id_token_hint"))
		if p.broken {
			http.Error(w, private+" "+p.account, http.StatusInternalServerError)
		}
	default:
		http.NotFound(w, r)
	}
}

// hearsay is a running server whose sign-in goes to the provider.
type hearsay struct {
	t     *testing.T
	url   string
	guard *signin.Guard
	file  string // with the accounts
}

// people writes an accounts file with these accounts. The owner is one.
func people(t *testing.T, accounts ...string) (file string) {
	t.Helper()
	list := []any{}
	for _, id := range accounts {
		role := "member"
		if id == owner {
			role = "owner"
		}
		list = append(list, map[string]any{"id": id, "role": role, "added": time.Now()})
	}
	content, err := json.Marshal(map[string]any{"version": 1, "accounts": list, "links": []any{}})
	if err != nil {
		t.Fatal(err)
	}
	file = filepath.Join(t.TempDir(), "accounts.json")
	if err := os.WriteFile(file, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// start runs Hearsay with this accounts file. A nil store is a new one.
func start(t *testing.T, p *provider, file string, store session.Store) *hearsay {
	t.Helper()
	s := httptest.NewUnstartedServer(nil)
	base := "https://" + s.Listener.Addr().String()
	variables := map[string]string{
		"PORTIKO_ISSUER": p.server.URL, "PORTIKO_CLIENT_ID": client, "PORTIKO_CLIENT_SECRET": secret,
		"PORTIKO_CRYPTO_KEY": cryptoKey, "BASE_URL": base, "HEARSAY_ACCOUNTS": file,
	}
	// With a database for tests, every test uses it.
	if database := os.Getenv(testDatabase); database != "" {
		variables["DATABASE_URL"], variables["SESSION_KEY"] = database, sessionKey
	}
	environment(t, variables)
	config, err := signin.FromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	guard, err := signin.New(config, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(guard.Close)
	guard.Trust(p.server.Client().Transport)
	if store != nil {
		guard.SetStore(store)
	}
	h, err := server.New(server.Config{Interpreter: words{}, Files: web.Files, Hosts: []string{config.Host()}, SignIn: guard, Log: slog.Default()})
	if err != nil {
		t.Fatal(err)
	}
	s.Config = server.HTTPServer("", h, slog.Default())
	s.StartTLS()
	t.Cleanup(s.Close)
	return &hearsay{t, base, guard, file}
}

// ready also reaches the provider.
func ready(t *testing.T, p *provider, file string, store session.Store) *hearsay {
	t.Helper()
	h := start(t, p, file, store)
	h.guard.Start(t.Context())
	b := h.browser(p)
	for range 200 {
		if status, _, _ := b.get("/auth/sign-in"); status == 200 {
			return h
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("sign-in did not become ready")
	return nil
}
