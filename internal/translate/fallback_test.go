package translate

import (
	"context"
	"errors"
	"testing"
)

func TestFallbackUsesTheNextModel(t *testing.T) {
	for _, first := range []*standIn{
		{status: 529}, {status: 500}, {status: 404},
		{status: 200, reply: `{"stop_reason":"refusal"}`},
		{status: 200, reply: `{"stop_reason":"max_tokens"}`},
	} {
		second := &standIn{status: 200, reply: goodReply}
		third := &standIn{status: 200, reply: goodReply}
		f := &Fallback{Translators: []Translator{first.start(t, "claude-haiku-5-5"), second.start(t, "claude-sonnet-5-6"), third.start(t, "claude-opus-5-6")}}
		out, err := f.Translate(context.Background(), hola)
		if err != nil || out.Text != "Hello" || first.count != 1 || second.count != 1 || third.count != 0 {
			t.Errorf("%d: got %+v, %v after %d, %d, %d requests", first.status, out, err, first.count, second.count, third.count)
		}
	}
}

func TestFallbackSkipsTheSameAccount(t *testing.T) {
	for status, kind := range map[int]error{401: ErrKey, 429: ErrLimit} {
		claude := &standIn{status: status}
		haiku := claude.start(t, "claude-haiku-5-5")
		sonnet := *haiku
		sonnet.Model = "claude-sonnet-5-6"
		if _, err := (&Fallback{Translators: []Translator{haiku, &sonnet}}).Translate(context.Background(), hola); !errors.Is(err, kind) || claude.count != 1 {
			t.Errorf("%d: got %v after %d requests", status, err, claude.count)
		}
		other := serve(t, 200, `{"choices":[{"message":{"content":"Hi"}}]}`, nil)
		out, err := (&Fallback{Translators: []Translator{haiku, &sonnet, other}}).Translate(context.Background(), hola)
		if err != nil || out.Text != "Hi" || claude.count != 2 {
			t.Errorf("%d: another account was not tried: %+v, %v after %d requests", status, out, err, claude.count)
		}
	}
}

func TestFallbackCheck(t *testing.T) {
	bad := errors.New("wrong language")
	first := &standIn{status: 200, reply: `{"content":[{"type":"text","text":"Hallo"}],"stop_reason":"end_turn"}`}
	second := &standIn{status: 200, reply: goodReply}
	f := &Fallback{
		Translators: []Translator{first.start(t, "claude-haiku-5-5"), second.start(t, "claude-sonnet-5-6")},
		Check: func(_ Request, out Result) error {
			if out.Text != "Hello" {
				return bad
			}
			return nil
		},
	}
	if out, err := f.Translate(context.Background(), hola); err != nil || out.Text != "Hello" {
		t.Errorf("got %+v, %v", out, err)
	}
	f.Translators = f.Translators[:1]
	if out, err := f.Translate(context.Background(), hola); !errors.Is(err, bad) || out.Text != "" {
		t.Errorf("a bad answer was returned: %+v, %v", out, err)
	}
}

func TestFallbackStops(t *testing.T) {
	s := &standIn{status: 200, reply: goodReply}
	a := s.start(t, "claude-haiku-5-5")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (&Fallback{Translators: []Translator{a, a}}).Translate(ctx, hola); !errors.Is(err, context.Canceled) || s.count != 0 {
		t.Errorf("got %v after %d requests", err, s.count)
	}
	if _, err := (&Fallback{}).Translate(context.Background(), hola); err == nil {
		t.Error("no translators should fail")
	}
}
