package main

import "testing"

func TestCLIArgs(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		rest int
		cli  bool
	}{
		{"configmagic", []string{"cli", "status"}, 1, true},
		{"/usr/bin/cmcli", []string{"status"}, 1, true},
		{"cmcli", nil, 0, true},
		{"configmagic", []string{"status"}, 1, false},
	} {
		if rest, cli := cliArgs(c.name, c.args); len(rest) != c.rest || cli != c.cli {
			t.Error(c.name, c.args, rest, cli)
		}
	}
}

// A name of its own is the program itself, not one of the servers.
func TestAsNamed(t *testing.T) {
	for _, name := range []string{"/usr/local/bin/configmagic", `configmagic.exe`, "configmagic-linux-amd64"} {
		if _, was := asNamed(name, nil); was {
			t.Error(name)
		}
	}
}
