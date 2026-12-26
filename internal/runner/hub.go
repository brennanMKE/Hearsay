package runner

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
	"github.com/brennanMKE/Hearsay/internal/translate"
)

const (
	// claimWait is how long a claim waits for work before it answers 204.
	claimWait = 25 * time.Second
	// away is how long after its last request a runner still counts as there.
	away = 10 * time.Second
	// pickUp is how long work waits for a runner that is there.
	pickUp = 5 * time.Second
	// warmEvery is less than local servers keep an unused model.
	warmEvery = 10 * time.Minute
	// largest fits a full request or translation in any alphabet.
	largest = 256 << 10
)

// Hub is the server's end. It is a translate.Translator that gives each request
// to a runner, and the http.Handler that runners call.
type Hub struct {
	key  [sha256.Size]byte // the hash of it
	jobs chan *work
	done chan struct{}
	end  sync.Once

	mu      sync.Mutex
	open    map[string]*work // that somebody waits for
	waiting int              // claims that wait for work
	seen    time.Time
	warmed  time.Time
	hosted  string
}

type work struct {
	job
	taken    bool        // by a runner; the hub's lock guards it
	answered chan answer // has room for one
}

// NewHub returns a hub for runners whose key has this SHA-256.
func NewHub(key [sha256.Size]byte) *Hub {
	return &Hub{key: key, jobs: make(chan *work), done: make(chan struct{}), open: map[string]*work{}}
}

// Close sends waiting runners away, so that the server can stop.
func (h *Hub) Close() { h.end.Do(func() { close(h.done) }) }

// Hosted is who else gets the words, as the runner last said, or "" before that.
func (h *Hub) Hosted() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.hosted
}

func (h *Hub) isThere() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.waiting > 0 || time.Since(h.seen) < away {
		return true
	}
	for _, w := range h.open {
		if w.taken {
			return true
		}
	}
	return false
}

// Translate has a runner do it. Without one it fails at once with ErrDown.
func (h *Hub) Translate(ctx context.Context, r translate.Request) (translate.Result, error) {
	if !h.isThere() {
		return translate.Result{}, translate.ErrDown
	}
	w := &work{job: job{rand.Text(), r}, answered: make(chan answer, 1)}
	h.mu.Lock()
	h.open[w.ID] = w
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.open, w.ID)
	}()
	late := time.NewTimer(pickUp)
	defer late.Stop()
	select {
	case h.jobs <- w:
	case <-late.C:
		return translate.Result{}, translate.ErrDown
	case <-h.done:
		return translate.Result{}, translate.ErrDown
	case <-ctx.Done():
		return translate.Result{}, ctx.Err()
	}
	select {
	case a := <-w.answered:
		return translate.Result{Text: a.Text, Reasoned: a.Reasoned}, errorFor(a.Error)
	case <-ctx.Done():
		return translate.Result{}, ctx.Err()
	}
}

// Warm has the runner translate a word, so that a local model is loaded before
// somebody needs it. Call it when a person comes. It returns at once.
func (h *Hub) Warm() {
	if !h.isThere() {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if time.Since(h.warmed) < warmEvery {
		return
	}
	h.warmed = time.Now()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), jobTime)
		defer cancel()
		_, _ = h.Translate(ctx, translate.Request{Text: "Hello", From: "en", To: "es"})
	}()
}

// ServeHTTP answers runners. Anybody else gets 401.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	given := sha256.Sum256([]byte(key))
	if !ok || subtle.ConstantTimeCompare(given[:], h.key[:]) != 1 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	switch r.URL.Path {
	case claimPath:
		h.claim(w, r)
	case finishPath:
		h.finish(w, r)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func read(w http.ResponseWriter, r *http.Request, to any) bool {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, largest)).Decode(to) != nil {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	return true
}

func (h *Hub) claim(w http.ResponseWriter, r *http.Request) {
	var c claim
	if !read(w, r, &c) {
		return
	}
	if c.Version != Version {
		w.WriteHeader(http.StatusUpgradeRequired)
		return
	}
	switch c.Hosted {
	case settings.HostedNone, settings.HostedAnthropic, settings.HostedCompany:
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	h.mu.Lock()
	h.hosted = c.Hosted
	h.waiting++
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.waiting--
		h.seen = time.Now()
	}()
	end := time.NewTimer(claimWait)
	defer end.Stop()
	select {
	case next := <-h.jobs:
		h.mu.Lock()
		next.taken = true
		h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(next.job)
	case <-end.C:
		w.WriteHeader(http.StatusNoContent)
	case <-h.done:
		w.WriteHeader(http.StatusNoContent)
	case <-r.Context().Done():
	}
}

func (h *Hub) finish(w http.ResponseWriter, r *http.Request) {
	var a answer
	if !read(w, r, &a) {
		return
	}
	h.mu.Lock()
	next := h.open[a.ID]
	delete(h.open, a.ID)
	h.seen = time.Now()
	h.mu.Unlock()
	if next == nil {
		w.WriteHeader(http.StatusGone) // nobody waits for it any more
		return
	}
	next.answered <- a
	w.WriteHeader(http.StatusNoContent)
}
