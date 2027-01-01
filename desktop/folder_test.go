package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinkedFolder(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"plain", "Some.app"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	at := "file://" + filepath.ToSlash(dir)
	for u, want := range map[string]bool{
		at + "/plain/": true, "file://localhost" + filepath.ToSlash(dir): true,
		at + "/run.sh": false, at + "/missing": false, "file://elsewhere" + filepath.ToSlash(dir): false,
		"file:////server/share": false, "file:relative": false, "https://example.org/": false,
	} {
		if _, err := linkedFolder(u, "linux"); (err == nil) != want {
			t.Errorf("linkedFolder(%q): %v", u, err)
		}
	}
	if _, err := linkedFolder(at+"/Some.app", "darwin"); err == nil {
		t.Error("an application package was accepted")
	}
}
