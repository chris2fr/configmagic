package core

import (
	"os"
	"strings"
	"testing"
)

func TestWithFossilUser(t *testing.T) {
	for _, k := range []string{"FOSSIL_USER", "USER", "LOGNAME", "USERNAME"} {
		t.Setenv(k, "")
	}
	got := withFossilUser([]string{"A=b"})
	found := false
	for _, e := range got {
		if strings.HasPrefix(e, "FOSSIL_USER=") && len(e) > len("FOSSIL_USER=") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no FOSSIL_USER added: %v", got)
	}
	t.Setenv("USER", "alice")
	if got := withFossilUser([]string{"A=b"}); len(got) != 1 {
		t.Fatalf("env changed although USER is set: %v", got)
	}
}

func TestInitGroupWithoutUser(t *testing.T) {
	if bin, _ := fossilBinary(); bin == "" {
		t.Skip("no fossil")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	for _, k := range []string{"FOSSIL_USER", "USER", "LOGNAME", "USERNAME"} {
		t.Setenv(k, "") // registers the restore
		os.Unsetenv(k)  // Fossil treats "unset" and "empty" differently
	}
	if _, err := InitGroup("nouser", t.TempDir()+"/w"); err != nil {
		t.Fatal(err)
	}
}

// `fossil sql` reports a failed statement on its output and still exits 0.
func TestRunFossilSQLErrorIsAnError(t *testing.T) {
	if bin, _ := fossilBinary(); bin == "" {
		t.Skip("no fossil")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	dir, err := InitGroup("sqlerr", t.TempDir()+"/w")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(dir, "sql", "SELECT 1"); err != nil {
		t.Fatalf("good statement failed: %v", err)
	}
	_, err = RunFossil(dir, "sql", "INSERT INTO no_such_table VALUES(1)")
	if err == nil || !strings.Contains(err.Error(), "no_such_table") {
		t.Fatalf("a failed statement was reported as success: %v", err)
	}
}
