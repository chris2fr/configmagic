package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrefs(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_FOSSIL", "")
	if p := LoadPrefs(); p != (Prefs{SyncMinutes: DefaultSyncMinutes, CodeWarnMB: DefaultCodeWarnMB, CodeMaxMB: DefaultCodeMaxMB}) {
		t.Fatalf("defaults: %+v", p)
	}
	// legacy opener file is still read
	os.WriteFile(filepath.Join(HomeDir(), "opener"), []byte("thunar\n"), 0o644)
	if GetOpener() != "thunar" {
		t.Fatal("legacy opener ignored")
	}
	root := t.TempDir()
	if err := SetPrefs(Prefs{Opener: "dolphin", WorkRoot: root}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(HomeDir(), "opener")); err == nil {
		t.Error("legacy file not removed")
	}
	if m := LoadPrefs().SyncMinutes; m != 0 {
		t.Errorf("an interval chosen as Off stays off, got %d", m)
	}
	if p := LoadPrefs(); p.Opener != "dolphin" || p.WorkRoot != root {
		t.Fatalf("%+v", p)
	}
	if d := DefaultDir("acme"); d != filepath.Join(root, "acme") {
		t.Errorf("default dir %q", d)
	}
	for _, bad := range []Prefs{{WorkRoot: "relative/dir"}, {FossilPath: "/no/such/fossil"}, {Opener: "a\nb"}} {
		if SetPrefs(bad) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	// a program that exists but is not Fossil
	if SetPrefs(Prefs{FossilPath: "/bin/echo"}) == nil {
		t.Error("echo accepted as Fossil")
	}
	// a real Fossil is accepted and used
	if w := WhichFossil(); w.Source != "missing" {
		if err := SetPrefs(Prefs{FossilPath: w.Path}); err != nil {
			t.Fatal(err)
		}
		if got := WhichFossil(); got.Source != "settings" || !strings.Contains(strings.ToLower(got.Version), "fossil") {
			t.Errorf("%+v", got)
		}
		t.Setenv("CONFIGMAGIC_FOSSIL", w.Path)
		if WhichFossil().Source != "environment" {
			t.Error("environment should win")
		}
	}
	// ~ expands
	if err := SetPrefs(Prefs{WorkRoot: "~/ConfigMagicTest"}); err != nil || !filepath.IsAbs(LoadPrefs().WorkRoot) {
		t.Errorf("tilde: %v %+v", err, LoadPrefs())
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Acme":          "acme",
		"  Mon Projet!": "mon-projet",
		"Café été%20x":  "cafe-ete-20x",
		"a//b..c":       "a-b..c",
		"v1.2_x":        "v1.2_x",
		"%%%":           "",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q)=%q want %q", in, got, want)
		}
	}
}
