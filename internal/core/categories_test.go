package core

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFillCategories(t *testing.T) {
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("USER", "tester")
	repo := filepath.Join(d, "r.fossil")
	run := func(args ...string) string {
		out, err := RunFossil(d, args...)
		if err != nil {
			t.Fatal(out, err)
		}
		return strings.TrimSpace(out)
	}
	run("new", repo)
	fill := func() (string, string) {
		if err := FillCategories(repo); err != nil {
			t.Fatal(err)
		}
		return run("user", "capabilities", "reader", "-R", repo), run("user", "capabilities", "developer", "-R", repo)
	}
	if r, dev := fill(); r != ReaderCategory || dev != DeveloperCategory {
		t.Error("Fossil's starting values were not filled", r, dev)
	}
	run("user", "capabilities", "developer", "gjo", "-R", repo)
	run("sql", "-R", repo, "DELETE FROM user WHERE login='reader'")
	if r, dev := fill(); r != ReaderCategory || dev != "gjo" {
		t.Error("a set value was changed, or a missing account not made", r, dev)
	}
}
