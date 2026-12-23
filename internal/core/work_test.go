package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWorkAndRepositoryFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	root := t.TempDir()
	dir, err := InitGroup("work", filepath.Join(root, "work"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "a b.txt", "one\n")
	write(t, dir, "sub.txt", "x\n")
	os.MkdirAll(filepath.Join(dir, "d", "é"), 0o755)
	write(t, dir, filepath.Join("d", "é", "f.txt"), "two\n")
	if err := TrackFiles(dir, []string{"a b.txt", "d/é/f.txt"}); err != nil {
		t.Fatal(err)
	}
	if _, err := CommitTracked(dir, "files"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "a b.txt", "changed\n")
	files, err := Tree(dir)
	if err != nil {
		t.Fatal(err)
	}
	state := map[string]string{}
	for _, f := range files {
		state[f.Path] = f.State
	}
	if state["a b.txt"] != "changed" || state["d/é/f.txt"] != "" || state["sub.txt"] != "untracked" {
		t.Fatal(state)
	}

	// tags
	if err := AddTag(dir, "v1.0"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "-x", "two words", "a\nb"} {
		if AddTag(dir, bad) == nil {
			t.Errorf("accepted tag %q", bad)
		}
	}
	if tags, err := Tags(dir); err != nil || !slices.Equal(tags, []string{"v1.0"}) {
		t.Fatal(tags, err)
	}

	// the repository file
	info, err := RepoFileInfo(dir)
	if err != nil || info.Size == 0 || len(info.Users) == 0 {
		t.Fatal(info, err)
	}
	if err := SetDefaultUser(dir, "nobody-here"); err == nil {
		t.Error("unknown user accepted")
	}
	if err := SetDefaultUser(dir, info.Users[0]); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "relative.fossil", filepath.Join(root, "x.txt"), info.Path, filepath.Join(root, "no", "x.fossil")} {
		if _, err := SaveRepositoryAs(dir, bad); err == nil {
			t.Errorf("saved as %q", bad)
		}
	}
	backup := filepath.Join(root, "backup.fossil")
	if _, err := SaveRepositoryAs(dir, backup); err != nil {
		t.Fatal(err)
	}
	// another file must be a copy of this project, and nothing may be uncommitted
	if _, err := UseRepository(dir, backup); err == nil || !strings.Contains(err.Error(), "commit or undo") {
		t.Fatal(err)
	}
	if _, err := CommitTracked(dir, "change"); err != nil {
		t.Fatal(err)
	}
	if _, err := UseRepository(dir, backup); err == nil || !strings.Contains(err.Error(), "does not hold the version") {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other.fossil")
	if _, err := RunFossil(root, "new", other); err != nil {
		t.Fatal(err)
	}
	if _, err := UseRepository(dir, other); err == nil || !strings.Contains(err.Error(), "not a copy") {
		t.Fatal(err)
	}
	second := filepath.Join(root, "second.fossil")
	if _, err := SaveRepositoryAs(dir, second); err != nil {
		t.Fatal(err)
	}
	if _, err := UseRepository(dir, second); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "a b.txt", "after switching\n")
	if _, err := CommitTracked(dir, "after switching"); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(root, "moved.fossil")
	if _, err := MoveRepository(dir, moved); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(second); !os.IsNotExist(err) {
		t.Fatal("the old file is still there")
	}
	if now, _ := RepositoryFile(dir); !samePath(now, moved) {
		t.Fatal(now)
	}

	// a folder that is gone is opened again from its file
	if st := ProjectState("work", dir); st.Missing != "" || !st.HasFile {
		t.Fatal(st)
	}
	if err := os.Rename(dir, dir+".elsewhere"); err != nil {
		t.Fatal(err)
	}
	if st := ProjectState("work", dir); st.Missing != "folder" || !st.HasFile {
		t.Fatal(st)
	}
	back, err := RestoreCopy("work")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(back, "a b.txt")); err != nil || string(b) != "after switching\n" {
		t.Fatal(string(b), err)
	}
	// with the file gone too and no server, there is nothing to restore from
	os.Rename(back, back+".elsewhere")
	os.Rename(moved, moved+".elsewhere")
	if _, err := RestoreCopy("work"); err == nil || !strings.Contains(err.Error(), "not known") {
		t.Fatal(err)
	}
	if d, _ := GroupDir("work"); d != back {
		t.Fatal("the project left the list")
	}
}

func TestProjectKeys(t *testing.T) {
	const hub = "https://fossil.example.org/"
	for in, want := range map[string]string{"fossil/chris": "chris", "fossil~chris": "chris", "chris": "chris", "team/beta": "team-beta", "team~beta": "team-beta", "fossil": "fossil"} {
		if got := keyFromServer(in, hub); got != want {
			t.Errorf("keyFromServer(%q) = %q, want %q", in, got, want)
		}
	}
	for name, ok := range map[string]bool{"acme": true, "a.b_c-1": true, "Acme": false, "a b": false, "été": false,
		".x": false, "-x": false, "_x": false, "a/b": false, "": false} {
		if projectKeyRe.MatchString(name) != ok {
			t.Errorf("%q: want %v", name, ok)
		}
	}
	for _, in := range []string{"Été 2026!", "  _My Project_  ", "A/B"} {
		if s := Slug(in); !projectKeyRe.MatchString(s) {
			t.Errorf("Slug(%q) = %q", in, s)
		}
	}
}
