package pagestyle

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestAnimals(t *testing.T) {
	for _, name := range []string{Ladybug, Cat, Mouse, Dog} {
		ours, err := animals.ReadFile("animals/" + name + ".svg")
		theirs, err2 := os.ReadFile("../../docs/img/" + name + ".svg")
		if err != nil || err2 != nil || !bytes.Equal(ours, theirs) {
			t.Errorf("%s is not the documentation's drawing", name)
		}
	}
	for path, name := range map[string]string{"/hub/": Ladybug, "/hub/app/": Cat, "/hub/app/private/": Cat, "/hub/app/requests/": Mouse, "/hub/admin/": Dog, "/f/x/home": ""} {
		page := Page("h", path, "en", "t", "")
		if animalFor(path) != name || strings.Count(page, `class="cm-animal"`) != map[bool]int{true: 0, false: 1}[name == ""] {
			t.Errorf("%s: %q, wanted %q", path, animalFor(path), name)
		}
	}
}

// Only the cat and the mouse chase, and the skin's copy of the script is this one.
func TestChase(t *testing.T) {
	for name, chases := range map[string]bool{Cat: true, Mouse: true, Dog: false, Ladybug: false} {
		if strings.Contains(Animal(name), ChaseJS) != chases {
			t.Errorf("%s: chases %v", name, !chases)
		}
	}
	footer, err := os.ReadFile("../../skins/configmagic-multilingual/footer.txt")
	if help := strings.TrimPrefix(HelpScript(), "<script>"); err != nil || !strings.Contains(string(footer), help) || strings.Contains(help, "$") {
		t.Error("the skin does not carry the help script as it is now (copy HelpScript into footer.txt)")
	}
	if err != nil || !strings.Contains(string(footer), ChaseJS) || strings.Contains(ChaseJS, "$") {
		t.Error("the skin does not carry the chase script (TH1 would read a dollar sign)")
	}
}
