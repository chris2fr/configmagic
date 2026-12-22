package core

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFolderOpener(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	dir := t.TempDir()
	if err := SetFolderOpener(dir, " thunar --new-window "); err != nil {
		t.Fatal(err)
	}
	if got := FolderOpener(dir + string(filepath.Separator)); got != "thunar --new-window" {
		t.Errorf("stored: %q", got)
	}
	// saving the Settings dialog leaves the project's choice alone
	if err := SetPrefs(Prefs{Opener: "nautilus"}); err != nil {
		t.Fatal(err)
	}
	if FolderOpener(dir) == "" || FolderOpener(t.TempDir()) != "" {
		t.Error("the choice is per project")
	}
	if err := SetFolderOpener(dir, ""); err != nil || FolderOpener(dir) != "" {
		t.Errorf("back to default: %v %q", err, FolderOpener(dir))
	}
	spaced := filepath.Join(t.TempDir(), "My Files.exe")
	if err := os.WriteFile(spaced, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := openerArgv("windows", spaced, "d"); !reflect.DeepEqual(got, []string{spaced, "d"}) {
		t.Errorf("a path with spaces: %q", got)
	}
}
