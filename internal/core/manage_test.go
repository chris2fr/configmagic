package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManageGroups(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	d1, d2 := t.TempDir(), t.TempDir()
	for _, d := range []string{d1, d2} {
		os.WriteFile(filepath.Join(d, ".fslckout"), nil, 0o644)
	}
	regMu.Lock()
	saveRegistry(map[string]string{"a": d1, "b": d2})
	regMu.Unlock()

	if err := RenameGroup("a", "b"); err == nil {
		t.Error("rename onto an existing name")
	}
	if err := RenameGroup("a", "bad name%"); err == nil {
		t.Error("bad name accepted")
	}
	if err := RenameGroup("a", "alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := GroupDir("a"); err == nil {
		t.Error("old name still there")
	}
	if err := MoveGroup("alpha", d2); err == nil {
		t.Error("folder of another project accepted")
	}
	if err := MoveGroup("alpha", t.TempDir()); err == nil {
		t.Error("non-checkout accepted")
	}
	d3 := t.TempDir()
	os.WriteFile(filepath.Join(d3, ".fslckout"), nil, 0o644)
	if err := MoveGroup("alpha", d3); err != nil {
		t.Fatal(err)
	}
	if d, _ := GroupDir("alpha"); d != d3 {
		t.Errorf("dir %q", d)
	}
	os.Remove(filepath.Join(d3, ".fslckout"))
	var found bool
	for _, g := range Groups() {
		if g.Name == "alpha" {
			found = g.Missing
		}
	}
	if !found {
		t.Error("lost checkout not flagged missing")
	}
	if err := ForgetGroup("alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(d3); err != nil {
		t.Error("forget touched the folder")
	}
	if err := ForgetGroup("alpha"); err == nil {
		t.Error("forgot twice")
	}
}
