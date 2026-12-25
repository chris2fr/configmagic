package core

import "testing"

func TestRecentProjects(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	for _, r := range []Recent{{Name: "a", Server: "x/a"}, {Name: "b", Server: "x/b"}, {Name: "a", Server: "x/a"}} {
		if _, err := RecentProjects(r); err != nil {
			t.Fatal(err)
		}
	}
	got, err := RecentProjects(Recent{})
	if err != nil || len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("%v %v", got, err)
	}
	// a project of this computer that is not on the list of projects is not offered
	if _, err := RecentProjects(Recent{Name: "gone"}); err != nil {
		t.Fatal(err)
	}
	if got, _ = RecentProjects(Recent{}); len(got) != 2 {
		t.Fatalf("%v", got)
	}
}
