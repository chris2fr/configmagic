package core

// Opening a page of the Hub in the browser, already signed in: the Hub is asked for a one-time
// link with the app's own sign-in. Anything else, or a Hub that does not do this yet, gets the
// page's plain address, where the browser signs in as it always did.

import (
	"encoding/json"
	"net/url"
	"regexp"
)

var handoffPathRe = regexp.MustCompile(`^/auth/handoff\?code=[A-Za-z0-9_-]{32,128}$`)

// BrowserLink is the address to open for page.
func BrowserLink(page string) string {
	base, err := AdminSite()
	if err != nil || base == "" {
		return page
	}
	return browserLinkAt(base, page, AdminOpAt)
}

func browserLinkAt(base, page string, ask func(string, string, map[string]string) (json.RawMessage, error)) string {
	u, err := url.Parse(page)
	b, berr := url.Parse(base)
	// only the Hub the app is signed in to
	if err != nil || berr != nil || u.Scheme != "https" || u.Host == "" || u.Host != b.Host {
		return page
	}
	next := u.EscapedPath()
	if u.RawQuery != "" {
		next += "?" + u.RawQuery
	}
	out, err := ask(base, "browser", map[string]string{"next": next})
	if err != nil {
		return page
	}
	var answer struct {
		Path string `json:"path"`
	}
	if json.Unmarshal(out, &answer) != nil || !handoffPathRe.MatchString(answer.Path) {
		return page
	}
	return "https://" + u.Host + answer.Path
}
