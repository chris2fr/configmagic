package core

import "testing"

func TestSavedLanguage(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if got := SavedLanguage(); got != "" {
		t.Fatalf("before any choice: %q", got)
	}
	SaveLanguage("fr")
	SaveLanguage("../x")
	if got := SavedLanguage(); got != "fr" {
		t.Fatalf("saved: %q", got)
	}
}
