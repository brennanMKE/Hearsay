package signin

import (
	"net/http"

	"github.com/Kolonnade/Portiko/provider"
	"github.com/Kolonnade/Portiko/rp/session"
)

// Trust makes the guard accept the certificate of a stand-in.
func (g *Guard) Trust(t http.RoundTripper) { g.http.Transport = wordless{t} }

func (g *Guard) Store() session.Store     { return g.store }
func (g *Guard) SetStore(s session.Store) { g.store = s }

var WordsFor = func(header string) string { return wordsFor(header).language }

// SetMailer replaces the mail server.
func (c *Config) SetMailer(m provider.Mailer) { c.mailer = m }
