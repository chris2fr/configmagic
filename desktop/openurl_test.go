package main

import "testing"

func TestMayOpen(t *testing.T) {
	const admin = "https://hub.example.org/admin"
	for u, want := range map[string]bool{
		"https://configmagic.com/hub/wiki":        true,
		"https://hub.example.org/hub/wiki":        true,
		"https://hub.example.org/hub/chat":        true,
		"https://hub.example.org/app/demo/admin/": true,
		"https://hub.example.org/elsewhere":       false,
		"https://hub.example.org.evil.test/hub/":  false,
		"file:///etc/passwd":                      false,
	} {
		if got := mayOpen(u, admin); got != want {
			t.Errorf("mayOpen(%q) = %v", u, got)
		}
	}
}
