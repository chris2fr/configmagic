package core

import (
	"context"
	"errors"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// AppLink is what a configmagic:// link asks the app to prepare: today only "clone
// this project". It only ever prefills a form; the person still presses Clone.
type AppLink struct {
	Action string `json:"action"`          // "clone"
	URL    string `json:"url"`             // the repository address, plain https
	Name   string `json:"name"`            // the project name to use, optional
	Group  string `json:"group,omitempty"` // the project already here with that address
	// a connect link to a server one is signed in to: the app only comes forward
	SignedIn bool `json:"signed_in,omitempty"`
}

var appLinkNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// ParseAppLink reads `configmagic://host/repo`, short for the project at https://host/repo,
// and `configmagic://clone?url=https://host/repo&name=repo` (also the `configmagic:clone?...`
// form some systems pass). Anything else is refused.
func ParseAppLink(raw string) (AppLink, error) {
	if len(raw) > 4000 {
		return AppLink{}, errors.New("link too long")
	}
	rest, ok := strings.CutPrefix(raw, "configmagic:")
	if !ok {
		return AppLink{}, errors.New("not a configmagic link")
	}
	rest, slashes := strings.CutPrefix(rest, "//")
	// a host has a dot, which tells it from an action
	if host, _, _ := strings.Cut(rest, "/"); slashes && strings.Contains(host, ".") && !strings.ContainsAny(host, "?#") {
		return shortAppLink(rest)
	}
	action, query, _ := strings.Cut(rest, "?")
	action = strings.Trim(action, "/")
	if action == "connect" {
		q, err := url.ParseQuery(query)
		if err != nil {
			return AppLink{}, errors.New("unreadable link")
		}
		return connectLink(q.Get("server"))
	}
	if action != "clone" {
		return AppLink{}, errors.New("unknown action in the link")
	}
	q, err := url.ParseQuery(query)
	if err != nil {
		return AppLink{}, errors.New("unreadable link")
	}
	u, err := url.Parse(q.Get("url"))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(u.String()) > 2000 {
		return AppLink{}, errors.New("the link must name a plain https address")
	}
	name := q.Get("name")
	if name != "" && !appLinkNameRe.MatchString(name) {
		return AppLink{}, errors.New("the project name in the link is not a plain name")
	}
	return AppLink{Action: "clone", URL: u.String(), Name: name}, nil
}

// shortAppLink reads the host/path of a short link: a plain address and nothing else.
func shortAppLink(rest string) (AppLink, error) {
	u, err := url.Parse("https://" + strings.TrimRight(rest, "/"))
	if err != nil || u.Host == "" || u.User != nil || strings.ContainsAny(rest, "?#") {
		return AppLink{}, errors.New("the link must name a plain https address")
	}
	// the hub's own address alone: connect to it
	if d, err := url.Parse(DefaultServer); err == nil && u.Path == "" && u.Host == d.Host {
		return connectLink(u.String())
	}
	name := strings.TrimSuffix(path.Base(u.Path), ".fossil")
	if u.Path == "" {
		name, _, _ = strings.Cut(u.Hostname(), ".")
	}
	if !appLinkNameRe.MatchString(name) {
		name = ""
	}
	return AppLink{Action: "clone", URL: u.String(), Name: name}, nil
}

// localProject names the project here whose server address is address, or "".
func localProject(address string) string {
	want := remoteKey(address)
	regMu.Lock()
	have := LoadRegistry()
	regMu.Unlock()
	var names []string
	for name, dir := range have {
		if r, err := GetRemote(dir); err == nil && want != "" && remoteKey(r) == want && !GroupMissing(dir) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return names[0]
}

// LinkFromArgs returns the first configmagic: argument, parsed, or false when there is none.
func LinkFromArgs(args []string) (AppLink, bool, error) {
	for _, a := range args {
		if strings.HasPrefix(a, "configmagic:") {
			l, err := ParseAppLink(a)
			return l, true, err
		}
	}
	return AppLink{}, false, nil
}

var (
	startMu   sync.Mutex
	startLink *AppLink
)

// SetStartLink remembers the link the program was started with, for the page to pick up.
func SetStartLink(l AppLink) { startMu.Lock(); startLink = &l; startMu.Unlock() }

// TakeStartLink returns the remembered link once, then forgets it.
func TakeStartLink() *AppLink {
	startMu.Lock()
	defer startMu.Unlock()
	l := startLink
	startLink = nil
	if l != nil && l.Action == "clone" {
		l.Group = localProject(l.URL)
	}
	if l != nil && l.Action == "connect" {
		if u, err := url.Parse(l.URL); err == nil {
			_, _, err = TokenFor(context.Background(), u.Host)
			l.SignedIn = err == nil
		}
	}
	return l
}

// connectLink asks the app to sign in to a server; the person confirms first.
func connectLink(server string) (AppLink, error) {
	u, err := url.Parse(server)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || len(server) > 300 {
		return AppLink{}, errors.New("the link must name a plain https address")
	}
	return AppLink{Action: "connect", URL: "https://" + u.Host}, nil
}
