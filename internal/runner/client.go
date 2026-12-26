package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

const (
	workers = 2 // so that a slow translation doesn't hold up the next
	// jobTime is a little less than the server waits.
	jobTime = 28 * time.Second
	// callTime is longer than the server holds a claim open.
	callTime = claimWait + 10*time.Second
	longest  = 30 * time.Second // between tries
)

// Client is the runner: it asks a server for work and does it.
type Client struct {
	Server     string // such as https://hearsay.example.com
	Key        string
	Hosted     string // who gets the words, from settings.Settings.Hosted
	Translator translate.Translator
	Log        *slog.Logger
	HTTP       *http.Client  // nil for one that follows no redirects
	Pause      time.Duration // the first wait after a failure; 0 is a second
}

// CheckServer refuses an address where the key and the words would cross a
// network in the clear.
func CheckServer(address string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(address), "/"))
	if err != nil || u.Host == "" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("give the server's address, such as https://hearsay.example.com")
	}
	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return "", errors.New("the server's address must start with https://")
	}
	return u.Scheme + "://" + u.Host, nil
}

// Run works until ctx ends. It finishes the work in hand first. Any failure to
// reach the server is tried again, so the two can start in either order.
func (c *Client) Run(ctx context.Context) {
	if c.HTTP == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.MaxIdleConnsPerHost = 2 * workers
		c.HTTP = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	if c.Pause == 0 {
		c.Pause = time.Second
	}
	var all sync.WaitGroup
	for range workers {
		all.Go(func() { c.work(ctx) })
	}
	all.Wait()
}

func (c *Client) work(ctx context.Context) {
	pause, failing := c.Pause, false
	for ctx.Err() == nil {
		var next job
		status, err := c.call(ctx, claimPath, claim{Version, c.Hosted}, &next)
		if ctx.Err() != nil && status != http.StatusOK {
			return
		}
		if err == nil {
			err = refusal(status)
		}
		if err != nil {
			c.Log.Warn("no work from the server; trying again", "in", pause.String(), "why", err.Error())
			failing = true
			wait(ctx, pause)
			pause = min(2*pause, longest)
			continue
		}
		if failing {
			c.Log.Info("the server answers again")
		}
		pause, failing = c.Pause, false
		if status == http.StatusOK {
			c.do(context.WithoutCancel(ctx), next)
		}
	}
}

func refusal(status int) error {
	switch status {
	case http.StatusOK, http.StatusNoContent:
		return nil
	case http.StatusUnauthorized:
		return errors.New("it doesn't accept this runner's key")
	case http.StatusUpgradeRequired:
		return errors.New("it has another version of Hearsay")
	case http.StatusNotFound:
		return errors.New("it isn't set up for a runner")
	}
	return fmt.Errorf("it answered %d", status)
}

func (c *Client) do(ctx context.Context, next job) {
	began := time.Now()
	inner, cancel := context.WithTimeout(ctx, jobTime)
	defer cancel()
	out, err := c.Translator.Translate(inner, next.Request)
	a := answer{ID: next.ID, Text: out.Text, Reasoned: out.Reasoned, Error: wordFor(err)}
	if err != nil {
		a.Text = ""
	}
	// Never what was said, nor the text of an error.
	if line := c.Log.With("ms", time.Since(began).Milliseconds()); err != nil {
		line.Warn("not translated", "why", a.Error)
	} else {
		line.Info("translated")
	}
	for try := 1; try <= 3; try++ {
		if status, err := c.call(ctx, finishPath, a, nil); err == nil && status < 500 {
			return
		}
		wait(ctx, c.Pause)
	}
	c.Log.Warn("an answer could not be sent")
}

// call sends JSON, and reads JSON from a 200 answer if out is there.
func (c *Client) call(ctx context.Context, path string, in, out any) (status int, err error) {
	ctx, cancel := context.WithTimeout(ctx, callTime)
	defer cancel()
	data, err := json.Marshal(in)
	if err != nil {
		return 0, errors.New("the request could not be written")
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Server+path, bytes.NewReader(data))
	if err != nil {
		return 0, errors.New("the address is wrong")
	}
	r.Header.Set("Authorization", "Bearer "+c.Key)
	r.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(r)
	if err != nil {
		return 0, errors.New("it can't be reached")
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, largest))
	if err != nil {
		return 0, errors.New("its answer broke off")
	}
	if res.StatusCode == http.StatusOK && out != nil && json.Unmarshal(body, out) != nil {
		return 0, errors.New("it doesn't answer like Hearsay")
	}
	return res.StatusCode, nil
}

func wait(ctx context.Context, d time.Duration) {
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
}
