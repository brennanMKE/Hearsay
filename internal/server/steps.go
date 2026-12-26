package server

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"mime"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

const (
	// maxText is the most characters in a turn. Two minutes of fast speech,
	// the longest recording, is under 3,000.
	maxText = 4000
	// maxEarlier is the most turns of context.
	maxEarlier = 6
	// maxContext is the most characters of context that the translator gets,
	// because a hosted one charges for them. Older turns are left out.
	maxContext = 4000
	// maxJSON fits all of those in any alphabet.
	maxJSON = 256 << 10
)

var (
	jsonType = map[string]bool{"application/json": true}
	// recordingTypes are what Earshot takes. Some servers take only WAV.
	recordingTypes = map[string]bool{
		"audio/wav": true, "audio/x-wav": true, "audio/wave": true, "audio/vnd.wave": true,
		"audio/mp4": true, "audio/x-m4a": true, "audio/webm": true, "audio/ogg": true, "audio/mpeg": true,
	}
)

func mediaType(r *http.Request) string {
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		return ""
	}
	return kind
}

func known(language string) bool { return translate.Languages[language] != "" }

type language struct {
	Code   string   `json:"code"`
	Voices []string `json:"voices"` // empty means text only
}

// languages lists what Hearsay translates. That works without a voice, so the
// list is whole even when the voices can't be known.
func (s *server) languages(r *http.Request, _ []byte) reply {
	if s.Runner != nil {
		s.Runner.Warm() // somebody opened the page
	}
	voices, known := s.voices(r.Context())
	list := []language{}
	for _, code := range slices.Sorted(maps.Keys(translate.Languages)) {
		has := []string{}
		for _, voice := range []string{"female", "male"} {
			if slices.Contains(voices[code], voice) {
				has = append(has, voice)
			}
		}
		list = append(list, language{code, has})
	}
	return ok(struct {
		Languages   []language `json:"languages"`
		VoicesKnown bool       `json:"voices_known"`
		Hosted      string     `json:"hosted"`
		Accounts    string     `json:"accounts,omitempty"` // for the link to it
	}{list, known, s.hosted(), accountsPage(r)})
}

type heard struct {
	Outcome  string `json:"outcome"`
	Text     string `json:"text,omitempty"`
	Language string `json:"language,omitempty"`
}

func (s *server) listen(r *http.Request, recording []byte) reply {
	given := r.URL.Query().Get("language")
	if given != "" && !known(given) {
		return because(badRequest, "language")
	}
	if len(recording) == 0 {
		return because(badRequest, "no recording")
	}
	h, err := s.Interpreter.Listen(r.Context(), recording, given)
	switch {
	case err != nil:
		return failed(err)
	case h.Nothing:
		return ok(heard{Outcome: "nothing_heard"})
	case given != "":
		return ok(heard{"heard", h.Text, given})
	case !known(h.Language):
		return ok(heard{"other_language", h.Text, h.Language})
	}
	return ok(heard{"heard", h.Text, h.Language})
}

type earlierTurn struct {
	Text        string `json:"text"`
	Translation string `json:"translation"`
}

type translated struct {
	Outcome     string `json:"outcome"`
	Translation string `json:"translation"`
	// Pieces are the translation in parts to ask speak for, one at a time.
	Pieces []string `json:"pieces"`
	// MissingTimes are clock times that were said and may be wrong or missing.
	MissingTimes []string `json:"missing_times"`
	// MissingAmounts are the same for amounts, such as a price.
	MissingAmounts []string `json:"missing_amounts"`
	// Reasoned means that the model is set up wrongly and wastes seconds.
	Reasoned bool `json:"reasoned"`
}

func (s *server) translate(r *http.Request, body []byte) reply {
	var in struct {
		Text    string        `json:"text"`
		From    string        `json:"from"`
		To      string        `json:"to"`
		Earlier []earlierTurn `json:"earlier"`
	}
	if !decode(body, &in) {
		return because(badRequest, "JSON")
	}
	switch {
	case !known(in.From) || !known(in.To):
		return because(badRequest, "language")
	case in.From == in.To:
		return because(sameLanguage, "language")
	case strings.TrimSpace(in.Text) == "":
		return because(badRequest, "no text")
	case tooLong(in.Text, maxText) || len(in.Earlier) > maxEarlier:
		return because(tooLarge, "text")
	}
	request := translate.Request{Text: in.Text, From: in.From, To: in.To}
	for _, t := range in.Earlier {
		if tooLong(t.Text, maxText) || tooLong(t.Translation, maxText) {
			return because(tooLarge, "text")
		}
		request.Earlier = append(request.Earlier, translate.Turn{Text: t.Text, Translation: t.Translation})
	}
	request.Earlier = newest(request.Earlier, maxContext)
	out, err := s.Interpreter.Translate(r.Context(), request)
	if err != nil {
		return failed(err)
	}
	return ok(translated{
		Outcome:        "translated",
		Translation:    out.Text,
		Pieces:         append([]string{}, speech.Sentences(out.Text, in.To)...),
		MissingTimes:   append([]string{}, out.MissingTimes...),
		MissingAmounts: append([]string{}, out.MissingAmounts...),
		Reasoned:       out.Reasoned,
	})
}

// speak answers with the sound itself, or with JSON if there is none.
func (s *server) speak(r *http.Request, body []byte) reply {
	var in struct {
		Text     string `json:"text"`
		Language string `json:"language"`
		Voice    string `json:"voice"`
	}
	if !decode(body, &in) {
		return because(badRequest, "JSON")
	}
	switch {
	case !known(in.Language):
		return because(badRequest, "language")
	case in.Voice != "" && in.Voice != "female" && in.Voice != "male":
		return because(badRequest, "voice")
	case tooLong(in.Text, speech.MaxText):
		return because(tooLarge, "text")
	}
	spoken, err := s.Interpreter.SpeakPiece(r.Context(), in.Text, in.Language, in.Voice)
	switch {
	case err != nil:
		return failed(err)
	case spoken.NoVoice:
		return ok(map[string]string{"outcome": "no_voice"})
	case spoken.Nothing || len(spoken.Sound) == 0:
		return ok(map[string]string{"outcome": "nothing_to_say"})
	}
	return reply{status: http.StatusOK, sound: spoken.Sound, kind: spoken.Type}
}

func tooLong(text string, limit int) bool { return utf8.RuneCountInString(text) > limit }

// newest returns the last turns that have at most limit characters together.
func newest(turns []translate.Turn, limit int) []translate.Turn {
	first := len(turns)
	for first > 0 {
		t := turns[first-1]
		if limit -= utf8.RuneCountInString(t.Text) + utf8.RuneCountInString(t.Translation); limit < 0 {
			break
		}
		first--
	}
	return turns[first:]
}

// decode reads one JSON value, and refuses names it doesn't know.
func decode(body []byte, to any) bool {
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	if d.Decode(to) != nil {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}

// hosted says who else gets the words, or "" if that isn't known yet.
func (s *server) hosted() string {
	if s.Runner == nil {
		return s.Hosted
	}
	return settings.Together(s.Hosted, s.Runner.Hosted())
}
