package kdbx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const pw = "correct horse"

func TestReadWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v.kdbx")
	if err := Create(path, "short"); err == nil {
		t.Error("a short password taken")
	}
	if err := Create(path, pw); err != nil {
		t.Fatal(err)
	}
	if err := Create(path, pw); err == nil {
		t.Error("a file replaced")
	}
	if _, err := List(path, "wrong password"); err != ErrPassword {
		t.Errorf("wrong password: %v", err)
	}
	var ids []string
	for _, e := range []Entry{
		{Item: Item{Title: "Site", User: "anne", URL: "https://example.org", Group: "Work/Web"}, Password: "s3cret <&>", Notes: "a\nb"},
		{Item: Item{Title: "work", Group: "AutoOpen", URL: "{DB_DIR}/work.kdbx"}, Password: "shared-é"},
		{Item: Item{Title: "Top"}, Password: "top"},
	} {
		id, err := Save(path, pw, e)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	e, err := Read(path, pw, ids[0])
	if err != nil || e.Password != "s3cret <&>" || e.Group != "Work/Web" || e.Notes != "a\nb" {
		t.Fatalf("read: %+v %v", e, err)
	}
	stale := e
	e.Password = "changed"
	if _, err := Save(path, pw, e); err != nil {
		t.Fatal(err)
	}
	if now, _ := Read(path, pw, ids[0]); now.Password != "changed" {
		t.Errorf("changed: %+v", now)
	}
	stale.Stamp = "2000-01-01T00:00:00Z"
	if _, err := Save(path, pw, stale); err != errStale {
		t.Errorf("stale: %v", err)
	}
	if err := Remove(path, pw, ids[2]); err != nil {
		t.Fatal(err)
	}
	if err := Remove(path, pw, ids[2]); err == nil {
		t.Error("removed from the bin")
	}
	list, err := List(path, pw)
	if err != nil || len(list) != 3 || !list[2].Binned || list[2].Title != "Top" {
		t.Fatalf("list: %+v %v", list, err)
	}
	for id, want := range map[string]string{ids[0]: "changed", ids[1]: "shared-é", ids[2]: "top"} {
		if got, err := Read(path, pw, id); err != nil || got.Password != want {
			t.Errorf("password after all: %q %v", got.Password, err)
		}
	}
	if _, err := os.Stat(Before(path)); err != nil {
		t.Error("no copy of the file as it was")
	}

	// KeePassXC, where there is one, reads what was written, history included
	bin, err := exec.LookPath("keepassxc-cli")
	if err != nil {
		t.Skip("no keepassxc-cli")
	}
	c := exec.Command(bin, "export", "-f", "xml", path)
	c.Stdin = strings.NewReader(pw + "\n")
	out, err := c.Output()
	if err != nil {
		t.Fatalf("keepassxc: %v", err)
	}
	for _, s := range []string{"changed", "s3cret &lt;&amp;&gt;", "shared-é", "Recycle Bin", "<History>"} {
		if !strings.Contains(string(out), s) {
			t.Errorf("keepassxc does not see %q", s)
		}
	}
}
