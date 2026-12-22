package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestActivity(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("USER", "tester")
	co, repo := t.TempDir(), filepath.Join(t.TempDir(), "r.fossil")
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	if _, err := RunFossil(co, "open", repo, "--user", "tester"); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(t.TempDir(), "p.md")
	if err := os.WriteFile(page, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"wiki", "create", "It's a page", page}, {"ticket", "add", "title", "A bug", "status", "Open"}} {
		if _, err := RunFossil(co, args...); err != nil {
			t.Fatal(err)
		}
	}
	list, err := Activity(co)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Entry{}
	for _, e := range list {
		got[e.Kind] = e
	}
	if w := got["w"]; w.Text != "It's a page" || w.Change != "added" || !w.Unsent {
		t.Errorf("wiki: %+v", w)
	}
	if k := got["t"]; !strings.Contains(k.Text, "A bug") || strings.ContainsAny(k.Text, "<[") {
		t.Errorf("ticket: %+v", k)
	}
	if on, err := ServerActivity(co); err != nil || len(on) != 0 {
		t.Errorf("nothing was sent yet: %+v %v", on, err)
	}
	if _, err := EntryURL(co, "../x", false); err == nil {
		t.Error("an address must not be taken from the page")
	}
	if _, err := SetRemote(co, "https://fossil.example.org/r"); err != nil {
		t.Fatal(err)
	}
	u, err := EntryURL(co, got["w"].ID, true)
	if err != nil || u != "https://fossil.example.org/r/info/"+got["w"].ID {
		t.Errorf("%q %v", u, err)
	}
	if a := AccountFor(co); a.SignedIn || a.Address != "https://fossil.example.org/" {
		t.Errorf("account: %+v", a)
	}
}
