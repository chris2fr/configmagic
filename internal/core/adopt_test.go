package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAdoptGroup(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	// a checkout made outside ConfigMagic
	repo := filepath.Join(t.TempDir(), "r.fossil")
	co := t.TempDir()
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	if _, err := RunFossil(co, "open", repo, "--user", "tester"); err != nil {
		t.Fatal(err)
	}
	if _, err := AdoptGroup("", co); err != nil {
		t.Fatal(err)
	}
	name := SuggestName(co)
	if d, err := GroupDir(name); err != nil || d != co {
		t.Fatalf("not registered: %q %v", d, err)
	}
	if _, err := AdoptGroup("again", co); err == nil {
		t.Error("same folder adopted twice")
	}
	if _, err := AdoptGroup("plain", t.TempDir()); err == nil {
		t.Error("plain folder accepted")
	}
	if _, err := AdoptGroup("bad name!", co); err == nil {
		t.Error("bad name accepted")
	}
	if SuggestName("/x/My Config (old)") != "My-Config-old" {
		t.Errorf("suggest: %q", SuggestName("/x/My Config (old)"))
	}
	_ = os.Remove(repo)
}
