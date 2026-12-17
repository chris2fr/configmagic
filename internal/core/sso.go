package core

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/sso"
)

// SSOStore is where logins are kept: the secrets in the operating system's
// keychain when there is one (see sso.KeysFromEnv), the rest in
// ~/.configmagic/sso.json, which holds everything when there is no keychain.
func SSOStore() *sso.Store { return &sso.Store{Dir: HomeDir(), Keys: sso.KeysFromEnv()} }

// ssoRoute describes a remote that sits behind an SSO gate we have a login for.
type ssoRoute struct {
	host         string
	target       *url.URL
	user, passwd string
}

// routeFor returns a route if rawURL's host has a stored SSO entry.
func routeFor(rawURL string) (*ssoRoute, bool) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, false
	}
	e, ok := SSOStore().Get(u.Host)
	if !ok {
		return nil, false
	}
	r := &ssoRoute{host: u.Host, target: u, user: e.FossilUser, passwd: e.FossilPassword}
	if u.User != nil {
		if n := u.User.Username(); n != "" {
			r.user = n
		}
		if p, ok := u.User.Password(); ok {
			r.passwd = p
		}
	}
	return r, true
}

// realURL is the remote as it should be remembered: the real address with no
// credentials. (Fossil prompts for a password when a remote has a user name but no
// password, which fails without a terminal; the user name lives in the SSO entry.)
func (r *ssoRoute) realURL() string {
	u := *r.target
	u.User = nil
	return u.String()
}

// withProxy runs f with a URL that goes through a local proxy adding the bearer
// token. The Fossil credentials are put in that URL for the duration of f only.
func (r *ssoRoute) withProxy(f func(effective string) (string, error)) (string, error) {
	st := SSOStore()
	p, err := sso.StartProxy(r.target, func() (string, error) {
		return sso.Token(context.Background(), st, r.host)
	})
	if err != nil {
		return "", err
	}
	defer p.Close()
	eff, err := url.Parse(p.BaseURL + r.target.Path)
	if err != nil {
		return "", err
	}
	switch {
	case r.user != "" && r.passwd != "":
		eff.User = url.UserPassword(r.user, r.passwd)
	case r.user != "":
		eff.User = url.User(r.user)
	}
	out, err := f(eff.String())
	return maskURL(out), maskErr(err)
}

func maskErr(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(maskURL(err.Error()))
}
