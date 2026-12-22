package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Two people change the same line: each refusal says what happened and what to do, and
// nothing with conflict marks in it is committed.
func TestTwoPeopleSameLine(t *testing.T) {
	d := t.TempDir()
	run := func(dir string, args ...string) {
		t.Helper()
		if out, err := RunFossil(dir, args...); err != nil {
			t.Fatal(err, out)
		}
	}
	write := func(dir, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "web1.md"), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	srv := filepath.Join(d, "srv.fossil")
	run(d, "init", srv)
	a, b := filepath.Join(d, "a"), filepath.Join(d, "b")
	for _, x := range []string{a, b} {
		if err := os.Mkdir(x, 0o700); err != nil {
			t.Fatal(err)
		}
		run(d, "clone", "file://"+srv, x+".fossil")
		run(x, "open", x+".fossil")
		run(x, "settings", "autosync", "on")
	}
	write(a, "name: web1\nowner: Alex\n")
	if _, err := Snapshot(a, "first"); err != nil {
		t.Fatal(err)
	}
	run(b, "update")
	write(b, "name: web1\nowner: Zoe\n")
	if _, err := Snapshot(b, "zoe"); err != nil {
		t.Fatal(err)
	}
	write(a, "name: web1\nowner: Marie\n")
	if _, err := Snapshot(a, "marie"); err == nil || !strings.Contains(err.Error(), "someone else has committed") {
		t.Fatalf("not told to update: %v", err)
	}
	run(a, "update")
	if _, err := Snapshot(a, "marie"); err == nil || !strings.Contains(err.Error(), "same lines (web1.md)") {
		t.Fatalf("not told about the conflict: %v", err)
	}
	write(a, "name: web1\nowner: Marie and Zoe\n")
	if _, err := Snapshot(a, "both"); err != nil {
		t.Fatalf("resolved, yet: %v", err)
	}
}

// A project made here can be searched, and a choice of files made by someone is kept.
func TestSearchInNewProject(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	dir, err := InitGroup("found", filepath.Join(t.TempDir(), "found"))
	if err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(HomeDir(), "repos", "found.fossil")
	if on, err := SearchOn(dir, repo); err != nil || !on {
		t.Fatalf("search: %v %v", on, err)
	}
	if _, err := RunFossil(dir, "sql", "-R", repo, "UPDATE config SET value='*.rst' WHERE name='doc-glob'"); err != nil {
		t.Fatal(err)
	}
	if err := EnableSearch(dir, repo); err != nil {
		t.Fatal(err)
	}
	if out, _ := RunFossil(dir, "sql", "-R", repo, "SELECT value FROM config WHERE name='doc-glob'"); !strings.Contains(out, "*.rst") {
		t.Errorf("the chosen files were replaced: %s", out)
	}
}
