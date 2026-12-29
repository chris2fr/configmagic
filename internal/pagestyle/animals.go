package pagestyle

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/chris2fr/configmagic/internal/help"
)

// Each animal has one job, so where it sits says something: the ladybug welcomes, the cat
// looks over projects, the mouse asks, the dog keeps watch over administration.
const (
	Ladybug = "ladybug"
	Cat     = "cat"
	Mouse   = "mouse"
	Dog     = "dog"
)

// The drawings are the documentation's (docs/img); a test keeps the copies the same.
//
//go:embed animals/*.svg
var animals embed.FS

// ChaseJS lets the cat and the mouse go after the pointer now and then.
//
//go:embed chase.js
var ChaseJS string

//go:embed help.js
var helpJS string

// HelpScript makes the animals open their pages (internal/help).
func HelpScript() string {
	urls := map[string]string{}
	for _, a := range help.Animals {
		urls[a] = AnimalURL(a)
	}
	b, _ := json.Marshal(urls)
	return `<script>window.cmAnimals=` + string(b) + `;window.cmHelpPages=` + help.JSON() + `;` + helpJS + `</script>`
}

// AnimalURL is one of the drawings as an address that needs no request.
func AnimalURL(name string) string {
	b, err := animals.ReadFile("animals/" + name + ".svg")
	if err != nil {
		return ""
	}
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(b)
}

// animalCSS keeps it small, at the far end of the view, above the foot; never on paper.
const animalCSS = `.cm-animal{display:block;height:34px;width:auto;margin-top:1.5rem;margin-inline-start:auto;opacity:.75;position:relative;z-index:30;pointer-events:none}@media print{.cm-animal{display:none}}`

// Animal is the drawing to put at the end of a view: an ornament, unread by screen readers.
func Animal(name string) string {
	u := AnimalURL(name)
	if u == "" {
		return ""
	}
	chases, script := "", ""
	if name == Cat || name == Mouse {
		chases, script = " data-chases", `<script>`+ChaseJS+`</script>`
	}
	return `<style>` + animalCSS + `</style><img class="cm-animal" data-who="` + name + `"` + chases + ` src="` + u + `" alt="" aria-hidden="true">` + script + HelpScript()
}

// animalFor picks by what the page at path is for; "" for a page that has none, or has all.
func animalFor(path string) string {
	switch {
	case strings.HasPrefix(path, "/hub/app/requests"), strings.HasPrefix(path, "/hub/app/access"), strings.HasPrefix(path, "/hub/app/new"):
		return Mouse
	case strings.HasPrefix(path, "/hub/admin"), strings.HasPrefix(path, "/admin"):
		return Dog
	case strings.HasPrefix(path, "/hub/app"), strings.HasPrefix(path, "/app/"):
		return Cat
	case path == "/hub/" || path == "/":
		return Ladybug
	}
	return ""
}
