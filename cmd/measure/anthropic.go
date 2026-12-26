package main

import (
	"errors"

	"github.com/brennanMKE/Hearsay/internal/translate"
)

// anthropic returns a translator for Anthropic's API with the settings of s.
func anthropic(s *translate.Server) (translate.Translator, error) {
	if s.SkipThinking {
		return nil, errors.New("-skip-thinking doesn't work with -anthropic")
	}
	if s.Token == "" {
		return nil, errors.New("put the API key in HEARSAY_MODEL_TOKEN")
	}
	a := &translate.Anthropic{URL: s.URL, Model: s.Model, Key: s.Token, Extra: s.Extra}
	if a.URL == localServer {
		a.URL = translate.AnthropicURL
	}
	return a, nil
}
