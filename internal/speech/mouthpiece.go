package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

// MaxText is the most characters that Speak takes. Sentences never returns
// that many. Mouthpiece takes 2,000, but a slow backup server could not finish
// that in the time it gets.
const MaxText = 500

// The longest piece took 1 s on a quiet backup server. It can be slower when
// other work runs there, and up to five other requests can be ahead.
const (
	quickSpeak = 10 * time.Second
	slowSpeak  = 30 * time.Second
	infoTime   = 5 * time.Second
)

const (
	// maxSound is far more than MaxText characters take: a WAV is 48 kB a second.
	maxSound = 8 << 20
	maxInfo  = 64 << 10
	// infoAge is how long a server's languages and formats are remembered.
	infoAge = 10 * time.Minute
)

// Mouthpiece turns text into speech. It is safe for concurrent use.
type Mouthpiece struct {
	pool *pool

	mu    sync.Mutex
	infos []info // one for each server
}

// info is what a server said that it can do.
type info struct {
	voices map[string][]string // by language, each with at least one
	format string
	until  time.Time // when to ask again
}

// NewMouthpiece returns a client that tries the servers in order.
func NewMouthpiece(servers []settings.Server) *Mouthpiece {
	return &Mouthpiece{pool: newPool("Mouthpiece", servers), infos: make([]info, len(servers))}
}

// Spoken is what Mouthpiece made of a text.
type Spoken struct {
	Sound []byte // the whole clip, 24 kHz mono
	Type  string // of the sound: "audio/mpeg" or "audio/wav"
	// NoVoice is true when no server speaks the language. There is no sound
	// then, so show the text.
	NoVoice bool
	// Nothing is true when the text has nothing to say, such as "…".
	Nothing bool
}

// Speak says one of the pieces that Sentences returns. The language is the code
// of the one that the text is in, such as "es": Mouthpiece can't tell, and
// speaks nonsense if it is wrong. The voice is "female" or "male", or "" for
// the usual one. A language with one voice gets that one.
//
// The error is ErrBusy, ErrDown, ErrRefused, a *Rejected, or the context's. If
// the servers that answer lack the language and another is down, it is ErrDown.
// With two servers it can take 50 seconds, so give ctx a deadline if that
// is too long.
func (m *Mouthpiece) Speak(ctx context.Context, text, language, voice string) (Spoken, error) {
	if strings.TrimSpace(text) == "" {
		return Spoken{Nothing: true}, nil
	}
	if utf8.RuneCountInString(text) > MaxText {
		return Spoken{}, &Rejected{Name: m.pool.name, Status: http.StatusRequestEntityTooLarge, Code: "too_large"}
	}
	spoken, server, remembered, err := m.speak(ctx, text, language, voice)
	var rejected *Rejected
	if errors.As(err, &rejected) && rejected.Status == http.StatusBadRequest && remembered {
		// The server may have changed since it said what it can do.
		m.forget(server)
		spoken, _, _, err = m.speak(ctx, text, language, voice)
	}
	switch {
	case errors.Is(err, errUnsuited):
		return Spoken{NoVoice: true}, nil
	case errors.As(err, &rejected) && rejected.Code == "no_speech":
		return Spoken{Nothing: true}, nil
	case err != nil:
		return Spoken{}, err
	}
	return spoken, nil
}

// speak also returns the last server that was asked to speak, and whether what
// it can do was remembered from an earlier call.
func (m *Mouthpiece) speak(ctx context.Context, text, language, voice string) (spoken Spoken, server int, remembered bool, err error) {
	err = m.pool.do(ctx, call{
		method:      http.MethodPost,
		path:        "/v1/speak",
		contentType: "application/json",
		maxReply:    maxSound,
		quick:       quickSpeak,
		slow:        slowSpeak,
		skip: func(i int) bool {
			known, ok := m.recall(i)
			return ok && len(known.voices[language]) == 0
		},
		prepare: func(ctx context.Context, i int) ([]byte, string, error) {
			server = i
			_, remembered = m.recall(i)
			can, reason, err := m.ask(ctx, i)
			if reason != "" || err != nil {
				return nil, reason, err
			}
			if len(can.voices[language]) == 0 {
				return nil, "", errUnsuited
			}
			body, err := json.Marshal(struct {
				Text     string `json:"text"`
				Language string `json:"language"`
				Voice    string `json:"voice,omitempty"`
				Format   string `json:"format"`
			}{text, language, voice, can.format})
			return body, "", err
		},
		read: func(body []byte) bool {
			kind := soundType(body)
			spoken = Spoken{Sound: body, Type: kind}
			return kind != ""
		},
	})
	return spoken, server, remembered, err
}

// Languages returns the voices of each language that can be spoken, by the
// language's code: "female", "male" or both. What a server said is remembered
// for 10 minutes. One that has not answered is left out, so ask again now and
// then. The error is as for Speak, and there is none if any server answered.
//
// A server that is asleep can hold this up for 3 seconds, once a minute.
func (m *Mouthpiece) Languages(ctx context.Context) (map[string][]string, error) {
	all := map[string][]string{}
	err := m.pool.do(ctx, call{
		// Every server is asked, and none is asked for more.
		prepare: func(ctx context.Context, i int) ([]byte, string, error) {
			_, known := m.recall(i)
			_, resting := m.pool.order()
			if !known && len(all) > 0 && slices.Contains(resting, i) {
				return nil, "", errUnsuited
			}
			can, reason, err := m.ask(ctx, i)
			if reason != "" || err != nil {
				return nil, reason, err
			}
			for language, voices := range can.voices {
				for _, voice := range voices {
					if !slices.Contains(all[language], voice) {
						all[language] = append(all[language], voice)
					}
				}
			}
			return nil, "", errUnsuited
		},
	})
	if len(all) > 0 {
		return all, nil
	}
	return nil, err
}

// recall returns what a server said lately.
func (m *Mouthpiece) recall(server int) (info, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	known := m.infos[server]
	return known, m.pool.now().Before(known.until)
}

func (m *Mouthpiece) forget(server int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.infos[server] = info{}
}

// ask returns what a server can do, from memory if it said so lately. The other
// results are as for try.
func (m *Mouthpiece) ask(ctx context.Context, server int) (can info, reason string, err error) {
	if known, ok := m.recall(server); ok {
		return known, "", nil
	}
	reason, err = m.pool.try(ctx, m.pool.servers[server], call{
		method:   http.MethodGet,
		path:     "/v1/info",
		maxReply: maxInfo,
		read: func(body []byte) bool {
			var ok bool
			can, ok = readInfo(body)
			return ok
		},
	}, infoTime)
	if reason != "" || err != nil {
		return info{}, reason, err
	}
	can.until = m.pool.now().Add(infoAge)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.infos[server] = can
	return can, "", nil
}

func readInfo(body []byte) (info, bool) {
	var reply struct {
		Languages      []string            `json:"languages"`
		Voices         []string            `json:"voices"`
		LanguageVoices map[string][]string `json:"language_voices"`
		Formats        []string            `json:"formats"`
	}
	if json.Unmarshal(body, &reply) != nil {
		return info{}, false
	}
	voices := map[string][]string{}
	for language, list := range reply.LanguageVoices {
		if len(list) > 0 {
			voices[language] = list
		}
	}
	if reply.LanguageVoices == nil { // before version 0.2.0
		for _, language := range reply.Languages {
			if len(reply.Voices) > 0 {
				voices[language] = reply.Voices
			}
		}
	}
	can := info{voices: voices, format: "wav"} // every server makes WAV
	if slices.Contains(reply.Formats, "mp3") {
		can.format = "mp3"
	}
	return can, len(voices) > 0
}

// soundType returns "" if the bytes are not the start of a sound.
func soundType(b []byte) string {
	switch {
	case len(b) > 44 && bytes.HasPrefix(b, []byte("RIFF")) && string(b[8:12]) == "WAVE":
		return "audio/wav"
	case len(b) > 4 && (bytes.HasPrefix(b, []byte("ID3")) || b[0] == 0xff && b[1]&0xe0 == 0xe0):
		return "audio/mpeg"
	}
	return ""
}
