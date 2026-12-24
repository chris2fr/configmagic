package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

func TestHubPaths(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	dir := t.TempDir()
	repos, state := filepath.Join(dir, "repos"), filepath.Join(dir, "state")
	for _, d := range []string{repos, state} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	if out, err := exec.Command(bin, "new", "--admin-user", "boss@example.org", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	for _, u := range []string{"nobody", "anonymous"} { // a private project
		if out, err := exec.Command(bin, "user", "capabilities", u, "", "-R", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	admins := filepath.Join(dir, "admins.txt")
	if err := os.WriteFile(admins, []byte("boss@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := NewHubService("hub", []string{"--repos", repos, "--admins", admins, "--state-dir", state, "--public-url", "https://hub.example.org"}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := adminsrv.New(h.cfg).HubHandler()
	if err != nil {
		t.Fatal(err)
	}
	get := func(path, who string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "https://hub.example.org"+path, nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Accept", "text/html")
		if who != "" {
			r.Header.Set("X-Forwarded-Email", who)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct {
		path, who string
		code      int
		holds     string
	}{
		{"/admin/", "boss@example.org", 200, `<base href="/admin/">`},
		{"/admin/p/essai", "boss@example.org", 200, `<base href="/admin/">`},
		{"/admin/api/whoami", "boss@example.org", 200, `"essai"`},
		{"/admin/icon.svg", "boss@example.org", 200, "<svg"},
		{"/admin", "boss@example.org", 301, ""},
		{"/access/", "new@example.org", 200, `<base href="/access/">`},
		{"/access/api/request/projects", "new@example.org", 200, `"essai"`},
		{"/", "boss@example.org", 200, `href="/admin/"`},
		{"/essai/home", "boss@example.org", 200, "boss@example.org"},
		{"/essai/home", "stranger@example.org", 403, "https://hub.example.org/access/?project=essai"},
		{"/admin/", "", 401, ""},
		{"/admin/api/whoami", "", 401, ""},
	} {
		w := get(c.path, c.who)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.holds) {
			t.Errorf("%s as %q: %d, wanted %d holding %q\n%.300s", c.path, c.who, w.Code, c.code, c.holds, w.Body.String())
		}
	}
}

// Projects in the root folder are at /<name>; a new one is asked for, made and then opened.
func TestHubRootFolderAndNewProject(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	dir := t.TempDir()
	repos, state, emails := filepath.Join(dir, "repos"), filepath.Join(dir, "state"), filepath.Join(dir, "emails")
	requests := filepath.Join(dir, "data", "demandes")
	for _, d := range []string{filepath.Join(repos, "fossil"), state, emails, requests} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	t.Setenv("CONFIGMAGIC_FOSSIL", bin)
	admins := filepath.Join(dir, "admins.txt")
	if err := os.WriteFile(admins, []byte("boss@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := NewHubService("hub", []string{"--repos", repos, "--admins", admins, "--emails-dir", emails, "--state-dir", state,
		"--requests-dir", requests, "--root-folder", "fossil", "--new-projects", "--public-url", "https://hub.example.org"}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s := adminsrv.New(h.cfg)
	handler, err := s.HubHandler()
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, who, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://hub.example.org"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Accept", "text/html")
		r.Header.Set("X-Requested-With", "configmagic")
		r.Header.Set("X-Forwarded-Email", who)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, code int, holds string) {
		t.Helper()
		if w.Code != code || !strings.Contains(w.Body.String(), holds) {
			t.Fatalf("%d, wanted %d holding %q\n%.400s", w.Code, code, holds, w.Body.String())
		}
	}
	const ask = "/access/api/request/new-project"
	check(do("GET", "/access/new", "new@example.org", ""), 200, `<base href="/access/">`)
	check(do("POST", ask, "new@example.org", `{"name":"admin","visibility":"private"}`), 400, "reserved")
	check(do("POST", ask, "new@example.org", `{"name":"garage","visibility":"private","template":"servers","lang":"fr"}`), 200, `"accepted":false`)
	check(do("POST", ask, "other@example.org", `{"name":"garage","visibility":"private"}`), 409, "taken")
	if n := s.CreateProjects(); n != 0 {
		t.Fatalf("made %d before anyone accepted", n)
	}
	check(do("POST", ask, "boss@example.org", `{"name":"atelier","visibility":"protected"}`), 200, `"accepted":true`)
	if n := s.CreateProjects(); n != 1 {
		t.Fatalf("made %d, wanted 1", n)
	}
	if b, err := os.ReadFile(filepath.Join(emails, "fossil~atelier.txt")); err != nil || string(b) != "boss@example.org\n*@*\n" {
		t.Fatalf("list: %q %v", b, err)
	}
	check(do("GET", "/", "boss@example.org", ""), 200, `href="/atelier/"`)
	check(do("GET", "/atelier/home", "boss@example.org", ""), 200, `<base href="https://hub.example.org/atelier/home">`)
	check(do("GET", "/fossil/atelier/home", "stranger@example.org", ""), 403, "")
	check(do("GET", "/admin/p/atelier", "boss@example.org", ""), 200, `<base href="/admin/">`)
	for path, to := range map[string]string{"/admin/atelier": "/admin/p/atelier", "/access/nouveau?project=abc": "/access/new?project=abc"} {
		if w := do("GET", path, "boss@example.org", ""); w.Code != 302 || w.Header().Get("Location") != to {
			t.Fatalf("%s: %d %s", path, w.Code, w.Header().Get("Location"))
		}
	}
	check(do("GET", "/admin/api/projects", "boss@example.org", ""), 200, `"clone_url":"https://hub.example.org/atelier"`)
	check(do("GET", "/access/api/request/projects", "boss@example.org", ""), 200, `"url":"/atelier/"`)
}
