package speech

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

const (
	bothInfo = `{"languages":["en","fr"],"voices":["female","male"],"language_voices":{"en":["female","male"],"fr":["female"]},"formats":["mp3","wav"],"max_chars":2000}`
	oldInfo  = `{"languages":["en","ko"],"voices":["female","male"],"formats":["wav"],"max_chars":2000}`
	mp3      = "ID3 a made-up clip"
)

var wav = string(silence(0)) + "\x00\x00"

// speaker is a stand-in Mouthpiece with counts for each of its two endpoints.
type speaker struct{ info, speak *standIn }

func startSpeaker(t *testing.T, info, speak http.HandlerFunc) (*speaker, settings.Server) {
	t.Helper()
	s := &speaker{start(t, info), start(t, speak)}
	front := start(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+secret {
			t.Error("the token is wrong")
		}
		to := s.speak
		switch r.Method + " " + r.URL.Path {
		case "GET /mouthpiece/v1/info":
			to = s.info
		case "POST /mouthpiece/v1/speak":
		default:
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		to.Config.Handler.ServeHTTP(w, r)
	})
	return s, settings.Server{URL: front.URL + "/mouthpiece", Token: settings.NewToken(secret)}
}

func wantCounts(t *testing.T, s *speaker, info, speak int32) {
	t.Helper()
	if i, n := s.info.asked.Load(), s.speak.asked.Load(); i != info || n != speak {
		t.Errorf("asked %d times for info and %d to speak, want %d and %d", i, n, info, speak)
	}
}

func TestSpeakSendsWhatTheContractSays(t *testing.T) {
	for _, c := range []struct {
		info, sound, language, voice string
		want                         map[string]string
		kind                         string
	}{
		{bothInfo, mp3, "fr", "", map[string]string{"text": said, "language": "fr", "format": "mp3"}, "audio/mpeg"},
		{oldInfo, wav, "ko", "male", map[string]string{"text": said, "language": "ko", "format": "wav", "voice": "male"}, "audio/wav"},
	} {
		s, server := startSpeaker(t, reply(200, c.info), func(w http.ResponseWriter, r *http.Request) {
			if got := r.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("sent Content-Type %q", got)
			}
			var got map[string]string
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !maps.Equal(got, c.want) {
				t.Errorf("sent %v, want %v", got, c.want)
			}
			_, _ = io.WriteString(w, c.sound)
		})
		m := NewMouthpiece([]settings.Server{server})
		for range 2 {
			got, err := m.Speak(t.Context(), said, c.language, c.voice)
			if err != nil || string(got.Sound) != c.sound || got.Type != c.kind || got.NoVoice || got.Nothing {
				t.Errorf("got %+v, %v", got, err)
			}
		}
		wantCounts(t, s, 1, 2) // what it can do is remembered
	}
}

func TestLanguageWithNoVoiceIsNotAnError(t *testing.T) {
	first, a := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
	second, b := startSpeaker(t, reply(200, oldInfo), reply(200, wav))
	m := NewMouthpiece([]settings.Server{a, b})
	for range 2 {
		got, err := m.Speak(t.Context(), said, "sv", "")
		if err != nil || !got.NoVoice || got.Nothing || got.Sound != nil {
			t.Errorf("got %+v, %v", got, err)
		}
	}
	wantCounts(t, first, 1, 0)
	wantCounts(t, second, 1, 0)
	// Only the second one speaks Korean.
	if got, err := m.Speak(t.Context(), said, "ko", ""); err != nil || got.Type != "audio/wav" {
		t.Errorf("got %+v, %v", got, err)
	}
	wantCounts(t, first, 1, 0)
	wantCounts(t, second, 1, 1)
}

func TestNoVoiceIsNotSaidWhenAServerIsUnknown(t *testing.T) {
	_, a := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
	_, b := startSpeaker(t, problem(503, "unavailable"), reply(200, wav))
	got, err := NewMouthpiece([]settings.Server{a, b}).Speak(t.Context(), said, "ko", "")
	if !errors.Is(err, ErrDown) || got.NoVoice {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestNothingToSayIsNotAnError(t *testing.T) {
	s, server := startSpeaker(t, reply(200, bothInfo), problem(422, "no_speech"))
	m := NewMouthpiece([]settings.Server{server})
	for _, text := range []string{" \n", "…"} {
		if got, err := m.Speak(t.Context(), text, "en", ""); err != nil || !got.Nothing || got.NoVoice {
			t.Errorf("got %+v, %v", got, err)
		}
	}
	wantCounts(t, s, 1, 1)
}

func TestSpeakTriesTheNextServer(t *testing.T) {
	for name, c := range map[string]struct {
		info, speak http.HandlerFunc
		asked       int32 // to speak, in two calls
	}{
		"busy":              {reply(200, bothInfo), problem(503, "busy"), 2},
		"down":              {reply(200, bothInfo), problem(503, "unavailable"), 1},
		"down at info":      {problem(503, "unavailable"), reply(200, mp3), 0},
		"other info":        {reply(200, "{}"), reply(200, mp3), 0},
		"not a sound":       {reply(200, bothInfo), reply(200, "<html>"+said), 1},
		"too long a sound":  {reply(200, bothInfo), reply(200, mp3+strings.Repeat("x", maxSound)), 1},
		"too long an info":  {reply(200, bothInfo+strings.Repeat(" ", maxInfo)), reply(200, mp3), 0},
		"language not here": {reply(200, `{"languages":["ko"],"voices":["male"]}`), reply(200, mp3), 0},
	} {
		first, a := startSpeaker(t, c.info, c.speak)
		second, b := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
		m := NewMouthpiece([]settings.Server{a, b})
		for range 2 {
			if got, err := m.Speak(t.Context(), said, "en", ""); err != nil || string(got.Sound) != mp3 {
				t.Errorf("%s: got %d bytes, %v", name, len(got.Sound), err)
			}
		}
		wantCounts(t, first, 1, c.asked)
		wantCounts(t, second, 1, 2)
	}
}

func TestInfoIsAskedForAgain(t *testing.T) {
	s, server := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
	m := NewMouthpiece([]settings.Server{server})
	now := time.Now()
	m.pool.now = func() time.Time { return now }
	speak := func(want bool) {
		t.Helper()
		if got, err := m.Speak(t.Context(), said, "fr", ""); err != nil || got.NoVoice == want {
			t.Errorf("got %+v, %v", got, err)
		}
	}
	speak(true)
	now = now.Add(infoAge)
	speak(true)
	wantCounts(t, s, 2, 2)

	// The server is replaced by one that lacks French, and says so with a 400.
	s.info.answer.Store(reply(200, oldInfo))
	s.speak.answer.Store(problem(400, "bad_request"))
	speak(false)
	wantCounts(t, s, 3, 3)
}

func TestSpeakIsNotRepeatedForever(t *testing.T) {
	s, server := startSpeaker(t, reply(200, bothInfo), problem(400, "bad_request"))
	other, spare := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
	m := NewMouthpiece([]settings.Server{server, spare})
	for i, want := range []int32{1, 3} { // the second time, the info was remembered
		_, err := m.Speak(t.Context(), said, "en", "robot")
		var rejected *Rejected
		if !errors.As(err, &rejected) || rejected.Name != "Mouthpiece" || rejected.Code != "bad_request" {
			t.Errorf("got %v", err)
		}
		wantCounts(t, s, int32(i+1), want)
	}
	wantCounts(t, other, 0, 0)
}

func TestTooLongATextIsNotSent(t *testing.T) {
	s, server := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
	m := NewMouthpiece([]settings.Server{server})
	_, err := m.Speak(t.Context(), strings.Repeat("é", MaxText+1), "fr", "")
	var rejected *Rejected
	if !errors.As(err, &rejected) || rejected.Code != "too_large" {
		t.Errorf("got %v", err)
	}
	wantCounts(t, s, 0, 0)
	if _, err := m.Speak(t.Context(), strings.Repeat("é", MaxText), "fr", ""); err != nil {
		t.Error(err)
	}
}

func TestLanguagesComeFromTheServers(t *testing.T) {
	first, a := startSpeaker(t, reply(200, bothInfo), reply(200, mp3))
	second, b := startSpeaker(t, reply(200, oldInfo), reply(200, wav))
	down, c := startSpeaker(t, problem(503, "unavailable"), reply(200, wav))
	m := NewMouthpiece([]settings.Server{a, b, c})
	want := map[string][]string{"en": {"female", "male"}, "fr": {"female"}, "ko": {"female", "male"}}
	for range 2 {
		got, err := m.Languages(t.Context())
		if err != nil || !maps.EqualFunc(got, want, slices.Equal) {
			t.Errorf("got %v, %v", got, err)
		}
		got["en"][0] = "changed" // the caller's own copy
	}
	wantCounts(t, first, 1, 0)
	wantCounts(t, second, 1, 0)
	wantCounts(t, down, 1, 0) // it rests

	if got, err := NewMouthpiece([]settings.Server{c}).Languages(t.Context()); !errors.Is(err, ErrDown) || got != nil {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := NewMouthpiece(nil).Languages(t.Context()); !errors.Is(err, ErrDown) {
		t.Errorf("no servers: got %v", err)
	}
}

func TestSpeakErrorsCanBeToldApartAndHoldNoSecrets(t *testing.T) {
	leak := secret + " " + said
	fine := reply(200, bothInfo)
	for name, c := range map[string]struct {
		info, speak http.HandlerFunc
		want        error
	}{
		"busy":            {fine, problem(503, "busy"), ErrBusy},
		"down":            {fine, problem(503, leak), ErrDown},
		"refused":         {fine, problem(401, leak), ErrRefused},
		"refused at info": {problem(401, leak), fine, ErrRefused},
		"not a sound":     {fine, reply(200, leak), ErrDown},
		"not an info":     {reply(200, leak), fine, ErrDown},
		"unknown code":    {fine, problem(400, leak), nil},
	} {
		_, server := startSpeaker(t, c.info, c.speak)
		_, err := NewMouthpiece([]settings.Server{server}).Speak(t.Context(), said, "en", "")
		if err == nil || c.want != nil && !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
			continue
		}
		for _, hidden := range []string{secret, said, strings.TrimSuffix(strings.TrimPrefix(server.URL, "http://"), "/mouthpiece")} {
			if strings.Contains(err.Error(), hidden) {
				t.Errorf("%s: the error holds %q", name, hidden)
			}
		}
	}
}

func TestGivingUpOnSpeechBlamesNoServer(t *testing.T) {
	for name, handlers := range map[string][2]http.HandlerFunc{
		"info":  {hang, hang},
		"speak": {reply(200, bothInfo), hang},
	} {
		_, server := startSpeaker(t, handlers[0], handlers[1])
		m := NewMouthpiece([]settings.Server{server})
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		_, err := m.Speak(ctx, said, "en", "")
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s: got %v", name, err)
		}
		if _, resting := m.pool.order(); len(resting) > 0 {
			t.Errorf("%s: the server rests", name)
		}
	}
}
