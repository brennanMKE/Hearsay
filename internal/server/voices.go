package server

import (
	"context"
	"sync"
	"time"
)

const (
	// voicesTime is for the voice servers to say what they speak.
	voicesTime = 10 * time.Second
	// voicesWait is how long somebody who opens the page waits for that.
	voicesWait = time.Second
)

// voices is what the voice servers last said that they speak.
type voices struct {
	mu     sync.Mutex
	asking chan struct{} // closed when the answer is in; nil if nobody asks
	known  bool
	list   map[string][]string // by language; not changed once it is here
}

// voices returns the voices of each language, and whether they are known. It
// waits only briefly. The asking goes on without the request, so that a later
// one gets the answer. Until then the last answer holds.
func (s *server) voices(ctx context.Context) (map[string][]string, bool) {
	v := &s.spoken
	v.mu.Lock()
	if v.asking == nil {
		v.asking = make(chan struct{})
		go s.askVoices(v.asking)
	}
	answered := v.asking
	v.mu.Unlock()

	select {
	case <-answered:
	case <-time.After(voicesWait):
	case <-ctx.Done():
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.list, v.known
}

func (s *server) askVoices(answered chan struct{}) {
	var list map[string][]string
	known := false
	defer func() {
		// Nothing else would catch it here, and it would end the program.
		if recover() != nil {
			s.Log.Error("panic", "at", callers())
		}
		v := &s.spoken
		v.mu.Lock()
		defer v.mu.Unlock()
		v.list, v.known, v.asking = list, known, nil
		close(answered)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), voicesTime)
	defer cancel()
	got, err := s.Interpreter.Languages(ctx)
	if err != nil {
		why := failed(err)
		s.Log.Warn("the voices are not known", "code", string(why.code), "reason", why.reason)
		return
	}
	list, known = got, true
}
