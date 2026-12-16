package guiserver

import (
	"os"
	"testing"
)

// Each test program gets its own HOME so Fossil's global config
// (~/.fossil) is not created by several programs at once on a fresh machine.
func TestMain(m *testing.M) {
	h, err := os.MkdirTemp("", "cmtest-home")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", h)
	os.Setenv("USERPROFILE", h)
	code := m.Run()
	os.RemoveAll(h)
	os.Exit(code)
}
