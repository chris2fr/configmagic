package adminsrv

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/core"
)

func TestSiteProject(t *testing.T) {
	s := setup(t)
	s.hub = true
	d := s.cfg.ReposDir
	repo, work := filepath.Join(d, "hub.fossil"), filepath.Join(t.TempDir(), "work")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "root@example.org")
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	fossil(t, "open", repo, "--workdir", work)
	for name, body := range map[string]string{
		"menu.md":          "- [Start](index.md)\n- [Guide](docs/)\n",
		"en/index.md":      "# Welcome\n\nHello <script>alert(1)</script> [bad](javascript:alert(2))\n\n| a |\n|---|\n| cell |\n",
		"en/about.md":      "# About us\n\nEnglish only.\n",
		"en/docs/index.md": "# Guide\n\n![c](../../img/c.svg)\n",
		"fr/index.md":      "# Bienvenue\n",
		"img/c.svg":        "<svg xmlns='http://www.w3.org/2000/svg'/>",
		"notes.txt":        "not served",
	} {
		p := filepath.Join(work, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fossil(t, "add", work, "--force", "--chdir", work)
	fossil(t, "commit", "--chdir", work, "-m", "pages", "--no-warnings", "--nosign")

	www := func(path, lang string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://hub"+path, nil)
		r.Header.Set("Accept-Language", lang)
		w := httptest.NewRecorder()
		s.wwwRoot().ServeHTTP(w, r)
		return w
	}

	// a language asked for on a page of the website is remembered for the other pages
	if got := www("/www/fr/?lang=fr", "en").Header().Get("Set-Cookie"); !strings.HasPrefix(got, "lang=fr") {
		t.Errorf("the choice was not remembered: %q", got)
	}

	for _, c := range []struct {
		path, lang string
		code       int
		has, at    string
	}{
		{"/www/", "fr-FR", 302, "", "/www/fr/"},
		{"/www/", "de", 302, "", "/www/en/"},
		{"/www/en", "", 301, "", "/www/en/"},
		{"/www/en/", "", 200, "cell", ""},
		{"/www/en/", "", 200, `href="/www/en/docs/"`, ""},
		{"/www/fr/", "", 200, "Bienvenue", ""},
		{"/www/fr/about", "", 200, "English only.", ""},
		{"/www/en/about.md", "", 200, "About us", ""},
		{"/www/en/docs", "", 301, "", "/www/en/docs/"},
		{"/www/en/docs/", "", 200, `src="../../img/c.svg"`, ""},
		{"/www/img/c.svg", "", 200, "<svg", ""},
		{"/www/en/nothing", "", 404, "no such page", ""},
		{"/www/notes.txt", "", 404, "", ""},
		{"/www/en/../../etc/passwd", "", 404, "", ""},
	} {
		w := www(c.path, c.lang)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.has) || w.Header().Get("Location") != c.at {
			t.Errorf("%s: %d %q %q", c.path, w.Code, w.Header().Get("Location"), w.Body.String()[max(0, w.Body.Len()-900):])
		}
	}
	if b := www("/www/en/", "").Body.String(); strings.Contains(b, "<script") || strings.Contains(b, "javascript:") {
		t.Error("raw HTML or a script link went through")
	}

	// a commit is online at once
	os.WriteFile(filepath.Join(work, "en", "about.md"), []byte("# About us\n\nChanged.\n"), 0o644)
	fossil(t, "commit", "--chdir", work, "-m", "change", "--no-warnings", "--nosign")
	if w := www("/www/en/about", ""); !strings.Contains(w.Body.String(), "Changed.") {
		t.Errorf("not the latest: %s", w.Body)
	}

	// written in src/hub/www/ it is compiled from there, broken links are told, static/ is served
	for name, body := range map[string]string{
		"src/hub/www/en/index.md": "# Compiled\n\n![l](/static/logo.svg) [gone](nowhere.md)\n",
		"src/static/logo.svg":     "<svg xmlns='http://www.w3.org/2000/svg'/>",
		"src/hub/static/site.css": "h1{color:teal}",
		"src/app/static/a.css":    "p{}",
		"src/hub/static/run.js":   "alert(1)",
	} {
		p := filepath.Join(work, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fossil(t, "add", work, "--force", "--chdir", work)
	fossil(t, "commit", "--chdir", work, "-m", "src", "--no-warnings", "--nosign")
	w := www("/www/en/", "")
	if b := w.Body.String(); !strings.Contains(b, "Compiled") || !strings.Contains(b, `href="/static/site.css"`) || !strings.Contains(b, `href="/hub/p/public/"`) {
		t.Errorf("front page: %d %s", w.Code, b[max(0, len(b)-1500):])
	}
	// the website ends with its own footer, in columns
	if b := w.Body.String(); strings.Count(b, "<footer") != 1 || !strings.Contains(b, `class="cm-bar cm-foot site-foot"`) || !strings.Contains(b, "https://github.com/chris2fr/configmagic") || strings.Contains(b, "My Projects") {
		t.Errorf("website foot: %s", b[max(0, len(b)-1500):])
	}
	if c, _, _ := s.siteState(); c == nil || strings.Join(c.problems, ";") != "en/index.md → nowhere.md" {
		t.Errorf("problems: %+v", c.problems)
	}
	for path, code := range map[string]int{"/static/site.css": 200, "/static/app/a.css": 200, "/static/logo.svg": 200, "/static/run.js": 404, "/static/../menu.md": 404} {
		rec := httptest.NewRecorder()
		s.siteStatic(rec, httptest.NewRequest("GET", "http://hub"+path, nil))
		if rec.Code != code {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}

	// a template page is filled in for who reads it, and escapes what it shows
	os.WriteFile(filepath.Join(work, "src", "hub", "www", "en", "who.tmpl"), []byte(`{{define "title"}}Who{{end}}<p>You: {{.Email}}{{range .Projects}} [{{.Name}}]{{end}} {{"<b>"}}</p>`), 0o644)
	os.WriteFile(filepath.Join(work, "src", "hub", "www", "en", "bad.tmpl"), []byte("{{if}}"), 0o644)
	fossil(t, "add", work, "--force", "--chdir", work)
	fossil(t, "commit", "--chdir", work, "-m", "templates", "--no-warnings", "--nosign")
	if b := www("/www/en/who", "").Body.String(); !strings.Contains(b, "<title>Who") || !strings.Contains(b, "You:  [hub] &lt;b&gt;") {
		t.Errorf("template: %s", b[max(0, len(b)-900):])
	}
	if c, _, _ := s.siteState(); c == nil || !strings.Contains(strings.Join(c.problems, ";"), "en/bad.tmpl: ") {
		t.Error("a bad template is not told")
	}

	// a front page written as a template lists the projects itself: the Hub adds no list
	os.Rename(filepath.Join(work, "src", "hub", "www", "en", "index.md"), filepath.Join(work, "src", "hub", "www", "en", "index.tmpl"))
	fossil(t, "rm", "src/hub/www/en/index.md", "--chdir", work)
	fossil(t, "add", work, "--force", "--chdir", work)
	fossil(t, "commit", "--chdir", work, "-m", "front", "--no-warnings", "--nosign")
	if b := www("/www/en/", "").Body.String(); !strings.Contains(b, "Compiled") || strings.Contains(b, `class="tabs"`) {
		t.Errorf("template front page: %s", b[max(0, len(b)-900):])
	}

	// building takes the themes of the sources, for the Hub's project and for the others
	s.cfg.StateDir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(work, "src", "hub", "skin"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(work, "src", "hub", "skin", "extra.css"), []byte("body{color:teal}\n"), 0o644)
	fossil(t, "add", work, "--force", "--chdir", work)
	fossil(t, "commit", "--chdir", work, "-m", "skin", "--no-warnings", "--nosign")
	if taken, err := s.buildSkins(); err != nil || strings.Join(taken, " ") != "src/hub/skin/extra.css" {
		t.Fatalf("built %v %v", taken, err)
	}
	writeMu.Lock()
	s.hubSkin(s.cfg.ReposDir, repo)
	writeMu.Unlock()
	if out, _ := core.RunFossil(s.cfg.ReposDir, "sql", "-R", repo, "SELECT value FROM config WHERE name='css'"); !strings.Contains(out, "body{color:teal}") || !strings.Contains(out, "cm-hubmark") {
		t.Error("the Hub’s project does not wear its theme")
	}
	if o := s.skinOpts("another", core.SkinOptions{}); o.Overlay != "" {
		t.Errorf("the projects took the Hub’s theme: %+v", o)
	}

	// a theme file may be a Go template, turned into TH1 when built; a bad one changes nothing
	os.WriteFile(filepath.Join(work, "src", "hub", "skin", "footer.txt.tmpl"), []byte("<th1>set n <% th1 .HubName %></th1> <% .Target %> {{kept}}"), 0o644)
	fossil(t, "add", work, "--force", "--chdir", work)
	fossil(t, "commit", "--chdir", work, "-m", "tmpl", "--no-warnings", "--nosign")
	if _, err := s.buildSkins(); err != nil {
		t.Fatal(err)
	}
	made := filepath.Join(s.skinDir("hub"), "footer.txt")
	if b, _ := os.ReadFile(made); string(b) != "<th1>set n {Configmagic}</th1> hub {{kept}}" {
		t.Errorf("made: %q", b)
	}
	os.WriteFile(filepath.Join(work, "src", "hub", "skin", "footer.txt.tmpl"), []byte("<% nope %>"), 0o644)
	fossil(t, "commit", "--chdir", work, "-m", "bad tmpl", "--no-warnings", "--nosign")
	if _, err := s.buildSkins(); err == nil {
		t.Error("a bad theme template built")
	} else if b, _ := os.ReadFile(made); !strings.Contains(string(b), "{{kept}}") {
		t.Error("a bad build changed what was there")
	}

	// somebody else may change the files: the project is no longer used
	fossil(t, "user", "new", "dev@example.org", "x", "pw", "-R", repo)
	fossil(t, "user", "capabilities", "dev@example.org", "v", "-R", repo)
	delete(s.cache, "hub")
	if w := www("/www/en/", ""); w.Code != http.StatusNotFound {
		t.Errorf("still used: %d", w.Code)
	}
}

// The Hub's project is made by the server, run by the Hub Admins, and is not in the lists.
func TestHubProject(t *testing.T) {
	s := setup(t)
	s.hub = true
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "root@example.org")
	if s.hubProject() != "" {
		t.Fatal("not made yet")
	}
	for range 2 { // the second time it is there already
		if err := s.ensureHubProject(); err != nil {
			t.Fatal(err)
		}
	}
	us, err := s.users(s.hubProject())
	if err != nil {
		t.Fatal(err)
	}
	ok := false
	for _, u := range us {
		ok = ok || u.Login == "root@example.org" && u.Caps == "s"
	}
	if !ok {
		t.Fatalf("the Hub Admin has no Setup: %v", us)
	}
	listed := false
	for _, e := range s.Directory("") {
		listed = listed || e.Name == HubProject && e.Visibility == Public
	}
	if !listed || !s.published(HubProject) {
		t.Error("the Hub’s project is not among the public ones")
	}
	if m := s.hubMenu("/hub/", "root@example.org", "en"); !strings.Contains(m, ">Hub Wiki<") || !strings.Contains(m, ">Hub Fossil UI<") {
		t.Errorf("the administrator’s menu: %s", m)
	}
	if m := s.hubMenu("/hub/", "", "en"); !strings.Contains(m, ">Hub Wiki<") || strings.Contains(m, "/hub/admin/") {
		t.Errorf("a visitor’s menu: %s", m)
	}
	// its skin follows the program's: an older one is replaced at the next start
	repo := filepath.Join(s.cfg.ReposDir, HubProject+".fossil")
	status := func() core.SkinState {
		st, err := core.SkinStatus(s.cfg.ReposDir, repo, core.SkinOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	fossil(t, "sql", "-R", repo, "UPDATE config SET value=replace(value,'hash=','hash=old') WHERE name='configmagic-skin'")
	if status().UpToDate {
		t.Fatal("not made older")
	}
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	if st := status(); !st.UpToDate || st.Edited {
		t.Errorf("skin not updated: %+v", st)
	}
	// a project someone else called "hub" is left alone
	other := setup(t)
	fossil(t, "new", "--admin-user", "x@example.org", filepath.Join(other.cfg.ReposDir, "hub.fossil"))
	if err := other.ensureHubProject(); err == nil || other.hubProject() != "" {
		t.Errorf("taken over: %v", err)
	}
}

// The Hub's chat is for everyone signed in, without having opened a page first, as the apps
// ask for it; a project's chat stays its own.
func TestHubChatForEveryone(t *testing.T) {
	s := setup(t)
	s.hub = true
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "root@example.org")
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	const stranger = "stranger@example.org"
	if w := get(s, "/api/repo/chat?project=hub", stranger); w.Code != 200 {
		t.Fatalf("read: %d %s", w.Code, w.Body)
	}
	if w := post(s, "/api/repo/chat/send", stranger, `{"project":"hub","text":"hello"}`, true); w.Code != 200 {
		t.Fatalf("write: %d %s", w.Code, w.Body)
	}
	// an account made before this gets the chat on its next visit, also when only writing
	const old = "old@example.org"
	if _, _, err := s.createAccount(HubProject, old, hubVisitorOld, "x1234567890"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	delete(s.cache, HubProject)
	s.mu.Unlock()
	if w := post(s, "/api/repo/chat/send", old, `{"project":"hub","text":"again"}`, true); w.Code != 200 {
		t.Fatalf("older account: %d %s", w.Code, w.Body)
	}
	if w := get(s, "/api/repo/chat?project=hub", ""); w.Code != 401 {
		t.Errorf("without a sign-in: %d", w.Code)
	}
	if w := get(s, "/api/repo/chat?project=sviatlana", stranger); w.Code != 403 {
		t.Errorf("another project's chat: %d", w.Code)
	}
}

// What the Hub hands the skin: each person's own list, and nothing that can break out of it.
func TestTH1Projects(t *testing.T) {
	s := setup(t)
	s.hub = true
	if got := th1Word("a } {b \\ c\nd"); got != "{a    b   c d}" {
		t.Errorf("word: %q", got)
	}
	if list := s.th1Projects("boss@example.org"); !strings.Contains(list, "{sviatlana} {private} 1") {
		t.Errorf("a member: %q", list)
	}
	for _, who := range []string{"", "stranger@example.org"} {
		if list := s.th1Projects(who); strings.Contains(list, "sviatlana") {
			t.Errorf("%q sees a private project: %q", who, list)
		}
	}
}
