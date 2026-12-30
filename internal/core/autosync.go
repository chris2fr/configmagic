package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/chris2fr/configmagic/internal/auth"
	"net/url"
	"os"
	"strings"
)

// Autosync means Fossil pushes and pulls by itself at every commit. Plain Fossil cannot do that
// through a single sign-on gate with the bearer token Configmagic uses (it expires in minutes and
// only our own commands can add it). So, for a project behind such a gate, Configmagic asks the
// server for a sync token (a long-lived secret that belongs to the person, can be revoked and
// expires), and hands it to Fossil as the password of an HTTP Basic login. The gate must accept
// that login: see "Sync tokens" in the server guide.

// SetAutosync turns autosync on or off for the project in dir and, when it is turned on behind
// a gate, makes the token. It never prints the token.
func SetAutosync(dir string, on bool) (string, error) {
	if !on {
		if _, err := SetSetting(dir, "autosync", "off"); err != nil {
			return "", err
		}
		return "Auto-sync is off.", nil
	}
	remote, err := RunFossil(dir, "remote")
	remote = strings.TrimSpace(remote)
	if err != nil || remote == "" || remote == "off" {
		return "", errors.New("this project has no server to sync with yet: set its remote address first")
	}
	if _, viaSSO := sharedRoute(remote); viaSSO {
		if err := giveFossilAToken(dir, remote); err != nil {
			return "", err
		}
	}
	if _, err := SetSetting(dir, "autosync", "on"); err != nil {
		return "", err
	}
	return "Auto-sync is on.", nil
}

// ownSyncToken is the sign-in itself when it is one of the hub's own tokens: Fossil takes it
// as it is, and the hub refuses to make a token with a token.
func ownSyncToken(host string) (user, token string, ok bool) {
	e, found := SSOStore().Get(host)
	if !found || !strings.HasPrefix(e.AccessToken, auth.TokenPrefix) || e.Email == "" {
		return "", "", false
	}
	return e.Email, e.AccessToken, true
}

// giveFossilAToken makes a sync token on the server and hands it to Fossil for this checkout.
func giveFossilAToken(dir, remote string) error {
	route, _ := sharedRoute(remote)
	// signed in with the hub's own token: it is the sync token (a token cannot make another)
	if user, token, ok := ownSyncToken(route.host); ok {
		return syncWithToken(dir, route, user, token)
	}
	// the site of the server the project syncs with, never another's
	base := adminSiteFor(route.target)
	if base == "" {
		return errors.New("auto-sync through a sign-in gate needs the administration site: set the Hub domain name in Settings")
	}
	label := "Configmagic"
	if h, err := os.Hostname(); err == nil && h != "" {
		label += " on " + h
	}
	raw, err := AdminOpAt(base, "token-new", map[string]string{"label": label, "days": "90"})
	if err != nil {
		return fmt.Errorf("auto-sync was not turned on (the sync token could not be made): %w", err)
	}
	var t struct {
		Token string `json:"token"`
		User  string `json:"user"`
	}
	if json.Unmarshal(raw, &t) != nil || t.Token == "" || t.User == "" {
		return errors.New("the administration site did not give a sync token (is the sync-token sign-in turned on there?)")
	}
	return syncWithToken(dir, route, t.User, t.Token)
}

// syncWithToken hands Fossil a sync token for this checkout.
func syncWithToken(dir string, route *ssoRoute, user, token string) error {
	hide := func(s string) string { return strings.ReplaceAll(maskURL(s), token, "****") }
	real := route.realURL()
	if _, err := url.Parse(real); err != nil {
		return err
	}
	// Fossil keeps the first password it learned for a URL and ignores a new one: forget the old ones first
	if _, err := RunFossil(dir, "remote", "scrub"); err != nil {
		return errors.New(hide(err.Error()))
	}
	// no --once: that is what makes Fossil remember the credentials for autosync
	if out, err := RunFossil(dir, "sync", "--httpauth", user+":"+token, real); err != nil {
		msg := hide(firstNonEmpty(out, err.Error()))
		return errors.New("the server did not accept the sync token over HTTP Basic: its sign-in gate has to let Basic through (" + strings.TrimSpace(msg) + ")")
	}
	return nil
}
