package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// CheckStep is one line of the auto-sync check. Name and Detail are fixed English sentences (the
// interface translates them); Info is what varies (a host, a status, an error).
type CheckStep struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok, fail or skip
	Detail string `json:"detail,omitempty"`
	Info   string `json:"info,omitempty"`
}

var probeHTTP = &http.Client{Timeout: 20 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// probe sends an empty sync message to the project's sync address and says what status came
// back, with the address asked and, after a redirection, the one it points to. It must be a
// POST: Fossil itself redirects a GET of /xfer, which looks like a sign-in gate refusing.
// A 200 that is not a Fossil answer (a login page) comes back as 401.
func probe(remote, user, password string) (int, string, error) {
	address := strings.TrimRight(remote, "/") + "/xfer"
	req, err := http.NewRequest("POST", address, strings.NewReader("\n"))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/x-fossil-debug")
	if password != "" {
		req.SetBasicAuth(user, password)
	}
	resp, err := probeHTTP.Do(req)
	if err != nil {
		return 0, "", err
	}
	resp.Body.Close()
	seen := address
	if to, err := resp.Location(); err == nil {
		// without the query and fragment: a login address carries one-time values there
		to.User, to.RawQuery, to.Fragment = nil, "", ""
		seen += " → " + to.String()
	}
	code := resp.StatusCode
	if code == http.StatusOK && !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/x-fossil") {
		code = http.StatusUnauthorized
	}
	return code, seen, nil
}

// AutosyncCheck tries, one after the other, the things auto-sync needs for the project in dir and
// says which one fails. It changes nothing in the project; the test token it makes is revoked.
func AutosyncCheck(dir string) []CheckStep {
	var steps []CheckStep
	add := func(name, status, detail, info string) {
		steps = append(steps, CheckStep{name, status, detail, info})
	}
	remote, err := RunFossil(dir, "remote")
	remote = strings.TrimSpace(remote)
	u, uerr := url.Parse(remote)
	if err != nil || uerr != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		add("Check if the project has a server address", "fail", "Set the remote address of the project first.", "")
		return steps
	}
	u.User = nil
	remote = u.String()
	add("Check if the project has a server address", "ok", "", remote)

	route, signedIn := sharedRoute(remote)
	if !signedIn {
		code, _, err := probe(remote, "", "")
		switch {
		case err != nil:
			add("Check if the server answers", "fail", "The server could not be reached.", err.Error())
		case code == http.StatusUnauthorized || (code >= 300 && code < 400):
			add("Check if the server answers", "fail", "This server asks for a sign-in. Use the “Sign in…” button of the app, or run configmagic login for it.", fmt.Sprintf("%s: %d", u.Host, code))
		default:
			add("Check if the server answers", "ok", "No sign-in gate: plain Fossil auto-sync is enough.", fmt.Sprintf("%d", code))
		}
		return steps
	}
	real := route.realURL()

	base, err := AdminURL(LoadPrefs().AdminURL)
	if err == nil && base == "" {
		if info, derr := Discover(route.target.Scheme + "://" + route.target.Host); derr == nil && info.Admin != "" {
			base, err = AdminURL(info.Admin)
		}
	}
	if err != nil || base == "" {
		add("Check if the administration site is known", "fail", "Set the address of the administration site in Settings.", "")
		return steps
	}
	add("Check if the administration site is known", "ok", "", base)

	a, _ := url.Parse(base)
	if _, _, err := TokenFor(context.Background(), a.Host); err != nil {
		add("Check if signed in to the administration site", "fail", "Not signed in, or the sign-in has expired. Sign in again with the “Sign in…” button of the app, or run configmagic login.", err.Error())
		return steps
	}
	add("Check if signed in to the administration site", "ok", "", "")

	raw, err := AdminOpAt(base, "token-new", map[string]string{"label": "ConfigMagic check", "days": "1"})
	var t struct {
		Token string `json:"token"`
		User  string `json:"user"`
		ID    string `json:"id"`
	}
	if err == nil && (json.Unmarshal(raw, &t) != nil || t.Token == "" || t.User == "") {
		err = errors.New("the answer held no token: is the sync-token sign-in turned on there?")
	}
	if err != nil {
		add("Check if the administration site makes a sync token", "fail", "The administration site refused to make a sync token.", err.Error())
		return steps
	}
	add("Check if the administration site makes a sync token", "ok", "", "")
	defer func() {
		if t.ID != "" {
			_, _ = AdminOpAt(base, "token-revoke", map[string]string{"id": t.ID})
		}
	}()

	code, seen, err := probe(real, t.User, t.Token)
	name := "Check if the server accepts the sync token"
	info := fmt.Sprintf("%d: POST %s", code, seen)
	switch {
	case err != nil:
		add(name, "fail", "The server could not be reached.", strings.ReplaceAll(err.Error(), t.Token, "****"))
	case code >= 300 && code < 400:
		add(name, "fail", "The sign-in gate sends the token to the login page: it has to let HTTP Basic through.", info)
	case code == http.StatusUnauthorized:
		add(name, "fail", "The sign-in gate refuses the token: it has to check HTTP Basic logins with the administration server.", info)
	case code == http.StatusForbidden:
		add(name, "fail", "The token is accepted but your address is not on the project's list.", info)
	case code >= 400:
		add(name, "fail", "The server answered with an error.", info)
	default:
		add(name, "ok", "Auto-sync can be turned on.", info)
	}
	return steps
}
