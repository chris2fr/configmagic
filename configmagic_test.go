package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("fossil"); err != nil {
		t.Skip("fossil not installed")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if os.Getenv("USER") == "" {
		t.Setenv("USER", "tester")
	}
	dir, err := initGroup("demo", filepath.Join(t.TempDir(), "demo"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCommitSecretsRollback(t *testing.T) {
	dir := setup(t)
	write(t, dir, "nginx.conf", "listen 80;\n")
	if _, err := snapshot(dir, "add nginx"); err != nil {
		t.Fatal(err)
	}
	info, _ := runFossil(dir, "info")
	var first string
	for _, l := range strings.Split(info, "\n") {
		if strings.HasPrefix(l, "checkout:") {
			first = strings.Fields(l)[1]
		}
	}
	write(t, dir, "nginx.conf", "listen 443;\n")
	if _, err := snapshot(dir, "tls"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "app.env", "db_password = hunter2hunter2\n")
	if _, err := snapshot(dir, "oops"); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("secret should be refused without being echoed, got %v", err)
	}
	write(t, dir, "app.env", "db_password = vault:kv/demo/db\n")
	if _, err := snapshot(dir, "pointer"); err != nil {
		t.Fatal(err)
	}
	if _, err := rollback(dir, "--evil"); err == nil {
		t.Fatal("option-like version must be rejected")
	}
	if _, err := rollback(dir, first); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "nginx.conf"))
	if !strings.Contains(string(b), "listen 80") {
		t.Fatalf("rollback failed: %q", b)
	}
}

func TestGUIAuth(t *testing.T) {
	setup(t)
	s := &server{token: "tok", host: "127.0.0.1:1"}
	h := s.routes()
	do := func(method, path, host, cookie, hdr string) int {
		r := httptest.NewRequest(method, path, nil)
		r.Host = host
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "cm", Value: cookie})
		}
		if hdr != "" {
			r.Header.Set("X-Requested-With", hdr)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := do("GET", "/api/groups", s.host, "", ""); c != 401 {
		t.Errorf("no cookie: %d", c)
	}
	if c := do("GET", "/api/groups", "evil.com", "tok", ""); c != 403 {
		t.Errorf("bad host: %d", c)
	}
	if c := do("POST", "/api/init?group=x", s.host, "tok", ""); c != 403 {
		t.Errorf("missing header: %d", c)
	}
	if c := do("GET", "/api/commit?group=demo", s.host, "tok", ""); c != 405 {
		t.Errorf("GET commit: %d", c)
	}
	if c := do("GET", "/api/groups", s.host, "tok", ""); c != 200 {
		t.Errorf("ok: %d", c)
	}
	if c := do("GET", "/?t=tok", s.host, "", ""); c != 200 {
		t.Errorf("index: %d", c)
	}
}

func TestSplitLinesNonNil(t *testing.T) {
	if splitLines("") == nil {
		t.Fatal("must be non-nil so JSON emits []")
	}
}

func TestCloneSyncSettings(t *testing.T) {
	a := setup(t)
	write(t, a, "hosts.conf", "10.0.0.1 db\n")
	if _, err := snapshot(a, "add hosts"); err != nil {
		t.Fatal(err)
	}
	repoA := filepath.Join(homeDir(), "repos", "demo.fossil")
	b, err := cloneGroup("copy", "file://"+repoA, filepath.Join(t.TempDir(), "copy"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(b, "hosts.conf")); err != nil {
		t.Fatalf("clone missing file: %v", err)
	}
	// new commit in A reaches B after sync + update
	write(t, a, "hosts.conf", "10.0.0.2 db\n")
	if _, err := snapshot(a, "move db"); err != nil {
		t.Fatal(err)
	}
	if r, err := getRemote(b); err != nil || !strings.Contains(r, "demo.fossil") {
		t.Fatalf("remote: %q %v", r, err)
	}
	if _, err := syncGroup(b); err != nil {
		t.Fatal(err)
	}
	if _, err := runFossil(b, "update"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(b, "hosts.conf"))
	if !strings.Contains(string(got), "10.0.0.2") {
		t.Fatalf("sync did not propagate: %q", got)
	}
	// settings allowlist
	if _, err := setSetting(b, "autosync", "off"); err != nil {
		t.Fatal(err)
	}
	if _, err := setSetting(b, "web-browser", "evil"); err == nil {
		t.Fatal("non-allowlisted setting must be refused")
	}
}

func TestURLValidationAndMasking(t *testing.T) {
	for _, bad := range []string{"--evil", "ftp://x", "/etc/passwd", "https://a b"} {
		if checkURL(bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if got := maskURL("https://bob:s3cret@host/r"); strings.Contains(got, "s3cret") {
		t.Errorf("password leaked: %s", got)
	}
}

func TestGetSettingExactName(t *testing.T) {
	d := setup(t)
	if _, err := setSetting(d, "autosync", "on"); err != nil {
		t.Fatal(err)
	}
	v, err := getSetting(d, "autosync")
	if err != nil || !strings.HasSuffix(v, "on") || strings.Contains(v, "tries") {
		t.Fatalf("got %q, %v", v, err)
	}
}
