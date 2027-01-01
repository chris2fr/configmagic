// Package auth answers "who is asking?" for configmagic-server (design/configmagic-server.md,
// section 3). A backend turns a request into an Identity; what that person may do is decided
// elsewhere. Today there is one backend, Header: a sign-in proxy in front says who it is.
package auth

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Identity is who a request comes from.
type Identity struct {
	Email   string // lower-cased; the key everywhere (lists, Fossil logins, audit)
	Subject string // the backend's stable id, for the audit log (empty when it has none)
	// Sub is the sign-in service's own identifier of the person (the OpenID "sub"), which a
	// change of e-mail address does not change. Empty when the backend has none.
	Sub           string
	EmailVerified bool // a backend that cannot tell says false
	Groups        []string
	Source        string // which backend said so
}

// Authenticator is one way of knowing who is asking.
type Authenticator interface {
	Name() string
	// Identity returns (nil, nil) when the request carries nothing this backend
	// understands, and an error when it carries something wrong.
	Identity(r *http.Request) (*Identity, error)
}

// Chain tries the backends in order. The first identity wins; an error stops the request,
// so a bad credential never falls through to a weaker backend.
type Chain []Authenticator

// Name implements Authenticator.
func (c Chain) Name() string { return "chain" }

// Identity implements the chain's rule.
func (c Chain) Identity(r *http.Request) (*Identity, error) {
	for _, a := range c {
		id, err := a.Identity(r)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.Name(), err)
		}
		if id != nil {
			return id, nil
		}
	}
	return nil, nil
}

// Header trusts a header filled by a sign-in proxy, but only when the request comes from
// one of the proxies' addresses; from anyone else the header is ignored as if absent.
type Header struct {
	Header string // e.g. X-Forwarded-Email
	// SubjectHeader, if set, is the header the proxy fills with the "sub". The proxy must set
	// or remove it on every request: a value it lets through from the person would be believed.
	SubjectHeader string
	Trusted       []netip.Prefix // peers allowed to set it
}

// Loopback is the default set of trusted proxies: this machine.
var Loopback = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128")}

// Name implements Authenticator.
func (h *Header) Name() string { return "header" }

// Identity implements Authenticator.
func (h *Header) Identity(r *http.Request) (*Identity, error) {
	if !h.trusts(r.RemoteAddr) {
		return nil, nil
	}
	v := r.Header.Get(h.Header)
	if strings.TrimSpace(v) == "" {
		return nil, nil
	}
	e := strings.ToLower(strings.TrimSpace(v))
	if len(e) > 254 || !strings.Contains(e, "@") || strings.ContainsAny(e, " \t\r\n,;<>\"'") {
		return nil, errors.New("the header does not hold one e-mail address")
	}
	id := &Identity{Email: e, Subject: e, Source: "header"}
	if h.SubjectHeader != "" {
		sub := strings.TrimSpace(r.Header.Get(h.SubjectHeader))
		if !validSub(sub) {
			return nil, errors.New("the header does not hold one identifier")
		}
		id.Sub = sub
		if sub != "" {
			id.Subject = sub
		}
	}
	return id, nil
}

func (h *Header) trusts(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	a, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range h.Trusted {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// ParsePrefixes reads addresses and CIDR ranges ("127.0.0.1", "10.0.0.0/8", "::1").
// A range that covers every address is refused: trusting the whole world is no trust.
func ParsePrefixes(list []string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, s := range list {
		s = strings.TrimSpace(s)
		var p netip.Prefix
		if strings.Contains(s, "/") {
			var err error
			if p, err = netip.ParsePrefix(s); err != nil {
				return nil, fmt.Errorf("%q is not an address or a range like 10.0.0.0/8", s)
			}
		} else {
			a, err := netip.ParseAddr(s)
			if err != nil {
				return nil, fmt.Errorf("%q is not an address or a range like 10.0.0.0/8", s)
			}
			p = netip.PrefixFrom(a, a.BitLen())
		}
		p = p.Masked()
		if p.Bits() == 0 {
			return nil, fmt.Errorf("%q covers every address: list the proxies, not the world", s)
		}
		out = append(out, p)
	}
	return out, nil
}

// TrustEveryone is for tests only: a header backend that believes any peer.
func TrustEveryone(header string) *Header {
	return &Header{Header: header, Trusted: []netip.Prefix{netip.MustParsePrefix("0.0.0.0/1"), netip.MustParsePrefix("128.0.0.0/1")}}
}

// validSub says whether s can be a "sub": none at all, or printable ASCII without a comma,
// 255 characters at most (OpenID Connect).
func validSub(s string) bool {
	return len(s) <= 255 && !strings.ContainsFunc(s, func(r rune) bool { return r <= ' ' || r >= 0x7f || r == ',' })
}
