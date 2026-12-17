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
