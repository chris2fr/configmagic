package core

import (
	"os"
	"path/filepath"
	"testing"
)

// A project started from a folder adds its files and leaves them for the first commit.
func TestProjectFromFolder(t *testing.T) {
	if _, err := RunFossil(".", "version"); err != nil {
		t.Skip("no fossil")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "tester")
	dir := t.TempDir()
	file := filepath.Join(dir, "README.md")
	if err := os.WriteFile(file, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InitProject("kept", dir, "@folder", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(file); string(b) != "mine\n" {
		t.Errorf("the file was written over: %q", b)
	}
	changed, err := ChangedFiles(dir)
	if err != nil || len(changed) != 1 {
		t.Errorf("want the one file waiting to be committed, got %v %v", changed, err)
	}
	if _, err := InitProject("again", dir, "@folder", "", "", ""); err == nil {
		t.Error("a folder that already holds a project was taken")
	}
}
