package core

import (
	"path/filepath"
	"strings"
	"testing"
)

// A query longer than a command line may be still reaches Fossil, and its errors are still seen.
func TestLongSQL(t *testing.T) {
	d := t.TempDir()
	repo := filepath.Join(d, "a.fossil")
	t.Setenv("USER", "tester")
	if _, err := RunFossil(d, "init", repo); err != nil {
		t.Skip(err)
	}
	long := strings.Repeat("é'';", 60000)
	if _, err := RunFossil(d, "sql", "REPLACE INTO config(name,value,mtime) VALUES('long','"+long+"',0)", "-R", repo); err != nil {
		t.Fatal(err.Error()[:200])
	}
	if out, _ := RunFossil(d, "sql", "-R", repo, "SELECT length(value) FROM config WHERE name='long'"); out != "180000" {
		t.Error(out)
	}
	for _, bad := range []string{"bad sql", "SELECT nothing FROM config"} {
		if _, err := RunFossil(d, "sql", "-R", repo, bad+" /*"+strings.Repeat("x", 20000)+"*/"); err == nil {
			t.Error("no error for: " + bad)
		}
	}
	if _, err := RunFossil(d, "sql", "--readonly", "-R", repo, "DELETE FROM config WHERE name='long' AND value<>'"+strings.Repeat("x", 20000)+"'"); err == nil {
		t.Error("a read-only write passed")
	}
}
