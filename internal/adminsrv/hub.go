package adminsrv

import (
	"bytes"
	"encoding/json"
	"html"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/pagestyle"
	"github.com/chris2fr/configmagic/web"
)

// Configmagic Hub: every part of the server behind one address. The front door answers at the
// root (the list of projects) and Fossil itself at /f/<project>/; the administration site,
// with the requests for access, is under /admin/ (one project: /admin/p/<project>, asking:
// /hub/p/access/); the console, where it is turned on, at /p/<project>/console. One sign-in
// covers them all.

// FossilPrefix is where the hub serves the projects themselves.
const FossilPrefix = "/f"

// HubReserved are first parts of a project's name that cannot be reached under the server's
// old name, where "/<project>" is passed on to "/f/<project>".
var HubReserved = []string{"wiki", "tickets", "forum", "chat", "install", "f", "hub", "app", "admin", "hub-admin", "console", "api", "static", "auth", "public", "www", "site", "access", "permissions", "logout"}

// Shadowed lists the projects whose old addresses would not lead to them.
func (s *Server) Shadowed() []string {
	var out []string
	for _, p := range s.projects() {
		if p != s.hubProject() && slices.Contains(HubReserved, firstSegment("/"+s.urlName(p))) {
			out = append(out, p)
		}
	}
	return out
}

// fossilPath is the part of a request's path that names a project and a page of it: on the hub,
// what follows /f.
func (s *Server) fossilPath(p string) (string, bool) {
	if !s.hub {
		return p, true
	}
	rest, ok := strings.CutPrefix(p, FossilPrefix+"/")
	return "/" + rest, ok
}

// HubHandler serves the whole hub. console is the console's handler, or nil.
func (s *Server) HubHandler(console http.Handler) (http.Handler, error) {
	s.hub, s.console = true, console != nil
	if err := s.ensureHubProject(); err != nil {
		log.Printf("hub: it has no project of its own: %v", err)
	}
	front, err := s.FrontHandler()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	to := func(address string, code int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			a := address
			if r.URL.RawQuery != "" {
				a += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, a, code)
		}
	}
	admin, requests := s.adminByName(s.Handler()), s.RequestHandler()
	// one handler for /admin/: it sees paths without the prefix
	both := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		// the earlier addresses of the two request pages, which installed programs still open
		case p == "/app" || p == "/app/" || p == "/permissions" || p == "/permissions/":
			to("/hub/p/access/", http.StatusFound)(w, r)
		case p == "/app/new" || p == "/permissions/new" || p == "/permissions/nouveau":
			to("/hub/p/new/", http.StatusFound)(w, r)
		case p == "/api/request" || strings.HasPrefix(p, "/api/request/"):
			requests.ServeHTTP(w, r)
		case strings.HasPrefix(p, "/permissions/api/request"):
			http.StripPrefix("/permissions", requests).ServeHTTP(w, r)
		default:
			admin.ServeHTTP(w, r)
		}
	})
	isPage := func(rest string) bool {
		if rest == "/" || rest == "/connect" {
			return true
		}
		if strings.HasSuffix(rest, "/permissions") {
			return false
		}
		if after, ok := strings.CutPrefix(rest, "/p/"); ok {
			return projectPage("/" + after)
		}
		return s.adminProject(strings.Trim(rest, "/"))
	}
	inner := s.projectPermissions(both)
	section := s.hubSection("/admin", inner, isPage, s.mayUseAdminPage)
	mux.Handle("/admin/", s.earlierAdmin(section))
	mux.HandleFunc("/admin", to("/admin/", http.StatusMovedPermanently))
	mux.Handle("/hub/admin/", s.hubSection("/hub/admin", inner, func(rest string) bool { return hubViews[strings.Trim(rest, "/")] || isPage(rest) }, s.mayUseHubAdmin))
	mux.HandleFunc("/hub/admin", to("/hub/admin/", http.StatusMovedPermanently))
	mux.HandleFunc("/hub-admin/", func(w http.ResponseWriter, r *http.Request) { // its address while being built
		forward(w, r, "/hub/admin/"+strings.TrimPrefix(r.URL.EscapedPath(), "/hub-admin/"))
	})
	mux.HandleFunc("/p/", s.appOrAdmin(inner, console))
	mux.HandleFunc("/p", to("/p/", http.StatusMovedPermanently))
	// the addresses these pages had while they were called the app's
	mux.HandleFunc("/app", to("/p/", http.StatusPermanentRedirect))
	mux.HandleFunc("/app/", movedFrom("/app/", "/p/"))
	mux.HandleFunc("/hub/app", to("/hub/p/", http.StatusPermanentRedirect))
	mux.HandleFunc("/hub/app/", movedFrom("/hub/app/", "/hub/p/"))
	if console != nil {
		mux.Handle("/console/", s.earlierConsole(s.hubSection("/console", console, projectPageOrRoot, nil)))
		if s.hubProject() != "" {
			mux.HandleFunc("/hub/console", s.consolePage(console, s.hubProject()))
			mux.HandleFunc("/hub/console/", s.hubConsole(console))
		}
		mux.HandleFunc("/console", to("/console/", http.StatusMovedPermanently))
	}
	// shorter and earlier addresses of the same pages
	for from, at := range map[string]string{"/access": "/hub/p/access/", "/access/{$}": "/hub/p/access/", "/access/new": "/hub/p/new/", "/access/nouveau": "/hub/p/new/",
		"/permissions": "/hub/p/access/", "/permissions/{$}": "/hub/p/access/", "/admin/access": "/hub/p/access/", "/admin/access/{$}": "/hub/p/access/", "/admin/access/new": "/hub/p/new/"} {
		mux.HandleFunc(from, to(at, http.StatusTemporaryRedirect))
	}
	bin, err := core.FossilPath()
	if err != nil {
		return nil, err
	}
	// a browser goes on to the list of today; programs, a clone among them, are still served
	public := s.publicHandler(bin)
	mux.HandleFunc(PublicPrefix+"/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == PublicPrefix+"/" && browses(r) {
			forward(w, r, "/hub/p/public/")
			return
		}
		public.ServeHTTP(w, r)
	})
	mux.HandleFunc(PublicPrefix, to(PublicPrefix+"/", http.StatusMovedPermanently))
	mux.HandleFunc("/hub/p/", s.hubApps(requests))
	mux.HandleFunc("/hub/p", to("/hub/p/", http.StatusMovedPermanently))
	mux.Handle("/www/", s.wwwRoot())
	mux.HandleFunc("/static/", s.siteStatic)
	mux.HandleFunc("/www", to("/www/", http.StatusMovedPermanently))
	mux.HandleFunc(FossilPrefix, to("/", http.StatusMovedPermanently))
	mux.HandleFunc(FossilPrefix+"/{$}", to("/", http.StatusFound))
	mux.HandleFunc("/hub/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/hub/" {
			http.NotFound(w, r)
			return
		}
		// having signed in from the website, back to it
		if _, signed := s.identity(r); signed && r.URL.Query().Get("signin") != "" && s.hasSiteProject() {
			forward(w, r, "/www/")
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = "/", ""
		front.ServeHTTP(w, r2)
	})
	mux.HandleFunc("/hub", to("/hub/", http.StatusMovedPermanently))
	mux.HandleFunc("/llms.txt", s.llmsText)
	s.hubProjectRoutes(mux, bin)
	mux.Handle("/", s.hubRoot(front))
	return branded(s.cfg.Brand, friendly404(s.notFound, s.apiAddresses(console != nil, mux))), nil
}

// hubApps is /hub/p/: the projects, by kind, and what is asked about them.
//
//	/hub/p/                             the projects
//	/hub/p/{public,protected,private}/  those of one kind
//	/hub/p/new/                         ask for a new one
//	/hub/p/access/                      ask for access
//	/hub/p/requests/                    what one has asked for, and where it stands
func (s *Server) hubApps(requests http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/hub/p/")
		if strings.HasPrefix(rest, "access/api/request") { // apps take the access page's address as their base
			http.StripPrefix("/hub/p/access", requests).ServeHTTP(w, r)
			return
		}
		switch at := strings.TrimSuffix(rest, "/"); at {
		case "":
			if _, signed := s.identity(r); !signed && r.URL.Query().Get("signin") != "" {
				s.signInFirst(w, r)
				return
			}
			s.appLanding(w, r, r.URL.Query().Get("tab"))
		case Public:
			s.appLanding(w, r, at)
		case Protected, Private:
			if _, signed := s.identity(r); !signed {
				s.signInFirst(w, r)
				return
			}
			s.appLanding(w, r, at)
		case "requests":
			email, signed := s.identity(r)
			if !signed {
				s.signInFirst(w, r)
				return
			}
			s.myRequestsPage(w, r, email)
		case "new", "access":
			if _, signed := s.identity(r); !signed {
				s.signInFirst(w, r)
				return
			}
			s.hubRequestPage(w, r, requests, at == "new")
		case "access/new", "access/nouveau", "new/nouveau": // apps add /nouveau to the access page's address
			forward(w, r, "/hub/p/new/")
		default:
			s.notFound(w, r)
		}
	}
}

// movedFrom sends an earlier address to today's, keeping the rest of it, the query and what
// was posted.
func movedFrom(from, to string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		at := to + strings.TrimPrefix(r.URL.EscapedPath(), from)
		if r.URL.RawQuery != "" {
			at += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, at, http.StatusPermanentRedirect)
	}
}

// appPage is /p/: the desktop app's interface for the projects on this hub.
func (s *Server) appPage(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/p/hubapp.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(web.HubApp)
		return
	case "/p/manifest.webmanifest": // nothing of anyone's: it names the application
		w.Header().Set("Content-Type", "application/manifest+json")
		_, _ = w.Write(appManifest())
		return
	case "/p/": // the list is the Hub's
		forward(w, r, "/hub/p/")
		return
	default:
		// /p/ and /p/<project>
		if name := strings.Trim(strings.TrimPrefix(r.URL.Path, "/p/"), "/"); name != "" && !projectPage("/"+name) {
			http.NotFound(w, r)
			return
		}
	}
	// without a sign-in, a public project opens all the same, to be read
	if _, ok := s.identity(r); !ok && (r.URL.Query().Get("signin") != "" || !s.publicView(strings.Trim(strings.TrimPrefix(r.URL.Path, "/p/"), "/"))) {
		if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
			return
		}
		http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(appIndex)
}

// publicView reports whether <project> or <project>/<view> is one anyone may read.
func (s *Server) publicView(path string) bool {
	public := func(name string) bool {
		return name != "" && s.isProject(name) && s.visibility(s.fullName(name)) == Public
	}
	if public(path) {
		return true
	}
	name, view, _ := cutLast(path, "/")
	switch view {
	case "wiki", "tickets", "forum", "uv", "files", "history", "branches", "tags":
		return public(name)
	}
	return false
}

func cutLast(s, sep string) (before, after string, found bool) {
	if i := strings.LastIndex(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

var appIndex = bytes.Replace(web.Index, []byte("<body>\n"), []byte("<body>\n<script src=\"/p/hubapp.js\"></script>\n"), 1)

// appManifest lets /p/ be installed as an application, with the interface's own icon.
func appManifest() []byte {
	icon := ""
	if m := appIcon.FindSubmatch(web.Index); m != nil {
		icon = string(m[1])
	}
	b, _ := json.Marshal(map[string]any{
		"name": "Configmagic", "short_name": "Configmagic", "start_url": "/hub/p/", "scope": "/",
		"display": "standalone", "theme_color": "#2e1f7a", "background_color": "#2e1f7a",
		"icons": []map[string]string{{"src": icon, "sizes": "any", "type": "image/svg+xml"}},
	})
	return b
}

var appIcon = regexp.MustCompile(`<img class="brand"[^>]*src="(data:image/svg\+xml;base64,[^"]+)"`)

func projectPageOrRoot(p string) bool { return p == "/" || projectPage(p) }

// projectPermissions answers /admin/p/<project>/permissions and /admin/<project>/permissions:
// an administrator of the project manages them there, anyone else asks. It sees paths without
// /admin.
func (s *Server) projectPermissions(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rest, ok := strings.CutSuffix(strings.TrimRight(r.URL.Path, "/"), "/permissions"); ok && r.Method == http.MethodGet {
			name := strings.Trim(strings.TrimPrefix(rest, "/p/"), "/")
			if name != "" && projectPage("/"+name) {
				if _, err := s.repoFile(s.fullName(name)); err == nil {
					email, signed := s.identity(r)
					if !signed {
						if ch, ok := s.cfg.Auth.(auth.Challenger); ok {
							r2 := r.Clone(r.Context())
							r2.URL.Path, r2.URL.RawPath = "/admin"+r.URL.Path, ""
							if ch.Challenge(w, r2) {
								return
							}
						}
						http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
						return
					}
					at := "/hub/p/access/?project=" + url.QueryEscape(name)
					if s.MayAdminister(email, s.fullName(name)) {
						at = s.adminPath(name)
					}
					http.Redirect(w, r, at, http.StatusFound)
					return
				}
			}
		}
		inner.ServeHTTP(w, r)
	})
}

// mayUseAdminPage sends a person who administers nothing there to where access is asked for.
// It sees the path without /admin, and says whether it answered.
func (s *Server) mayUseAdminPage(w http.ResponseWriter, r *http.Request, email, rest string) bool {
	if rest == "/connect" {
		s.connectPage(w, r, email)
		return true
	}
	// /admin/ in a browser: the way in to each administration
	if rest == "/" && browses(r) && strings.HasPrefix(r.URL.Path, "/admin/") {
		if list, global := s.visible(email); global || len(list) > 0 {
			at := "/hub/p/"
			if global {
				at = "/hub/admin/"
			}
			forward(w, r, at)
			return true
		}
	}
	at := "/hub/p/access/"
	name, ok := strings.CutPrefix(rest, "/p/")
	if !ok && s.adminProject(strings.Trim(rest, "/")) {
		name, ok = rest, true
	}
	if ok {
		if s.MayAdminister(email, s.fullName(strings.Trim(name, "/"))) {
			return false
		}
		at += "?project=" + url.QueryEscape(strings.Trim(name, "/"))
	} else if list, global := s.visible(email); global || len(list) > 0 {
		return false
	}
	http.Redirect(w, r, at, http.StatusFound)
	return true
}

// hubViews are the views of Hub Admin, each at /hub/admin/<view>/.
var hubViews = map[string]bool{"requests": true, "access": true, "settings": true}

// mayUseHubAdmin keeps Hub Admin to the administrators of Configmagic: the others are sent
// to what they do administer.
func (s *Server) mayUseHubAdmin(w http.ResponseWriter, r *http.Request, email, rest string) bool {
	if v := strings.Trim(rest, "/"); v != "" && !hubViews[v] {
		return s.mayUseAdminPage(w, r, email, rest)
	}
	if s.isGlobalAdmin(email) {
		return false
	}
	http.Redirect(w, r, "/admin/", http.StatusFound)
	return true
}

// hubRequestPage is the page where access is asked for, under /admin/.
func (s *Server) hubRequestPage(w http.ResponseWriter, r *http.Request, requests http.Handler, asking bool) {
	r2 := r.Clone(r.Context())
	r2.URL.Path, r2.URL.RawPath = "/", ""
	if asking {
		r2.URL.Path = "/new"
	}
	page := &buffered{header: http.Header{}, code: http.StatusOK}
	requests.ServeHTTP(page, r2)
	if page.code == http.StatusOK && bytes.Contains(page.body.Bytes(), []byte(`<header class="cm-head">`)) {
		s.frameRequestPage(w, r, page, asking)
	}
	page.send(w, "/admin/")
}

var requestTitles = map[string][2]string{ // asking for access, asking for a new project
	"en": {"Ask for access", "Create a project"}, "fr": {"Demander l’accès", "Créer un projet"}, "es": {"Solicitar acceso", "Crear un proyecto"},
	"ru": {"Запросить доступ", "Создать проект"}, "ar": {"طلب الوصول", "إنشاء مشروع"},
}

// frameRequestPage puts the request page in the frame of the Hub's other pages: their bar with
// the language and the account, their menu and their links at the foot, in place of its own.
func (s *Server) frameRequestPage(w http.ResponseWriter, r *http.Request, page *buffered, asking bool) {
	lang := pagestyle.LangFor(w, r)
	titles, ok := requestTitles[lang]
	if !ok {
		lang, titles = "en", requestTitles["en"]
	}
	title := titles[0]
	if asking {
		title = titles[1]
	}
	email, _ := s.identity(r)
	seen := r
	style, top := pagestyle.Frame(seen, lang, title, pagestyle.Account{Email: email, SignIn: "/?signin=1"})
	// the page's own script writes the title when the language changes
	top = strings.Replace(top, "<h1>"+html.EscapeString(title)+"</h1>", `<h1><span data-i="title">`+html.EscapeString(title)+`</span></h1>`, 1)
	doc := page.body.String()
	from, to := strings.Index(doc, `<div class="cm-bar" role="region" aria-label="Configmagic">`), strings.Index(doc, "<main>")
	if from < 0 || to < from {
		return
	}
	doc = doc[:from] + top + "<main>\n" + s.hubMenu(seen.URL.Path, email, lang) + doc[to+len("<main>"):]
	doc = strings.Replace(doc, `"Configmagic "+d.version`, `"configmagic-hub "+d.version`, 1) // as the other pages of the Hub say it
	if from, to := strings.Index(doc, "<script>function sites()"), strings.Index(doc, "</main><footer"); from >= 0 && to > from {
		doc = doc[:from] + `</main><footer class="cm-bar cm-foot"><nav aria-label="Configmagic">` + pagestyle.Sites(lang, r.Host, seen.URL.Path) + "</nav></footer></body></html>\n"
	}
	doc = pagestyle.ToFooter(strings.Replace(doc, "</head>", style+"</head>", 1))
	page.body.Reset()
	page.body.WriteString(doc)
}

// adminByName sends /admin/<project>, the address clients make by adding a project's name to
// the administration site's, to that project's page. It sees paths without /admin.
func (s *Server) adminByName(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.Trim(r.URL.Path, "/")
		if r.Method == http.MethodGet && name != "" && projectPage("/"+name) {
			// earlier apps added the project's whole address, /f/<project>
			bare, served := strings.CutPrefix(name, "f/")
			if _, err := s.repoFile(s.fullName(bare)); err == nil {
				http.Redirect(w, r, s.adminPath(bare), http.StatusFound)
				return
			}
			if served { // the page under this address could not find its data
				http.Redirect(w, r, "/admin/", http.StatusFound)
				return
			}
		}
		inner.ServeHTTP(w, r)
	})
}

// hubSection serves one part under prefix. Its own handler sees paths without the prefix; its
// page is told where it is (<base>), and a visitor who is not signed in is sent to sign in and
// back to the address that was asked for. instead may answer in the page's place.
func (s *Server) hubSection(prefix string, inner http.Handler, isPage func(string) bool, instead func(w http.ResponseWriter, r *http.Request, email, rest string) bool) http.Handler {
	stripped := http.StripPrefix(prefix, inner)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, prefix)
		if r.Method != http.MethodGet || !isPage(rest) {
			stripped.ServeHTTP(w, r)
			return
		}
		email, ok := s.identity(r)
		if !ok {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		if instead != nil && instead(w, r, email, rest) {
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = "/", ""
		page := &buffered{header: http.Header{}, code: http.StatusOK}
		inner.ServeHTTP(page, r2)
		page.send(w, prefix+"/")
	})
}

// send passes a held page on, telling it that it is at base.
func (b *buffered) send(w http.ResponseWriter, base string) {
	for k, v := range b.header {
		w.Header()[k] = v
	}
	w.Header().Del("Content-Length")
	w.WriteHeader(b.code)
	_, _ = w.Write(bytes.Replace(b.body.Bytes(), []byte(`<base href="/">`), []byte(`<base href="`+html.EscapeString(base)+`">`), 1))
}

// urlName is a project's path on the hub: without the root folder.
func (s *Server) urlName(project string) string {
	if s.hub && s.cfg.RootFolder != "" {
		return strings.TrimPrefix(project, s.cfg.RootFolder+"/")
	}
	return project
}

// fullName is the project a name typed or linked on the hub means.
func (s *Server) fullName(name string) string {
	if s.hub && s.cfg.RootFolder != "" && validProject(name) {
		if full := s.cfg.RootFolder + "/" + name; validProject(full) {
			if _, err := s.repoFile(full); err == nil {
				return full
			}
		}
	}
	return name
}

// buffered holds an answer so that it can be changed before it is sent.
type buffered struct {
	header http.Header
	code   int
	body   bytes.Buffer
}

func (b *buffered) Header() http.Header         { return b.header }
func (b *buffered) WriteHeader(code int)        { b.code = code }
func (b *buffered) Write(p []byte) (int, error) { return b.body.Write(p) }

// Identity is the signed-in person of a request.
func (s *Server) Identity(r *http.Request) (string, bool) { return s.identity(r) }

// ProjectURL is the public address of a project, or "".
func (s *Server) ProjectURL(project string) string { return s.projectURL(project) }
