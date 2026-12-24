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
