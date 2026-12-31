package main

import "testing"

// A name of its own is the program itself, not one of the servers.
func TestAsNamed(t *testing.T) {
	for _, name := range []string{"/usr/local/bin/configmagic", `configmagic.exe`, "configmagic-linux-amd64"} {
		if _, was := asNamed(name, nil); was {
			t.Error(name)
		}
	}
}
