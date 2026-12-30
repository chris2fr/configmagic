package core

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
		case "/admin/api/tokens/new":
			if r.Header.Get("Authorization") == "Bearer cmt_x" {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":"a sync token cannot create or list tokens; sign in with your account"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"token": "cmt_x", "user": "a@x.org", "id": "i1"})
		case "/admin/api/tokens/revoke":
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
				w.Header().Set("Content-Type", "application/x-fossil-debug")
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
	if err := SetPrefs(Prefs{HubDomain: srv.URL}); err != nil {
		t.Fatal(err)
	}
	if s := last(); s.Status != "fail" || s.Info != "302: POST "+srv.URL+"/p/xfer → "+srv.URL+"/oauth2/start" {
		t.Errorf("redirecting gate: %+v", s)
	}
	mode = "ok"
	if s := last(); s.Status != "ok" || s.Name != "Check if the server accepts the sync token" {
		t.Errorf("good gate: %+v", s)
	}
	if revoked != "i1" {
		t.Errorf("the test token was not revoked (%q)", revoked)
	}

	// signed in with the hub's own token: none is made, and it is the one tried
	if _, err := AdminOpAt(srv.URL+"/admin", "token-new", nil); err != nil {
		t.Fatal(err)
	}
	if err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli", AccessToken: "cmt_x", Email: "a@x.org", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if s := last(); s.Status != "ok" || s.Name != "Check if the server accepts the sync token" {
		t.Errorf("signed in with a token: %+v", s)
	}
	if _, err := AdminOpAt(srv.URL+"/admin", "token-new", nil); err == nil || !strings.Contains(err.Error(), "a sync token cannot") {
		t.Errorf("want the site's own words, got %v", err)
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

// A real Fossil server must pass the probe: it redirects a GET of /xfer but answers a POST.
func TestProbeRealFossil(t *testing.T) {
	// not t.TempDir: a process forked by "fossil server" may still be writing after the kill,
	// and a folder left behind must not fail the test
	dir, err := os.MkdirTemp("", "probe")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	repo := filepath.Join(dir, "r.fossil")
	if _, err := RunFossil(t.TempDir(), "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	l.Close()
	bin, _ := fossilBinary()
	cmd := exec.Command(bin, "server", "--localhost", "--port", port, repo)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	for i := 0; ; i++ {
		code, seen, err := probe("http://127.0.0.1:"+port, "u", "p")
		if err == nil {
			if code != 200 {
				t.Errorf("%d %s", code, seen)
			}
			return
		}
		if i == 50 {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
