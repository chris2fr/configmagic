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

// Every reader that goes through `fossil sql` must see a failed statement as an
// error, on the Fossil versions we bundle and the ones people have installed.
func TestSQLReadersReportFailures(t *testing.T) {
	if bin, _ := fossilBinary(); bin == "" {
		t.Skip("no fossil")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	dir, err := InitGroup("readers", t.TempDir()+"/w")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"SELEC 1", "SELECT * FROM no_such_table", "SELECT 1; SELECT * FROM no_such_table", "SELECT json('{bad')"} {
		if out, err := RunFossil(dir, "sql", q); err == nil {
			t.Errorf("%q reported success: %q", q, out)
		}
	}
	// a readable repository still reads
	if _, err := GetProject(dir); err != nil {
		t.Fatalf("GetProject: %v", err)
	}
	run := projectRunner(dir, "")
	if _, err := readConfig(run); err != nil {
		t.Fatalf("readConfig: %v", err)
	}
	// and a reader whose query fails reports it instead of "nothing there"
	bad := func(args ...string) (string, error) { return RunFossil(dir, "sql", "SELECT * FROM no_such_table") }
	if _, err := readConfig(bad); err == nil {
		t.Fatal("readConfig turned a failed read into an empty result")
	}
}
