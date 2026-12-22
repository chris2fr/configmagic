package main

import (
	"strings"
	"testing"
)

func TestHelpFor(t *testing.T) {
	for cmd, want := range map[string]string{"merge": "merge [--integrate]", "sync": "push/pull", "autosync": "on|off|check", "skin": "look"} {
		if h := helpFor(cmd); !strings.Contains(h, want) || strings.Contains(h, "\n") {
			t.Errorf("%s: %q", cmd, h)
		}
	}
	for _, cmd := range []string{"nonsense", "", "Commits", "configmagic"} {
		if h := helpFor(cmd); h != "" {
			t.Errorf("%q: %q", cmd, h)
		}
	}
}
