package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

// The check names the step that fails: no sign-in, a gate that redirects Basic, a good gate.
func TestAutosyncCheck(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	mode := "redirect"
	revoked := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tokens/new":
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "cmt_x", "user": "a@x.org", "id": "i1"})
		case "/api/tokens/revoke":
			var b struct{ ID string }
			_ = json.NewDecoder(r.Body).Decode(&b)
			revoked = b.ID
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/p/xfer":
			user, pw, ok := r.BasicAuth()
			switch {
			case mode == "redirect":
				http.Redirect(w, r, "/oauth2/start", http.StatusFound)
			case mode == "ok" && ok && user == "a@x.org" && pw == "cmt_x":
				w.WriteHeader(200)
			default:
				w.WriteHeader(401)
			}
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)

	co, repo := t.TempDir(), filepath.Join(t.TempDir(), "r.fossil")
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	if _, err := RunFossil(co, "open", repo, "--user", "tester"); err != nil {
		t.Fatal(err)
	}
	last := func() CheckStep { s := AutosyncCheck(co); return s[len(s)-1] }

	if s := last(); s.Status != "fail" || s.Name != "Check if the project has a server address" {
		t.Errorf("no remote: %+v", s)
	}
	if _, err := RunFossil(co, "remote", srv.URL+"/p"); err != nil {
		t.Fatal(err)
	}
	if s := last(); s.Status != "fail" || s.Name != "Check if the server answers" {
		t.Errorf("gate, not signed in: %+v", s)
	}
	if err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli", AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := SetPrefs(Prefs{AdminURL: srv.URL}); err != nil {
		t.Fatal(err)
	}
	if s := last(); s.Status != "fail" || s.Info != "302: GET "+srv.URL+"/p/xfer → "+srv.URL+"/oauth2/start" {
		t.Errorf("redirecting gate: %+v", s)
	}
	mode = "ok"
	if s := last(); s.Status != "ok" || s.Name != "Check if the server accepts the sync token" {
		t.Errorf("good gate: %+v", s)
	}
	if revoked != "i1" {
		t.Errorf("the test token was not revoked (%q)", revoked)
	}
}

// A redirection says which address was asked and where it leads, without one-time values.
func TestProbeSaysWhere(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login?state=secret#x", http.StatusFound)
	}))
	defer srv.Close()
	code, seen, err := probe(srv.URL+"/demo/", "u", "p")
	if err != nil || code != 302 || seen != srv.URL+"/demo/xfer → "+srv.URL+"/login" {
		t.Errorf("%d %q %v", code, seen, err)
	}
}
