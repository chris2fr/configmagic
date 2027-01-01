package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTooLarge(t *testing.T) {
	t.Setenv("CONFIGMAGIC_ALLOW_LARGE", "")
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	dir := t.TempDir()
	for name, size := range map[string]int64{"small": 2 << 20, "medium": 2<<20 + 1, "big.iso": 10<<20 + 1} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(p, size); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{"small", "medium", "big.iso", "gone"}
	if got := over(dir, names, DefaultCodeWarnMB); !slices.Equal(got, []string{"medium", "big.iso"}) {
		t.Fatalf("to confirm: %v", got)
	}
	err := tooLarge(dir, names)
	if err == nil || !strings.Contains(err.Error(), "big.iso") || strings.Contains(err.Error(), "medium") {
		t.Fatalf("got %v", err)
	}
	if err := SetPrefs(Prefs{CodeWarnMB: 5, CodeMaxMB: 20}); err != nil {
		t.Fatal(err)
	}
	if err := tooLarge(dir, names); err != nil {
		t.Fatal(err)
	}
	if SetPrefs(Prefs{CodeWarnMB: 30, CodeMaxMB: 20}) == nil {
		t.Error("a confirmation above the refusal was accepted")
	}
}
