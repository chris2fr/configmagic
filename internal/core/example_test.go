package core

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestExample(t *testing.T) {
	for _, r := range exampleInventory {
		for lang, line := range map[string]string{"en": r.en, "fr": r.fr} {
			if got, want := len(strings.Split(line, "|"))-1, len(AddFields(r.kind, lang)); got != want {
				t.Errorf("%s %s %q: %d answers for %d questions", lang, r.kind, line[:20], got, want)
			}
		}
	}
}

func TestExampleProject(t *testing.T) {
	if _, err := exec.LookPath("fossil"); err != nil {
		t.Skip("fossil not installed")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "tester")
	for _, lang := range []string{"en", "fr"} {
		dir, err := Example("ex-"+lang, t.TempDir()+"/d", lang, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		items, err := Inventory(dir, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		past, soon := 0, 0
		for _, it := range items {
			if it.BadDate != "" {
				t.Errorf("%s: date not understood: %s", it.Path, it.BadDate)
			}
			if it.Due != "" && it.Days < 0 {
				past++
			}
			if it.Due != "" && it.Days >= 0 && it.Days <= 30 {
				soon++
			}
		}
		if len(items) != len(exampleInventory) || past == 0 || soon == 0 {
			t.Errorf("%s: %d records, %d past, %d soon", lang, len(items), past, soon)
		}
	}
	if _, err := Example("ex-ru", t.TempDir()+"/d", "ru", time.Now()); err == nil {
		t.Error("made an example in a language it has not")
	}
}
