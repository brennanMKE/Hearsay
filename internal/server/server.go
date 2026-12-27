// Package server gives the page its files and does the steps of a turn for it.
//
// It never logs or stores speech, translations or sound. It logs only fixed
// words: which step failed, and what kind of failure it was. Not even the text
// of an error is logged. The page gets codes, never sentences to show and never
// anything a speech or translation server said about a failure.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/brennanMKE/Hearsay/internal/runner"
	"github.com/brennanMKE/Hearsay/internal/signin"
	"github.com/brennanMKE/Hearsay/internal/speech"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

// Interpreter does the steps. It is a *turn.Interpreter, except in tests.
type Interpreter interface {
	Languages(ctx context.Context) (map[string][]string, error)
	Listen(ctx context.Context, recording []byte, language string) (speech.Heard, error)
	Translate(ctx context.Context, r translate.Request) (translate.Result, error)
	SpeakPiece(ctx context.Context, piece, language, voice string) (speech.Spoken, error)
}

// Config is what a server needs.
type Config struct {
	Interpreter Interpreter
	Files       fs.FS // the page
	// Hosts are the names that people open, such as "hearsay.example.com",
	// with a port unless it is 443. This computer's own names always work.
	Hosts []string
	// SignIn is nil if everybody who can reach the address may use Hearsay.
	SignIn SignIn
	Log    *slog.Logger
	// Hosted is who else gets the words, from settings.Settings.Hosted. The
	// page says that it isn't known if this is empty.
	Hosted string
	// Runner is nil unless a runner translates. It says for itself who gets the
	// words, which is added to Hosted.
	Runner *runner.Hub
}

const (
	// maxAtOnce bounds the memory that recordings take. The speech servers do
	// one request at a time and queue four, so more would only wait.
	maxAtOnce = 16
	// maxForOne leaves half of that for the other accounts.
	maxForOne = maxAtOnce / 2

	// uploadTime is for a whole request to arrive, on a slow phone.
	uploadTime = 60 * time.Second
	// answerTime is from the request's header to the end of the answer. The
	// slowest step is listening, which may take 40 s after the upload.
	answerTime = 2 * time.Minute
)

type server struct {
	Config
	hosts  map[string]bool
	slots  chan struct{}
	limits *limits // on all requests
	daily  *limits // on translations
	spoken voices
	// version is of the page: versionOf.
	version string
}

// New returns the handler for the page and its endpoints.
func New(c Config) (http.Handler, error) {
	s := &server{Config: c, hosts: map[string]bool{}, slots: make(chan struct{}, maxAtOnce), limits: newLimits(accountRate, overallRate), daily: newLimits(accountDay, overallDay)}
	for _, host := range c.Hosts {
		if !validHost(host) {
			return nil, errors.New("a host must look like hearsay.example.com or hearsay.example.com:8443")
		}
		s.hosts[plainHost(host)] = true
	}
	if c.Files != nil {
		var err error
		if s.version, err = versionOf(c.Files); err != nil {
			return nil, err
		}
	}
	// These are all behind the gate, whatever is added here.
	steps := http.NewServeMux()
	steps.HandleFunc("GET /api/languages", s.api("languages", 0, nil, s.languages))
	steps.HandleFunc("POST /api/listen", s.api("listen", speech.MaxRecording, recordingTypes, s.listen))
	steps.HandleFunc("POST /api/translate", s.api("translate", maxJSON, jsonType, s.translate))
	steps.HandleFunc("POST /api/speak", s.api("speak", maxJSON, jsonType, s.speak))
	steps.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { failure(notFound).write(w) })

	mux := http.NewServeMux()
	// For whoever runs Hearsay: this program works. It asks no other server, and
	// answers when all slots are taken.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { ok(map[string]bool{"ok": true}).write(w) })
	// For a page that has been open for long: whether there is a newer one. It is
	// not behind the gate, as it says nothing that the files don't.
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) { ok(map[string]string{"version": s.version}).write(w) })
	mux.Handle("/api/", s.gate(steps))
	if s.Runner != nil {
		mux.Handle(runner.Prefix, s.Runner) // it has a key of its own
	}
	mux.HandleFunc("/", s.file)
	if s.SignIn != nil {
		// The other files hold nothing secret: they are in the public repo.
		page := s.SignIn.Page(s.file)
		mux.HandleFunc("/{$}", page)
		mux.HandleFunc("/index.html", page)
		for _, address := range signin.Addresses {
			mux.Handle(address, s.SignIn)
		}
	}
	return s.outside(mux), nil
}

// HTTPServer returns a server with time limits, for an address such as
// "127.0.0.1:8790".
func HTTPServer(address string, h http.Handler, log *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       uploadTime,
		WriteTimeout:      answerTime,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
}

// outside is around everything: it catches panics, sets the headers that every
// answer has, and refuses requests that did not come from Hearsay's own page.
func (s *server) outside(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler {
				panic(v) // net/http ends the connection and logs nothing
			}
			// net/http would log the value, which can hold what was said.
			s.Log.Error("panic", "at", callers())
			// Handlers write last, so nearly always nothing was written yet.
			failure(internal).write(w)
		}()
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("Permissions-Policy", "microphone=(self), screen-wake-lock=(self), camera=(), geolocation=()")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if !s.knownHost(r.Host) {
			failure(wrongHost).write(w)
			return
		}
		// Signing in comes back from the provider's website, with a GET.
		read := r.Method == http.MethodGet || r.Method == http.MethodHead
		if (!read || strings.HasPrefix(r.URL.Path, "/api/")) && !sameOrigin(r) {
			failure(forbidden).write(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// callers lists the functions that led to a panic, without their arguments.
func callers() []string {
	pc := make([]uintptr, 24)
	frames := runtime.CallersFrames(pc[:runtime.Callers(3, pc)])
	var out []string
	for {
		f, more := frames.Next()
		out = append(out, fmt.Sprintf("%s:%d", f.Function, f.Line))
		if !more {
			return out
		}
	}
}

// reply is an answer that is ready to write.
type reply struct {
	status int
	body   any // as JSON, unless there is a sound
	sound  []byte
	kind   string // of the sound
	code   code   // of a failure
	reason string // of a failure, for the log: always one of our own words
}

func ok(body any) reply { return reply{status: http.StatusOK, body: body} }

func failure(c code) reply {
	return reply{status: statuses[c], code: c, body: map[string]any{"error": map[string]code{"code": c}}}
}

func (a reply) write(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	if a.sound != nil {
		w.Header().Set("Content-Type", a.kind)
		w.WriteHeader(a.status)
		_, _ = w.Write(a.sound)
		return
	}
	data, err := json.Marshal(a.body)
	if err != nil {
		panic("an answer can't be written as JSON")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(a.status)
	_, _ = w.Write(data)
}

// api reads a request of at most limit bytes and one of the content types, and
// has step answer it. None of the types is one that another website could send
// without the browser asking Hearsay first, and Hearsay never agrees.
func (s *server) api(name string, limit int64, types map[string]bool, step func(r *http.Request, body []byte) reply) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a := func() reply {
			select {
			case s.slots <- struct{}{}:
				defer func() { <-s.slots }()
			default:
				return because(busy, "too many requests at once")
			}
			if types != nil && !types[mediaType(r)] {
				return because(unsupportedMedia, "content type")
			}
			// Reading to the end is also what lets net/http notice a hang-up.
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
			if err != nil {
				return unread(err)
			}
			// Otherwise the time limit for uploading would end the step.
			_ = http.NewResponseController(w).SetReadDeadline(time.Time{})
			return step(r, body)
		}()
		// net/http also ends the context when an upload takes too long, but
		// then somebody is still there.
		if r.Context().Err() != nil && a.code != slow {
			panic(http.ErrAbortHandler) // hung up: there is nobody to answer
		}
		if a.code != "" {
			s.Log.Warn("a request failed", "step", name, "code", string(a.code), "reason", a.reason, "ms", time.Since(start).Milliseconds())
		}
		a.write(w)
	}
}
