package settings

import (
	"net/url"
	"strings"
)

// What Hosted answers. The page has a sentence for each, so they are fixed
// words, and never an address or the name of a model.
const (
	HostedNone      = "none"      // the words stay on this computer or a private network
	HostedAnthropic = "anthropic" // they go to Anthropic
	HostedCompany   = "company"   // they go to somebody else, or not only to Anthropic
)

// Hosted says who may get the words that people say, to translate them. It
// counts every translator in the settings, because any of them can be next.
//
// A name that anyone could own counts as a company, even if it happens to lead
// to a private network: better to warn once too often.
func (s Settings) Hosted() string {
	hosted := HostedNone
	for _, t := range s.Translator {
		host := ""
		if u, err := url.Parse(t.URL); err == nil {
			host = strings.ToLower(u.Hostname())
		}
		switch {
		case host == "anthropic.com" || strings.HasSuffix(host, ".anthropic.com"):
			if hosted == HostedNone {
				hosted = HostedAnthropic
			}
		// Behind a nearby address of this kind there may be a gateway.
		case t.Kind == Anthropic || !encryptedOrNear(host):
			hosted = HostedCompany
		}
	}
	return hosted
}
