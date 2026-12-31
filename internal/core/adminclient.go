package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// The administration site (configmagic serve-admin) keeps the accounts of each
// project on the server. These functions let the desktop app and the browser GUI
// use it, with the same single sign-on login as clone and sync: they send the
// stored bearer token and never follow a redirect to a login page.

var adminPathRe = regexp.MustCompile(`^(/[a-z0-9][a-z0-9_-]{0,30}){1,3}$`)

// AdminURL checks and cleans the address of the administration site.
func AdminURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", errors.New("the administration site address must look like https://admin.example.org/")
	}
	loopback := false
	if h, _, err := net.SplitHostPort(u.Host); err == nil {
		loopback = h == "localhost" || h == "127.0.0.1" || h == "::1"
	} else {
		loopback = u.Hostname() == "localhost"
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback) {
		return "", errors.New("the administration site address must start with https://")
	}
	if u.User != nil {
		return "", errors.New("do not put a user name or password in the address")
	}
	// the site may be a path of a server, as /admin on Configmagic Hub
	path := strings.TrimRight(u.EscapedPath(), "/")
	if u.RawQuery != "" || u.Fragment != "" || (path != "" && !adminPathRe.MatchString(path)) {
		return "", errors.New("give only the address of the site, with no page or query")
	}
	return u.Scheme + "://" + u.Host + path, nil
}

// adminHTTP never follows redirects: a redirect means the gate did not accept the token.
var adminHTTP = &http.Client{
	Timeout:       30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// adminOps are the only calls the app makes: operation -> path, and whether it changes anything.
var adminOps = map[string]struct {
	path  string
	write bool
	keys  []string // fields sent
}{
	"whoami":         {"/api/whoami", false, nil},
	"users":          {"/api/users", false, []string{"project"}},
	"create":         {"/api/users/create", true, []string{"project", "email", "caps"}},
	"email-add":      {"/api/emails/add", true, []string{"project", "email"}},
	"caps":           {"/api/users/caps", true, []string{"project", "email", "caps"}},
	"password":       {"/api/users/password", true, []string{"project", "email"}},
	"delete":         {"/api/users/delete", true, []string{"project", "email"}},
	"requests":       {"/api/requests", false, []string{"project"}},
	"pending":        {"/api/request/pending", false, nil},
	"request-accept": {"/api/requests/accept", true, []string{"project", "id"}},
	"request-refuse": {"/api/requests/refuse", true, []string{"project", "id"}},
	"details":        {"/api/details", false, []string{"project"}},
	"details-set":    {"/api/details/set", true, []string{"project", "name", "description"}},
	"look-color":     {"/api/look/set", true, []string{"project", "color"}},
	"look-logo":      {"/api/look/set", true, []string{"project", "logo"}},
	"browser":        {"/api/browser", true, []string{"next"}},
	"skin":           {"/api/skin", false, []string{"project"}},
	"skin-apply":     {"/api/skin/apply", true, []string{"project", "lang", "wiki", "dry_run", "index_page"}},
	"skin-restore":   {"/api/skin/restore", true, []string{"project"}},
	"me":             {"/api/me/settings", false, nil},
	"me-set":         {"/api/me/settings", true, []string{"name", "value"}},
	"keys":           {"/api/me/keys", false, nil},
	"vault-lock":     {"/api/vault/lock", true, []string{"project"}},
	"vault-unlock":   {"/api/vault/unlock", true, []string{"project", "id"}},
	"keys-add":       {"/api/me/keys", true, []string{"name", "recipient", "signer"}},
	"keys-remove":    {"/api/me/keys/remove", true, []string{"id"}},
	"token-new":      {"/api/tokens/new", true, []string{"label", "days"}},
	"token-revoke":   {"/api/tokens/revoke", true, []string{"id"}},
}

// AdminWrites says whether an operation changes anything (so callers can require POST).
func AdminWrites(op string) (known, write bool) {
	o, ok := adminOps[op]
	return ok, o.write
}

// AdminOp calls one operation on the administration site and returns its JSON answer.
func AdminOp(op string, args map[string]string) (json.RawMessage, error) {
	base, err := AdminSite()
	if err != nil {
		return nil, err
	}
	if base == "" {
		return nil, errors.New("set the administration site address in Settings first")
	}
	return AdminOpAt(base, op, args)
}

// AdminOpAt is AdminOp for an administration site whose address is already known and checked.
func AdminOpAt(base, op string, args map[string]string) (json.RawMessage, error) {
	o, ok := adminOps[op]
	if !ok {
		return nil, errors.New("unknown administration operation")
	}
	u, _ := url.Parse(base)
	tok, _, err := TokenFor(context.Background(), u.Host)
	if err != nil {
		return nil, fmt.Errorf("%v (log in to the administration site: configmagic login --issuer … --client-id … %s/)", err, base)
	}
	var req *http.Request
	if o.write {
		body := map[string]any{}
		for _, k := range o.keys {
			body[k] = args[k]
			if k == "wiki" || k == "dry_run" {
				body[k] = args[k] == "1"
			}
			if k == "days" {
				n, _ := strconv.Atoi(args[k])
				body[k] = n
			}
		}
		b, _ := json.Marshal(body)
		req, _ = http.NewRequest("POST", base+o.path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Requested-With", "configmagic")
	} else {
		q := url.Values{}
		for _, k := range o.keys {
			q.Set(k, args[k])
		}
		full := base + o.path
		if len(q) > 0 {
			full += "?" + q.Encode()
		}
		req, _ = http.NewRequest("GET", full, nil)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Accept", "application/json")
	resp, err := adminHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not reach the administration site %s: %v", u.Host, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400, resp.StatusCode == http.StatusUnauthorized && !json.Valid(body):
		return nil, fmt.Errorf("the administration site did not accept the sign-in token (status %d from %s). Run configmagic login again for %s; if it still fails, its sign-in gate does not accept command-line logins yet: ask whoever runs the server to let Bearer tokens through for /api/ (see \"Sync tokens\" in the server guide)", resp.StatusCode, u.Host, u.Host)
	case resp.StatusCode >= 400:
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error == "" {
			e.Error = http.StatusText(resp.StatusCode)
		}
		// a token belongs to the person, not to a project: a refusal there is about the
		// sign-in, and the site's own words say what
		if resp.StatusCode == http.StatusForbidden && !(strings.HasPrefix(op, "token-") && json.Valid(body) && e.Error != http.StatusText(resp.StatusCode)) {
			// a 403 with the site's own words means "signed in, but not an administrator
			// of that project"; a bare one comes from the sign-in gate (not on its list)
			cause := "gate"
			if json.Valid(body) && e.Error != http.StatusText(resp.StatusCode) {
				cause = "rights"
			}
			a := accessFor(u.Host, args["project"], "admin", cause, e.Error)
			a.RequestURL = requestURLFrom(resp.Header, body)
			return nil, a
		}
		return nil, errors.New(e.Error)
	}
	if !json.Valid(body) {
		return nil, errors.New("the administration site answered with something that is not data; is the address right?")
	}
	return body, nil
}
