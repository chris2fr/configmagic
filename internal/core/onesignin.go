package core

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

// ConfigMagic's own sites share one login service, so a sign-in to one serves them all.
// Only these names are ever given another site's token, and only one obtained from the
// login service this program is built for.
var ownSites = []string{"configmagic.com", "fossil.configmagic.com", "admin.configmagic.com", "acces.configmagic.com"}

// siblings are the other sites whose sign-in may serve host.
func siblings(host string) []string {
	var out []string
	own := false
	for _, h := range ownSites {
		if h == host {
			own = true
		} else {
			out = append(out, h)
		}
	}
	if !own {
		return nil
	}
	st := SSOStore()
	kept := out[:0]
	for _, h := range out {
		if e, ok := st.Get(h); ok && e.Issuer == DefaultIssuer {
			kept = append(kept, h)
		}
	}
	return kept
}

// supersede drops what was stored for the other sites once host has a fresh sign-in: a
// site's own token is preferred, so an old one the server refuses would keep being used.
// A Fossil password kept with it stays.
func supersede(host string) {
	st := SSOStore()
	if e, ok := st.Get(host); !ok || e.Issuer != DefaultIssuer {
		return
	}
	for _, h := range siblings(host) {
		e, ok := st.Get(h)
		switch {
		case !ok:
		case e.FossilPassword == "":
			_ = st.Delete(h)
		default:
			e.AccessToken, e.RefreshToken, e.IDToken, e.Expiry = "", "", "", time.Time{}
			_ = st.Put(h, e)
		}
	}
}

// renamed is the name an old address of ConfigMagic's server has today, when a sign-in is
// stored under it: it is the same server, so that sign-in serves a working copy still on the
// old address, whichever way it was made (the hub's own token included). One direction only.
func renamed(host string) string {
	if now := oldServers[strings.ToLower(host)]; now != "" {
		if _, ok := SSOStore().Get(now); ok {
			return now
		}
	}
	return ""
}

// SignedInFor reports whether a sign-in is stored that may serve host.
func SignedInFor(host string) bool {
	_, ok := SSOStore().Get(host)
	return ok || renamed(host) != "" || len(siblings(host)) > 0
}

// TokenFor gives a token for host from its own sign-in, else from a sibling site's, and
// says which host's sign-in was used.
func TokenFor(ctx context.Context, host string) (token, from string, err error) {
	st := SSOStore()
	token, err = sso.Token(ctx, st, host)
	if err == nil {
		return token, host, nil
	}
	others := siblings(host)
	if now := renamed(host); now != "" {
		others = append([]string{now}, others...)
	}
	for _, h := range others {
		if t, e := sso.Token(ctx, st, h); e == nil {
			return t, h, nil
		}
	}
	return "", "", err
}

// sharedRoute is routeFor, and for an address of ConfigMagic's own with no sign-in of its
// own, the route a sibling's sign-in gives. An address that carries a password keeps it.
func sharedRoute(rawURL string) (*ssoRoute, bool) {
	if r, ok := routeFor(rawURL); ok {
		return r, true
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, false
	}
	if _, has := u.User.Password(); has || renamed(u.Host) == "" && len(siblings(u.Host)) == 0 {
		return nil, false
	}
	_, from, err := TokenFor(context.Background(), u.Host)
	if err != nil {
		return nil, false
	}
	return &ssoRoute{host: from, target: u}, true
}
