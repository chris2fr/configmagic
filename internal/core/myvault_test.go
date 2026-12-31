package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMyVault(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(root, "cm"))
	if m := MyVault(); m.Kind != "" {
		t.Fatalf("chosen before choosing: %+v", m)
	}
	if err := MyVaultOpen(); err == nil {
		t.Error("opened nothing")
	}
	bad, good := filepath.Join(root, "bad.kdbx"), filepath.Join(root, "mine.kdbx")
	_ = os.WriteFile(bad, []byte("hello, world"), 0o600)
	_ = os.WriteFile(good, []byte{0x03, 0xd9, 0xa2, 0x9a, 0x67, 0xfb, 0x4b, 0xb5, 1}, 0o600)
	if err := MyVaultInFile(bad); err == nil {
		t.Error("a text file taken")
	}
	if err := MyVaultInFile(good); err != nil {
		t.Fatal(err)
	}
	if m := MyVault(); m.Kind != "file" || m.Path != good || m.Missing {
		t.Errorf("file: %+v", m)
	}
	_ = os.Remove(good)
	if !MyVault().Missing {
		t.Error("a removed file not said missing")
	}
	if err := MyVaultForget(); err != nil || MyVault().Kind != "" {
		t.Errorf("forget: %v %+v", err, MyVault())
	}
	// a registered project's working copy is found by its name, the same on each computer
	if err := saveRegistry(map[string]string{"work": filepath.Join(root, "work")}); err != nil {
		t.Fatal(err)
	}
	if got := vaultFile(filepath.Join(root, "work")); got != filepath.Join(HomeDir(), "repos", "work.kdbx") {
		t.Errorf("path by name: %s", got)
	}
	if got := vaultFile(filepath.Join(root, "other")); !strings.HasPrefix(filepath.Base(got), "_") {
		t.Errorf("an unregistered folder: %s", got)
	}
}
