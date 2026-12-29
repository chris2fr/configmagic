package help

import (
	"strings"
	"testing"
)

func TestPages(t *testing.T) {
	for _, l := range Languages {
		for _, a := range Animals {
			if h := HTML(l, a); !strings.HasPrefix(h, "<h2>") || strings.Contains(h, "**") {
				t.Error(l, a, h)
			}
		}
	}
	if HTML("ru", "cat") != HTML("en", "cat") || HTML("en", "cow") != "" {
		t.Error("fallback")
	}
	if strings.Contains(JSON(), "<") {
		t.Error("not safe in a script")
	}
}
