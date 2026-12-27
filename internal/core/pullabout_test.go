package core

import (
	"path/filepath"
	"testing"
)

// A sync brings the name and description the server has, which Fossil's own leaves behind.
func TestSyncBringsTheName(t *testing.T) {
	if _, err := FossilPath(); err != nil {
		t.Skip("no fossil")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("FOSSIL_HOME", home)
	t.Setenv("CONFIGMAGIC_HOME", home)
	t.Setenv("USER", "boss")
	server, clone, work := filepath.Join(home, "a.fossil"), filepath.Join(home, "b.fossil"), t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := RunFossil(work, args...); err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	run("new", "-A", "boss", server)
	run("clone", "file://"+server, clone)
	run("open", "--force", clone)
	if err := SetProjectFile(work, server, Project{Name: "New name", Description: "What it is for"}); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncGroup(work); err != nil {
		t.Fatal(err)
	}
	if p, err := GetProject(work); err != nil || p.Name != "New name" || p.Description != "What it is for" {
		t.Errorf("after the sync: %+v %v", p, err)
	}
}
