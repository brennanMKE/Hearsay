package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

// MaxRecording is the most bytes that Listen takes: about 2 minutes of 16 kHz,
// 16-bit mono WAV. Earshot takes 25 MiB, but a slow backup server could not
// finish that in the time it gets.
const MaxRecording = 4 << 20

// One short sentence took 3.1 s on a primary server and 10.9 s on a backup,
// and up to four other requests can be ahead of it.
const (
	quickListen = 25 * time.Second
	slowListen  = 60 * time.Second
)

const maxTranscript = 1 << 20

// Earshot turns speech into text. It is safe for concurrent use.
type Earshot struct {
	pool *pool
}

// NewEarshot returns a client that tries the servers in order.
func NewEarshot(servers []settings.Server) *Earshot {
	return &Earshot{newPool("Earshot", servers)}
}

// Heard is what Earshot made of a recording.
type Heard struct {
	Text string
	// Language is the code of the language that was given or, without one, that
	// Earshot detected. That can be one that Hearsay does not translate.
	Language string
	// Nothing is true when there was no speech. Text is empty then.
	Nothing bool
}

// Listen sends a recording: WAV, M4A, WebM, Ogg or MP3. Some servers take only
// WAV with 16-bit samples. The language is a code such as "es", or "" to have
// Earshot detect it.
//
// The error is ErrBusy, ErrDown, ErrRefused, a *Rejected, or the context's.
// With two servers it can take 85 seconds, so give ctx a deadline if that is
// too long.
func (e *Earshot) Listen(ctx context.Context, recording []byte, language string) (Heard, error) {
	if len(recording) > MaxRecording {
		return Heard{}, &Rejected{Name: e.pool.name, Status: http.StatusRequestEntityTooLarge, Code: "too_large"}
	}
	body, contentType, err := form(recording, language)
	if err != nil {
		return Heard{}, err
	}
	var heard Heard
	err = e.pool.do(ctx, call{
		method:      http.MethodPost,
		path:        "/v1/transcribe",
		contentType: contentType,
		body:        body,
		maxReply:    maxTranscript,
		quick:       quickListen,
		slow:        slowListen,
		read: func(body []byte) bool {
			var reply struct {
				Text     *string `json:"text"`
				Language string  `json:"language"`
			}
			if json.Unmarshal(body, &reply) != nil || reply.Text == nil {
				return false
			}
			heard = Heard{Text: strings.TrimSpace(*reply.Text), Language: reply.Language}
			return true
		},
	})
	var rejected *Rejected
	if errors.As(err, &rejected) && rejected.Code == "no_speech" {
		return Heard{Nothing: true}, nil
	}
	if err != nil {
		return Heard{}, err
	}
	if heard.Text == "" {
		return Heard{Nothing: true}, nil
	}
	return heard, nil
}

func form(recording []byte, language string) (body []byte, contentType string, err error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if language != "" {
		if err := w.WriteField("language", language); err != nil {
			return nil, "", err
		}
	}
	// Without a Content-Type, Earshot finds the format from the bytes.
	part, err := w.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="file"; filename="speech"`},
	})
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(recording); err != nil {
		return nil, "", err
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return b.Bytes(), w.FormDataContentType(), nil
}
