package core

import (
	"reflect"
	"testing"
)

func TestOpenerArgv(t *testing.T) {
	cases := []struct {
		goos, custom string
		want         []string
	}{
		{"linux", "", []string{"xdg-open", "/d"}},
		{"darwin", "", []string{"open", "/d"}},
		{"windows", "", []string{"explorer", "/d"}},
		{"linux", "nautilus --new-window", []string{"nautilus", "--new-window", "/d"}},
	}
	for _, c := range cases {
		if got := openerArgv(c.goos, c.custom, "/d"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: %v", c, got)
		}
	}
}

func TestOpenerStore(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if GetOpener() != "" {
		t.Fatal("default not empty")
	}
	if err := SetOpener("thunar"); err != nil || GetOpener() != "thunar" {
		t.Fatal(err, GetOpener())
	}
	if SetOpener("a\nb") == nil {
		t.Fatal("newline accepted")
	}
	SetOpener("")
	if GetOpener() != "" {
		t.Fatal("not cleared")
	}
}
