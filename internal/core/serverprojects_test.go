package core

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

// The hub's projects the person may clone: nothing is asked before they sign in, and projects
// they already have or may only ask for are left out.
func TestListServerProjects(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		switch {
		case r.URL.Path == "/.well-known/configmagic":
			_, _ = w.Write([]byte(`{"server":"configmagic-server","api":["1"],"projects":"/api/projects"}`))
		case r.URL.Path == "/api/projects" && r.Header.Get("Authorization") == "Bearer tok":
			_, _ = w.Write([]byte(`{"projects":[{"name":"team/beta","role":"reader","visibility":"private"},{"name":"mine","role":"reader"},{"name":"closed","role":"visitor","visibility":"protected"},{"name":"open","role":"visitor","visibility":"public"}]}`))
		default:
			w.WriteHeader(401)
		}
	}))
	defer srv.Close()
	if err := SetCloneServer(srv.URL); err != nil {
		t.Fatal(err)
	}
	if got := ListServerProjects(); !got.SignIn || len(got.Projects) != 0 || asked != 0 || got.Server != srv.URL+"/" {
		t.Fatalf("before signing in: %+v, %d requests", got, asked)
	}
	u, _ := url.Parse(srv.URL)
	if err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli", AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := saveRegistry(map[string]string{"mine": t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if co, ok := checkoutOf(t, srv.URL+"/open"); ok {
		if err := saveRegistry(map[string]string{"mine": t.TempDir(), "renamed": co}); err != nil {
			t.Fatal(err)
		}
		if got := ListServerProjects(); len(got.Projects) != 2 || got.Projects[0].Local != "" || got.Projects[1].Local != "renamed" {
			t.Errorf("cloned under another name: %+v", got.Projects)
		}
		if err := saveRegistry(map[string]string{"mine": t.TempDir()}); err != nil {
			t.Fatal(err)
		}
	}
	got := ListServerProjects()
	if got.SignIn || len(got.Projects) != 2 || got.Projects[0].Name != "team-beta" || got.Projects[0].URL != srv.URL+"/team/beta" || got.Projects[1].Name != "open" {
		t.Errorf("signed in: %+v", got)
	}
}

// A new project asked for on the hub gets its future address; nothing is sent.
func TestAskOnServer(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("USER", "tester")
	co, repo := t.TempDir(), filepath.Join(t.TempDir(), "r.fossil")
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	if _, err := RunFossil(co, "open", repo, "--user", "tester"); err != nil {
		t.Fatal(err)
	}
	page, err := AskOnServer(co, "My Project")
	if err != nil || page != defaultNewProjectPage+"?project=my-project" {
		t.Fatalf("%q %v", page, err)
	}
	if r, _ := GetRemote(co); r != strings.TrimRight(DefaultServer, "/")+"/my-project" {
		t.Errorf("remote: %q", r)
	}
}

// When there is no list, the answer says why.
func TestListServerProjectsSaysWhy(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/configmagic" {
			_, _ = w.Write([]byte(`{"server":"configmagic-server","api":["1"],"projects":"/api/projects"}`))
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	}))
	defer srv.Close()
	if err := SetCloneServer(srv.URL); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(srv.URL)
	if err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli", AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if got := ListServerProjects(); got.SignIn || !strings.Contains(got.Problem, "302") {
		t.Errorf("a gate that refuses: %+v", got)
	}
}

func TestRemoteKey(t *testing.T) {
	want := remoteKey("https://fossil.example.org/team/beta")
	for _, a := range []string{"https://me%40x.org@Fossil.example.org/team/beta/", "http://fossil.example.org/team/beta.fossil\n"} {
		if got := remoteKey(a); got != want {
			t.Errorf("%q: %q, want %q", a, got, want)
		}
	}
	if remoteKey("off") != "" || remoteKey("https://fossil.example.org/beta") == want {
		t.Error("different projects must differ")
	}
}

// checkoutOf makes a checkout whose server address is remote; false without fossil.
func checkoutOf(t *testing.T, remote string) (string, bool) {
	t.Setenv("USER", "tester")
	co, repo := t.TempDir(), filepath.Join(t.TempDir(), "r.fossil")
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		return "", false
	}
	if _, err := RunFossil(co, "open", repo, "--user", "tester"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetRemote(co, remote); err != nil {
		t.Fatal(err)
	}
	return co, true
}

func TestProjectAddress(t *testing.T) {
	hub := "https://fossil.configmagic.com/"
	for _, c := range []struct{ clone, name, want string }{
		{"", "fossil/essai", "https://fossil.configmagic.com/essai"},
		{"https://fossil.configmagic.com/fossil/essai", "fossil/essai", "https://fossil.configmagic.com/essai"},
		{"https://fossil.configmagic.com/essai", "fossil/essai", "https://fossil.configmagic.com/essai"},
		{"https://terrafrik.configmagic.com/", "terrafrik", "https://terrafrik.configmagic.com/"},
		{"", "equipe/a", "https://fossil.configmagic.com/equipe/a"},
	} {
		if got := projectAddress(c.clone, hub, c.name); got != c.want {
			t.Errorf("projectAddress(%q, %q) = %q, want %q", c.clone, c.name, got, c.want)
		}
	}
}

func TestPublicProjects(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/public" || r.Header.Get("Authorization") != "" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"projects":[{"name":"open","description":"for all","visibility":"public"}]}`))
	}))
	defer srv.Close()
	if err := SetCloneServer(srv.URL + "/f/"); err != nil {
		t.Fatal(err)
	}
	list, err := PublicProjects()
	if err != nil || len(list) != 1 || list[0].Name != "open" || list[0].URL != srv.URL+"/f/open" {
		t.Errorf("%v %+v", err, list)
	}
}
