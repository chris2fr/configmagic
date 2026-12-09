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
