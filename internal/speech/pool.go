// Package speech calls the speech servers in the settings.
//
// No error holds a token, an address, anything that was said, or any part of
// a server's reply. The package logs nothing.
package speech

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/brennanMKE/Hearsay/internal/settings"
)

// Why no server did the work. Tell them apart with errors.Is.
var (
	// ErrBusy means that at least one server is up, but its queue is full.
	// It is worth trying again after a second or so.
	ErrBusy = errors.New("busy")
	// ErrDown means that no server works.
	ErrDown = errors.New("down")
	// ErrRefused means that a server does not accept the token in the settings.
	ErrRefused = errors.New("the token was refused")
)

// errUnsuited means that a server is up, but does not do what is asked.
var errUnsuited = errors.New("not something the server does")

// Rejected means that the request itself is wrong, so that another server
// would say the same. Find it with errors.As.
type Rejected struct {
	Name   string // of the kind of server, such as Earshot
	Status int
	Code   string // from the server's contract, or "" if it sent another
}

func (r *Rejected) Error() string {
	return strings.TrimSpace(fmt.Sprintf("%s rejected the request: HTTP %d %s", r.Name, r.Status, r.Code))
}

// codes are the ones in the contracts of Earshot and Mouthpiece. Others are
// not repeated, because a reply could hold anything.
var codes = map[string]bool{
	"bad_request": true, "unauthorized": true, "too_large": true,
	"unsupported_media": true, "format_unavailable": true, "no_speech": true,
	"busy": true, "unavailable": true,
}

const (
	// connectTime is short, so that a Mac that is asleep does not hold up a turn.
	connectTime = 3 * time.Second
	// restTime is how long a server that was down is passed over.
	restTime = time.Minute
	// largeBody is the size above which a server is asked before sending.
	largeBody = 16 << 10
)

// pool sends requests to the first server of one kind that can take them.
type pool struct {
	name    string
	servers []settings.Server
	client  *http.Client
	now     func() time.Time

	mu    sync.Mutex
	until []time.Time // when each server's rest ends
}

func newPool(name string, servers []settings.Server) *pool {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: connectTime}).DialContext
	transport.TLSHandshakeTimeout = connectTime
	transport.Proxy = nil // speech goes only to the servers in the settings
	// A kept connection to a Mac that has gone to sleep looks fine, and then
	// hangs. A new one fails after connectTime.
	transport.DisableKeepAlives = true
	return &pool{
		name:    name,
		servers: servers,
		client: &http.Client{
			Transport: transport,
			// Following one could take the speech somewhere else.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now:   time.Now,
		until: make([]time.Time, len(servers)),
	}
}

type call struct {
	method, path string
	contentType  string
	body         []byte
	maxReply     int64
	// quick is how long a server gets when another is waiting to be tried,
	// and slow is how long the last one gets.
	quick, slow time.Duration
	// read takes the body of a 200, and reports whether it is what this kind
	// of server sends. It may be called again for another server.
	read func(body []byte) bool

	// The rest is for servers that differ, and may be left out.

	// skip reports that a server is known not to do what is asked.
	skip func(server int) bool
	// prepare returns the body for one server, just before it is tried. It may
	// ask the server first. The other results are as for try, and the error can
	// also be errUnsuited.
	prepare func(ctx context.Context, server int) (body []byte, reason string, err error)
}

// do tries the servers in order. A busy or down one means the next, and a
// down one then rests. Servers that rest are tried only if the others are all
// down. The error is ErrBusy, ErrDown, ErrRefused, a *Rejected, or the
// context's. It is errUnsuited if every server is up and unsuited.
func (p *pool) do(ctx context.Context, c call) error {
	awake, resting := p.order()
	if c.skip != nil {
		awake = slices.DeleteFunc(awake, c.skip)
		resting = slices.DeleteFunc(resting, c.skip)
	}
	busy := false
	var reasons []string
	for n, i := range append(awake, resting...) {
		if busy && n >= len(awake) {
			break
		}
		limit := c.slow
		if n+1 < len(awake) {
			limit = c.quick
		}
		var reason string
		var err error
		if c.prepare != nil {
			c.body, reason, err = c.prepare(ctx, i)
		}
		if reason == "" && err == nil {
			reason, err = p.try(ctx, p.servers[i], c, limit)
		}
		if ctx.Err() != nil && (err != nil || reason != "") {
			return ctx.Err() // says nothing about the server
		}
		switch {
		case errors.Is(err, errUnsuited):
			continue
		case errors.Is(err, ErrBusy):
			busy = true
			reason = "is busy"
			p.rest(i, false)
		case err != nil:
			p.rest(i, false)
			return err
		case reason == "":
			p.rest(i, false)
			return nil
		default:
			p.rest(i, true)
		}
		reasons = append(reasons, fmt.Sprintf("server %d %s", i+1, reason))
	}
	if len(reasons) == 0 && len(p.servers) > 0 {
		return errUnsuited
	}
	why := ErrDown
	if busy {
		why = ErrBusy
	}
	if len(reasons) == 0 {
		reasons = []string{"there are no servers"}
	}
	return fmt.Errorf("%s: %w: %s", p.name, why, strings.Join(reasons, ", "))
}

// order returns the numbers of the servers, in the order of the settings.
func (p *pool) order() (awake, resting []int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	for i, until := range p.until {
		if now.Before(until) {
			resting = append(resting, i)
		} else {
			awake = append(awake, i)
		}
	}
	return awake, resting
}

func (p *pool) rest(i int, down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.until[i] = time.Time{}
	if down {
		p.until[i] = p.now().Add(restTime)
	}
}

// try asks one server. If it is down, the reason says how. An error is an
// answer from a server that is up.
func (p *pool) try(ctx context.Context, s settings.Server, c call, limit time.Duration) (reason string, err error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, c.method, s.URL+c.path, bytes.NewReader(c.body))
	if err != nil {
		return "has a wrong address", nil
	}
	if c.contentType != "" {
		req.Header.Set("Content-Type", c.contentType)
	}
	if token := s.Token.Reveal(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if len(c.body) > largeBody {
		// A busy server answers without reading the body, and then closes. Cut
		// off while sending, Go can lose that answer, and the server would seem
		// to be down. So wait up to a second for it to agree to read.
		req.Header.Set("Expect", "100-continue")
	}
	// Go's own errors can hold the address and parts of the reply.
	res, err := p.client.Do(req)
	if err != nil {
		return unanswered(err), nil
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, c.maxReply+1))
	if err != nil {
		return unanswered(err), nil
	}
	if res.StatusCode == http.StatusOK {
		if int64(len(body)) > c.maxReply {
			return "sent too long a reply", nil
		}
		if !c.read(body) {
			return "sent an unexpected reply", nil
		}
		return "", nil
	}

	var reply struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &reply) // no code is fine
	code := reply.Error.Code
	if !codes[code] {
		code = ""
	}
	switch res.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return "", fmt.Errorf("%s: %w", p.name, ErrRefused)
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity:
		return "", &Rejected{Name: p.name, Status: res.StatusCode, Code: code}
	case http.StatusServiceUnavailable:
		if code == "busy" {
			return "", ErrBusy
		}
	}
	// Not in the contracts, or "unavailable". Something else may be there, such
	// as a proxy whose server is off.
	return fmt.Sprintf("answered HTTP %d", res.StatusCode), nil
}

func unanswered(err error) string {
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return "did not answer in time"
	}
	return "can't be reached"
}
