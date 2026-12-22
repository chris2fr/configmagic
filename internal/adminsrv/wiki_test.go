package adminsrv

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWritingWiki(t *testing.T) {
	s := setup(t)
	t.Setenv("FOSSIL_USER", "boss@example.org")
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	fossil(t, "user", "capabilities", "boss@example.org", "jfk", "-R", repo)
	fossil(t, "user", "capabilities", "reader@example.org", "jrcq", "-R", repo)
	if err := os.WriteFile(filepath.Join(s.cfg.EmailsDir, "sviatlana.txt"), []byte("boss@example.org\nreader@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	const boss, reader = "boss@example.org", "reader@example.org"
	save := func(email string, c wikiChange, want int) {
		t.Helper()
		c.Project = "sviatlana"
		b, _ := json.Marshal(c)
		if w := post(s, "/api/repo/wiki/save", email, string(b), true); w.Code != want {
			t.Fatalf("%s %+v: %d %s", email, c, w.Code, w.Body)
		}
	}
	type page struct {
		Text, Mimetype, ID string
		Can                map[string]bool
	}
	read := func(email, name string) page {
		t.Helper()
		w := get(s, "/api/repo/page?project=sviatlana&name="+name, email)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		var p page
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		return p
	}

	text := "# Serveurs\n\n-R /etc/passwd é \"x\" 'y'\n"
	save(boss, wikiChange{Name: "Serveurs", Text: text}, 200)
	first := read(boss, "Serveurs")
	if first.Text != text || first.Mimetype != "text/x-markdown" || first.ID == "" || !first.Can["wiki_edit"] {
		t.Fatalf("not kept as written: %+v", first)
	}
	if read(reader, "Serveurs").Can["wiki_edit"] {
		t.Fatal("a reader is offered editing")
	}
	save(boss, wikiChange{Name: "Serveurs", Text: "encore"}, 409) // exists
	save(boss, wikiChange{Name: "Serveurs", Text: "deux\n", Base: first.ID}, 200)
	second := read(boss, "Serveurs")
	if second.Text != "deux\n" || second.ID == first.ID {
		t.Fatalf("not changed: %+v", second)
	}
	// the other person's newer version is not overwritten
	save(boss, wikiChange{Name: "Serveurs", Text: "vieux", Base: first.ID}, 409)
	if h := get(s, "/api/repo/history?project=sviatlana", boss).Body.String(); !strings.Contains(h, boss) {
		t.Fatal("the author is not the person: ", h)
	}

	// an emptied page can be written again
	cli := filepath.Join(t.TempDir(), "empty")
	if err := os.WriteFile(cli, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	fossil(t, "wiki", "commit", "Serveurs", cli, "-R", repo, "--user", boss)
	save(boss, wikiChange{Name: "Serveurs", Text: "revenue"}, 200)
	if read(boss, "Serveurs").Text != "revenue" {
		t.Fatal("not written again")
	}

	// rights, secrets and nonsense
	now := read(boss, "Serveurs").ID
	save(reader, wikiChange{Name: "Autre", Text: "x"}, 403)
	save(reader, wikiChange{Name: "Serveurs", Text: "x", Base: now}, 403)
	save("passant@example.org", wikiChange{Name: "Autre", Text: "x"}, 403)
	save(boss, wikiChange{Name: "Autre", Text: "password = hunter2hunter2"}, 403)
	save(boss, wikiChange{Name: "-x", Text: "x"}, 400)
	save(boss, wikiChange{Name: "a\nb", Text: "x"}, 400)
	save(boss, wikiChange{Name: "Serveurs", Text: "  \n", Base: now}, 400)

	// a project that checks changes first is not written around
	fossil(t, "sql", "-R", repo, "REPLACE INTO config(name,value,mtime) VALUES('modreq-wiki','1',0),('modreq-tkt','1',0)")
	save(boss, wikiChange{Name: "Serveurs", Text: "x", Base: now}, 403)
	fossil(t, "user", "capabilities", "boss@example.org", "jfklrnw", "-R", repo)
	delete(s.cache, "sviatlana") // rights are remembered for a few seconds
	save(boss, wikiChange{Name: "Serveurs", Text: "x", Base: now}, 200)
	ticket := `{"project":"sviatlana","title":"t"}`
	if w := post(s, "/api/repo/ticket/save", boss, ticket, true); w.Code != 403 {
		t.Fatal("a moderated ticket:", w.Code, w.Body)
	}
}

func TestDownload(t *testing.T) {
	s := setup(t)
	t.Setenv("FOSSIL_USER", "boss@example.org")
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	dir := t.TempDir()
	content := "%PDF-1.4\x00\xff\r\nbinary <script>\n\n"
	t.Chdir(dir)
	fossil(t, "open", "--force", repo)
	if err := os.WriteFile("plan é.pdf", []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	fossil(t, "add", "plan é.pdf")
	fossil(t, "commit", "-m", "plan", "--no-warnings", "--user-override", "boss@example.org")
	fossil(t, "close")
	w := get(s, "/api/repo/download?project=sviatlana&name=plan+%C3%A9.pdf", "boss@example.org")
	if w.Code != 200 || w.Body.String() != content {
		t.Fatalf("%d %q", w.Code, w.Body)
	}
	h := w.Header()
	if !strings.HasPrefix(h.Get("Content-Disposition"), "attachment") || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Content-Type") != "application/pdf" {
		t.Fatal(h)
	}
	if w := get(s, "/api/repo/download?project=sviatlana&name=absent", "boss@example.org"); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w := get(s, "/api/repo/download?project=sviatlana&name=plan+%C3%A9.pdf", "passant@example.org"); w.Code != 403 {
		t.Fatal(w.Code)
	}
}
