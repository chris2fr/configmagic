package core

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"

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
		fmt.Fprintf(&b, "\nTo ask for access, send this to the person who runs %s:\n> %s", a.Host, a.Request())
	}
	return b.String()
}

// Info is the data for the app's own wording.
func (a *AccessError) Info() map[string]string {
	return map[string]string{"host": a.Host, "project": a.Project, "need": a.Need, "cause": a.Cause,
		"email": a.Email, "user": a.SignedUser, "fossil_user": a.FossilUser, "who": a.Who(), "detail": a.Detail}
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
	project := strings.Trim(u.Path, "/")
	if h := u.Hostname(); project == "" && net.ParseIP(h) == nil && h != "localhost" {
		project = strings.Split(h, ".")[0] // one project per sub-domain, as in configmagic.configmagic.com
	}
	if need == "" && cause == "gate" {
		need = "read"
	}
	a := accessFor(u.Host, project, need, cause, output)
	if a.FossilUser == "" && u.User != nil { // a remote written with its user name: user@host
		a.FossilUser = u.User.Username()
	}
	return a
}
