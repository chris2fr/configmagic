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
