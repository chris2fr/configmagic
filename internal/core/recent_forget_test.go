package core

import "testing"

func TestForgetRecent(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	for _, r := range []Recent{{Name: "a", Server: "a"}, {Name: "b", Server: "b"}} {
		if _, err := RecentProjects(r); err != nil {
			t.Fatal(err)
		}
	}
	if l, err := ForgetRecent(Recent{Name: "a", Server: "a"}, false); err != nil || len(l) != 1 || l[0].Name != "b" {
		t.Fatal(l, err)
	}
	if l, err := ForgetRecent(Recent{}, true); err != nil || len(l) != 0 {
		t.Fatal(l, err)
	}
	if l, _ := RecentProjects(Recent{}); len(l) != 0 {
		t.Fatal(l)
	}
}
