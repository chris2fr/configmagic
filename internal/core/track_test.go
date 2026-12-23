package core

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTrackAndCommit(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	dir, err := InitGroup("track", t.TempDir()+"/track")
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "keep.txt", "one\n")
	write(t, dir, "-odd name.txt", "two\n")
	write(t, dir, "stray.txt", "three\n")
	// nothing is added by itself
	if out, err := CommitTracked(dir, "nothing"); err != nil || out != "Nothing to commit." {
		t.Fatal(out, err)
	}
	for _, bad := range [][]string{nil, {"--force"}, {"../x"}, {"keep.txt", "nothere"}} {
		if TrackFiles(dir, bad) == nil {
			t.Error("accepted", bad)
		}
	}
	if err := TrackFiles(dir, []string{"keep.txt", "-odd name.txt", "stray.txt"}); err != nil {
		t.Fatal(err)
	}
	if err := UntrackFile(dir, "stray.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "stray.txt")); err != nil {
		t.Fatal("leaving a file out must not delete it:", err)
	}
	if got, _ := AddedAndMissing(dir); len(got) != 2 {
		t.Fatal(got)
	}
	if _, err := CommitTracked(dir, "two files"); err != nil {
		t.Fatal(err)
	}
	if got := ExtraFiles(dir); !slices.Equal(got, []string{"stray.txt"}) {
		t.Fatal(got)
	}
	// a committed file cannot be "left out", and one deleted from the folder is recorded so
	if UntrackFile(dir, "keep.txt") == nil {
		t.Error("untracked a committed file")
	}
	os.Remove(filepath.Join(dir, "keep.txt"))
	if _, got := AddedAndMissing(dir); !slices.Equal(got, []string{"keep.txt"}) {
		t.Fatal(got)
	}
	if _, err := CommitTracked(dir, "removed"); err != nil {
		t.Fatal(err)
	}
	if ch, _ := ChangedFiles(dir); len(ch) != 0 {
		t.Fatal(ch)
	}
}
