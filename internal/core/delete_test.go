package core

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func TestDeleteLocal(t *testing.T) {
	a := setup(t)
	if err := os.MkdirAll(filepath.Join(a, "etc", "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, a, "etc/deep/hosts", "10.0.0.1 db\n")
	if _, err := Snapshot(a, "add hosts"); err != nil {
		t.Fatal(err)
	}
	repo, err := RepositoryFile(a)
	if err != nil {
		t.Fatal(err)
	}
	c, err := CheckLocalDelete("demo")
	if err != nil || !c.NoServer || len(c.Changes) != 0 {
		t.Fatalf("a project with no server is the only copy: %+v %v", c, err)
	}

	write(t, a, "etc/deep/hosts", "10.0.0.2 db\n")
	write(t, a, "notes.txt", "mine, never added\n")
	outside := t.TempDir()
	write(t, outside, "keep", "not ours\n")
	if err := os.Symlink(outside, filepath.Join(a, "link")); err != nil {
		t.Log("no symlinks here:", err)
	}
	if c, err = CheckLocalDelete("demo"); err != nil || len(c.Changes) != 1 {
		t.Fatalf("the edit should be reported: %+v %v", c, err)
	}
	for _, ok := range [][2]bool{{false, false}, {false, true}, {true, false}} {
		if _, err := DeleteLocal("demo", ok[0], ok[1]); !errors.Is(err, ErrWouldLose) {
			t.Fatalf("discard=%v unsent=%v must be refused, got %v", ok[0], ok[1], err)
		}
	}
	if !exists(repo) || !exists(filepath.Join(a, "etc", "deep", "hosts")) {
		t.Fatal("a refused deletion must delete nothing")
	}
	done, err := DeleteLocal("demo", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if exists(repo) || exists(filepath.Join(a, "etc")) || exists(filepath.Join(a, ".fslckout")) {
		t.Fatal("the project's files and repository should be gone")
	}
	if !exists(filepath.Join(a, "notes.txt")) || !exists(filepath.Join(outside, "keep")) || done.Left == 0 {
		t.Fatalf("what is not part of the project stays: %+v", done)
	}
	if _, err := GroupDir("demo"); err == nil {
		t.Fatal("it should be off the list")
	}
}

// What has been committed but not sent is counted, and sending it clears the count.
func TestDeleteCheckSeesUnsent(t *testing.T) {
	a := setup(t)
	write(t, a, "one", "1\n")
	if _, err := Snapshot(a, "one"); err != nil {
		t.Fatal(err)
	}
	server, err := RepositoryFile(a)
	if err != nil {
		t.Fatal(err)
	}
	b := filepath.Join(t.TempDir(), "copy")
	repo := b + ".fossil"
	if _, err := RunFossil(filepath.Dir(b), "clone", "file://"+filepath.ToSlash(server), repo, "--no-open"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(b, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(b, "open", repo); err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(b, "settings", "autosync", "off"); err != nil {
		t.Fatal(err)
	}
	reg := LoadRegistry()
	reg["copy"] = b
	if err := saveRegistry(reg); err != nil {
		t.Fatal(err)
	}
	unsent := func(want bool, when string) {
		t.Helper()
		c, err := CheckLocalDelete("copy")
		if err != nil || (c.Unsent > 0) != want {
			t.Fatalf("%s: unsent=%d, want some=%v (%v)", when, c.Unsent, want, err)
		}
	}
	unsent(false, "just cloned")
	write(t, b, "two", "2\n")
	if _, err := Snapshot(b, "two"); err != nil {
		t.Fatal(err)
	}
	unsent(true, "after a commit")
	if _, err := RunFossil(b, "sync"); err != nil {
		t.Fatal(err)
	}
	unsent(false, "after sync")
	page := filepath.Join(t.TempDir(), "p.md")
	if err := os.WriteFile(page, []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(b, "wiki", "create", "Page", page); err != nil {
		t.Fatal(err)
	}
	unsent(true, "after a wiki page")
}
