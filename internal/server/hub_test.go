package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

func TestHubPaths(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	// Fossil may still be writing when the test ends: remove what can be, without failing for it
	dir, err := os.MkdirTemp("", "hubpaths")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	repos, state := filepath.Join(dir, "repos"), filepath.Join(dir, "state")
	for _, d := range []string{repos, state} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	if out, err := exec.Command(bin, "new", "--admin-user", "boss@example.org", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	for _, u := range []string{"nobody", "anonymous"} { // a private project
		if out, err := exec.Command(bin, "user", "capabilities", u, "", "-R", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	admins := filepath.Join(dir, "admins.txt")
	if err := os.WriteFile(admins, []byte("boss@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := NewHubService("hub", []string{"--repos", repos, "--admins", admins, "--state-dir", state, "--public-url", "https://hub.example.org", "--website-origin", "https://www.example.org/"}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := adminsrv.New(h.cfg).HubHandler(nil)
	if err != nil {
		t.Fatal(err)
	}
	// the website may read who is signed in; no other site may, and sign-in goes back only there
	ask := func(path, who, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "https://hub.example.org"+path, nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Origin", origin)
		if who != "" {
			r.Header.Set("X-Forwarded-Email", who)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	// /app/ installs as an application, with an icon
	if w := ask("/app/manifest.webmanifest", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"display":"standalone"`) || !strings.Contains(w.Body.String(), `"src":"data:image/svg+xml;base64,`) {
		t.Errorf("manifest: %d %.200s", w.Code, w.Body)
	}
	// an app's "/admin/f/<project>" leads to the project's page, not to one that cannot load
	for path, want := range map[string]string{"/admin/f/essai": "/app/essai/admin/", "/admin/f/nope": "/admin/"} {
		if w := ask(path, "boss@example.org", ""); w.Code != 302 || w.Header().Get("Location") != want {
			t.Errorf("%s: %d %q, want %q", path, w.Code, w.Header().Get("Location"), want)
		}
	}
	// after signing in, back to a page of the hub or of a named website, nowhere else
	for back, want := range map[string]int{"%2Ff%2Fessai%2Fhome": 302, "https%3A%2F%2Fwww.example.org%2F": 302, "%2F%2Fevil.example.org%2F": 400, "https%3A%2F%2Fevil.example.org%2F": 400, "%2F%5Cevil.example.org": 400, "evil": 400, "": 400} {
		if w := ask("/site/login?back="+back, "boss@example.org", ""); w.Code != want {
			t.Errorf("back %q: %d %s", back, w.Code, w.Header().Get("Location"))
		}
	}
	if w := ask("/api/site", "boss@example.org", "https://www.example.org"); w.Header().Get("Access-Control-Allow-Origin") != "https://www.example.org" || !strings.Contains(w.Body.String(), `"path":"/f/essai"`) {
		t.Errorf("website: %v %s", w.Header(), w.Body)
	}
	if w := ask("/api/site", "boss@example.org", "https://evil.example.org"); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("another site may read the answer: %v", w.Header())
	}
	if w := ask("/api/site", "stranger@example.org", "https://www.example.org"); strings.Contains(w.Body.String(), "essai") {
		t.Errorf("a private project named to a stranger: %s", w.Body)
	}
	if w := ask("/api/site", "", "https://www.example.org"); !strings.Contains(w.Body.String(), `"signed_in":false`) || strings.Contains(w.Body.String(), "essai") {
		t.Errorf("signed out: %s", w.Body)
	}
	for back, code := range map[string]int{"https://www.example.org/en/": 302, "https://evil.example.org/": 400, "https://www.example.org@evil.example.org/": 400, "//evil.example.org": 400, "": 400} {
		if w := ask("/site/login?back="+url.QueryEscape(back), "boss@example.org", ""); w.Code != code {
			t.Errorf("back to %q: %d", back, w.Code)
		}
	}
	get := func(path, who string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "https://hub.example.org"+path, nil)
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Accept", "text/html")
		if who != "" {
			r.Header.Set("X-Forwarded-Email", who)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	// the page where access is asked for stands in the same frame as the Hub's other pages
	for path, title := range map[string]string{"/admin/app": "Ask for access", "/admin/app?lang=ar": "طلب الوصول"} {
		body := get(path, "new@example.org").Body.String()
		for _, want := range []string{`<span data-i="title">` + title + `</span>`, `class="cm-tools"`, `class="hub-menu"`, `href="/admin/app?lang=fr"`, `href="/logout"`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %s", path, want)
			}
		}
		if strings.Contains(body, `class="seg"`) || strings.Contains(body, "function sites()") || strings.Count(body, `<header class="cm-head">`) != 1 {
			t.Errorf("%s keeps its own header or footer", path)
		}
	}
	for _, c := range []struct {
		path, who string
		code      int
		holds     string
	}{
		{"/hub/admin/", "boss@example.org", 200, `<base href="/hub/admin/">`},
		{"/hub/admin/api/whoami", "boss@example.org", 200, `"essai"`},
		{"/hub/admin", "boss@example.org", 301, ""},
		{"/hub-admin/access/", "boss@example.org", 302, "/hub/admin/access/"},
		{"/hub/admin/", "new@example.org", 302, "/admin/"},
		{"/hub/admin/", "", 401, ""},
		{"/app/essai/admin/", "boss@example.org", 200, `<base href="/admin/">`},
		{"/app/essai/admin/", "new@example.org", 302, "/admin/app?project=essai"},
		{"/app/nothing/admin/", "new@example.org", 302, "/admin/app?project=nothing"},
		{"/app/essai/admin/", "", 401, ""},
		// the earlier addresses still lead to the new ones, and the new ones answer
		{"/admin/permissions?project=essai", "new@example.org", 302, "/admin/app?project=essai"},
		{"/admin/app", "new@example.org", 200, `<base href="/admin/">`},
		{"/admin/app/api/request/projects", "new@example.org", 200, `"projects":[]`},
		{"/auth/connect?port=1234&state=" + strings.Repeat("a", 43) + "&challenge=" + strings.Repeat("a", 43) + "&name=pc", "boss@example.org", 200, `"/api/connect/allow"`},
		{"/api/me", "boss@example.org", 200, `"email":"boss@example.org"`},
		{"/api/me", "", 401, ""},
		{"/api/www", "boss@example.org", 200, `"signed_in":true`},
		{"/api/www", "", 200, `"signed_in":false`},
		{"/api/projects/essai/users", "boss@example.org", 200, `"users"`},
		{"/api/projects/essai/users", "new@example.org", 403, ""},
		{"/api/projects/essai/users", "", 401, ""},
		{"/api/projects/essai/access/emails", "boss@example.org", 200, `"emails"`},
		{"/api/projects/essai/settings/skin", "boss@example.org", 200, `"skin"`},
		{"/api/projects/essai/history", "boss@example.org", 200, `"entries"`},
		{"/api/projects/essai/downloads", "boss@example.org", 200, `"files"`},
		{"/api/projects/nothing/users", "boss@example.org", 404, "unknown project"},
		{"/api/hub/admins", "boss@example.org", 200, `"permanent"`},
		{"/api/hub/admins", "new@example.org", 403, ""},
		{"/api/hub/whoami", "boss@example.org", 404, ""},
		// downloads are handled in the project: the earlier address leads there
		{"/app/essai/admin/downloads/", "boss@example.org", 302, "/app/essai/uv"},
		// the list of projects leads to the administration of those one administers
		{"/app/", "boss@example.org", 200, `href="/app/essai/admin/">Project Admin</a>`},
		{"/admin/essai", "boss@example.org", 302, "/app/essai/admin/"},
		{"/admin/essai", "new@example.org", 302, "/app/essai/admin/"},
		{"/admin/essai", "", 302, "/app/essai/admin/"},
		// earlier addresses lead to the present ones
		{"/admin/", "boss@example.org", 200, `<a href="/f/essai/setup/">Fossil Setup</a>`},
		{"/admin/", "boss@example.org", 200, `href="/hub/admin/">Hub Admin</a>`},
		{"/admin/", "new@example.org", 302, "/admin/app"},
		{"/app/essai/admin/access/", "boss@example.org", 200, `<base href="/admin/">`},
		{"/hub/admin/access/", "boss@example.org", 200, `<base href="/hub/admin/">`},
		{"/hub/admin/settings/", "new@example.org", 302, "/admin/"},
		{"/admin/", "", 401, ""},
		{"/admin/p/essai", "boss@example.org", 302, "/app/essai/admin/"},
		{"/admin/api/whoami", "boss@example.org", 200, `"essai"`},
		{"/admin/icon.svg", "boss@example.org", 200, "<svg"},
		{"/admin", "boss@example.org", 301, ""},
		{"/admin/app", "new@example.org", 200, `<base href="/admin/">`},
		{"/admin/api/request/projects", "new@example.org", 200, `"projects":[]`},
		{"/admin/permissions/api/request/projects", "new@example.org", 200, `"projects":[]`},
		{"/admin/api/request/who", "new@example.org", 200, `"admin":false`},
		{"/admin/api/request/who", "boss@example.org", 200, `"admin":true`},
		{"/access/?project=essai", "new@example.org", 307, "/admin/app?project=essai"},
		{"/", "boss@example.org", 302, "/hub/"},
		{"/hub/", "boss@example.org", 200, `href="/f/essai/"`},
		{"/hub/", "boss@example.org", 200, `href="/admin/"`},
		{"/hub", "boss@example.org", 301, ""},
		{"/hub/other", "boss@example.org", 404, ""},
		{"/llms.txt", "", 200, "https://hub.example.org/.well-known/configmagic"},
		{"/f/essai/home", "boss@example.org", 200, "boss@example.org"},
		{"/f/essai/home", "stranger@example.org", 403, "https://hub.example.org/admin/app?project=essai"},
		{"/essai/home", "boss@example.org", 404, ""},
		{"/admin/p/essai/permissions", "boss@example.org", 302, "/app/essai/admin/"},
		{"/admin/essai/permissions", "new@example.org", 302, "/admin/app?project=essai"},
		{"/admin/access", "new@example.org", 307, "/admin/app"},
		{"/admin/api/whoami", "", 401, ""},
		// the desktop's interface over the hub's projects
		{"/app/", "boss@example.org", 200, `href="/app/essai"`},
		{"/app/essai", "boss@example.org", 200, `<script src="/app/hubapp.js"></script>`},
		{"/app/hubapp.js", "boss@example.org", 200, "window.hubCalls"},
		{"/app", "boss@example.org", 301, ""},
		{"/app/.other", "boss@example.org", 404, ""},
		{"/app/", "", 200, `id="install"`},
		{"/app/?signin=1", "", 401, ""},
		{"/app/essai", "", 401, ""},
		{"/hub/fossil", "boss@example.org", 302, "/hub/fossil/"},
		{"/hub/fossil/wiki?name=Welcome", "new@example.org", 200, "Logged in as"},
		{"/hub/fossil/wiki?name=Welcome", "", 401, ""},
		{"/f/hub/wiki?name=Welcome", "new@example.org", 403, ""},
		{"/wiki/", "boss@example.org", 302, "/hub/wiki"},
		{"/wiki?name=index", "boss@example.org", 302, "/hub/wiki?name=index"},
		{"/tickets", "boss@example.org", 302, "/hub/tickets"},
		{"/hub/tickets", "boss@example.org", 200, `id="cm-hubbar"`},
		{"/hub/chat", "new@example.org", 200, `href="/hub/fossil/"`},
		{"/hub/wiki", "", 401, ""},
		{"/hub/uv", "boss@example.org", 200, `id="cm-hubbar"`},
		{"/hub/files", "boss@example.org", 200, `id="cm-hubbar"`},
		{"/hub/setup/", "boss@example.org", 302, "/hub/fossil/setup"},
		{"/install/", "", 302, "/app/#install"},
	} {
		w := get(c.path, c.who)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.holds) {
			t.Errorf("%s as %q: %d, wanted %d holding %q\n%.300s", c.path, c.who, w.Code, c.code, c.holds, w.Body.String())
		}
	}
	// the front page has the desktop's tabs; a visitor has no private one
	if w := get("/hub/?tab=private", "boss@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), `<a href="/hub/private/" aria-current="page">Private</a>`) || !strings.Contains(w.Body.String(), `href="/f/essai/"`) {
		t.Errorf("private tab: %d %.300s", w.Code, w.Body.String())
	}
	if w := get("/hub/?tab=public", "boss@example.org"); strings.Contains(w.Body.String(), `href="/f/essai/"`) || !strings.Contains(w.Body.String(), "None yet.") {
		t.Errorf("a private project under Public: %.300s", w.Body.String())
	}
	// programs asking / keep the answer they had
	r := httptest.NewRequest(http.MethodGet, "https://hub.example.org/", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("/ for a program: %d", w.Code)
	}
	// /hub/public/: only what somebody published, read only
	if w := get("/hub/public/", ""); w.Code != 200 || strings.Contains(w.Body.String(), "essai") {
		t.Errorf("private project listed: %d %.300s", w.Code, w.Body.String())
	}
	if w := get("/hub/public/essai/home", "boss@example.org"); w.Code != 404 {
		t.Errorf("private project read through /hub/public/: %d", w.Code)
	}
	if out, err := exec.Command(bin, "user", "capabilities", "nobody", "gjhorz", "-R", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	time.Sleep(5100 * time.Millisecond) // rights are remembered that long
	if w := get("/hub/public/", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `href="/hub/public/essai/"`) {
		t.Errorf("published project not listed: %d %.300s", w.Code, w.Body.String())
	}
	if w := get("/hub/public/essai/home", "boss@example.org"); w.Code != 200 || strings.Contains(w.Body.String(), "boss@example.org") {
		t.Errorf("/hub/hub/public/ must read as nobody: %d %.300s", w.Code, w.Body.String())
	}
	for _, p := range []string{"/hub/public/essai/login", "/hub/public/essai/setup"} {
		if w := get(p, ""); w.Code != 403 {
			t.Errorf("%s: %d, want 403", p, w.Code)
		}
	}
	// the earlier address still answers a program
	if w := get("/public/essai/home", ""); w.Code != 302 || w.Header().Get("Location") != "/hub/public/essai/home" {
		t.Errorf("/public/ in a browser: %d %s", w.Code, w.Header().Get("Location"))
	}
	for _, kind := range []string{"public", "protected", "private"} {
		if w := get("/hub/"+kind+"/", "boss@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), `href="/hub/private/"`) {
			t.Errorf("/hub/%s/: %d", kind, w.Code)
		}
	}
	if w := get("/hub/private/", ""); w.Code != 401 {
		t.Errorf("/hub/private/ to a visitor: %d", w.Code)
	}
}

// The console is part of the hub, at /console/, for those who may write to a project.
func TestHubConsole(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	dir, err := os.MkdirTemp("", "hubconsole")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	repos, state := filepath.Join(dir, "repos"), filepath.Join(dir, "state")
	for _, d := range []string{repos, state} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	t.Setenv("CONFIGMAGIC_FOSSIL", bin)
	if out, err := exec.Command(bin, "new", "--admin-user", "boss@example.org", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	admins := filepath.Join(dir, "admins.txt")
	if err := os.WriteFile(admins, []byte("boss@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := NewHubService("hub", []string{"--repos", repos, "--admins", admins, "--state-dir", state, "--public-url", "https://hub.example.org",
		"--console-state-dir", filepath.Join(dir, "console")}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s := adminsrv.New(h.cfg)
	work, err := newHubConsole(h.consoleState, h.cfg, s)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := s.HubHandler(work.Handler(s.Identity))
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, who, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://hub.example.org"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Accept", "text/html")
		r.Header.Set("X-Requested-With", "configmagic")
		r.Header.Set("X-Forwarded-Email", who)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, code int, holds string) {
		t.Helper()
		if w.Code != code || !strings.Contains(w.Body.String(), holds) {
			t.Fatalf("%d, wanted %d holding %q\n%.400s", w.Code, code, holds, w.Body.String())
		}
	}
	check(do("GET", "/app/essai/console", "boss@example.org", ""), 200, `<meta name="cm-project" content="essai">`)
	check(do("GET", "/hub/console", "boss@example.org", ""), 200, `<meta name="cm-project" content="hub">`)
	check(do("GET", "/app/essai/console", "", ""), 401, "")
	// the earlier addresses lead there
	check(do("GET", "/console/", "boss@example.org", ""), 302, "/app/")
	check(do("GET", "/console/essai", "boss@example.org", ""), 302, "/app/essai/console")
	check(do("GET", "/console/api/projects", "", ""), 401, "")
	check(do("GET", "/console/api/projects", "boss@example.org", ""), 200, `"admin":"https://hub.example.org/app/essai/admin/"`)
	check(do("POST", "/console/api/open", "boss@example.org", `{"project":"essai","area":"shared"}`), 200, "")
	check(do("POST", "/console/api/save", "boss@example.org", `{"project":"essai","area":"shared","path":"note.txt","text":"one","base":""}`), 200, "")
	check(do("GET", "/console/api/files?project=essai&area=shared", "boss@example.org", ""), 200, "note.txt")
	check(do("GET", "/admin/api/whoami", "boss@example.org", ""), 200, `"essai":"https://hub.example.org/app/essai/console"`)
	check(do("GET", "/app/", "boss@example.org", ""), 200, `href="/app/essai/console">Console</a>`)
}

// Projects in the root folder are at /f/<name>; a new one is asked for, made and then opened.
func TestHubRootFolderAndNewProject(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	dir := t.TempDir()
	repos, state, emails := filepath.Join(dir, "repos"), filepath.Join(dir, "state"), filepath.Join(dir, "emails")
	requests := filepath.Join(dir, "data", "demandes")
	for _, d := range []string{filepath.Join(repos, "fossil"), state, emails, requests} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	t.Setenv("CONFIGMAGIC_FOSSIL", bin)
	admins := filepath.Join(dir, "admins.txt")
	if err := os.WriteFile(admins, []byte("boss@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := NewHubService("hub", []string{"--repos", repos, "--admins", admins, "--emails-dir", emails, "--state-dir", state,
		"--requests-dir", requests, "--root-folder", "fossil", "--new-projects", "--public-url", "https://hub.example.org"}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s := adminsrv.New(h.cfg)
	handler, err := s.HubHandler(nil)
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, who, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://hub.example.org"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("Accept", "text/html")
		r.Header.Set("X-Requested-With", "configmagic")
		r.Header.Set("X-Forwarded-Email", who)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	check := func(w *httptest.ResponseRecorder, code int, holds string) {
		t.Helper()
		if w.Code != code || !strings.Contains(w.Body.String(), holds) {
			t.Fatalf("%d, wanted %d holding %q\n%.400s", w.Code, code, holds, w.Body.String())
		}
	}
	const ask = "/admin/api/request/new-project"
	check(do("GET", "/admin/app/new", "new@example.org", ""), 200, `<base href="/admin/">`)
	check(do("POST", ask, "new@example.org", `{"name":"admin","visibility":"private"}`), 400, "reserved")
	check(do("POST", ask, "new@example.org", `{"name":"garage","description":"Le garage","visibility":"private","template":"servers","lang":"fr"}`), 200, `"accepted":false`)
	check(do("POST", ask, "other@example.org", `{"name":"garage","description":"Le garage","visibility":"private"}`), 409, "taken")
	if n := s.CreateProjects(); n != 0 {
		t.Fatalf("made %d before anyone accepted", n)
	}
	check(do("POST", ask, "boss@example.org", `{"name":"atelier","description":"L atelier","visibility":"protected"}`), 200, `"accepted":true`)
	if n := s.CreateProjects(); n != 1 {
		t.Fatalf("made %d, wanted 1", n)
	}
	if b, err := os.ReadFile(filepath.Join(emails, "fossil~atelier.txt")); err != nil || string(b) != "boss@example.org\n" { // a Group project opens to its list only
		t.Fatalf("list: %q %v", b, err)
	}
	// an identifier with dots and underscores, a name and a description: both go in the repository, with the skin
	check(do("POST", ask, "boss@example.org", `{"name":"acme.prod_1","title":"`+strings.Repeat("x", 129)+`","description":"d","visibility":"private"}`), 400, "title")
	check(do("POST", ask, "boss@example.org", `{"name":"a..b","visibility":"private"}`), 400, "name")
	check(do("POST", ask, "boss@example.org", `{"name":"nodesc","visibility":"private","description":"  "}`), 400, "description")
	check(do("GET", ask, "boss@example.org", ""), 200, `"templates":[]`)
	check(do("POST", ask, "boss@example.org", `{"name":"acme.prod_1","title":"Acme: l'été","description":"Les serveurs","visibility":"private"}`), 200, `"accepted":true`)
	if n := s.CreateProjects(); n != 1 {
		t.Fatalf("made %d, wanted 1", n)
	}
	out, err := exec.Command(bin, "sql", "--readonly", "-R", filepath.Join(repos, "fossil", "acme.prod_1.fossil"),
		"SELECT group_concat(name||'='||CASE name WHEN 'header' THEN instr(value,'cm-bar')>0 ELSE value END, ';') FROM (SELECT name,value FROM config WHERE name IN ('header','project-name','project-description','email-url','index-page') ORDER BY name)").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "header=1") || !strings.Contains(string(out), "email-url=https://hub.example.org/f/acme.prod_1") || !strings.Contains(string(out), "index-page=/wiki?name=index") || !strings.Contains(string(out), "project-description=Les serveurs") || !strings.Contains(string(out), "été") {
		t.Errorf("repository: %v %s", err, out)
	}
	check(do("GET", "/hub/", "boss@example.org", ""), 200, `href="/f/atelier/"`)
	check(do("GET", "/f/atelier/wiki?name=index", "boss@example.org", ""), 200, `<base href="https://hub.example.org/f/atelier/wiki`)
	check(do("GET", "/f/fossil/atelier/home", "stranger@example.org", ""), 403, "")
	check(do("GET", "/app/atelier/admin/", "boss@example.org", ""), 200, `<base href="/admin/">`)
	for path, to := range map[string]string{"/admin/p/atelier": "/app/atelier/admin/", "/admin/permissions/nouveau?project=abc": "/admin/app/new?project=abc", "/admin/permissions/new?project=abc": "/admin/app/new?project=abc"} {
		if w := do("GET", path, "boss@example.org", ""); w.Code != 302 || w.Header().Get("Location") != to {
			t.Fatalf("%s: %d %s", path, w.Code, w.Header().Get("Location"))
		}
	}
	check(do("GET", "/admin/api/projects", "boss@example.org", ""), 200, `"clone_url":"https://hub.example.org/f/atelier"`)
	check(do("GET", "/admin/api/request/projects", "boss@example.org", ""), 200, `"url":"/f/atelier/"`)
}

// An access key opens its one project at the hub, and nothing else.
func TestHubAccessKey(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	dir, err := os.MkdirTemp("", "hubkey") // not t.TempDir: Fossil may still be writing behind a reply
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	repos, state := filepath.Join(dir, "repos"), filepath.Join(dir, "state")
	for _, d := range []string{repos, state} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	t.Setenv("CONFIGMAGIC_FOSSIL", bin)
	for _, n := range []string{"essai", "autre"} {
		repo := filepath.Join(repos, n+".fossil")
		for _, args := range [][]string{{"new", "--admin-user", "boss@example.org", repo}, {"user", "capabilities", "nobody", "", "-R", repo}, {"user", "capabilities", "anonymous", "", "-R", repo}} {
			if out, err := exec.Command(bin, args...).CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
		}
	}
	cfg := filepath.Join(dir, "cfg.json")
	body := `{"auth":[{"type":"header","header":"X-Forwarded-Email","trusted_proxies":["127.0.0.1"]},{"type":"token","tokens_file":"` + filepath.ToSlash(filepath.Join(dir, "tokens.json")) + `"}]}`
	if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	admins := filepath.Join(dir, "admins.txt")
	if err := os.WriteFile(admins, []byte("boss@example.org\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h, err := NewHubService("hub", []string{"--config", cfg, "--repos", repos, "--admins", admins, "--state-dir", state}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := adminsrv.New(h.cfg).HubHandler(nil)
	if err != nil {
		t.Fatal(err)
	}
	do := func(r *http.Request) *httptest.ResponseRecorder {
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	r := httptest.NewRequest("POST", "/admin/api/keys/new", strings.NewReader(`{"project":"essai","write":false,"hours":1,"label":"k"}`))
	r.Header.Set("X-Forwarded-Email", "boss@example.org")
	r.Header.Set("X-Requested-With", "configmagic")
	w := do(r)
	var made struct{ Key string }
	if err := json.Unmarshal(w.Body.Bytes(), &made); err != nil || made.Key == "" {
		t.Fatalf("no key: %d %s", w.Code, w.Body.String())
	}
	for path, code := range map[string]int{"/f/essai/home": 200, "/f/autre/home": 403} {
		r := httptest.NewRequest("GET", path, nil)
		r.SetBasicAuth("key", made.Key)
		if w := do(r); w.Code != code {
			t.Errorf("%s: %d, wanted %d", path, w.Code, code)
		}
	}
	r = httptest.NewRequest("GET", "/f/essai/home", nil)
	r.SetBasicAuth("key", "cmk_wrong")
	if w := do(r); w.Code != 401 {
		t.Errorf("wrong key: %d", w.Code)
	}
}
