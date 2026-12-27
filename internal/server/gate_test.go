package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/web"
)

// door is a sign-in that says the same about everybody. The account is in a
// header.
type door struct{ state signin.State }

func (d door) Check(_ http.ResponseWriter, r *http.Request) (string, signin.State) {
	return r.Header.Get("Account"), d.state
}
func (d door) Page(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.state != signin.Allowed {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		next(w, r)
	}
}
func (d door) ServeHTTP(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) }

func behind(t *testing.T, s SignIn, logs io.Writer) http.Handler {
	t.Helper()
	f := &fake{languages: func(context.Context) (map[string][]string, error) { return nil, nil }}
	h, err := New(Config{Interpreter: f, Files: web.Files, Hosts: []string{"hearsay.example.com"}, SignIn: s, Log: slog.New(slog.NewTextHandler(logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestTheGateIsAroundEveryStep(t *testing.T) {
	for state, c := range map[signin.State]struct {
		status int
		code   code
	}{
		signin.SignedOut: {401, "sign_in"}, signin.NotAllowed: {403, "not_allowed"}, signin.Unavailable: {503, "down"}, signin.State(99): {503, "down"},
	} {
		h := behind(t, door{state}, io.Discard)
		for _, r := range []*http.Request{
			request("GET", "/api/languages", "", ""),
			request("HEAD", "/api/languages", "", ""),
			request("POST", "/api/listen", wav, "sound"),
			request("POST", "/api/translate", asJS, "{}"),
			request("POST", "/api/speak", asJS, "{}"),
			request("GET", "/api/", "", ""),
			request("GET", "/api/added-later", "", ""),
		} {
			w := do(h, r)
			wantCode(t, w, c.status, c.code)
		}
		// Other ways to write the address.
		for _, path := range []string{"//api/languages", "/x/../api/languages", "/./api/languages", "/%61pi/languages", "/API/languages"} {
			if w := do(h, request("GET", path, "", "")); w.Code == 200 {
				t.Errorf("%s got in", path)
			}
		}
		for path, status := range map[string]int{"/": 418, "/index.html": 418, "/style.css": 200, "/healthz": 200, "/version": 200, "/auth/login": 202} {
			if w := do(h, request("GET", path, "", "")); w.Code != status {
				t.Errorf("%s got %d, want %d", path, w.Code, status)
			}
		}
	}
	if w := do(behind(t, nil, io.Discard), request("GET", "/auth/login", "", "")); w.Code != 404 {
		t.Errorf("without sign-in its addresses got %d", w.Code)
	}
}

func TestLimits(t *testing.T) {
	ask := func(h http.Handler, account string) (int, string) {
		r := request("GET", "/api/languages", "", "")
		r.Header.Set("Account", account)
		w := do(h, r)
		if w.Code == 429 {
			wantCode(t, w, 429, "limit")
		}
		return w.Code, w.Header().Get("Retry-After")
	}
	// use sends requests until one is refused, and returns how many got through.
	use := func(h http.Handler, account string) int {
		for n := range 1000 {
			if status, wait := ask(h, account); status == 429 {
				if wait != "1" {
					t.Errorf("Retry-After is %q", wait)
				}
				return n
			}
		}
		return 1000
	}

	synctest.Test(t, func(t *testing.T) {
		logs := &buffer{}
		h := behind(t, door{signin.Allowed}, logs)
		if n := use(h, "usr_MARKER"); n != 120 {
			t.Errorf("one account could send %d", n)
		}
		if n := use(h, "usr_two"); n != 120 {
			t.Errorf("another account could send %d", n)
		}
		if n := use(h, "usr_three"); n != 0 {
			t.Errorf("everybody together could send %d too many", n)
		}
		time.Sleep(10 * time.Second)
		if n := use(h, "usr_MARKER"); n != 10 {
			t.Errorf("after 10 seconds an account could send %d", n)
		}
		time.Sleep(24 * time.Hour)
		if n := use(h, "usr_MARKER"); n != 120 {
			t.Errorf("after a day an account could send %d", n)
		}
		s := logs.String()
		if strings.Contains(s, "MARKER") {
			t.Error("an account was logged")
		}
		if n := strings.Count(s, "code=limit"); n != 3 {
			t.Errorf("the limit was logged %d times:\n%s", n, s)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		if n := use(behind(t, nil, io.Discard), ""); n != 240 {
			t.Errorf("without sign-in, %d got through", n)
		}
	})
	// An hour of quick turns: 8 requests, every 10 seconds.
	synctest.Test(t, func(t *testing.T) {
		h := behind(t, door{signin.Allowed}, io.Discard)
		for range 360 {
			for range 8 {
				if status, _ := ask(h, "usr_one"); status != 200 {
					t.Fatalf("a conversation got %d", status)
				}
			}
			time.Sleep(10 * time.Second)
		}
	})
	// Strangers can't use up what is there for the others.
	d := &door{signin.SignedOut}
	h := behind(t, d, io.Discard)
	for range 500 {
		ask(h, "")
	}
	d.state = signin.Allowed
	if status, _ := ask(h, "usr_one"); status != 200 {
		t.Errorf("after many strangers, an account got %d", status)
	}
}

func TestOneAccountCannotTakeEverySlot(t *testing.T) {
	started, finish := make(chan struct{}), make(chan struct{})
	f := &fake{listen: func(context.Context, []byte, string) (speech.Heard, error) {
		started <- struct{}{}
		<-finish
		return speech.Heard{Nothing: true}, nil
	}}
	h, err := New(Config{Interpreter: f, Files: web.Files, Hosts: []string{"hearsay.example.com"}, SignIn: door{signin.Allowed}, Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	listen := func(account string) *httptest.ResponseRecorder {
		r := request("POST", "/api/listen?language=es", wav, "x")
		r.Header.Set("Account", account)
		return do(h, r)
	}
	answers := make(chan int, maxAtOnce)
	fill := func(account string) {
		for range maxForOne {
			go func() { answers <- listen(account).Code }()
		}
		for range maxForOne {
			select {
			case <-started:
			case status := <-answers:
				t.Fatalf("%s got %d", account, status)
			}
		}
	}
	fill("usr_one")
	go func() { answers <- listen("usr_one").Code }()
	select {
	case <-started:
		t.Fatal("one account got more than its part")
	case status := <-answers:
		if status != 503 {
			t.Errorf("one too many got %d", status)
		}
	}
	fill("usr_two") // there is room for another account
	close(finish)
	for range 2 * maxForOne {
		if status := <-answers; status != 200 {
			t.Errorf("got %d", status)
		}
	}
	go func() { answers <- listen("usr_one").Code }()
	select {
	case <-started: // the places are free again
		<-answers
	case status := <-answers:
		t.Errorf("afterwards the account got %d", status)
	}
}
