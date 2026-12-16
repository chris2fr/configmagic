package core

import (
	"os"
	"path/filepath"
	"strings"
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

func TestImportGroup(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	src := filepath.Join(t.TempDir(), "My Config.fossil")
	if _, err := RunFossil(t.TempDir(), "init", src, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	before, _ := os.ReadFile(src)
	dir, kind, err := OpenExisting("", src)
	if err != nil || kind != "file" {
		t.Fatalf("%q %q %v", dir, kind, err)
	}
	if got, _ := GroupDir("My-Config"); got != dir {
		t.Fatalf("not registered under My-Config: %q", got)
	}
	if v, _ := GetSetting(dir, "autosync"); !strings.Contains(v, "on") && !strings.Contains(v, "1") {
		t.Errorf("autosync not on: %q", v)
	}
	if _, err := os.Stat(filepath.Join(HomeDir(), "repos", "My-Config.fossil")); err != nil {
		t.Error("repository not copied")
	}
	after, _ := os.ReadFile(src)
	if string(before) != string(after) {
		t.Error("original file was modified")
	}
	if _, _, err := OpenExisting("My-Config", src); err == nil {
		t.Error("imported twice")
	}
	bad := filepath.Join(t.TempDir(), "x.fossil")
	os.WriteFile(bad, []byte("not a repo"), 0o644)
	if _, _, err := OpenExisting("bad", bad); err == nil {
		t.Error("garbage accepted")
	}
	if _, err := GroupDir("bad"); err == nil {
		t.Error("garbage registered")
	}
}
