package core

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

func TestAdminURL(t *testing.T) {
	for in, want := range map[string]string{"": "", " https://admin.example.org/ ": "https://admin.example.org", "http://127.0.0.1:8080": "http://127.0.0.1:8080", "https://hub.example.org/admin/": "https://hub.example.org/admin"} {
		if got, err := AdminURL(in); err != nil || got != want {
			t.Errorf("%q -> %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"http://admin.example.org", "ftp://x", "https://u:p@x.org", "https://x.org/index.html", "https://x.org/?a=1", "admin.example.org", "javascript:alert(1)"} {
		if _, err := AdminURL(bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestAdminOp(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	var gotAuth, gotXRW, gotMethod, gotPath string
	var gotBody map[string]string
	mode := "ok"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotXRW, gotMethod, gotPath = r.Header.Get("Authorization"), r.Header.Get("X-Requested-With"), r.Method, r.URL.RequestURI()
		gotBody = nil
		if r.Method == "POST" {
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
		}
		switch mode {
		case "redirect":
			http.Redirect(w, r, "/oauth2/start", http.StatusFound)
		case "unauth":
			w.WriteHeader(401)
		case "denied":
			w.WriteHeader(403)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "not an administrator of this project"})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "users": []any{}})
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)

	// ConfigMagic's own site is the default, with ConfigMagic's server
	if a, err := AdminSite(); err != nil || a != "https://hub.configmagic.com/admin" {
		t.Fatalf("default: %q %v", a, err)
	}
	// another server and nothing set: there is none
	if err := SetPrefs(Prefs{CloneServer: "https://fossil.example.org/"}); err != nil {
		t.Fatal(err)
	}
	if _, err := AdminOp("users", nil); err == nil || !strings.Contains(err.Error(), "Settings") {
		t.Fatalf("no address: %v", err)
	}
	if err := SetPrefs(Prefs{AdminURL: srv.URL}); err != nil {
		t.Fatal(err)
	}
	if _, err := AdminOp("users", map[string]string{"project": "p"}); err == nil || !strings.Contains(err.Error(), "log") {
		t.Fatalf("no login: %v", err)
	}
	if err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli", AccessToken: "tok-1", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	// a read: GET, bearer, no CSRF header needed, project in the query
	if _, err := AdminOp("users", map[string]string{"project": "p q"}); err != nil {
		t.Fatal(err)
	}
	if gotMethod != "GET" || gotAuth != "Bearer tok-1" || gotPath != "/api/users?project=p+q" {
		t.Errorf("read: %s %s %s", gotMethod, gotPath, gotAuth)
	}
	// a write: POST with the custom header and only the fields it needs
	if _, err := AdminOp("create", map[string]string{"project": "p", "email": "a@x.org", "caps": "", "junk": "no"}); err != nil {
		t.Fatal(err)
	}
	if gotMethod != "POST" || gotXRW != "configmagic" || gotAuth != "Bearer tok-1" || gotPath != "/api/users/create" || gotBody["email"] != "a@x.org" || gotBody["junk"] != "" {
		t.Errorf("write: %s %s %s %v", gotMethod, gotXRW, gotPath, gotBody)
	}
	// a redirect to the login page is explained, not followed
	mode = "redirect"
	if _, err := AdminOp("users", map[string]string{"project": "p"}); err == nil || !strings.Contains(err.Error(), "did not accept the sign-in token") {
		t.Errorf("redirect: %v", err)
	}
	mode = "unauth"
	if _, err := AdminOp("users", map[string]string{"project": "p"}); err == nil || !strings.Contains(err.Error(), "did not accept the sign-in token") {
		t.Errorf("401 from the gate: %v", err)
	}
	// the server's own refusal is passed on
	mode = "denied"
	_, err := AdminOp("delete", map[string]string{"project": "p", "email": "a@x.org"})
	var ae *AccessError
	if !errors.As(err, &ae) || ae.Need != "admin" || ae.Cause != "rights" || ae.Project != "p" || ae.Host != u.Host || ae.Detail != "not an administrator of this project" {
		t.Errorf("denied: %#v", err)
	}
	if _, err := AdminOp("rm-rf", nil); err == nil {
		t.Error("unknown operation accepted")
	}
}
