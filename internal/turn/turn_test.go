package turn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

const secret = "made-up-token"

// world is a stand-in for all three servers. Each handler may be replaced.
type world struct {
	listen, translate, speak http.HandlerFunc

	mu       sync.Mutex
	requests []string // "listen", "translate" and "speak", in order
	prompts  []string // the whole body of each translation request
	pieces   []string // what was asked to be spoken
	url      string
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func chat(text string) http.HandlerFunc {
	body, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": text}}}})
	return answer(200, string(body))
}

// inTurn answers each request with the next handler, and then the last again.
func inTurn(handlers ...http.HandlerFunc) http.HandlerFunc {
	var mu sync.Mutex
	n := 0
	return func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		h := handlers[min(n, len(handlers)-1)]
		n++
		mu.Unlock()
		h(w, r)
	}
}

// hang holds a request until the client gives up.
func hang(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }

var busy = answer(503, `{"error":{"code":"busy","message":"busy"}}`)

func newWorld(t *testing.T) (*world, *Interpreter) {
	t.Helper()
	w := &world{
		listen:    answer(200, `{"text":"Buenos días. ¿Dónde está la estación de tren?","language":"es"}`),
		translate: chat("Good morning to you, everyone. Where is the train station, please?"),
		speak:     answer(200, "ID3 a made-up clip"),
	}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+secret {
			t.Error("the token is wrong")
		}
		body, _ := io.ReadAll(r.Body)
		name := map[string]string{"/ear/v1/transcribe": "listen", "/model/v1/chat/completions": "translate", "/mouth/v1/speak": "speak"}[r.URL.Path]
		w.mu.Lock()
		if name != "" {
			w.requests = append(w.requests, name)
		}
		switch name {
		case "translate":
			w.prompts = append(w.prompts, string(body))
		case "speak":
			var asked struct{ Text string }
			_ = json.Unmarshal(body, &asked)
			w.pieces = append(w.pieces, asked.Text)
		}
		w.mu.Unlock()
		switch {
		case name == "listen":
			w.listen(rw, r)
		case name == "translate":
			w.translate(rw, r)
		case name == "speak":
			w.speak(rw, r)
		case r.URL.Path == "/mouth/v1/info":
			answer(200, `{"language_voices":{"en":["female"],"de":["female"]},"formats":["mp3"]}`)(rw, r)
		default:
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(server.Close)
	w.url = server.URL
	token := settings.NewToken(secret)
	i := New(settings.Settings{
		Earshot:    []settings.Server{{URL: server.URL + "/ear", Token: token}},
		Mouthpiece: []settings.Server{{URL: server.URL + "/mouth", Token: token}},
		Translator: []settings.Translator{{Server: settings.Server{URL: server.URL + "/model/v1", Token: token}, Model: "stand-in"}},
	})
	i.limits.busyWait = time.Millisecond
	return w, i
}

func (w *world) counts() (listen, translate, speak int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, r := range w.requests {
		switch r {
		case "listen":
			listen++
		case "translate":
			translate++
		case "speak":
			speak++
		}
	}
	return
}

func wantCounts(t *testing.T, w *world, listen, translate, speak int) {
	t.Helper()
	if l, tr, s := w.counts(); l != listen || tr != translate || s != speak {
		t.Errorf("asked to listen %d, translate %d and speak %d times, want %d, %d and %d", l, tr, s, listen, translate, speak)
	}
}

var spanish = Request{Recording: []byte("a made-up recording"), From: "es", To: "en"}

func TestTurnSpeaksTheFirstSentenceFirst(t *testing.T) {
	w, i := newWorld(t)
	// The second sentence is held back until the first has been handed over.
	first := make(chan struct{})
	sound := answer(200, "ID3 a made-up clip")
	w.speak = inTurn(sound, func(rw http.ResponseWriter, r *http.Request) {
		select {
		case <-first:
		case <-time.After(5 * time.Second):
			t.Error("the first sentence waited for the second")
		}
		time.Sleep(20 * time.Millisecond)
		sound(rw, r)
	})
	var order []string
	out, err := i.Run(t.Context(), spanish, Progress{
		Heard: func(r Result) { order = append(order, "heard "+r.From+" "+r.Text) },
		Translated: func(r Result) {
			order = append(order, "translated "+r.Translation)
		},
		Sound: func(s Sound) {
			if len(s.Data) == 0 || s.Type != "audio/mpeg" {
				t.Errorf("got a sound of %d bytes, %q", len(s.Data), s.Type)
			}
			if s.Text == "Good morning to you, everyone." {
				close(first)
			}
			order = append(order, "sound "+s.Text)
		},
	})
	want := []string{
		"heard es Buenos días. ¿Dónde está la estación de tren?",
		"translated Good morning to you, everyone. Where is the train station, please?",
		"sound Good morning to you, everyone.",
		"sound Where is the train station, please?",
	}
	if err != nil || out.Outcome != Translated || !slices.Equal(order, want) {
		t.Errorf("got %+v, %v and %q", out, err, order)
	}
	times := out.Times
	if times.Listen <= 0 || times.Translate <= 0 || times.FirstSound < times.Listen+times.Translate || times.Total < times.FirstSound+20*time.Millisecond {
		t.Errorf("the times don't add up: %+v", times)
	}
}

func TestDetectedLanguageDecides(t *testing.T) {
	for language, want := range map[string]Outcome{"es": Translated, "ja": OtherLanguage, "": OtherLanguage, "en": SameLanguage} {
		w, i := newWorld(t)
		w.listen = answer(200, fmt.Sprintf(`{"text":"something","language":%q}`, language))
		r := spanish
		r.From = ""
		out, err := i.Run(t.Context(), r, Progress{})
		if err != nil || out.Outcome != want || out.From != language || out.Text != "something" {
			t.Errorf("%q: got %+v, %v", language, out, err)
		}
		if want != Translated {
			wantCounts(t, w, 1, 0, 0)
		}
	}
}

func TestNothingHeardGoesNoFurther(t *testing.T) {
	w, i := newWorld(t)
	w.listen = answer(422, `{"error":{"code":"no_speech"}}`)
	out, err := i.Run(t.Context(), spanish, Progress{Heard: func(Result) { t.Error("something was heard") }})
	if err != nil || out.Outcome != NothingHeard || out.Text != "" {
		t.Errorf("got %+v, %v", out, err)
	}
	wantCounts(t, w, 1, 0, 0)
}

func TestUnknownLanguageIsNotSent(t *testing.T) {
	w, i := newWorld(t)
	for _, r := range []Request{{From: "ja", To: "en"}, {From: "es", To: "ja"}, {From: "es"}} {
		if out, err := i.Run(t.Context(), r, Progress{}); err == nil || out.Outcome != Failed {
			t.Errorf("%+v: got %+v", r, out)
		}
	}
	wantCounts(t, w, 0, 0, 0)
}

func TestWrongLanguageIsNeverSpoken(t *testing.T) {
	const german = "Guten Morgen. Wo ist der Bahnhof, und wann fährt der nächste Zug nach Hause?"
	w, i := newWorld(t)
	w.translate = chat(german)
	out, err := i.Run(t.Context(), spanish, Progress{
		Translated: func(Result) { t.Error("it was shown") },
		Sound:      func(Sound) { t.Error("it was spoken") },
	})
	var failed *Error
	if !errors.As(err, &failed) || failed.Step != Translating || !errors.Is(err, translate.ErrLanguage) {
		t.Errorf("got %v", err)
	}
	if out.Outcome != Failed || out.Translation != "" || out.Text == "" {
		t.Errorf("got %+v", out)
	}
	wantCounts(t, w, 1, 2, 0)

	w, i = newWorld(t)
	w.translate = inTurn(chat(german), w.translate)
	if out, err := i.Run(t.Context(), spanish, Progress{}); err != nil || !strings.HasPrefix(out.Translation, "Good morning") {
		t.Errorf("a good second answer was not used: %+v, %v", out, err)
	}
}

func TestMissingTimeIsAskedForOnceMore(t *testing.T) {
	const right, wrong = "The bus leaves at 8:45 in the morning.", "The bus leaves at 8:15 in the morning."
	for _, c := range []struct {
		name    string
		answers []http.HandlerFunc
		want    string
		missing []string
	}{
		{"right the first time", []http.HandlerFunc{chat(right)}, right, nil},
		{"right the second time", []http.HandlerFunc{chat(wrong), chat(right)}, right, nil},
		{"wrong twice", []http.HandlerFunc{chat(wrong), chat("The bus leaves at 9:15.")}, wrong, []string{"8:45"}},
		{"then down", []http.HandlerFunc{chat(wrong), answer(500, "")}, wrong, []string{"8:45"}},
		{"then too slow", []http.HandlerFunc{chat(wrong), hang}, wrong, []string{"8:45"}},
		{"then in the wrong language", []http.HandlerFunc{chat(wrong), chat("Der Bus fährt um 8:45 Uhr und ist nicht teuer.")}, wrong, []string{"8:45"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, i := newWorld(t)
			i.limits.again = 100 * time.Millisecond
			w.listen = answer(200, `{"text":"El autobús sale a las nueve menos cuarto de la mañana.","language":"es"}`)
			w.translate = inTurn(c.answers...)
			out, err := i.Run(t.Context(), spanish, Progress{})
			if err != nil || out.Outcome != Translated || out.Translation != c.want || !slices.Equal(out.MissingTimes, c.missing) {
				t.Errorf("got %+v, %v", out, err)
			}
			if !strings.Contains(out.Text, "nueve menos cuarto") {
				t.Errorf("what was said is shown as %q", out.Text)
			}
			wantCounts(t, w, 1, len(c.answers), 1)
			if !strings.Contains(w.prompts[0], "8:45") {
				t.Error("the model did not get the time in digits")
			}
			if len(w.prompts) > 1 && w.prompts[0] == w.prompts[1] {
				t.Error("the second request was the same as the first")
			}
		})
	}
}

func TestNoVoiceStillGivesText(t *testing.T) {
	w, i := newWorld(t)
	w.translate = chat("Buongiorno. Dov'è la stazione dei treni?")
	r := spanish
	r.To = "it"
	out, err := i.Run(t.Context(), r, Progress{Sound: func(Sound) { t.Error("there was a sound") }})
	if err != nil || out.Outcome != Translated || !out.NoVoice || out.Translation == "" || out.Times.FirstSound != 0 {
		t.Errorf("got %+v, %v", out, err)
	}
	wantCounts(t, w, 1, 1, 0)
}

func TestFailedStepIsNamedAndTheRestIsKept(t *testing.T) {
	down := answer(500, "")
	for _, c := range []struct {
		step                Step
		breaks              func(*world)
		is                  error
		text, translation   bool
		listen, model, talk int
	}{
		{Listening, func(w *world) { w.listen = down }, speech.ErrDown, false, false, 1, 0, 0},
		{Listening, func(w *world) { w.listen = answer(401, "") }, speech.ErrRefused, false, false, 1, 0, 0},
		{Listening, func(w *world) { w.listen = busy }, speech.ErrBusy, false, false, busyTries, 0, 0},
		{Listening, func(w *world) { w.listen = hang }, ErrSlow, false, false, 1, 0, 0},
		{Translating, func(w *world) { w.translate = down }, nil, true, false, 1, 1, 0},
		{Translating, func(w *world) { w.translate = hang }, ErrSlow, true, false, 1, 1, 0},
		{Speaking, func(w *world) { w.speak = down }, speech.ErrDown, true, true, 1, 1, 1},
		{Speaking, func(w *world) { w.speak = hang }, ErrSlow, true, true, 1, 1, 1},
		{Speaking, func(w *world) { w.speak = inTurn(w.speak, down) }, speech.ErrDown, true, true, 1, 1, 2},
	} {
		w, i := newWorld(t)
		i.limits.listen, i.limits.translate, i.limits.speak = 300*time.Millisecond, 300*time.Millisecond, 300*time.Millisecond
		c.breaks(w)
		out, err := i.Run(t.Context(), spanish, Progress{})
		var failed *Error
		if !errors.As(err, &failed) || failed.Step != c.step || c.is != nil && !errors.Is(err, c.is) {
			t.Errorf("%s, %v: got %v", c.step, c.is, err)
			continue
		}
		if out.Outcome != Failed || (out.Text != "") != c.text || (out.Translation != "") != c.translation {
			t.Errorf("%v: got %+v", err, out)
		}
		wantCounts(t, w, c.listen, c.model, c.talk)
	}
}

func TestBusyServerIsAskedAgain(t *testing.T) {
	w, i := newWorld(t)
	w.listen = inTurn(busy, w.listen)
	w.speak = inTurn(busy, busy, w.speak)
	if out, err := i.Run(t.Context(), spanish, Progress{}); err != nil || out.Outcome != Translated {
		t.Errorf("got %+v, %v", out, err)
	}
	wantCounts(t, w, 2, 1, 4)
}

func TestHangingUpStopsTheTurn(t *testing.T) {
	for _, step := range []Step{Listening, Translating, Speaking} {
		w, i := newWorld(t)
		ctx, cancel := context.WithCancel(t.Context())
		h := func(_ http.ResponseWriter, r *http.Request) {
			cancel()
			<-r.Context().Done()
		}
		want := [3]int{1, 1, 1}
		switch step {
		case Listening:
			w.listen, want = h, [3]int{1, 0, 0}
		case Translating:
			w.translate, want = h, [3]int{1, 1, 0}
		case Speaking:
			w.speak = h
		}
		_, err := i.Run(ctx, spanish, Progress{})
		var failed *Error
		if !errors.Is(err, context.Canceled) || errors.As(err, &failed) {
			t.Errorf("%s: got %v", step, err)
		}
		wantCounts(t, w, want[0], want[1], want[2])
	}
}

func TestErrorsHoldNoSecrets(t *testing.T) {
	const said = "a private sentence"
	leak := answer(500, `{"error":{"code":"`+said+`","message":"`+said+`"}}`)
	for _, breaks := range []func(*world){
		func(w *world) { w.listen = leak },
		func(w *world) { w.translate = leak },
		func(w *world) { w.translate = answer(302, said) },
		func(w *world) { w.translate = func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) } },
		func(w *world) { w.speak = leak },
	} {
		w, i := newWorld(t)
		breaks(w)
		_, err := i.Run(t.Context(), spanish, Progress{})
		if err == nil {
			t.Fatal("there was no error")
		}
		host := strings.TrimPrefix(w.url, "http://")
		for _, private := range []string{said, secret, host, "estación", "station"} {
			if strings.Contains(err.Error(), private) {
				t.Errorf("the error holds %q: %v", private, err)
			}
		}
	}
}

func TestTranslatorsComeFromTheSettings(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/claude/v1/messages" {
			answer(529, `{"error":{"type":"overloaded_error"}}`)(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"reasoning_effort":"none"`) || !strings.Contains(string(body), `"model":"local"`) {
			t.Error("the settings were not used")
		}
		chat("Good morning.")(w, r)
	}))
	defer server.Close()
	i := New(settings.Settings{Translator: []settings.Translator{
		{Kind: settings.Anthropic, Server: settings.Server{URL: server.URL + "/claude/v1", Token: settings.NewToken(secret)}, Model: "claude-haiku-5-5"},
		{Server: settings.Server{URL: server.URL + "/v1"}, Model: "local", Extra: map[string]any{"reasoning_effort": "none"}},
	}})
	out, err := i.Translate(t.Context(), translate.Request{Text: "Buenos días.", From: "es", To: "en"})
	if err != nil || out.Text != "Good morning." || !slices.Equal(paths, []string{"/claude/v1/messages", "/v1/chat/completions"}) {
		t.Errorf("got %+v, %v from %q", out, err, paths)
	}
}

func TestMissingAmountIsAskedForOnceMore(t *testing.T) {
	const right, wrong = "The taxi costs 15,000 won.", "The taxi costs 150,000 won."
	for _, c := range []struct {
		name    string
		answers []http.HandlerFunc
		want    string
		missing []string
	}{
		{"right the first time", []http.HandlerFunc{chat(right)}, right, nil},
		{"right the second time", []http.HandlerFunc{chat(wrong), chat(right)}, right, nil},
		{"wrong twice", []http.HandlerFunc{chat(wrong), chat("It costs 5,000 won.")}, wrong, []string{"15.000"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w, i := newWorld(t)
			w.listen = answer(200, `{"text":"El taxi cuesta quince mil wones.","language":"es"}`)
			w.translate = inTurn(c.answers...)
			out, err := i.Run(t.Context(), spanish, Progress{})
			if err != nil || out.Translation != c.want || !slices.Equal(out.MissingAmounts, c.missing) || out.MissingTimes != nil {
				t.Errorf("got %+v, %v", out, err)
			}
			wantCounts(t, w, 1, len(c.answers), 1)
			if !strings.Contains(w.prompts[0], "15.000") {
				t.Error("the model did not get the amount in digits")
			}
		})
	}
}
