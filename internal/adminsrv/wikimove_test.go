package adminsrv

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelinkText(t *testing.T) {
	const md, wiki = "text/x-markdown", "text/x-fossil-wiki"
	for _, c := range []struct {
		mime, in, want string
		n              int
	}{
		{md, "[a](Été à Paris) [b](<Été à Paris>) [c](Été à Paris \"titre\")", "[a](Lieux/Rome) [b](<Lieux/Rome>) [c](Lieux/Rome \"titre\")", 3},
		{md, "[a](/wiki?name=%C3%89t%C3%A9+%C3%A0+Paris#x) [b](wiki?name=%c3%89t%C3%A9%20%C3%A0%20Paris&p=1)", "[a](/wiki?name=Lieux/Rome#x) [b](wiki?name=Lieux/Rome&p=1)", 2},
		{md, "[a](wiki:Été à Paris)\n\n[r]: Été à Paris\n<a href=\"/wiki/%C3%89t%C3%A9%20%C3%A0%20Paris\">x</a>", "[a](wiki:Lieux/Rome)\n\n[r]: Lieux/Rome\n<a href=\"/wiki/Lieux/Rome\">x</a>", 3},
		{md, "Été à Paris, [Été à Paris], [Été à Paris](Autre), [x](Été à Paris 2), `[a](Été à Paris)`", "", 0},
		{md, "```\n[a](Été à Paris)\n```\n[b](Été à Paris)", "```\n[a](Été à Paris)\n```\n[b](Lieux/Rome)", 1},
		{wiki, "[Été à Paris] [Été à Paris|là] [wiki:Été à Paris] [/wiki?name=%C3%89t%C3%A9+%C3%A0+Paris|x] [Autre|Été à Paris]", "[Lieux/Rome] [Lieux/Rome|là] [wiki:Lieux/Rome] [/wiki?name=Lieux/Rome|x] [Autre|Été à Paris]", 4},
		{"", "[Été à Paris]", "[Lieux/Rome]", 1},
		{"text/plain", "[a](Été à Paris)", "", 0},
	} {
		if c.want == "" {
			c.want = c.in
		}
		if got, n := relinkText(c.in, c.mime, "Été à Paris", "Lieux/Rome"); got != c.want || n != c.n {
			t.Errorf("%s\n in   %q\n got  %q (%d)\n want %q (%d)", c.mime, c.in, got, n, c.want, c.n)
		}
	}
	// a name that would break a plain link is written as an address
	if got, _ := relinkText("[a](Old)", md, "Old", "New (2)"); got != "[a](/wiki?name=New%20%282%29)" {
		t.Error(got)
	}
}

func TestRenamingAndDeletingWiki(t *testing.T) {
	s := setup(t)
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit")
	t.Setenv("FOSSIL_USER", "boss@example.org")
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	fossil(t, "user", "capabilities", "boss@example.org", "jfk", "-R", repo)
	fossil(t, "user", "capabilities", "reader@example.org", "jk", "-R", repo)
	if err := os.WriteFile(filepath.Join(s.cfg.EmailsDir, "sviatlana.txt"), []byte("boss@example.org\nreader@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const boss, reader = "boss@example.org", "reader@example.org"
	read := func(name string) (text, mime, id string, code int) {
		w := get(s, "/api/repo/page?project=sviatlana&name="+url.QueryEscape(name), boss)
		var p struct{ Text, Mimetype, ID string }
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		return p.Text, p.Mimetype, p.ID, w.Code
	}
	write := func(name, text string) {
		t.Helper()
		b, _ := json.Marshal(wikiChange{Project: "sviatlana", Name: name, Text: text})
		if w := post(s, "/api/repo/wiki/save", boss, string(b), true); w.Code != 200 {
			t.Fatal(name, w.Code, w.Body)
		}
	}
	do := func(what, email string, c wikiMove, want int) string {
		t.Helper()
		c.Project = "sviatlana"
		if c.Base == "" {
			_, _, c.Base, _ = read(c.Name)
		}
		b, _ := json.Marshal(c)
		w := post(s, "/api/repo/wiki/"+what, email, string(b), true)
		if w.Code != want {
			t.Fatalf("%s %+v: %d %s", what, c, w.Code, w.Body)
		}
		return w.Body.String()
	}
	pages := func() string { return get(s, "/api/repo/wiki?project=sviatlana", boss).Body.String() }

	write("Serveur", "# Serveur\n\nVoir [moi](Serveur).\n")
	write("Accès", "Le [serveur](Serveur) et [encore](/wiki?name=Serveur).\n")
	write("Autre", "Le mot Serveur, sans lien.\n")
	old := filepath.Join(t.TempDir(), "old")
	os.WriteFile(old, []byte("<b>x</b> [Serveur|ici]\n"), 0o600)
	fossil(t, "wiki", "create", "Vieux", old, "-R", repo, "--user", boss, "--mimetype", "text/x-fossil-wiki")

	// looking first changes nothing, and names the pages that would be corrected
	if b := do("rename", boss, wikiMove{Name: "Serveur", To: "Serveurs/web1", DryRun: true}, 200); !strings.Contains(b, `"links":["Accès","Vieux"]`) {
		t.Fatal(b)
	}
	if strings.Contains(pages(), "web1") {
		t.Fatal("a look changed the wiki")
	}
	// refusals
	do("rename", reader, wikiMove{Name: "Serveur", To: "X"}, 403) // may edit, not create
	do("rename", "stranger@example.org", wikiMove{Name: "Serveur", To: "X"}, 403)
	do("rename", boss, wikiMove{Name: "Serveur", To: "Autre"}, 409)
	do("rename", boss, wikiMove{Name: "Serveur", To: "Serveur"}, 400)
	do("rename", boss, wikiMove{Name: "Serveur", To: "-x"}, 400)
	do("rename", boss, wikiMove{Name: "Serveur", To: "ticket/abc"}, 400)
	do("rename", boss, wikiMove{Name: "Serveur", To: "X", Base: "0123"}, 409)
	do("rename", boss, wikiMove{Name: "Absente", To: "X", Base: "0123"}, 404)

	do("rename", boss, wikiMove{Name: "Serveur", To: "Serveurs/web1"}, 200)
	if text, mime, _, _ := read("Serveurs/web1"); text != "# Serveur\n\nVoir [moi](Serveurs/web1).\n" || mime != "text/x-markdown" {
		t.Errorf("%q %s", text, mime)
	}
	if _, _, _, code := read("Serveur"); code != 404 {
		t.Error("the old name is still there")
	}
	if text, _, _, _ := read("Accès"); text != "Le [serveur](Serveurs/web1) et [encore](/wiki?name=Serveurs/web1).\n" {
		t.Errorf("%q", text)
	}
	if text, mime, _, _ := read("Vieux"); text != "<b>x</b> [Serveurs/web1|ici]\n" || strings.Contains(mime, "markdown") {
		t.Errorf("%q %s", text, mime)
	}
	// back to a name that was used before
	do("rename", boss, wikiMove{Name: "Serveurs/web1", To: "Serveur"}, 200)
	if text, _, _, _ := read("Serveur"); !strings.Contains(text, "[moi](Serveur)") {
		t.Errorf("%q", text)
	}

	// the page the project opens on stays
	fossil(t, "sql", "-R", repo, "REPLACE INTO config(name,value,mtime) VALUES('index-page','/wiki?name=Serveur',now())")
	do("delete", boss, wikiMove{Name: "Serveur"}, 409)
	do("rename", boss, wikiMove{Name: "Serveur", To: "X"}, 409)
	fossil(t, "sql", "-R", repo, "DELETE FROM config WHERE name='index-page'")

	if b := do("delete", reader, wikiMove{Name: "Serveur", DryRun: true}, 200); !strings.Contains(b, "Accès") {
		t.Error(b)
	}
	do("delete", reader, wikiMove{Name: "Serveur"}, 200)
	if strings.Contains(pages(), `"Serveur"`) || !strings.Contains(pages(), "Accès") {
		t.Error(pages())
	}
	write("Serveur", "revenue\n") // the name can be used again

	// a file attached to the page would be lost on the way
	fossil(t, "attachment", "add", "Autre", old, "-R", repo)
	do("rename", boss, wikiMove{Name: "Autre", To: "Ailleurs"}, 409)

	// a project that checks changes first
	fossil(t, "sql", "-R", repo, "REPLACE INTO config(name,value,mtime) VALUES('modreq-wiki','1',now())")
	do("delete", boss, wikiMove{Name: "Accès"}, 403)

	b, _ := os.ReadFile(s.cfg.AuditFile)
	for _, want := range []string{"wiki-rename\tServeur -> Serveurs/web1", "wiki-delete\tServeur"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("not in the audit log: %s", want)
		}
	}
}
