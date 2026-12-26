package translate

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// AnthropicURL is where Anthropic's own API is.
const AnthropicURL = "https://api.anthropic.com/v1"

// anthropicVersion no longer accepts temperature, for any model.
const anthropicVersion = "2026-10-21"

// Anthropic is a Claude model behind Anthropic's Messages API. It sends each
// request once: whoever calls it decides whether to try again.
type Anthropic struct {
	URL    string // up to and including /v1; "" means AnthropicURL
	Model  string
	Key    string         // an API key that is limited to one workspace
	Extra  map[string]any // more request fields; they replace the ones set here
	Client *http.Client   // nil means http.DefaultClient
}

// The kinds of failure that need different handling. Use errors.Is.
// ErrCutOff is another.
var (
	// ErrKey means the key is missing, wrong, or not allowed to do this.
	// Trying again can't help.
	ErrKey = errors.New("the translation server did not accept the API key")
	// ErrLimit means the account has sent too much or spent too much.
	ErrLimit = errors.New("the translation account has reached a limit")
	// ErrOverloaded means the server is too busy, whoever asks.
	ErrOverloaded = errors.New("the translation server is overloaded")
	// ErrRefused means the model declined. The same model will do so again.
	ErrRefused = errors.New("the model refused to translate this")

	errAnswer = errors.New("the translation server answered with an error")
)

// AnswerError is an error answer from the server. It leaves out the server's
// message, which may repeat what the person said.
type AnswerError struct {
	Kind       error // ErrKey, ErrLimit, ErrOverloaded or another
	Status     int
	Type       string        // Anthropic's name for the error, if it is a known one
	RetryAfter time.Duration // how long the server said to wait, or 0
}

func (e *AnswerError) Error() string {
	s := fmt.Sprintf("%v (%s)", e.Kind, strings.TrimSpace(strconv.Itoa(e.Status)+" "+e.Type))
	if e.RetryAfter > 0 {
		s += fmt.Sprintf(", wait %v", e.RetryAfter)
	}
	return s
}

func (e *AnswerError) Unwrap() error { return e.Kind }

// errorTypes are the ones safe to show, with their kinds.
var errorTypes = map[string]error{
	"authentication_error":  ErrKey,
	"permission_error":      ErrKey,
	"billing_error":         ErrLimit,
	"rate_limit_error":      ErrLimit,
	"overloaded_error":      ErrOverloaded,
	"invalid_request_error": errAnswer,
	"not_found_error":       errAnswer, // often a wrong model name
	"conflict_error":        errAnswer,
	"request_too_large":     errAnswer,
	"api_error":             errAnswer,
	"timeout_error":         errAnswer,
}

func answerError(resp *http.Response, data []byte) error {
	var reply struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	json.Unmarshal(data, &reply) // a proxy may answer with something else
	e := &AnswerError{Kind: errAnswer, Status: resp.StatusCode}
	if kind, ok := errorTypes[reply.Error.Type]; ok {
		e.Kind, e.Type = kind, reply.Error.Type
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		e.Kind = ErrKey
	case http.StatusPaymentRequired, http.StatusTooManyRequests:
		e.Kind = ErrLimit
	case 529:
		e.Kind = ErrOverloaded
	case http.StatusBadRequest:
		// A spend limit that the owner set looks like a bad request. Only the
		// documented start of the message tells them apart.
		if strings.HasPrefix(reply.Error.Message, "You have reached your specified") {
			e.Kind = ErrLimit
		}
	}
	if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && s > 0 {
		e.RetryAfter = time.Duration(s) * time.Second
	}
	return e
}

func (a *Anthropic) url() string {
	return strings.TrimRight(cmp.Or(a.URL, AnthropicURL), "/")
}

func (a *Anthropic) account() string { return a.url() + " " + a.Key }

func (a *Anthropic) Translate(ctx context.Context, r Request) (Result, error) {
	if a.Key == "" {
		return Result{}, fmt.Errorf("%w: there is none", ErrKey)
	}
	system, err := prompt(r)
	if err != nil {
		return Result{}, err
	}
	body := map[string]any{
		"model": a.Model,
		// Thinking counts towards this, so it is more than a translation needs.
		"max_tokens": 4096,
		"system":     system,
		"messages":   []map[string]string{{"role": "user", "content": "<speech>" + clean(r.Text) + "</speech>"}},
	}
	// Only the Haiku models can turn thinking off. Sonnet 5.6 and Opus 5.6
	// refuse a request that tries, and think least at low effort.
	if strings.HasPrefix(a.Model, "claude-haiku-") {
		body["thinking"] = map[string]string{"type": "disabled"}
	} else {
		body["output_config"] = map[string]string{"effort": "low"}
	}
	maps.Copy(body, a.Extra)
	data, err := json.Marshal(body)
	if err != nil {
		return Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", a.url()+"/messages", bytes.NewReader(data))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Anthropic-Version", anthropicVersion)
	req.Header.Set("Authorization", "Bearer "+a.Key)
	resp, err := cmp.Or(a.Client, http.DefaultClient).Do(req)
	if err != nil {
		return Result{}, unanswered(ctx, err)
	}
	defer resp.Body.Close()
	data, err = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Result{}, unanswered(ctx, err)
	}
	if resp.StatusCode != http.StatusOK {
		return Result{}, answerError(resp, data)
	}
	var reply struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StopReason string `json:"stop_reason"`
		Usage      struct {
			Details struct {
				Thinking int `json:"thinking_tokens"`
			} `json:"output_tokens_details"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return Result{}, errors.New("the translation server's answer could not be read")
	}
	out := Result{Reasoned: reply.Usage.Details.Thinking > 0}
	var text strings.Builder
	for _, block := range reply.Content {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
		case "thinking", "redacted_thinking":
			out.Reasoned = true
		}
	}
	out.Text = strings.TrimSpace(clean(text.String()))
	switch reply.StopReason {
	case "end_turn":
	case "max_tokens", "model_context_window_exceeded":
		return out, ErrCutOff
	case "refusal":
		return Result{}, ErrRefused // what came before it is not complete
	default:
		return Result{}, errors.New("the model stopped for an unknown reason")
	}
	if out.Text == "" {
		return out, errors.New("the translation was empty")
	}
	return out, nil
}
