package pagestyle

import (
	"os"
	"strings"
	"testing"
)

// The same links in the same order everywhere; where we are is bold, and a link only away
// from the home page.
func TestSites(t *testing.T) {
	home := Sites("fr", "configmagic.com:443", "/")
	if !strings.Contains(home, `<b aria-current="page">Hub</b>`) || strings.Contains(home, `href="https://configmagic.com/hub/"`) {
		t.Error(home)
	}
	if in := Sites("en", "configmagic.com", "/f/essai/home"); !strings.Contains(in, `<b><a href="https://configmagic.com/hub/">Hub</a></b>`) {
		t.Error(in)
	}
	// Hub Admin is in the Hub's own row, not in this one
	for _, path := range []string{"/admin/", "/hub/admin/"} {
		if got := Sites("en", "configmagic.com", path); strings.Contains(got, "Admin") || !strings.Contains(got, `<b><a href="https://configmagic.com/hub/">Hub</a></b>`) {
			t.Errorf("%s: %s", path, got)
		}
	}
	last := -1
	for _, name := range []string{">ConfigMagic<", ">Hub<", ">Resdigita<"} {
		s := Sites("en", "example.org", "/")
		i := strings.Index(s, name)
		if i <= last || strings.Contains(s, "<b") {
			t.Errorf("%s: %s", name, s)
		}
		last = i
	}
}

// Every site starts with the same bar: each copy of its style is the one in this package.
func TestOneLook(t *testing.T) {
	for _, f := range []string{"web/admin.html", "web/request.html", "web/console.html", "services/fossil-public.py", "services/acces-demandes.py",
		"docs/css/custom.css", "scripts/make-landing.py", "skins/configmagic-multilingual/css.txt"} {
		b, err := os.ReadFile("../../" + f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), Bar) {
			t.Errorf("%s: its .cm-bar style is not pagestyle.Bar", f)
		}
	}
	if p := Page("configmagic.com", "/", "fr", "Mes <dépôts>", "<p>x</p>"); !strings.Contains(p, Bar) || !strings.Contains(p, "<h1>Mes &lt;dépôts&gt;</h1>") || strings.Count(p, "<h1>") != 1 {
		t.Error(p)
	}
}
