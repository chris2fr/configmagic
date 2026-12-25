package core

import (
	"errors"
	"path/filepath"
	"testing"
)

// Fossil ends well when the two repositories are not the same project: it must still fail here.
func TestTransferWrongProject(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "tester")
	root := t.TempDir()
	for _, n := range []string{"one", "two"} {
		if _, err := InitGroup(n, filepath.Join(root, n)); err != nil {
			t.Fatal(err)
		}
	}
	two, err := GroupDir("two")
	if err != nil {
		t.Fatal(err)
	}
	info, err := RepoFileInfo(filepath.Join(root, "one"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(two, "remote", "file://"+filepath.ToSlash(info.Path)); err != nil {
		t.Fatal(err)
	}
	if _, err := Transfer(two, "pull"); !errors.Is(err, ErrWrongProject) {
		t.Fatalf("got %v", err)
	}
}
