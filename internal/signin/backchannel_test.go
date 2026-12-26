package signin_test

import (
	"crypto/rand"
	"net/url"
	"testing"
	"time"

	"github.com/Kolonnade/Portiko/protocol"
	"github.com/Kolonnade/Portiko/verify/verifytest"
)

// The address is public, so only a token from the provider, made for this and
// for Hearsay, may sign somebody out.
func TestTheProviderSignsSomebodyOut(t *testing.T) {
	catchLogs(t)
	p := newProvider(t)
	h := ready(t, p, people(t, owner, stranger), nil)
	mine, other, caller := h.browser(p), h.browser(p), h.browser(p)
	mine.signIn("/auth/login")
	p.set(func() { p.account = stranger })
	other.signIn("/auth/login")
	mine.wantAPI(200, "")
	other.wantAPI(200, "")

	token := func(signer *verifytest.Provider, kind string, change func(map[string]any)) string {
		now := time.Now()
		claims := map[string]any{
			"iss": p.server.URL, "sub": owner, "aud": []any{client}, "jti": rand.Text(),
			"iat": now.Unix(), "exp": now.Add(2 * time.Minute).Unix(),
			protocol.ClaimEvents: map[string]any{protocol.EventBackchannelLogout: map[string]any{}},
		}
		if change != nil {
			change(claims)
		}
		return signer.Sign(t, kind, verifytest.KeyID, claims)
	}
	send := func(token string) int {
		t.Helper()
		status, _, _ := caller.do("POST", "/auth/backchannel", "application/x-www-form-urlencoded", url.Values{"logout_token": {token}}.Encode())
		return status
	}

	const right = protocol.TypeLogoutToken
	for name, bad := range map[string]string{
		"nothing":            "",
		"not a token":        "MARKERTOKEN",
		"another signer":     token(verifytest.NewProvider(t), right, nil),
		"another issuer":     token(p.signer, right, func(c map[string]any) { c["iss"] = "https://elsewhere.example" }),
		"for another client": token(p.signer, right, func(c map[string]any) { c["aud"] = []any{"another"} }),
		"expired":            token(p.signer, right, func(c map[string]any) { c["exp"] = time.Now().Add(-time.Hour).Unix() }),
		"an ID token":        token(p.signer, "JWT", nil),
		"with a nonce":       token(p.signer, right, func(c map[string]any) { c["nonce"] = "nonce" }),
		"without the event":  token(p.signer, right, func(c map[string]any) { delete(c, protocol.ClaimEvents) }),
	} {
		if status := send(bad); status != 400 {
			t.Errorf("%s: got %d, want 400", name, status)
		}
	}
	mine.wantAPI(200, "")

	if status := send(token(p.signer, right, nil)); status != 200 {
		t.Fatalf("a right token got %d", status)
	}
	mine.wantAPI(401, "sign_in")
	other.wantAPI(200, "") // nobody else
}
