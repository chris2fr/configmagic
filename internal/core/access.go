package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

// AccessError is a refusal explained for a person: who the server saw, what was
// refused, and what to send to whoever can change it. The command line prints
// Error(); the app builds its own wording (in the person's language) from the
// fields, which are what Info returns.
type AccessError struct {
	Host       string
	Project    string
	Need       string // read, write, clone, admin or "" when the server did not say
	Cause      string // rights: signed in but not allowed; gate: refused by the server's sign-in; login: credentials not accepted
	Email      string // from the sign-in, when there is one
	SignedUser string // the sign-in's user name
	FossilUser string // the Fossil account name stored for the host
	Detail     string // what the server said, with passwords hidden
	// RequestURL is where the server says to ask for access (its Link header or
	// JSON "request_url"), when it says so. Never built from anything but that answer.
	RequestURL string
}

// Who is how the person is named in the request: e-mail first, then the names.
func (a *AccessError) Who() string {
	var parts []string
	if a.Email != "" {
		parts = append(parts, a.Email)
	}
	if a.SignedUser != "" && a.SignedUser != a.Email {
		parts = append(parts, "user "+a.SignedUser)
	}
	if a.FossilUser != "" {
		parts = append(parts, "Fossil account "+a.FossilUser)
	}
	if len(parts) == 0 {
		return "me (not signed in: sign in first so the answer names you)"
	}
	return strings.Join(parts, ", ")
}

func (a *AccessError) needText() string {
	switch a.Need {
	case "read":
		return "read it"
	case "clone":
		return "copy it (clone)"
	case "write":
		return "send changes to it"
	case "admin":
		return "manage its accounts"
	}
	return "use it"
}

// Request is the sentence to send to whoever can give access.
func (a *AccessError) Request() string {
	what := "the project"
	if a.Project != "" {
		what = `the project "` + a.Project + `"`
	}
	switch a.Need {
	case "write":
		return fmt.Sprintf("Please give %s the right to read and write %s on %s.", a.Who(), what, a.Host)
	case "admin":
		return fmt.Sprintf("Please make %s an administrator of %s on %s.", a.Who(), what, a.Host)
	}
	return fmt.Sprintf("Please give %s access to %s on %s (read, and write if they should change it).", a.Who(), what, a.Host)
}

func (a *AccessError) Error() string {
	var b strings.Builder
	switch a.Cause {
	case "login":
		fmt.Fprintf(&b, "%s did not accept the sign-in (%s). Sign in again; if you keep a Fossil password for this server, check that it is still right.", a.Host, a.Who())
	case "gate":
		fmt.Fprintf(&b, "Access denied: %s is signed in to %s but is not on the list of people let in.", a.Who(), a.Host)
	default:
		fmt.Fprintf(&b, "Access denied: %s may not %s", a.Who(), a.needText())
		if a.Project != "" {
			fmt.Fprintf(&b, " (project %q on %s)", a.Project, a.Host)
		} else {
			fmt.Fprintf(&b, " on %s", a.Host)
		}
		b.WriteString(".")
	}
	if a.Cause != "login" {
		if a.RequestURL != "" {
			fmt.Fprintf(&b, "\nTo ask for access, open: %s", a.RequestURL)
			fmt.Fprintf(&b, "\nor send this to the person who runs %s:\n> %s", a.Host, a.Request())
		} else {
			fmt.Fprintf(&b, "\nTo ask for access, send this to the person who runs %s:\n> %s", a.Host, a.Request())
		}
	}
	return b.String()
}

// Info is the data for the app's own wording.
func (a *AccessError) Info() map[string]string {
	return map[string]string{"host": a.Host, "project": a.Project, "need": a.Need, "cause": a.Cause,
		"email": a.Email, "user": a.SignedUser, "fossil_user": a.FossilUser, "who": a.Who(), "detail": a.Detail, "request_url": a.RequestURL}
}

var (
	reRead   = regexp.MustCompile(`not authorized to (read|clone|sync)`)
	reWrite  = regexp.MustCompile(`not authorized to (write|push|commit)`)
	reLogin  = regexp.MustCompile(`login failed|unauthorized|invalid (credentials|password)`)
	reDenied = regexp.MustCompile(`forbidden|access denied|permission denied`)
)

// classifyDenied recognises what Fossil and the web servers in front of it say
// when a person is refused.
func classifyDenied(text string) (need, cause string, ok bool) {
	t := strings.ToLower(text)
	switch {
	case reWrite.MatchString(t):
		return "write", "rights", true
	case reRead.MatchString(t):
		m := reRead.FindStringSubmatch(t)
		if m[1] == "clone" {
			return "clone", "rights", true
		}
		return "read", "rights", true
	case reLogin.MatchString(t):
		return "", "login", true
	case reDenied.MatchString(t):
		return "", "gate", true
	}
	return "", "", false
}

// accessFor builds the explanation for a host, naming who the stored login is.
func accessFor(host, project, need, cause, detail string) *AccessError {
	a := &AccessError{Host: host, Project: project, Need: need, Cause: cause, Detail: maskURL(detail)}
	if e, ok := SSOStore().Get(host); ok {
		a.FossilUser = e.FossilUser
		a.Email, a.SignedUser = sso.Identity(e)
	}
	return a
}

// explainDenied turns a refusal in Fossil's or a gate's output into an
// AccessError, or returns nil when the text is not about access.
func explainDenied(rawURL, output string) *AccessError {
	need, cause, ok := classifyDenied(output)
	if !ok {
		return nil
	}
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return nil
	}
	project := strings.TrimPrefix(strings.Trim(u.Path, "/"), "f/")
	if h := u.Hostname(); project == "" && net.ParseIP(h) == nil && h != "localhost" {
		project = strings.Split(h, ".")[0] // one project per sub-domain, as in configmagic.configmagic.com
	}
	if need == "" && cause == "gate" {
		need = "read"
	}
	a := accessFor(u.Host, project, need, cause, output)
	if cause == "gate" && probeRequestURL != nil {
		a.RequestURL = probeRequestURL(rawURL)
	}
	if a.FossilUser == "" && u.User != nil { // a remote written with its user name: user@host
		a.FossilUser = u.User.Username()
	}
	return a
}

// ---- where to ask for access
//
// A server (its sign-in gate) may say where a refused person can ask for access:
//   Link: <https://…/demande?service=host&projet=name>; rel="https://configmagic.com/rel/request-access"
// or, for programs, a JSON body {"error":"access_denied","cause":"gate","request_url":"https://…"}.
// The program only reads this when it is there, and only keeps a plain https address.

const requestRel = "https://configmagic.com/rel/request-access"

var reLink = regexp.MustCompile(`<([^>]*)>((?:\s*;\s*[^;,<]*)*)`)

// safeRequestURL returns s when it is fit to show and open (https, or http on this
// computer for tests; no user name or password in it), else "".
func safeRequestURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 2000 || strings.ContainsAny(s, " \t\r\n\x00") {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.User != nil {
		return ""
	}
	switch u.Scheme {
	case "https":
		return u.String()
	case "http":
		if h := u.Hostname(); h == "localhost" || h == "127.0.0.1" || h == "::1" {
			return u.String()
		}
	}
	return ""
}

// requestURLFrom reads the address from a refusal's headers, then its JSON body.
func requestURLFrom(h http.Header, body []byte) string {
	for _, line := range h.Values("Link") {
		for _, m := range reLink.FindAllStringSubmatch(line, -1) {
			for _, param := range strings.Split(m[2], ";") {
				k, v, ok := strings.Cut(strings.TrimSpace(param), "=")
				if !ok || strings.ToLower(strings.TrimSpace(k)) != "rel" {
					continue
				}
				for _, rel := range strings.Fields(strings.Trim(strings.TrimSpace(v), `"`)) {
					if rel == requestRel || strings.EqualFold(rel, "request-access") {
						if u := safeRequestURL(m[1]); u != "" {
							return u
						}
					}
				}
			}
		}
	}
	var j struct {
		RequestURL string `json:"request_url"`
	}
	if json.Valid(body) && json.Unmarshal(body, &j) == nil {
		return safeRequestURL(j.RequestURL)
	}
	return ""
}

// probeRequestURL asks a refusing host where to ask for access: Fossil's own output
// carries no headers, so one short request to the host (with the sign-in token when
// there is one) reads the refusal's Link header. Tests turn probeRequestURL off.
func probeHost(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", u.Scheme+"://"+u.Host+u.Path, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Accept", "application/json")
	if tok, _, err := TokenFor(ctx, u.Host); err == nil {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	c := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		return ""
	}
	buf := make([]byte, 64<<10)
	n, _ := resp.Body.Read(buf)
	return requestURLFrom(resp.Header, buf[:n])
}

var probeRequestURL = probeHost

// the address of the last refusal, so the app can open it without being able to open anything else
var (
	requestMu   sync.Mutex
	requestPage string
)

// RememberRequestPage keeps the address a refusal named (called when it reaches the page).
func RememberRequestPage(u string) {
	requestMu.Lock()
	requestPage = u
	requestMu.Unlock()
}

// RequestPage is the address the last refusal named, or "".
func RequestPage() string {
	requestMu.Lock()
	defer requestMu.Unlock()
	return requestPage
}
