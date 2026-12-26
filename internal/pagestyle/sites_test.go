package pagestyle

import (
	"os"
	"strings"
	"testing"
)

// The same links in the same order everywhere; where we are is bold, and a link only away
// from the home page.
func TestSites(t *testing.T) {
	home := Sites("fr", "hub.configmagic.com:443", "/")
	if !strings.Contains(home, `<b aria-current="page">Hub</b>`) || strings.Contains(home, `href="https://hub.configmagic.com/hub/"`) {
		t.Error(home)
	}
	if in := Sites("en", "hub.configmagic.com", "/f/essai/home"); !strings.Contains(in, `<b><a href="https://hub.configmagic.com/hub/">Hub</a></b>`) {
		t.Error(in)
	}
	for _, c := range []struct{ path, want string }{
		{"/admin/", `<b aria-current="page">Hub-Admin</b>`},
		{"/admin/p/essai", `<b><a href="https://hub.configmagic.com/hub-admin/">Hub-Admin</a></b>`},
		{"/admin/permissions", `<b aria-current="page">Hub-Admin</b>`},
		{"/hub-admin/", `<b aria-current="page">Hub-Admin</b>`},
		{"/console/", `<b aria-current="page">Console</b>`},
	} {
		if got := Sites("en", "hub.configmagic.com", c.path); !strings.Contains(got, c.want) || strings.Count(got, "<b") != 1 {
			t.Errorf("%s: %s", c.path, got)
		}
	}
	last := -1
	for _, name := range []string{">www<", ">Hub<", ">Hub-Admin<", ">Console<", ">resdigita.com<"} {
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
	if p := Page("hub.configmagic.com", "/", "fr", "Mes <dépôts>", "<p>x</p>"); !strings.Contains(p, Bar) || !strings.Contains(p, "<h1>Mes &lt;dépôts&gt;</h1>") || strings.Count(p, "<h1>") != 1 {
		t.Error(p)
	}
}
