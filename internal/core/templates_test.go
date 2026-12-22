package core

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Every template is whole in every language, passes our own secret check, and links only to
// pages it makes.
func TestTemplatesWhole(t *testing.T) {
	link := regexp.MustCompile(`\]\(([^)]+)\)`)
	want := Templates("en")
	if len(want) != 3 || len(Templates("xx")) != 3 {
		t.Fatal(want)
	}
	for _, lang := range []string{"en", "fr", "ru"} {
		if have, en := templateText(lang), templateText("en"); len(have) != len(en) {
			t.Errorf("%s: %d sections, %d in English", lang, len(have), len(en))
		} else {
			for i := range en {
				if have[i].kind != en[i].kind || have[i].id != en[i].id || strings.Count(have[i].body, "\n") != strings.Count(en[i].body, "\n") {
					t.Errorf("%s: section %s %s differs from the English one", lang, en[i].kind, en[i].id)
				}
			}
		}
		for _, info := range want {
			p, err := loadTemplate(info.ID, lang, "acme")
			if err != nil {
				t.Fatal(err)
			}
			if len(p.tickets) < 2 || len(p.pages) < 5 || len(p.files) < 1 || p.pages[0].name != "acme" {
				t.Errorf("%s %s: %+v", lang, info.ID, p)
			}
			names := map[string]bool{}
			for _, x := range p.pages {
				names[x.name] = true
			}
			for _, x := range append(append([]tplPage{{"README.md", p.readme}}, p.pages...), p.files...) {
				if hits := ScanText(x.name, x.text); len(hits) > 0 {
					t.Errorf("%s: our own secret check refuses it: %v", x.name, hits)
				}
				if strings.Contains(x.text, "{{") || strings.Contains(x.text, "@@") {
					t.Errorf("%s: not filled in", x.name)
				}
				for _, m := range link.FindAllStringSubmatch(x.text, -1) {
					if !strings.HasPrefix(m[1], "https://") && !names[m[1]] {
						t.Errorf("%s %s: %s links to %s, which it does not make", lang, info.ID, x.name, m[1])
					}
				}
			}
		}
	}
}

func TestStartFromTemplate(t *testing.T) {
	d := t.TempDir()
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(d, "home"))
	t.Setenv("HOME", d)
	t.Setenv("USER", "tester")
	dir, err := InitFrom("acme", filepath.Join(d, "acme"), "servers", "fr")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "serveurs", "exemple.md")); !strings.Contains(string(b), "Responsable") {
		t.Error("the example file is missing")
	}
	if ch, _ := ChangedFiles(dir); len(ch) > 0 || len(ExtraFiles(dir)) > 0 {
		t.Error("something is left to commit")
	}
	out, _ := RunFossil(dir, "wiki", "list")
	for _, w := range []string{"acme", "Accès", "Procédures", "Contacts", "Décisions"} {
		if !strings.Contains(out, w) {
			t.Errorf("no page %s: %s", w, out)
		}
	}
	if v, _ := configValue(dir, "ticket-common"); !strings.Contains(v, "{Incident Changement Question}") {
		t.Error(v)
	}
	if _, err := InitFrom("other", filepath.Join(d, "other"), "nothing", "fr"); err == nil {
		t.Error("an unknown template was accepted")
	}
	if _, err := os.Stat(filepath.Join(d, "other")); err == nil {
		t.Error("a refused template left a folder")
	}

	// on a server: a repository just made, with no checkout
	repo := filepath.Join(d, "srv.fossil")
	if _, err := RunFossil(d, "new", "--admin-user", "ana@example.org", repo); err != nil {
		t.Fatal(err)
	}
	if err := FillRepository(repo, "ana@example.org", Project{Name: "srv", Description: "Un essai"}, "office", "fr"); err != nil {
		t.Fatal(err)
	}
	out, _ = RunFossil(d, "sql", "-R", repo, "SELECT DISTINCT user FROM event")
	if strings.Trim(out, "'") != "ana@example.org" {
		t.Errorf("written under another name: %s", out)
	}
	out, _ = RunFossil(d, "sql", "-R", repo, "SELECT value FROM config WHERE name IN ('project-name','ticket-common','project-description')")
	if !strings.Contains(out, "srv") || !strings.Contains(out, "{{À faire} Incident}") || !strings.Contains(out, "Un essai") {
		t.Error(out)
	}
	if err := FillRepository(repo, "ana@example.org", Project{Name: "srv"}, "client", "fr"); err == nil {
		t.Error("a project that has content was filled again")
	}
}
