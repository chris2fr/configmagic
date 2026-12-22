package core

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A wiki page does not autosync by itself; the interval sync takes it to the server.
func TestSyncDue(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("USER", "tester")
	base := t.TempDir()
	srv, repo, co := filepath.Join(base, "srv.fossil"), filepath.Join(base, "c.fossil"), filepath.Join(base, "co")
	if _, err := RunFossil(base, "init", srv, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	run := func(dir string, args ...string) string {
		out, err := RunFossil(dir, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return out
	}
	run(base, "clone", "file://"+srv, repo)
	run(base, "open", repo, "--workdir", co)
	run(co, "remote", "file://"+srv)
	reg := LoadRegistry()
	reg["demo"] = co
	if err := saveRegistry(reg); err != nil {
		t.Fatal(err)
	}
	pages := func() string { return run(base, "sql", "-R", srv, "SELECT count(*) FROM event WHERE type='w'") }

	page := filepath.Join(base, "page.txt")
	if err := os.WriteFile(page, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	run(co, "settings", "autosync", "on")
	run(co, "wiki", "create", "Page", page)
	if n := pages(); strings.TrimSpace(n) != "0" {
		t.Fatalf("a wiki page reached the server without a sync: %s", n)
	}

	run(co, "settings", "autosync", "off")
	SyncDue(5*time.Minute, time.Now())
	if s := SyncStatus(co); !s.Tried.IsZero() {
		t.Fatalf("synced a project with auto-sync off: %+v", s)
	}
	run(co, "settings", "autosync", "on")
	SyncDue(5*time.Minute, time.Now())
	first := SyncStatus(co)
	if first.OK.IsZero() || first.Error != "" || strings.TrimSpace(pages()) != "1" {
		t.Fatalf("not synced: %+v, pages %s", first, pages())
	}
	SyncDue(5*time.Minute, time.Now())
	if s := SyncStatus(co); s.Tried != first.Tried {
		t.Error("synced again before it was due")
	}

	// the server is gone: the failure is kept, and so is the last success
	if err := os.Remove(srv); err != nil {
		t.Fatal(err)
	}
	SyncDue(5*time.Minute, time.Now().Add(time.Hour))
	if s := SyncStatus(co); s.Error == "" || s.OK != first.OK {
		t.Errorf("after a failure: %+v", s)
	}
}

func TestNewerVersion(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		_, _ = w.Write([]byte(`{"tag_name":"v0.2.10"}`))
	}))
	defer srv.Close()
	old := latestReleaseURL
	latestReleaseURL = srv.URL
	defer func() { latestReleaseURL = old }()

	if NewerVersion("dev") != "" || NewerVersion("v0.1.19-3-gabc") != "" || asked != 0 {
		t.Fatalf("a build that is not a release was looked up (%d)", asked)
	}
	if got := NewerVersion("v0.2.9"); got != "v0.2.10" {
		t.Errorf("newer: %q", got)
	}
	if NewerVersion("v0.2.10") != "" || NewerVersion("v1.0.0") != "" || asked != 1 {
		t.Errorf("same or older announced, or asked %d times", asked)
	}
	if err := SetPrefs(Prefs{NoUpdateCheck: true}); err != nil {
		t.Fatal(err)
	}
	if NewerVersion("v0.2.9") != "" {
		t.Error("announced although turned off")
	}
}
