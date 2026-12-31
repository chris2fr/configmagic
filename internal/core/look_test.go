package core

import (
	"strings"
	"testing"
)

func TestLocalLook(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("FOSSIL_HOME", t.TempDir())
	t.Setenv("USER", "tester")
	dir, err := InitProject("looks", t.TempDir(), "", "en", "", "")
	if err != nil {
		t.Skip("no fossil:", err)
	}
	repo, err := RepositoryFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := ReadLook(repo); got != (Look{}) {
		t.Fatalf("a new project chose nothing: %+v", got)
	}
	if err := SetLook(repo, "", "#aa3377", []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")); err != nil {
		t.Fatal(err)
	}
	got := ReadLook(repo)
	if got.Color != "#aa3377" || !strings.HasPrefix(got.Logo, "data:image/svg+xml;base64,") {
		t.Fatalf("%+v", got)
	}
	if g := Groups(); len(g) != 1 || g[0].Color != "#aa3377" {
		t.Fatalf("the list says it: %+v", g)
	}
	if err := SetLook(repo, "", "-", []byte{}); err != nil {
		t.Fatal(err)
	}
	if got := ReadLook(repo); got != (Look{}) {
		t.Fatalf("taken back: %+v", got)
	}
}
