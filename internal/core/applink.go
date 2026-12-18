package core

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// AppLink is what a configmagic:// link asks the app to prepare: today only "clone
// this project". It only ever prefills a form; the person still presses Clone.
type AppLink struct {
	Action string `json:"action"` // "clone"
	URL    string `json:"url"`    // the repository address, plain https
	Name   string `json:"name"`   // the project name to use, optional
}

var appLinkNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// ParseAppLink reads `configmagic://clone?url=https://host/repo&name=repo` (also the
// `configmagic:clone?...` form some systems pass). Anything else is refused.
func ParseAppLink(raw string) (AppLink, error) {
	if len(raw) > 4000 {
		return AppLink{}, errors.New("link too long")
	}
	rest, ok := strings.CutPrefix(raw, "configmagic:")
	if !ok {
		return AppLink{}, errors.New("not a configmagic link")
	}
	rest = strings.TrimPrefix(rest, "//")
	action, query, _ := strings.Cut(rest, "?")
	action = strings.Trim(action, "/")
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
	return l
}
