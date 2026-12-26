package server

import (
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

// policy lets the page use only its own files. Sound that it was sent plays
// from a blob, and the silence that unlocks sound on iPhone can be a data URL.
const policy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"font-src 'self'; media-src 'self' blob: data:; connect-src 'self'; manifest-src 'self'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func validHost(host string) bool {
	u, err := url.Parse("https://" + host)
	return err == nil && u.Host == host && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(host, "*, ")
}

// plainHost makes two ways to write the same host equal.
func plainHost(host string) string {
	return strings.TrimSuffix(strings.ToLower(host), ":443")
}

// knownHost stops a website from pointing its own name at this computer, which
// would make its pages look like Hearsay's own to a browser.
func (s *server) knownHost(host string) bool {
	return s.hosts[plainHost(host)] || loopback(host)
}

func loopback(host string) bool {
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	}
	if strings.EqualFold(name, "localhost") {
		return true
	}
	ip, err := netip.ParseAddr(strings.Trim(name, "[]"))
	return err == nil && ip.IsLoopback()
}

// sameOrigin refuses what a browser says came from another website. Browsers
// send Sec-Fetch-Site with every request to HTTPS, and older ones at least send
// Origin with a POST. Without either, it is not a browser, or it was one that
// first had to ask about the content type; see api.
//
// A program can send any header. This does not say who someone is.
func sameOrigin(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return false
	}
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return true
	}
	u, err := url.Parse(origins[0])
	if err != nil || len(origins) > 1 || plainHost(u.Host) != plainHost(r.Host) {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && loopback(r.Host)
}
