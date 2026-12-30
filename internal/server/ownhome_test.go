package server

import (
	"os"
	"testing"
)

func TestOwnFossilHome(t *testing.T) {
	t.Setenv("HOME", "/var/empty")
	t.Setenv("FOSSIL_HOME", "")
	_ = os.Unsetenv("FOSSIL_HOME")
	done, err := ownFossilHome()
	if err != nil {
		t.Fatal(err)
	}
	dir := os.Getenv("HOME")
	if dir == "/var/empty" || os.Getenv("FOSSIL_HOME") != dir {
		t.Fatalf("HOME=%q FOSSIL_HOME=%q", dir, os.Getenv("FOSSIL_HOME"))
	}
	done()
	if _, set := os.LookupEnv("FOSSIL_HOME"); set || os.Getenv("HOME") != "/var/empty" {
		t.Error("the environment is not put back")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("the folder is left behind")
	}
}
