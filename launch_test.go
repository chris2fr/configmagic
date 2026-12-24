package main

import "testing"

func TestLaunchedFromDesktop(t *testing.T) {
	screen := func(k string) string { return map[string]string{"DISPLAY": ":0"}[k] }
	none := func(string) string { return "" }
	for _, c := range []struct {
		goos     string
		terminal bool
		env      func(string) string
		want     bool
	}{
		{"linux", false, screen, true},
		{"linux", true, screen, false}, // typed in a terminal
		{"linux", false, none, false},  // cron, CI
		{"darwin", false, none, true},
		{"darwin", true, none, false},
	} {
		if got := launchedFromDesktop(c.goos, c.terminal, c.env); got != c.want {
			t.Errorf("%s terminal=%v: %v", c.goos, c.terminal, got)
		}
	}
}
