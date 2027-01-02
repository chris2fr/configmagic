package adminsrv

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/core"
)

func TestReadingAProject(t *testing.T) {
	s := setup(t)
	s.cfg.AdminsFile = filepath.Join(t.TempDir(), "admins")
	if err := os.WriteFile(s.cfg.AdminsFile, []byte("root@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(s.cfg.ReposDir, "lecture.fossil")
	t.Setenv("FOSSIL_USER", "root@example.org")
	fossil(t, "init", repo, "-A", "root@example.org")
	work := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := core.RunFossil(work, args...); err != nil {
			t.Fatalf("fossil %v: %v %s", args, err, out)
		}
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(work, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("open", "--force", repo)
	write("servers/web1.md", "# web1\nL'hôte \"principal\"\n")
	write("logo.bin", "a\x00b")
	run("add", "servers/web1.md", "logo.bin")
	run("commit", "-m", "premier serveur", "--no-warnings", "--user-override", "root@example.org", "--tag", "v1")
	write("secret.txt", "private branch only")
	run("add", "secret.txt")
	run("commit", "-m", "essai caché", "--private", "--no-warnings", "--user-override", "root@example.org")
	write("page.md", "## Accueil\nBonjour 'à' tous\n")
	run("wiki", "create", "Accueil", filepath.Join(work, "page.md"), "-M", "text/x-markdown", "-U", "root@example.org")
	run("ticket", "add", "title", "Renouveler le certificat", "status", "Open", "type", "Task", "private_contact", "cache@example.org", "comment", "avant mars")
	for _, u := range []struct{ login, caps string }{{"lecteur@example.org", "o"}, {"nobody", ""}, {"anonymous", ""}} {
		if u.login != "nobody" && u.login != "anonymous" {
			fossil(t, "user", "new", u.login, u.login, "not-a-real-one", "-R", repo)
		}
		fossil(t, "user", "capabilities", u.login, u.caps, "-R", repo)
	}
	if err := os.WriteFile(filepath.Join(s.cfg.EmailsDir, "lecture.txt"), []byte("lecteur@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	read := func(email, what, more string, want int) string {
		t.Helper()
		w := get(s, "/api/repo/"+what+"?project=lecture"+more, email)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", email, what, w.Code, w.Body)
		}
		return w.Body.String()
	}
	has := func(body string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if !strings.Contains(body, p) {
				t.Fatalf("missing %q in %s", p, body)
			}
		}
	}
	lacks := func(body string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if strings.Contains(body, p) {
				t.Fatalf("%q should not be in %s", p, body)
			}
		}
	}

	// the Hub keeps a project’s users a few seconds
	forget := func() { s.mu.Lock(); delete(s.cache, "lecture"); s.mu.Unlock() }
	// without a sign-in: nothing of a project that is not public, then only what nobody may read
	read("", "history", "", 401)
	fossil(t, "user", "capabilities", "nobody", publicCaps, "-R", repo)
	forget()
	home := read("", "home", "", 200)
	has(home, `"files":true`, `"wiki":true`, `"tickets":true`, `"chat":false`, `"ticket_new":false`, `"wiki_edit":false`, `"uv_write":false`, `"admin":false`)
	lacks(read("", "history", "", 200), "essai caché")
	lacks(read("", "files", "", 200), "secret.txt")
	shown := read("", "tickets", "", 200)
	has(shown, "Renouveler le certificat")
	lacks(shown, "cache@example.org", "private_contact")
	// a search: titles, texts and names, whatever the case, and nothing that is not to be read
	has(read("", "search", "&q=CERTIFICAT", 200), `"kind":"ticket"`)
	has(read("", "search", "&q=avant+mars", 200), `"kind":"ticket"`)
	has(read("", "search", "&q=bonjour", 200), `"kind":"page"`, "Accueil")
	has(read("", "search", "&q=web1", 200), `"kind":"file"`, "servers/web1.md")
	has(read("", "search", "&q=premier", 200), `"kind":"checkin"`)
	for _, q := range []string{"cache%40example", "essai+cach", "secret", "c"} {
		has(read("", "search", "&q="+q, 200), `"hits":[]`)
	}
	read("", "chat", "", 401)
	read("", "wait", "", 401)
	// the web app opens for a visitor what anyone may read, and nothing else
	for path, want := range map[string]bool{"lecture": true, "lecture/wiki": true, "lecture/chat": false, "nosuch": false} {
		if got := s.publicView(path); got != want {
			t.Errorf("publicView(%q) = %v", path, got)
		}
	}
	if w := get(s, "/api/repo/home?project=nosuch", ""); w.Code != 401 {
		t.Errorf("a visitor and no such project: %d", w.Code)
	}
	fossil(t, "user", "capabilities", "nobody", "", "-R", repo)
	forget()
	read("", "home", "", 401)

	const admin = "root@example.org"
	h := read(admin, "history", "", 200)
	has(h, "premier serveur", `"type":"ci"`, `"type":"w"`, `"type":"t"`)
	lacks(h, "essai caché")
	files := read(admin, "files", "", 200)
	has(files, "servers/web1.md", "logo.bin")
	lacks(files, "secret.txt")
	has(read(admin, "file", "&name="+url.QueryEscape("servers/web1.md"), 200), `L'hôte \"principal\"`, `"binary":false`)
	has(read(admin, "file", "&name=logo.bin", 200), `"binary":true`, `"text":""`)
	read(admin, "file", "&name=secret.txt", 404)
	has(read(admin, "branches", "", 200), `"name":"trunk"`)
	has(read(admin, "tags", "", 200), `"v1"`)
	has(read(admin, "files", "&ref=v1", 200), "servers/web1.md")
	has(read(admin, "wiki", "", 200), "Accueil")
	has(read(admin, "page", "&name=Accueil", 200), "Bonjour 'à' tous", "text/x-markdown")
	list := read(admin, "tickets", "", 200)
	has(list, "Renouveler le certificat", `"status":"Open"`)
	id := list[strings.Index(list, `"id":"`)+6:]
	id = id[:strings.Index(id, `"`)]
	one := read(admin, "ticket", "&id="+id, 200)
	has(one, "avant mars")
	lacks(one, "cache@example.org", "private_contact")
	// a link written with the start of a hash is told what it leads to, by who may read that
	has(read(admin, "find", "&id="+id[:10], 200), `"kind":"ticket"`, id)
	has(read(admin, "find", "&id="+strings.ToUpper(id[:10]), 200), `"kind":"ticket"`)
	for _, no := range []string{"abc", "ffffffffffff", "x%27+OR+1", ""} {
		read(admin, "find", "&id="+no, 404)
	}
	read("lecteur@example.org", "find", "&id="+id[:10], 404)
	// the apps offer "New thread" and the reply box from what the answer says they may do
	has(read(admin, "forum", "", 200), `"threads":[]`, `"forum_post":true`)
	// a hostile name is only a name
	read(admin, "page", "&name="+url.QueryEscape("x' OR 1=1 --"), 404)
	read(admin, "file", "&ref="+url.QueryEscape("'); DROP TABLE user; --")+"&name=logo.bin", 404)

	// an account that may only read code
	const reader = "lecteur@example.org"
	has(read(reader, "home", "", 200), `"files":true`, `"tickets":false`)
	only := read(reader, "history", "", 200)
	has(only, "premier serveur")
	lacks(only, `"type":"w"`, `"type":"t"`)
	read(reader, "tickets", "", 403)
	read(reader, "page", "&name=Accueil", 403)
	// nobody on any list, a project that does not exist, and no sign-in
	read("passant@example.org", "history", "", 403)
	if w := get(s, "/api/repo/history?project=absent", "passant@example.org"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := get(s, "/api/repo/history?project=lecture", ""); w.Code != 401 {
		t.Fatal(w.Code)
	}
}
