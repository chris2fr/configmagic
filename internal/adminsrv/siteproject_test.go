package adminsrv

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSiteProject(t *testing.T) {
	s := setup(t)
	s.hub = true
	d := s.cfg.ReposDir
	repo, work := filepath.Join(d, "site.fossil"), filepath.Join(t.TempDir(), "work")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USER", "root@example.org")
	fossil(t, "new", "--admin-user", "root@example.org", repo)
	fossil(t, "user", "capabilities", "nobody", "", "-R", repo)
	fossil(t, "user", "capabilities", "anonymous", "", "-R", repo)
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

	set := func(email, project string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/www", strings.NewReader(`{"project":"`+project+`"}`))
		r.Header.Set("X-Forwarded-Email", email)
		r.Header.Set("X-Requested-With", "configmagic")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w
	}
	www := func(path, lang string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://hub"+path, nil)
		r.Header.Set("Accept-Language", lang)
		w := httptest.NewRecorder()
		s.wwwRoot().ServeHTTP(w, r)
		return w
	}

	if w := www("/www/en/", ""); w.Code != http.StatusNotFound {
		t.Fatalf("no site project yet: %d", w.Code)
	}
	if w := set("boss@example.org", "site"); w.Code != http.StatusForbidden {
		t.Fatalf("only a Hub Admin chooses: %d %s", w.Code, w.Body)
	}
	// another administrator of a project is no Hub Admin
	if w := set("root@example.org", "sviatlana"); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "boss@example.org") {
		t.Fatalf("a project others may change: %d %s", w.Code, w.Body)
	}
	if w := set("root@example.org", "site"); w.Code != http.StatusOK {
		t.Fatalf("choose: %d %s", w.Code, w.Body)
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

	// somebody else may change the files: the project is no longer used
	fossil(t, "user", "new", "dev@example.org", "x", "pw", "-R", repo)
	fossil(t, "user", "capabilities", "dev@example.org", "v", "-R", repo)
	delete(s.cache, "site")
	if w := www("/www/en/", ""); w.Code != http.StatusNotFound {
		t.Errorf("still used: %d", w.Code)
	}
}
