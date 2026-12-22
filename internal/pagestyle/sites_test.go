package pagestyle

import (
	"os"
	"strings"
	"testing"
)

// The same seven links in the same order everywhere; where we are is bold, and a link only away
// from the home page.
func TestSites(t *testing.T) {
	home := Sites("fr", "fossil.configmagic.com:443", "/")
	if !strings.Contains(home, `<b aria-current="page">Fossil</b>`) || strings.Contains(home, `href="https://fossil.configmagic.com/"`) {
		t.Error(home)
	}
	if in := Sites("en", "fossil.configmagic.com", "/essai/home"); !strings.Contains(in, `<b><a href="https://fossil.configmagic.com/">Fossil</a></b>`) {
		t.Error(in)
	}
	last := -1
	for _, name := range []string{">www<", ">Public<", ">Fossil<", ">App<", ">Access<", ">Admin<", ">Console<", ">resdigita.org<"} {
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
	if p := Page("fossil.configmagic.com", "/", "fr", "Mes <dépôts>", "<p>x</p>"); !strings.Contains(p, Bar) || !strings.Contains(p, "<h1>Mes &lt;dépôts&gt;</h1>") || strings.Count(p, "<h1>") != 1 {
		t.Error(p)
	}
}
