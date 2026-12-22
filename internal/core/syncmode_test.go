package core

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSyncMode(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("USER", "tester")
	co, repo := t.TempDir(), filepath.Join(t.TempDir(), "r.fossil")
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	if _, err := RunFossil(co, "open", repo, "--user", "tester"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetRemote(co, "https://fossil.example.org/r"); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"15", "commit", "off"} {
		if _, err := SetSyncMode(co, mode); err != nil {
			t.Fatal(err)
		}
		if got := SyncMode(co); got != mode {
			t.Errorf("%q: got %q", mode, got)
		}
	}
	if _, err := SetSyncMode(co, "soon"); err == nil {
		t.Error("an unknown choice must be refused")
	}
	// "on commit" is left alone by the interval in Settings
	if _, err := SetSyncMode(co, "commit"); err != nil {
		t.Fatal(err)
	}
	if err := saveRegistry(map[string]string{"r": co}); err != nil {
		t.Fatal(err)
	}
	SyncDue(time.Minute, time.Now())
	if !SyncStatus(co).Tried.IsZero() {
		t.Error("synchronised although set to on commit only")
	}
}
