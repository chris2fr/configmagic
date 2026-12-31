package auth

import (
	"net/http"
	"strings"
	"time"
)

// Signing a browser in as somebody already known, for the link an app opens its pages with.
// The session is never longer than handedOver, whatever the sign-in's own length.

const handedOver = 8 * time.Hour

// SessionMaker is a sign-in that can give a browser its session cookie.
type SessionMaker interface {
	StartSession(w http.ResponseWriter, email string)
}

// Sessions returns the sign-in of an authenticator that can do so, nil if none: behind a
// proxy that signs people in, this server has no cookie of its own to give.
func Sessions(a Authenticator) SessionMaker {
	if c, ok := a.(Chain); ok {
		for _, x := range c {
			if m := Sessions(x); m != nil {
				return m
			}
		}
		return nil
	}
	m, _ := a.(SessionMaker)
	return m
}

func shorter(d time.Duration) time.Duration {
	if d <= 0 || d > handedOver {
		return handedOver
	}
	return d
}

// StartSession implements SessionMaker.
func (o *OIDC) StartSession(w http.ResponseWriter, email string) {
	ttl := shorter(o.SessionTTL)
	email = strings.ToLower(email)
	s := session{Email: email, Subject: email, Verified: true, Exp: o.now().Add(ttl).Unix(), Issuer: o.Issuer}
	o.setCookie(w, o.cookieName(), o.sign("session", s), "/", ttl)
}

// StartSession implements SessionMaker.
func (p *Password) StartSession(w http.ResponseWriter, email string) {
	ttl := shorter(p.SessionTTL)
	s := pwSession{Email: strings.ToLower(email), Exp: p.now().Add(ttl).Unix(), Kind: "password"}
	p.setCookie(w, (signer{p.SessionKey}).sign("session", s), ttl)
}
