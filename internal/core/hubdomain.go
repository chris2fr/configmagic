package core

// The Hub is one setting, its domain name: every address is made from it.

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"
)

var hubHostRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9.-]*[a-z0-9])?|\[::1\])(:[0-9]{1,5})?$`)

// DefaultHubDomain is the Hub used when none is named.
func DefaultHubDomain() string {
	u, err := url.Parse(DefaultServer)
	if err != nil {
		return ""
	}
	return u.Host
}

// HubDomain cleans what was typed: a domain name, or any address on the Hub, of which only the
// name is kept.
func HubDomain(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	bad := errors.New("give the Hub's domain name, such as hub.example.org")
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || (u.Scheme != "https" && u.Scheme != "configmagic" && u.Scheme != "http") {
		return "", bad
	}
	host := strings.ToLower(u.Host)
	if !hubHostRe.MatchString(host) || (u.Scheme == "http" && !loopbackHost(host)) {
		return "", bad
	}
	return host, nil
}

func loopbackHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "[::1]"
}

// chosenHub is the address of the Hub set in Settings; "" for the default one.
func chosenHub() string {
	d := LoadPrefs().HubDomain
	if now := oldServers[d]; now != "" {
		d = now // a name the Hub had: the setting follows it
	}
	switch {
	case d == "" || d == DefaultHubDomain():
		return ""
	case loopbackHost(d): // a Hub being tried out on this computer
		return "http://" + d
	}
	return "https://" + d
}

// CloneBase is the address projects are under on the Hub.
func CloneBase() string {
	if h := chosenHub(); h != "" {
		return h + "/f/"
	}
	return DefaultServer
}

// AdminSite is the Hub's administration site.
func AdminSite() (string, error) {
	if h := chosenHub(); h != "" {
		return AdminURL(h + "/admin")
	}
	return AdminURL(DefaultAdminSite)
}

// SetCloneServer makes the Hub at address the one used, keeping the other settings.
func SetCloneServer(address string) error {
	p := LoadPrefs()
	p.HubDomain = address
	return SetPrefs(p)
}

// currentRemote is the address a project of Configmagic's Hub has today, for one of its earlier
// forms; false when there is nothing to change, or the server is another one.
func currentRemote(remote string) (string, bool) {
	u, err := url.Parse(remote)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "configmagic") || !isDefaultServer(u.Host) {
		return "", false
	}
	if u.User != nil {
		if _, has := u.User.Password(); has {
			return "", false // never rewritten with a password in it
		}
	}
	name := strings.TrimPrefix(strings.TrimPrefix(strings.Trim(u.Path, "/"), "f/"), "fossil/")
	def, err := url.Parse(DefaultServer)
	if err != nil || name == "" || name == "f" || name == "fossil" || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	at := url.URL{Scheme: def.Scheme, User: u.User, Host: def.Host, Path: strings.TrimRight(def.Path, "/") + "/" + name}
	return at.String(), at.String() != remote
}

// UpgradeHub brings an earlier installation up to date (0.4.9 and 0.5.0): the Hub's name is
// filled in, in place of the two addresses kept before, and the projects still pointing at an
// earlier address of Configmagic's Hub get today's. It can be run again and again.
func UpgradeHub() {
	for _, dir := range LoadRegistry() {
		if GroupMissing(dir) {
			continue
		}
		out, err := RunFossil(dir, "remote")
		if err != nil {
			continue
		}
		if at, ok := currentRemote(strings.TrimSpace(out)); ok {
			// Only the address is edited: "fossil remote" with a user name and no password
			// fails and turns the remote off, and a saved password must stay.
			_, _ = RunFossil(dir, "sql", "UPDATE repository.config SET value='"+strings.ReplaceAll(at, "'", "''")+"' WHERE name='last-sync-url';")
		}
	}
	prefsMu.Lock()
	defer prefsMu.Unlock()
	if p := LoadPrefs(); p.HubDomain == "" {
		p.HubDomain = DefaultHubDomain()
		_ = savePrefs(p)
	}
}
