package server

import (
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	// /p/ installs as an application, with an icon
	if w := ask("/p/manifest.webmanifest", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"display":"standalone"`) || !strings.Contains(w.Body.String(), `"src":"data:image/svg+xml;base64,`) {
		t.Errorf("manifest: %d %.200s", w.Code, w.Body)
	}
	// an app's "/admin/f/<project>" leads to the project's page, not to one that cannot load
	for path, want := range map[string]string{"/admin/f/essai": "/p/essai/admin/", "/admin/f/nope": "/admin/"} {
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
	for path, title := range map[string]string{"/hub/p/access/": "Ask for access", "/hub/p/access/?lang=ar": "طلب الوصول"} {
		body := get(path, "new@example.org").Body.String()
		for _, want := range []string{`<span data-i="title">` + title + `</span>`, `class="cm-tools"`, `class="hub-links"`, `href="/hub/p/access/?lang=fr"`, `href="/logout"`} {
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
		{"/p/essai/admin/", "boss@example.org", 200, `<base href="/admin/">`},
		{"/p/essai/admin/", "new@example.org", 302, "/hub/p/access/?project=essai"},
		{"/p/nothing/admin/", "new@example.org", 302, "/hub/p/access/?project=nothing"},
		{"/p/essai/admin/", "", 401, ""},
		// the list of projects, by kind, and what is asked about them
		{"/hub/p/", "boss@example.org", 200, `href="/p/essai">Open in the web app</a>`},
		{"/hub/p/private/", "boss@example.org", 200, `href="/hub/p/public/"`},
		{"/hub/p/private/", "", 401, ""},
		{"/hub/p/public/", "", 200, ""},
		{"/hub/p/access/", "new@example.org", 200, `<base href="/admin/">`},
		{"/hub/p/access", "new@example.org", 200, `<base href="/admin/">`},
		{"/hub/p/access/api/request/projects", "new@example.org", 200, `"projects":[]`},
		{"/hub/p/access/nouveau", "new@example.org", 302, "/hub/p/new/"},
		{"/hub/p/other", "boss@example.org", 404, ""},
		{"/hub/p/requests/", "new@example.org", 200, "Your requests"},
		{"/hub/p/requests/", "", 401, ""},
		{"/admin/api/request/mine", "new@example.org", 200, `"requests":[]`},
		{"/api/hub/request/mine", "new@example.org", 200, `"requests":[]`},
		// the earlier addresses still lead to the new ones
		{"/admin/permissions?project=essai", "new@example.org", 302, "/hub/p/access/?project=essai"},
		{"/admin/permissions/new", "new@example.org", 302, "/hub/p/new/"},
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
		{"/p/essai/admin/downloads/", "boss@example.org", 302, "/p/essai/uv"},
		// the list of projects leads to the administration of those one administers
		{"/p/", "boss@example.org", 302, "/hub/p/"},
		{"/admin/essai", "boss@example.org", 302, "/p/essai/admin/"},
		{"/admin/essai", "new@example.org", 302, "/p/essai/admin/"},
		{"/admin/essai", "", 302, "/p/essai/admin/"},
		// earlier addresses lead to the present ones
		// /admin/ is shorthand: it leads to the Hub's administration, or to one's projects
		{"/admin/", "boss@example.org", 302, "/hub/admin/"},
		{"/admin/", "new@example.org", 302, "/hub/p/"},
		{"/p/essai/admin/access/", "boss@example.org", 200, `<base href="/admin/">`},
		{"/hub/admin/access/", "boss@example.org", 200, `<base href="/hub/admin/">`},
		{"/hub/admin/settings/", "new@example.org", 302, "/admin/"},
		{"/admin/", "", 401, ""},
		{"/admin/p/essai", "boss@example.org", 302, "/p/essai/admin/"},
		{"/admin/api/whoami", "boss@example.org", 200, `"essai"`},
		{"/admin/icon.svg", "boss@example.org", 200, "<svg"},
		{"/admin", "boss@example.org", 301, ""},
		{"/admin/app", "new@example.org", 302, "/hub/p/access/"},
		{"/admin/api/request/projects", "new@example.org", 200, `"projects":[]`},
		{"/admin/permissions/api/request/projects", "new@example.org", 200, `"projects":[]`},
		{"/admin/api/request/who", "new@example.org", 200, `"admin":false`},
		{"/admin/api/request/who", "boss@example.org", 200, `"admin":true`},
		{"/access/?project=essai", "new@example.org", 307, "/hub/p/access/?project=essai"},
		{"/", "boss@example.org", 302, "/hub/"},
		{"/hub/", "boss@example.org", 200, `href="/hub/p/"`},
		{"/hub", "boss@example.org", 301, ""},
		{"/hub/other", "boss@example.org", 404, ""},
		{"/llms.txt", "", 200, "https://hub.example.org/.well-known/configmagic"},
		{"/f/essai/home", "boss@example.org", 200, "boss@example.org"},
		{"/f/essai/home", "stranger@example.org", 403, "https://hub.example.org/hub/p/access?project=essai"},
		{"/essai/home", "boss@example.org", 404, ""},
		{"/admin/p/essai/permissions", "boss@example.org", 302, "/p/essai/admin/"},
		{"/admin/essai/permissions", "new@example.org", 302, "/hub/p/access/?project=essai"},
		{"/admin/access", "new@example.org", 307, "/hub/p/access/"},
		{"/admin/api/whoami", "", 401, ""},
		// the desktop's interface over the hub's projects
		{"/hub/p/", "boss@example.org", 200, `href="/p/essai"`},
		{"/p/essai", "boss@example.org", 200, `<script src="/p/hubapp.js"></script>`},
		{"/p/hubapp.js", "boss@example.org", 200, "window.hubCalls"},
		{"/p", "boss@example.org", 301, ""},
		{"/p/.other", "boss@example.org", 404, ""},
		{"/hub/p/", "", 200, `id="install"`},
		{"/hub/p/?signin=1", "", 401, ""},
		{"/p/essai", "", 401, ""},
		{"/hub/fossil", "boss@example.org", 302, "/hub/fossil/"},
		{"/hub/fossil/wiki?name=Welcome", "new@example.org", 200, "Logged in as"},
		{"/hub/fossil/wiki?name=Welcome", "", 200, ""}, // the Hub's project is public
		{"/f/hub/wiki?name=Welcome", "new@example.org", 200, ""},
		{"/wiki/", "boss@example.org", 302, "/hub/wiki"},
		{"/wiki?name=index", "boss@example.org", 302, "/hub/wiki?name=index"},
		{"/tickets", "boss@example.org", 302, "/hub/tickets"},
		{"/hub/tickets", "boss@example.org", 200, `id="cm-hubbar"`},
		{"/hub/chat", "new@example.org", 200, `href="/hub/fossil/"`},
		{"/hub/wiki", "", 302, ""},
		{"/hub/uv", "boss@example.org", 200, `id="cm-hubbar"`},
		{"/hub/files", "boss@example.org", 200, `id="cm-hubbar"`},
		{"/hub/setup/", "boss@example.org", 302, "/hub/fossil/setup"},
		{"/install/", "", 302, "/p/#install"},
	} {
		w := get(c.path, c.who)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.holds) {
			t.Errorf("%s as %q: %d, wanted %d holding %q\n%.300s", c.path, c.who, w.Code, c.code, c.holds, w.Body.String())
		}
	}
	// one list of projects: the Hub's front page leads to it and lists none itself
	if w := get("/hub/", "boss@example.org"); strings.Contains(w.Body.String(), `href="/f/essai/"`) {
		t.Error("/hub/ lists projects")
	}
	if w := get("/hub/p/private/", "boss@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), `<a href="/hub/p/private/" aria-current="page">Private</a>`) || !strings.Contains(w.Body.String(), `href="/p/essai"`) {
		t.Errorf("private tab: %d %.300s", w.Code, w.Body.String())
	}
	if w := get("/hub/p/public/", "boss@example.org"); strings.Contains(w.Body.String(), `href="/p/essai"`) || !strings.Contains(w.Body.String(), "hub") {
		t.Errorf("public tab: %.300s", w.Body.String())
	}
	followLinks(t, get, "boss@example.org")
	followLinks(t, get, "new@example.org")
	followLinks(t, get, "")
	r := httptest.NewRequest(http.MethodGet, "https://hub.example.org/", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("Accept", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("/ for a program: %d", w.Code)
	}
	program := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "https://hub.example.org"+path, nil)
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	// /public/: only what somebody published, read only
	if w := program("/public/"); w.Code != 200 || strings.Contains(w.Body.String(), "essai") {
		t.Errorf("private project listed: %d %.300s", w.Code, w.Body.String())
	}
	if w := get("/public/essai/home", "boss@example.org"); w.Code != 404 {
		t.Errorf("private project read through /public/: %d", w.Code)
	}
	if out, err := exec.Command(bin, "user", "capabilities", "nobody", "gjhorz", "-R", filepath.Join(repos, "essai.fossil")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	time.Sleep(5100 * time.Millisecond) // rights are remembered that long
	if w := program("/public/"); w.Code != 200 || !strings.Contains(w.Body.String(), `href="/public/essai/"`) {
		t.Errorf("published project not listed: %d %.300s", w.Code, w.Body.String())
	}
	if w := get("/public/essai/home", "boss@example.org"); w.Code != 200 || strings.Contains(w.Body.String(), "boss@example.org") {
		t.Errorf("/public/ must read as nobody: %d %.300s", w.Code, w.Body.String())
	}
	for _, p := range []string{"/public/essai/login", "/public/essai/setup"} {
		if w := get(p, ""); w.Code != 403 {
			t.Errorf("%s: %d, want 403", p, w.Code)
		}
	}
	// in a browser the list is the Hub's
	if w := get("/public/", ""); w.Code != 302 || w.Header().Get("Location") != "/hub/p/public/" {
		t.Errorf("/public/ in a browser: %d %s", w.Code, w.Header().Get("Location"))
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
	check(do("GET", "/p/essai/console", "boss@example.org", ""), 200, `<meta name="cm-project" content="essai">`)
	check(do("GET", "/hub/console", "boss@example.org", ""), 200, `<meta name="cm-project" content="hub">`)
	check(do("GET", "/p/essai/console", "", ""), 401, "")
	// the console's views are Fossil's pages
	check(do("GET", "/p/essai/console/tickets", "boss@example.org", ""), 302, "/f/essai/reportlist")
	check(do("GET", "/hub/console/branches", "boss@example.org", ""), 302, "/hub/fossil/brlist")
	check(do("GET", "/hub/console/nothing", "boss@example.org", ""), 404, "")
	// the earlier addresses lead there
	check(do("GET", "/console/", "boss@example.org", ""), 302, "/hub/p/")
	check(do("GET", "/console/essai", "boss@example.org", ""), 302, "/p/essai/console")
	check(do("GET", "/console/api/projects", "", ""), 401, "")
	check(do("GET", "/console/api/projects", "boss@example.org", ""), 200, `"admin":"https://hub.example.org/p/essai/admin/"`)
	check(do("POST", "/console/api/open", "boss@example.org", `{"project":"essai","area":"shared"}`), 200, "")
	check(do("POST", "/console/api/save", "boss@example.org", `{"project":"essai","area":"shared","path":"note.txt","text":"one","base":""}`), 200, "")
	check(do("GET", "/console/api/files?project=essai&area=shared", "boss@example.org", ""), 200, "note.txt")
	// links appear once the project, or the person, switched the beta console on
	check(do("POST", "/admin/api/console-beta/set", "boss@example.org", `{"project":"essai","on":true}`), 200, "")
	check(do("GET", "/admin/api/whoami", "boss@example.org", ""), 200, `"essai":"https://hub.example.org/p/essai/console"`)
	check(do("GET", "/hub/p/", "boss@example.org", ""), 200, `href="/p/essai/console">Console</a>`)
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
	check(do("GET", "/hub/p/new/", "new@example.org", ""), 200, `<base href="/admin/">`)
	check(do("POST", ask, "new@example.org", `{"name":"admin","visibility":"private"}`), 400, "reserved")
	check(do("POST", ask, "new@example.org", `{"name":"garage","description":"Le garage","visibility":"private","template":"servers","lang":"fr"}`), 200, `"accepted":false`)
	check(do("POST", ask, "other@example.org", `{"name":"garage","description":"Le garage","visibility":"private"}`), 409, "taken")
	// each sees what they asked for, and nobody else's
	check(do("GET", "/admin/api/request/mine", "new@example.org", ""), 200, `"name":"garage","state":"waiting"`)
	check(do("GET", "/admin/api/request/mine", "other@example.org", ""), 200, `"requests":[]`)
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
	check(do("GET", "/hub/p/private/", "boss@example.org", ""), 200, `href="/p/atelier"`)
	check(do("GET", "/f/atelier/wiki?name=index", "boss@example.org", ""), 200, `<base href="https://hub.example.org/f/atelier/wiki`)
	check(do("GET", "/f/fossil/atelier/home", "stranger@example.org", ""), 403, "")
	check(do("GET", "/p/atelier/admin/", "boss@example.org", ""), 200, `<base href="/admin/">`)
	for path, to := range map[string]string{"/admin/p/atelier": "/p/atelier/admin/", "/admin/permissions/nouveau?project=abc": "/hub/p/new/?project=abc", "/admin/permissions/new?project=abc": "/hub/p/new/?project=abc"} {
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

// Every link on the Hub's own pages leads somewhere, and no page is more than three clicks
// from the front.
func followLinks(t *testing.T, get func(path, who string) *httptest.ResponseRecorder, who string) {
	t.Helper()
	href := regexp.MustCompile(`href="(/[^"]*)"`)
	seen := map[string]int{"/hub/": 0}
	queue := []string{"/hub/"}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		w := get(at, who)
		for hops := 0; hops < 4 && w.Code >= 300 && w.Code < 400; hops++ {
			to := w.Header().Get("Location")
			if !strings.HasPrefix(to, "/") {
				break
			}
			w = get(to, who)
		}
		if w.Code == http.StatusNotFound {
			t.Errorf("%q: %s is linked and not found", who, at)
		}
		// the project's own pages are Fossil's and the app's: they are not walked into
		if w.Code != http.StatusOK || strings.HasPrefix(at, "/f/") || strings.HasPrefix(at, "/hub/fossil") || seen[at] >= 3 {
			continue
		}
		for _, m := range href.FindAllStringSubmatch(w.Body.String(), -1) {
			link := html.UnescapeString(m[1])
			link, _, _ = strings.Cut(link, "#")
			if i := strings.Index(link, "lang="); i > 0 {
				continue
			}
			if _, ok := seen[link]; ok || link == "" || strings.HasPrefix(link, "//") || link == "/logout" {
				continue
			}
			seen[link] = seen[at] + 1
			queue = append(queue, link)
		}
	}
	if who == "" && get("/hub/", "").Code != http.StatusOK {
		return // nothing public: a visitor is asked to sign in
	}
	for _, want := range []string{map[bool]string{true: "/hub/p/public/", false: "/hub/p/"}[who == ""]} {
		if _, ok := seen[want]; !ok {
			t.Errorf("%q: nothing links %s", who, want)
		}
	}
	if who == "boss@example.org" {
		// a project's administration is behind the gear inside it, which the page's script draws
		for want, depth := range map[string]int{"/hub/p/": 1, "/hub/p/access/": 2, "/hub/p/requests/": 2, "/p/essai": 2, "/hub/admin/": 1} {
			if d, ok := seen[want]; !ok || d > depth {
				t.Errorf("%s is %d clicks away (linked: %v), wanted %d", want, d, ok, depth)
			}
		}
	}
}
