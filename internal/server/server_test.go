package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
	"github.com/brennanMKE/Hearsay/internal/turn"
	"github.com/brennanMKE/Hearsay/web"
)

// fake is an interpreter that does what each test says.
type fake struct {
	languages func(context.Context) (map[string][]string, error)
	listen    func(context.Context, []byte, string) (speech.Heard, error)
	translate func(context.Context, translate.Request) (translate.Result, error)
	speak     func(context.Context, string, string, string) (speech.Spoken, error)
}

func (f *fake) Languages(ctx context.Context) (map[string][]string, error) { return f.languages(ctx) }
func (f *fake) Listen(ctx context.Context, b []byte, l string) (speech.Heard, error) {
	return f.listen(ctx, b, l)
}
func (f *fake) Translate(ctx context.Context, r translate.Request) (translate.Result, error) {
	return f.translate(ctx, r)
}
func (f *fake) SpeakPiece(ctx context.Context, p, l, v string) (speech.Spoken, error) {
	return f.speak(ctx, p, l, v)
}

func handler(t *testing.T, i Interpreter) http.Handler {
	t.Helper()
	h, err := New(Config{Interpreter: i, Files: web.Files, Hosts: []string{"Hearsay.example.com"}, Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// request is one that the page itself could send.
func request(method, path, contentType, body string) *http.Request {
	r := httptest.NewRequest(method, "https://hearsay.example.com"+path, strings.NewReader(body))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if method == "POST" {
		r.Header.Set("Origin", "https://hearsay.example.com")
		r.Header.Set("Content-Type", contentType)
	}
	return r
}

func do(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func want(t *testing.T, w *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if w.Code != status || w.Body.String() != body {
		t.Errorf("got %d %s\nwant %d %s", w.Code, w.Body, status, body)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("the answer may be stored")
	}
}

func wantCode(t *testing.T, w *httptest.ResponseRecorder, status int, c code) {
	t.Helper()
	want(t, w, status, `{"error":{"code":"`+string(c)+`"}}`)
}

const (
	wav  = "audio/wav"
	asJS = "application/json"
)

func TestLanguagesSayWhetherThereIsAVoice(t *testing.T) {
	f := &fake{languages: func(context.Context) (map[string][]string, error) {
		return map[string][]string{"en": {"male", "female"}, "ko": {"female"}, "ja": {"female"}}, nil
	}}
	h := handler(t, f)
	var got struct {
		Languages []struct {
			Code   string
			Voices []string
		}
		VoicesKnown bool `json:"voices_known"`
	}
	read := func() {
		t.Helper()
		w := do(h, request("GET", "/api/languages", "", ""))
		if err := json.Unmarshal(w.Body.Bytes(), &got); w.Code != 200 || err != nil {
			t.Fatal(w.Code, err)
		}
		if len(got.Languages) != len(translate.Languages) {
			t.Errorf("%d languages", len(got.Languages))
		}
		if strings.Contains(w.Body.String(), "null") {
			t.Errorf("a list is null: %s", w.Body)
		}
	}
	read()
	if !got.VoicesKnown {
		t.Error("the voices should be known")
	}
	for _, l := range got.Languages {
		if want := map[string]int{"en": 2, "ko": 1}[l.Code]; len(l.Voices) != want {
			t.Errorf("%s has voices %v", l.Code, l.Voices)
		}
	}

	// Without the voice server, people can still read.
	f.languages = func(context.Context) (map[string][]string, error) { return nil, speech.ErrDown }
	read()
	if got.VoicesKnown {
		t.Error("the voices should not be known")
	}
}

func TestListenOutcomes(t *testing.T) {
	for _, c := range []struct {
		name, given string
		heard       speech.Heard
		want        string
	}{
		{"given", "es", speech.Heard{Text: "Hola"}, `{"outcome":"heard","text":"Hola","language":"es"}`},
		{"detected", "", speech.Heard{Text: "Hola", Language: "es"}, `{"outcome":"heard","text":"Hola","language":"es"}`},
		{"other", "", speech.Heard{Text: "Hej", Language: "sv"}, `{"outcome":"other_language","text":"Hej","language":"sv"}`},
		{"nothing", "es", speech.Heard{Nothing: true}, `{"outcome":"nothing_heard"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := handler(t, &fake{listen: func(_ context.Context, b []byte, l string) (speech.Heard, error) {
				if string(b) != "a recording" || l != c.given {
					t.Errorf("got %q in %q", b, l)
				}
				return c.heard, nil
			}})
			want(t, do(h, request("POST", "/api/listen?language="+c.given, "audio/webm;codecs=opus", "a recording")), 200, c.want)
		})
	}
}

func TestTranslateCarriesWarningsAndPieces(t *testing.T) {
	var asked translate.Request
	h := handler(t, &fake{translate: func(_ context.Context, r translate.Request) (translate.Result, error) {
		asked = r
		return translate.Result{Text: "The first train leaves in the morning. The second one leaves at night.", MissingTimes: []string{"8:45"}, MissingAmounts: []string{"15,000"}, Reasoned: true}, nil
	}})
	w := do(h, request("POST", "/api/translate", asJS, `{"text":"Hola","from":"es","to":"en","earlier":[{"text":"a","translation":"b"}]}`))
	want(t, w, 200, `{"outcome":"translated","translation":"The first train leaves in the morning. The second one leaves at night.",`+
		`"pieces":["The first train leaves in the morning.","The second one leaves at night."],"missing_times":["8:45"],"missing_amounts":["15,000"],"reasoned":true}`)
	if asked.Text != "Hola" || asked.From != "es" || asked.To != "en" || !slices.Equal(asked.Earlier, []translate.Turn{{Text: "a", Translation: "b"}}) {
		t.Errorf("asked %+v", asked)
	}
}

func TestSpeakAnswersWithSound(t *testing.T) {
	var spoken speech.Spoken
	h := handler(t, &fake{speak: func(_ context.Context, p, l, v string) (speech.Spoken, error) {
		if p != "Hello." || l != "en" || v != "male" {
			t.Errorf("asked for %q, %q, %q", p, l, v)
		}
		return spoken, nil
	}})
	r := func() *http.Request {
		return request("POST", "/api/speak", asJS, `{"text":"Hello.","language":"en","voice":"male"}`)
	}
	spoken = speech.Spoken{Sound: []byte("ID3 clip"), Type: "audio/mpeg"}
	w := do(h, r())
	want(t, w, 200, "ID3 clip")
	if w.Header().Get("Content-Type") != "audio/mpeg" {
		t.Error("the type is wrong")
	}
	spoken = speech.Spoken{NoVoice: true}
	want(t, do(h, r()), 200, `{"outcome":"no_voice"}`)
	spoken = speech.Spoken{Nothing: true}
	want(t, do(h, r()), 200, `{"outcome":"nothing_to_say"}`)
}

func TestFailuresHaveCodes(t *testing.T) {
	for _, c := range []struct {
		err    error
		status int
		code   code
	}{
		{&turn.Error{Step: turn.Listening, Err: turn.ErrSlow}, 504, slow},
		{&turn.Error{Step: turn.Listening, Err: speech.ErrBusy}, 503, busy},
		{speech.ErrDown, 503, down},
		{speech.ErrRefused, 503, down},
		{&speech.Rejected{Status: 415}, 415, unsupportedMedia},
		{&speech.Rejected{Status: 413}, 413, tooLarge},
		{&speech.Rejected{Status: 400}, 400, badRequest},
		{errors.Join(translate.ErrDown, translate.ErrLanguage), 502, wrongLanguage},
		{errors.Join(translate.ErrRefused, translate.ErrDown), 502, notTranslated},
		{translate.ErrCutOff, 502, notTranslated},
		{&translate.AnswerError{Kind: translate.ErrOverloaded}, 503, busy},
		{&translate.AnswerError{Kind: translate.ErrLimit}, 503, down},
		{translate.ErrKey, 503, down},
		{translate.ErrDown, 503, down},
		{errors.New("something else"), 503, down},
	} {
		h := handler(t, &fake{listen: func(context.Context, []byte, string) (speech.Heard, error) { return speech.Heard{}, c.err }})
		w := do(h, request("POST", "/api/listen?language=es", wav, "x"))
		t.Log(c.err)
		wantCode(t, w, c.status, c.code)
	}
	for _, c := range []code{busy, down, slow, wrongLanguage, notTranslated, badRequest, sameLanguage, tooLarge, unsupportedMedia, forbidden, wrongHost, notFound, internal} {
		if statuses[c] == 0 {
			t.Errorf("%s has no status", c)
		}
	}
}

// Nothing in these reaches the interpreter: the fake would panic.
func TestBadRequestsAreRefused(t *testing.T) {
	h := handler(t, &fake{})
	long := strings.Repeat("я", maxText+1)
	turns := strings.TrimSuffix(strings.Repeat(`{"text":"a","translation":"b"},`, maxEarlier+1), ",")
	for _, c := range []struct {
		name, method, path, kind, body string
		status                         int
		code                           code
	}{
		{"recording too large", "POST", "/api/listen?language=es", wav, strings.Repeat("x", speech.MaxRecording+1), 413, tooLarge},
		{"no recording", "POST", "/api/listen?language=es", wav, "", 400, badRequest},
		{"unknown language", "POST", "/api/listen?language=xx", wav, "x", 400, badRequest},
		{"form", "POST", "/api/listen", "multipart/form-data; boundary=x", "x", 415, unsupportedMedia},
		{"no type", "POST", "/api/listen", "", "x", 415, unsupportedMedia},
		{"JSON as text", "POST", "/api/translate", "text/plain", `{"text":"a","from":"es","to":"en"}`, 415, unsupportedMedia},
		{"not JSON", "POST", "/api/translate", asJS, `{`, 400, badRequest},
		{"two values", "POST", "/api/translate", asJS, `{"text":"a","from":"es","to":"en"} {}`, 400, badRequest},
		{"unknown name", "POST", "/api/translate", asJS, `{"text":"a","from":"es","to":"en","tools":[]}`, 400, badRequest},
		{"no text", "POST", "/api/translate", asJS, `{"text":" ","from":"es","to":"en"}`, 400, badRequest},
		{"same language", "POST", "/api/translate", asJS, `{"text":"a","from":"es","to":"es"}`, 400, sameLanguage},
		{"language", "POST", "/api/translate", asJS, `{"text":"a","from":"es","to":"xx"}`, 400, badRequest},
		{"long text", "POST", "/api/translate", asJS, `{"text":"` + long + `","from":"es","to":"en"}`, 413, tooLarge},
		{"long context", "POST", "/api/translate", asJS, `{"text":"a","from":"es","to":"en","earlier":[{"text":"` + long + `"}]}`, 413, tooLarge},
		{"many turns", "POST", "/api/translate", asJS, `{"text":"a","from":"es","to":"en","earlier":[` + turns + `]}`, 413, tooLarge},
		{"JSON too large", "POST", "/api/translate", asJS, `{"text":"` + strings.Repeat("x", maxJSON) + `"}`, 413, tooLarge},
		{"long piece", "POST", "/api/speak", asJS, `{"text":"` + strings.Repeat("x", speech.MaxText+1) + `","language":"en"}`, 413, tooLarge},
		{"voice", "POST", "/api/speak", asJS, `{"text":"a","language":"en","voice":"robot"}`, 400, badRequest},
		{"method", "GET", "/api/listen", "", "", 404, notFound},
		{"asking first", "OPTIONS", "/api/listen", "", "", 404, notFound},
		{"path", "GET", "/api/other", "", "", 404, notFound},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := do(h, request(c.method, c.path, c.kind, c.body))
			wantCode(t, w, c.status, c.code)
			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Error("another website is let in")
			}
		})
	}
}

func TestOnlyThePageItselfMayAsk(t *testing.T) {
	h := handler(t, &fake{languages: func(context.Context) (map[string][]string, error) { return nil, nil }})
	for _, c := range []struct {
		name, host, origin, site string
		want                     int
	}{
		{"page", "hearsay.example.com", "https://hearsay.example.com", "same-origin", 200},
		{"page with port", "hearsay.example.com:443", "https://hearsay.example.com", "", 200},
		{"capitals", "HEARSAY.example.com", "https://hearsay.example.com", "", 200},
		{"this computer", "localhost:8790", "http://localhost:8790", "same-origin", 200},
		{"this computer, IPv6", "[::1]:8790", "http://[::1]:8790", "same-origin", 200},
		{"no browser", "127.0.0.1:8790", "", "", 200},
		{"other website", "hearsay.example.com", "https://evil.example", "cross-site", 403},
		{"other website, old browser", "hearsay.example.com", "https://evil.example", "", 403},
		{"other website, no origin", "hearsay.example.com", "", "cross-site", 403},
		{"neighbor", "hearsay.example.com", "", "same-site", 403},
		{"other local port", "localhost:8790", "http://localhost:3000", "", 403},
		{"not encrypted", "hearsay.example.com", "http://hearsay.example.com", "", 403},
		{"sandbox", "hearsay.example.com", "null", "", 403},
		{"rebound name", "evil.example", "https://evil.example", "same-origin", 421},
		{"other port", "hearsay.example.com:8443", "", "", 421},
		{"looks local", "localhost.evil.example", "", "", 421},
		{"looks like an address", "127.0.0.1.evil.example:8790", "", "", 421},
		{"no host", "", "", "", 421},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/api/languages", nil)
			r.Host = c.host
			if c.origin != "" {
				r.Header.Set("Origin", c.origin)
			}
			if c.site != "" {
				r.Header.Set("Sec-Fetch-Site", c.site)
			}
			if w := do(h, r); w.Code != c.want {
				t.Errorf("got %d, want %d", w.Code, c.want)
			}
		})
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "evil.example"
	wantCode(t, do(h, r), 421, wrongHost)
}

func TestWrongHostInTheConfiguration(t *testing.T) {
	for _, host := range []string{"", "https://hearsay.example.com", "hearsay.example.com/", "*.example.com", "a@b"} {
		if _, err := New(Config{Hosts: []string{host}}); err == nil {
			t.Errorf("%q was accepted", host)
		}
	}
}

func TestFilesOfThePage(t *testing.T) {
	h, err := New(Config{Log: slog.New(slog.DiscardHandler), Files: fstest.MapFS{
		"index.html":           {Data: []byte("page")},
		"web.go":               {Data: []byte("code")},
		".hidden.html":         {Data: []byte("hidden")},
		"soundtest/index.html": {Data: []byte("test page")},
		"soundtest/a.mjs":      {Data: []byte("script")},
		"empty/a.css":          {Data: []byte("style")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		return do(h, httptest.NewRequest("GET", "http://localhost"+path, nil))
	}
	for path, c := range map[string][2]string{
		"/":                {"page", "text/html; charset=utf-8"},
		"/soundtest/":      {"test page", "text/html; charset=utf-8"},
		"/soundtest/a.mjs": {"script", "text/javascript; charset=utf-8"},
		"/empty/a.css":     {"style", "text/css; charset=utf-8"},
	} {
		w := get(path)
		if w.Code != 200 || w.Body.String() != c[0] || w.Header().Get("Content-Type") != c[1] {
			t.Errorf("%s: %d %q %s", path, w.Code, w.Body, w.Header().Get("Content-Type"))
		}
		csp := w.Header().Get("Content-Security-Policy")
		if !strings.HasPrefix(csp, "default-src 'none'") || strings.Contains(csp, "unsafe") {
			t.Errorf("%s: the policy is %q", path, csp)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Permissions-Policy"), "microphone=(self)") {
			t.Errorf("%s: a header is missing", path)
		}
	}
	if w := get("/soundtest"); w.Code != 307 || w.Header().Get("Location") != "./soundtest/" {
		t.Errorf("/soundtest: %d %q", w.Code, w.Header().Get("Location"))
	}
	for _, path := range []string{"/web.go", "/.hidden.html", "/empty/", "/empty", "/none.html"} {
		wantCode(t, get(path), 404, notFound)
	}
}

func TestThePageIsInTheProgram(t *testing.T) {
	if _, err := fs.Stat(web.Files, "index.html"); err != nil {
		t.Error(err)
	}
}

func TestTooManyAtOnceIsBusy(t *testing.T) {
	started, finish := make(chan struct{}), make(chan struct{})
	h := handler(t, &fake{listen: func(context.Context, []byte, string) (speech.Heard, error) {
		started <- struct{}{}
		<-finish
		return speech.Heard{Nothing: true}, nil
	}})
	listen := func() *httptest.ResponseRecorder { return do(h, request("POST", "/api/listen?language=es", wav, "x")) }
	answers := make(chan int, maxAtOnce)
	for range maxAtOnce {
		go func() { answers <- listen().Code }()
	}
	for range maxAtOnce {
		<-started
	}
	wantCode(t, listen(), 503, busy)
	want(t, do(h, request("GET", "/healthz", "", "")), 200, `{"ok":true}`)
	close(finish)
	for range maxAtOnce {
		if status := <-answers; status != 200 {
			t.Errorf("got %d", status)
		}
	}
}

// serve runs a handler as the program does, but on any free port.
func serve(t *testing.T, h http.Handler, change func(*http.Server)) string {
	t.Helper()
	s := httptest.NewUnstartedServer(nil)
	s.Config = HTTPServer("", h, slog.New(slog.DiscardHandler))
	if change != nil {
		change(s.Config)
	}
	s.Start()
	t.Cleanup(s.Close)
	return s.URL
}

func TestTimeLimitForUploads(t *testing.T) {
	const limit = 200 * time.Millisecond
	url := serve(t, handler(t, &fake{listen: func(ctx context.Context, _ []byte, _ string) (speech.Heard, error) {
		select {
		case <-ctx.Done():
			return speech.Heard{}, ctx.Err()
		case <-time.After(3 * limit):
			return speech.Heard{Nothing: true}, nil
		}
	}}), func(s *http.Server) { s.ReadTimeout = limit })

	// A step may take longer than an upload may.
	res, err := http.Post(url+"/api/listen?language=es", wav, strings.NewReader("x"))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Errorf("a slow step got %d", res.StatusCode)
	}

	// An upload that never ends is cut off. Go's own client would wait for the
	// end of it, so this writes to the connection itself.
	address := strings.TrimPrefix(url, "http://")
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	_, _ = io.WriteString(conn, "POST /api/listen?language=es HTTP/1.1\r\nHost: "+address+"\r\nContent-Type: audio/wav\r\nContent-Length: 100\r\n\r\nx")
	data, err := io.ReadAll(conn)
	if err != nil || !bytes.HasPrefix(data, []byte("HTTP/1.1 504")) || !bytes.HasSuffix(data, []byte(`{"error":{"code":"slow"}}`)) {
		t.Errorf("an endless upload got %s, %v", data, err)
	}
}
