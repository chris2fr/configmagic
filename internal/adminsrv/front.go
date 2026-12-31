package adminsrv

import (
	"fmt"
	"github.com/chris2fr/configmagic/internal/pagestyle"
	"html"
	"net/http"
	"net/http/cgi"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
)

// The front door (design §5 and §12): it knows who is asking (the sign-in backends),
// checks the project's allowed list, and then lets Fossil answer as CGI with REMOTE_USER
// set to that person's e-mail, so nobody needs a Fossil password. It replaces the
// proxy + sign-in gate + list file of a site that wants one program.
//
// What it will not do: believe anything the client says about who they are (the CGI
// variable REMOTE_USER can only be set here; a client's headers arrive as HTTP_* and
// Authorization and our own cookies are removed), tell a signed-in person whether a
// project exists (unknown and forbidden answer the same), or run more Fossil processes at
// once than FrontMaxProcs. (Go's CGI handler stops a Fossil process only when the client has gone
// away and Fossil next writes; there is no overall time limit yet, which is why the number of
// processes is bounded.)

const (
	defaultFrontProcs = 16
	requestRel        = "https://configmagic.com/rel/request-access"
)

// frontState is what the front door remembers between requests.
type frontState struct {
	mu      sync.Mutex
	enabled map[string]bool // projects whose remote_user_ok is known to be on
	sem     chan struct{}
}

// FrontHandler is the front door.
func (s *Server) FrontHandler() (http.Handler, error) {
	bin, err := core.FossilPath()
	if err != nil {
		return nil, err
	}
	if s.cfg.StateDir == "" {
		return nil, fmt.Errorf("the front door needs --state-dir (a folder it may write: scripts for Fossil and its home)")
	}
	if err := os.MkdirAll(filepath.Join(s.cfg.StateDir, "cgi"), 0o700); err != nil {
		return nil, err
	}
	n := s.cfg.FrontMaxProcs
	if n <= 0 {
		n = defaultFrontProcs
	}
	s.front = &frontState{enabled: map[string]bool{}, sem: make(chan struct{}, n)}

	mux := http.NewServeMux()
	if m, ok := s.cfg.Auth.(auth.Router); ok {
		m.Mount(mux)
	}
	s.discoveryRoutes(mux)
	s.websiteRoutes(mux)
	mux.HandleFunc("/api/projects", func(w http.ResponseWriter, r *http.Request) {
		email, ok := s.identity(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "sign_in", "message": "not signed in"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"api": DiscoveryVersion, "projects": s.withMine(email, s.Directory(email))})
	})
	// what anyone may read, for the app before a sign-in: no more than the front page shows
	mux.HandleFunc("/api/public", func(w http.ResponseWriter, r *http.Request) {
		list := []DirectoryEntry{}
		for _, e := range s.Directory("") {
			if e.Visibility == Public && s.published(e.Name) {
				list = append(list, e)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"api": DiscoveryVersion, "projects": list})
	})
	mux.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case isRouter(s.cfg.Auth):
			http.Redirect(w, r, "/auth/logout", http.StatusFound)
		case s.cfg.SkinSSOLogout != "":
			http.Redirect(w, r, s.cfg.SkinSSOLogout, http.StatusFound)
		default:
			http.Error(w, "Sign out through your sign-in provider.", http.StatusOK)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path, fossil := s.fossilPath(r.URL.Path)
		if r.URL.Path != "/" && !fossil {
			http.NotFound(w, r)
			return
		}
		// an access key (auth/keys.go) opens its projects, as the account it stands for
		if _, key, basic := r.BasicAuth(); basic && strings.HasPrefix(key, auth.KeyPrefix) {
			login, project, code := s.keyLogin(key, r.URL.EscapedPath())
			if code != 0 {
				if code == http.StatusUnauthorized {
					w.Header().Set("WWW-Authenticate", `Basic realm="configmagic", charset="UTF-8"`)
				}
				http.Error(w, s.keyRefusal(key), code)
				return
			}
			s.serveFossil(w, r, bin, project, login)
			return
		}
		email, ok := s.identity(r)
		if !ok && r.URL.Query().Get("signin") == "" && !wantsJSON(r) {
			// a visitor who is not signed in may read a public project, and see what is listed
			if r.URL.Path == "/" {
				if list := s.Directory(""); len(list) > 0 {
					s.frontHomePage(w, r, "", list)
					return
				}
			} else if project := s.projectOfPath(r.URL.Path); project != "" && s.visibility(project) == Public {
				s.serveFossil(w, r, bin, project, "")
				return
			}
		}
		if !ok {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			w.Header().Set("WWW-Authenticate", `Bearer realm="configmagic"`)
			if auth.HasBasic(s.cfg.Auth) {
				w.Header().Add("WWW-Authenticate", `Basic realm="configmagic", charset="UTF-8"`)
			}
			if wantsJSON(r) {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "access_denied", "cause": "sign_in"})
				return
			}
			http.Error(w, "Sign in through the team's single sign-on.", http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/" {
			s.frontHome(w, r, email)
			return
		}
		project := s.projectOfPath(r.URL.Path)
		if project != "" && !s.mayReach(email, project) && s.visibility(project) == Public {
			// open to all; in a published one a signed-in person also opens tickets and writes in the forum
			s.serveFossil(w, r, bin, project, s.visitor(project, email))
			return
		}
		if project == "" || !s.mayReach(email, project) {
			s.frontDenied(w, r, firstSegment(path))
			return
		}
		s.serveFossil(w, r, bin, project, email)
	})
	return mux, nil
}

func isRouter(a auth.Authenticator) bool { return auth.HasRoutes(a) }

func wantsJSON(r *http.Request) bool {
	a := r.Header.Get("Accept")
	return strings.Contains(a, "application/json") && !strings.Contains(a, "text/html")
}

func firstSegment(p string) string {
	p = strings.TrimPrefix(p, "/")
	if i := strings.IndexByte(p, '/'); i >= 0 {
		p = p[:i]
	}
	return p
}

// projectOfPath finds the project a path belongs to: the longest prefix of up to three
// parts that is a real repository.
func (s *Server) projectOfPath(p string) string {
	p, ok := s.fossilPath(p)
	if !ok {
		return ""
	}
	parts := strings.Split(strings.Trim(p, "/"), "/")
	for n := min(len(parts), maxProjectDepth); n >= 1; n-- {
		cand := strings.Join(parts[:n], "/")
		if !validProject(cand) {
			continue
		}
		if full := s.fullName(cand); full != cand {
			return full
		}
		if s.hub && s.cfg.RootFolder != "" && strings.HasPrefix(cand, s.cfg.RootFolder+"/") {
			continue // its address is the short one
		}
		if _, err := s.repoFile(cand); err == nil {
			return cand
		}
	}
	return ""
}

// mayReach says whether this person may be let through to the project: a global
// administrator, or someone its allowed list names (or the wildcard).
func (s *Server) mayReach(email, project string) bool {
	if s.local != nil {
		return true
	}
	if s.isGlobalAdmin(email) {
		return true
	}
	for _, e := range s.allowedEmails(project) {
		if entryAllows(e, email) {
			return true
		}
	}
	return false
}

// frontDenied answers "not allowed" the same way whether the project exists or not.
func (s *Server) frontDenied(w http.ResponseWriter, r *http.Request, guess string) {
	var ask string
	if base := s.cfg.Discovery.RequestURL; base != "" {
		if u, err := url.Parse(base); err == nil {
			q := u.Query()
			if validProject(guess) {
				q.Set("project", guess)
			}
			if h := r.Host; serviceNameRe.MatchString(strings.ToLower(h)) {
				q.Set("service", strings.ToLower(h))
			}
			u.RawQuery = q.Encode()
			ask = u.String()
		}
	}
	if ask != "" {
		w.Header().Add("Link", "<"+ask+">; rel=\""+requestRel+"\"")
	}
	w.Header().Set("Cache-Control", "no-store")
	if wantsJSON(r) {
		body := map[string]any{"error": "access_denied", "cause": "rights"}
		if ask != "" {
			body["request_url"] = ask
		}
		writeJSON(w, http.StatusForbidden, body)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	link := ""
	if ask != "" {
		link = `<p><a href="` + html.EscapeString(ask) + `">Ask for access / Demander l’accès / Запросить доступ</a></p>`
		if u := s.newProjectURL(); u != "" {
			link += `<p><a href="` + html.EscapeString(u) + `">Create a project / Créer un projet / Создать проект</a></p>`
		}
	}
	fmt.Fprint(w, pagestyle.Page(r.Host, r.URL.Path, pagestyle.LangFor(w, r), "No access", `<p>You are signed in, but you are not allowed to open this page.</p><p lang="fr">Vous êtes connecté·e, mais vous n’avez pas le droit d’ouvrir cette page.</p><p lang="ru">Вы вошли, но у вас нет права открыть эту страницу.</p><p lang="es">Ha iniciado sesión, pero no tiene permiso para abrir esta página.</p><p lang="ar" dir="rtl">لقد سجّلت الدخول، لكن لا يُسمح لك بفتح هذه الصفحة.</p>`+link))
}

// frontHome lists the projects the person may reach, and those that are protected or public.
func (s *Server) frontHome(w http.ResponseWriter, r *http.Request, email string) {
	s.frontHomePage(w, r, email, s.Directory(email))
}

// homeWords are the words of the front page, the desktop's where it has the same thing.
var homeWords = map[string]map[string]string{
	"ar": {"both": "مشاريع الـHub والمشاريع المحلية", "local": "محلي", "hlocal": "على جهازك، بتطبيق Configmagic", "get": "نزّل التطبيق", "then": "بعد تثبيت التطبيق:", "projects": "المشاريع", "here": "افتح Configmagic هنا", Public: "عامة", Protected: "المجموعة", Private: "خاصة", "h" + Public: "مشاريع على الـHub يستطيع أي شخص قراءتها", "h" + Protected: "مشاريع على الـHub مشتركة مع مجموعة من الأشخاص", "h" + Private: "مشاريع على الـHub لا يراها إلا من سُمّوا",
		"signin": "تسجيل الدخول إلى الـHub", "signout": "تسجيل الخروج", "app": "افتح في Configmagic", "access": "الوصول", "ask": "طلب الوصول", "new": "إنشاء مشروع", "none": "لا شيء بعد.", "kinds": "أنواع المشاريع",
		"reader": "قراءة", "contributor": "مساهمة", "administrator": "إدارة", "visitor": "ليس لك بعد"},
	"en": {"both": "Hub and Local Projects", "local": "Local", "hlocal": "On your own device, with the Configmagic app", "get": "Download the app", "then": "Once the app is installed:", "projects": "Projects", "here": "Open Configmagic here", Public: "Public", Protected: "Group", Private: "Private", "h" + Public: "Projects on the Hub anyone may read", "h" + Protected: "Projects on the Hub shared with a group of people", "h" + Private: "Projects on the Hub only named people may see",
		"signin": "Log in to Hub", "signout": "Sign out", "app": "Open in Configmagic", "access": "Access", "ask": "Ask for access", "new": "Create a project", "none": "None yet.", "kinds": "Kinds of project",
		"reader": "reader", "contributor": "contributor", "administrator": "administrator", "visitor": "not yet yours"},
	"fr": {"both": "Projets du Hub et locaux", "local": "Local", "hlocal": "Sur votre appareil, avec l’application Configmagic", "get": "Télécharger l’application", "then": "Une fois l’application installée :", "projects": "Projets", "here": "Ouvrir Configmagic ici", Public: "Public", Protected: "Groupe", Private: "Privés", "h" + Public: "Projets du Hub que tout le monde peut lire", "h" + Protected: "Projets du Hub partagés avec un groupe de personnes", "h" + Private: "Projets du Hub que seules les personnes nommées peuvent voir",
		"signin": "Se connecter au Hub", "signout": "Se déconnecter", "app": "Ouvrir dans Configmagic", "access": "Accès", "ask": "Demander l’accès", "new": "Créer un projet", "none": "Aucun pour l’instant.", "kinds": "Sortes de projets",
		"reader": "lecture", "contributor": "contribution", "administrator": "administration", "visitor": "pas encore à vous"},
	"ru": {"both": "Проекты на Hub и на устройстве", "local": "На устройстве", "hlocal": "На вашем устройстве, с приложением Configmagic", "get": "Скачать приложение", "then": "Когда приложение установлено:", "projects": "Проекты", "here": "Открыть Configmagic здесь", Public: "Публичные", Protected: "Группа", Private: "Личные", "h" + Public: "Проекты на Hub, которые может читать любой", "h" + Protected: "Проекты на Hub, доступные группе людей", "h" + Private: "Проекты на Hub, видимые только названным людям",
		"signin": "Войти в Hub", "signout": "Выйти", "app": "Открыть в Configmagic", "access": "Доступ", "ask": "Запросить доступ", "new": "Создать проект", "none": "Пока нет.", "kinds": "Виды проектов",
		"reader": "чтение", "contributor": "участник", "administrator": "администратор", "visitor": "пока не ваш"},
	"es": {"both": "Proyectos del Hub y locales", "local": "Local", "hlocal": "En su dispositivo, con la aplicación Configmagic", "get": "Descargar la aplicación", "then": "Una vez instalada la aplicación:", "projects": "Proyectos", "here": "Abrir Configmagic aquí", Public: "Público", Protected: "Grupo", Private: "Privado", "h" + Public: "Proyectos del Hub que cualquiera puede leer", "h" + Protected: "Proyectos del Hub compartidos con un grupo de personas", "h" + Private: "Proyectos del Hub que solo ven las personas designadas",
		"signin": "Iniciar sesión en el Hub", "signout": "Cerrar sesión", "app": "Abrir en Configmagic", "access": "Acceso", "ask": "Pedir acceso", "new": "Crear un proyecto", "none": "Ninguno todavía.", "kinds": "Clases de proyectos",
		"reader": "lectura", "contributor": "contribución", "administrator": "administración", "visitor": "aún no es suyo"},
}

const homeCSS = `<style>.tabs{display:flex;flex-wrap:wrap;gap:4px;border-bottom:2px solid var(--accent);margin-top:1rem}
.tabs a{display:inline-block;min-height:44px;padding:10px 18px;border:1px solid var(--line);border-bottom:0;border-radius:10px 10px 0 0;background:var(--card);color:var(--fg);text-decoration:none}
.tabs a[aria-current]{background:var(--accent);border-color:var(--accent);color:#fff}
a.big{display:inline-block;min-height:44px;padding:10px 20px;border-radius:8px;background:var(--accent);color:#fff;text-decoration:none}
.tabs a{--folder:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24'%3E%3Cpath d='M2 5a2 2 0 0 1 2-2h5l2.5 3H20a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2z'/%3E%3C/svg%3E")}
.tabs a[aria-current]{--folder:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24'%3E%3Cpath d='M2 5a2 2 0 0 1 2-2h5l2.5 3H19a2 2 0 0 1 2 2v1H6.5L3 19a2 2 0 0 1-1-2zM7.6 10.5H24l-3 9.1a2 2 0 0 1-1.9 1.4H4z'/%3E%3C/svg%3E")}
.tabs a::before{content:'';display:inline-block;width:22px;height:18px;margin-inline-end:8px;vertical-align:-3px;background:currentColor;-webkit-mask:var(--folder) center/contain no-repeat;mask:var(--folder) center/contain no-repeat}
.tabs+p+ul.list>li>b:first-child::before{content:'';display:inline-block;width:18px;height:22px;margin-inline-end:7px;vertical-align:-5px;background:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 20 24'%3E%3Cpath d='M2 1h11l5 5v17H2z' fill='%23fff' stroke='%232f3350' stroke-width='1.5'/%3E%3Cpath d='M6 11l2 2.5h4L14 11v6a4 4 0 0 1-8 0z' fill='%232f1f7a'/%3E%3Cpath d='M8.3 16h.1M11.7 16h.1' stroke='%23e8ff7a' stroke-width='1.6' stroke-linecap='round'/%3E%3C/svg%3E") center/contain no-repeat}
.tabs+p+ul.list>li>b:first-child::after{content:'.fossil';font-weight:400;opacity:.65}
ul.list li.pcard{position:relative}li.pcard:hover,li.pcard:focus-within{border-color:var(--accent)}li.pcard>b a{color:inherit;text-decoration:none}li.pcard>b a::after{content:'';position:absolute;inset:0;border-radius:10px}li.pcard>a,li.pcard .getapp a{position:relative;z-index:1;display:inline-block;padding:4px 0}
main>.portal{max-width:none;display:grid;gap:2rem;grid-template-columns:minmax(0,1fr)}.portal>div{min-width:0}
@media (min-width:60rem){main>.portal{grid-template-columns:minmax(0,3fr) minmax(0,2fr)}}</style>`

// frontHomePage writes the listing as the desktop's start screen has it: a tab for each kind
// of project (?tab=). email is empty for a visitor who is not signed in, who has no private
// tab, and a group tab only when a protected project is listed.
func (s *Server) frontHomePage(w http.ResponseWriter, r *http.Request, email string, list []DirectoryEntry) {
	lang := pagestyle.LangFor(w, r)
	var body string
	if !s.hub { // the server without the Hub's pages lists its projects here
		body = s.listing(lang, email, list, r.URL.Query().Get("tab"))
	} else {
		words := homeWords[lang]
		if words == nil {
			words = homeWords["en"]
		}
		// the projects first, as /hub/p/ lists them; the installed app has its tab,
		// and the Hub's own links are at the foot of the page
		if email == "" {
			body += `<p><a class="big" href="/?signin=1">` + words["signin"] + `</a></p>`
		}
		projects := s.yourProjects(r, lang, email, email != "", r.URL.Query().Get("tab"), "/hub/")
		// reaching a project comes first; what happened and what waits stands beside it where
		// the screen is wide enough, and after it where it is not
		if email != "" {
			body += `<div class="portal"><div id="cm-projects">` + projects + `</div><div>` + s.dashboard(r, lang, email, list) + `</div></div>`
		} else {
			body += projects
		}
		body += s.hubMenu("/hub/", email, lang)
	}
	body = homeCSS + body
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	page := pagestyle.PageFor(r, lang, hubTitle(s.cfg.Discovery.Name), body, pagestyle.Account{Email: email, SignIn: "/?signin=1"})
	if s.hub {
		page = s.hubHeading(page, r.Host, lang)
	}
	_, _ = w.Write([]byte(page))
}

// waysIn is what /hub/ and the website's front page offer this person. The projects
// themselves are listed on one page only, /hub/p/.
func (s *Server) waysIn(lang, email string) string {
	words := homeWords[lang]
	if words == nil {
		words = homeWords["en"]
	}
	var b strings.Builder
	at, label := "/hub/p/", words["projects"]
	if email == "" {
		b.WriteString(`<p><a class="big" href="/?signin=1">` + words["signin"] + `</a></p>`)
		at, label = "/hub/p/public/", words["h"+Public]
		b.WriteString(`<p><a href="` + at + `">` + label + `</a></p>`)
	} else {
		b.WriteString(`<p><a class="big" href="` + at + `">` + label + `</a></p>`)
	}
	if s.appSignIn() != "" {
		b.WriteString(`<p><a href="configmagic://connect?server=` + html.EscapeString(url.QueryEscape(s.cfg.PublicURL)) + `">` + words["app"] + `</a></p>`)
	}
	return b.String()
}

// listing is the front page of a server without the Hub's pages: a tab for each kind of project.
func (s *Server) listing(lang, email string, list []DirectoryEntry, asked string) string {
	words := homeWords[lang]
	if words == nil {
		words = homeWords["en"]
	}
	of, tabs, tab := byKind(email, list, asked)
	var b strings.Builder
	if email == "" {
		b.WriteString(`<p><a class="big" href="/?signin=1">` + words["signin"] + `</a></p>`)
	}
	if s.appSignIn() != "" {
		b.WriteString(`<p><a href="configmagic://connect?server=` + html.EscapeString(url.QueryEscape(s.cfg.PublicURL)) + `">` + words["app"] + `</a></p>`)
	}
	b.WriteString(kindTabs(words, tabs, tab, "/"))
	for _, p := range of[tab] {
		name := s.urlName(p.Name)
		b.WriteString(`<li><a href="` + s.fossilHref(name) + `">` + html.EscapeString(name) + `</a>`)
		if email != "" {
			b.WriteString(` <small>` + html.EscapeString(words[p.Role]) + `</small>`)
		}
		if p.Description != "" {
			b.WriteString(`<br><small>` + html.EscapeString(p.Description) + `</small>`)
		}
		b.WriteString(`</li>`)
	}
	if len(of[tab]) == 0 {
		b.WriteString(`<li>` + words["none"] + `</li>`)
	}
	b.WriteString(`</ul>`)
	if u := s.cfg.Discovery.RequestURL; u != "" && email != "" {
		b.WriteString(`<p><a href="` + html.EscapeString(u) + `">` + words["ask"] + `</a></p>`)
	}
	if u := s.newProjectURL(); u != "" {
		b.WriteString(`<p><a href="` + html.EscapeString(u) + `">` + words["new"] + `</a></p>`)
	}
	return b.String()
}

// byKind sorts the projects by who may read them: the tabs this person has, and the one shown.
func byKind(email string, list []DirectoryEntry, asked string) (map[string][]DirectoryEntry, []string, string) {
	of := map[string][]DirectoryEntry{}
	for _, p := range list {
		of[p.Visibility] = append(of[p.Visibility], p)
	}
	tabs := []string{Public}
	if email != "" || len(of[Protected]) > 0 {
		tabs = append(tabs, Protected)
	}
	if email != "" {
		tabs = append(tabs, Private)
	}
	// the tab asked for, else the first that holds something
	tab := ""
	for _, v := range tabs {
		if v == asked {
			tab = v
		}
	}
	for _, v := range tabs {
		if tab == "" && len(of[v]) > 0 {
			tab = v
		}
	}
	if tab == "" {
		tab = Public
	}

	return of, tabs, tab
}

const hubTabs = "/hub/p/"

// kindTabs is the row of tabs, and the line saying what the open one holds.
func kindTabs(words map[string]string, tabs []string, tab, at string) string {
	var b strings.Builder
	b.WriteString(`<nav class="tabs" aria-label="` + words["kinds"] + `">`)
	for _, v := range tabs {
		cur := ""
		if v == tab {
			cur = ` aria-current="page"`
		}
		href := at + "?tab=" + v
		if at == hubTabs { // in the list of projects each kind has an address of its own
			href = at + v + "/"
		}
		b.WriteString(`<a href="` + href + `"` + cur + `>` + words[v] + `</a>`)
	}
	b.WriteString(`</nav><p class="muted">` + words["h"+tab] + `</p><ul class="list">`)
	return b.String()
}

// fossilHref is the link to a project from a page of this server.
func (s *Server) fossilHref(name string) string {
	prefix := ""
	if s.hub {
		prefix = FossilPrefix
	}
	return prefix + "/" + html.EscapeString(name) + "/"
}

// scriptFor writes (when it differs) the one-line CGI script Fossil reads and returns its path.
func (s *Server) scriptFor(project, repo string) (string, error) {
	p := filepath.Join(s.cfg.StateDir, "cgi", strings.ReplaceAll(project, "/", "~")+".cgi")
	want := "repository: " + repo + "\n"
	if b, err := os.ReadFile(p); err == nil && string(b) == want {
		return p, nil
	}
	return p, os.WriteFile(p, []byte(want), 0o600)
}

// enableRemoteUser makes sure the repository believes REMOTE_USER (once per project and run).
func (s *Server) enableRemoteUser(project, repo string) error {
	f := s.front
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.enabled[project] {
		return nil
	}
	out, err := core.RunFossil(s.cfg.ReposDir, "sql", "--readonly", "-R", repo, "SELECT value FROM config WHERE name='remote_user_ok'")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "1" {
		writeMu.Lock()
		_, err := core.RunFossil(s.cfg.ReposDir, "sql", "-R", repo, "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('remote_user_ok','1',now())")
		writeMu.Unlock()
		if err != nil {
			return err
		}
		s.audit("front", project, "remote-user-enable", "")
	}
	f.enabled[project] = true
	return nil
}

func (s *Server) serveFossil(w http.ResponseWriter, r *http.Request, bin, project, email string) {
	root := "/" + s.urlName(project)
	if s.hub {
		root = FossilPrefix + root
	}
	s.serveFossilAt(w, r, bin, project, email, root)
}

// serveFossilAt is serveFossil for a project reached at root.
func (s *Server) serveFossilAt(w http.ResponseWriter, r *http.Request, bin, project, email, root string) {
	repo, err := s.repoFile(project)
	if err != nil {
		s.frontDenied(w, r, project)
		return
	}
	if err := s.enableRemoteUser(project, repo); err != nil {
		s.failed(project, "enable REMOTE_USER", err, "")
		http.Error(w, "The project cannot be opened right now.", http.StatusBadGateway)
		return
	}
	script, err := s.scriptFor(project, repo)
	if err != nil {
		s.failed(project, "write the Fossil script", err, "")
		http.Error(w, "The project cannot be opened right now.", http.StatusBadGateway)
		return
	}
	select {
	case s.front.sem <- struct{}{}:
		defer func() { <-s.front.sem }()
	default:
		w.Header().Set("Retry-After", "5")
		http.Error(w, "Busy, try again in a moment.", http.StatusServiceUnavailable)
		return
	}
	// what Fossil gets: not our credentials, nor the cookie of our own session
	r2 := r.Clone(r.Context())
	r2.Header.Del("Authorization")
	r2.Header.Del("Proxy-Authorization")
	r2.Header.Set("Cookie", withoutCookies(r.Header.Get("Cookie"), "cm_session", "__Host-cm_session", "cm_flow", "__Host-cm_local", "__Host-cm_local_key"))
	if r2.Header.Get("Cookie") == "" {
		r2.Header.Del("Cookie")
	}
	// the language by the same rule as the Hub's own pages: with no choice remembered, the browser's
	if c, err := r2.Cookie("lang"); err != nil || c.Value == "" {
		r2.AddCookie(&http.Cookie{Name: "lang", Value: pagestyle.Lang(r.Header.Get("Accept-Language"))})
	}
	// the console's link, for those who switched the beta on; a cookie, not a server variable,
	// which Fossil's getParameter would hand on to the next one asked
	r2.Header.Set("Cookie", withoutCookies(r2.Header.Get("Cookie"), "cm_shows_console"))
	if s.consoleWanted(r, project) {
		r2.AddCookie(&http.Cookie{Name: "cm_shows_console", Value: "1"})
	}
	env := []string{"HOME=" + s.cfg.StateDir}
	if email != "" {
		env = append(env, "REMOTE_USER="+email)
	}
	if s.cfg.FrontHTTPS {
		env = append(env, "HTTPS=on")
	}
	if p := s.hubProject(); p != "" && project == p {
		who, _ := s.identity(r)
		env = append(env, "CM_HUB=1", "CM_PROJECTS="+s.th1Projects(strings.ToLower(who)))
	}
	h := &cgi.Handler{Path: bin, Root: root, Args: []string{"cgi", script}, Dir: s.cfg.StateDir, Env: env}
	GuardSecrets(h).ServeHTTP(w, r2)
}

// withoutCookies removes the named cookies from a Cookie header value.
func withoutCookies(header string, names ...string) string {
	var keep []string
	for _, c := range strings.Split(header, ";") {
		c = strings.TrimSpace(c)
		name, _, _ := strings.Cut(c, "=")
		drop := false
		for _, n := range names {
			if name == n {
				drop = true
			}
		}
		if c != "" && !drop {
			keep = append(keep, c)
		}
	}
	return strings.Join(keep, "; ")
}

// newProjectURL is where a person asks for, or makes, a new project: the "new" page next to the
// request page (<request address>/nouveau). Empty when no request address is configured.
func (s *Server) newProjectURL() string {
	base := s.cfg.Discovery.RequestURL
	if s.hub {
		if base == "" || !s.mayCreateProjects() {
			return ""
		}
		return strings.TrimSuffix(strings.TrimRight(base, "/"), "/access") + "/new/"
	}
	u, err := url.Parse(base)
	if base == "" || err != nil || u.Host == "" {
		return ""
	}
	u.RawQuery, u.Fragment = "", ""
	u.Path = strings.TrimRight(u.Path, "/") + "/nouveau"
	return u.String()
}

// CheckinRight says whether this person may change a project's files, for the console: on its
// list, with a Fossil account there, and that account may check in. It gives the login commits
// are recorded under and the repository file. A global administrator needs an account too.
func (s *Server) CheckinRight(email, project string) (login, repo string, ok bool) {
	email = strings.ToLower(email)
	if email == "" || email == "nobody" || email == "anonymous" {
		return "", "", false
	}
	repo, err := s.repoFile(project)
	if err != nil || !s.mayReach(email, project) {
		return "", "", false
	}
	us, err := s.users(project)
	if err != nil {
		return "", "", false
	}
	caps := map[string]string{}
	for _, u := range us {
		caps[strings.ToLower(u.Login)] = u.Caps
		if strings.ToLower(u.Login) == email {
			login = u.Login
		}
	}
	if login == "" {
		return "", "", false
	}
	all := caps[email] + caps["nobody"] + caps["anonymous"]
	if strings.Contains(all, "u") {
		all += caps["reader"]
	}
	if strings.Contains(all, "v") {
		all += caps["developer"]
	}
	return login, repo, strings.ContainsAny(all, "ias")
}

// Projects names every project of the server.
func (s *Server) Projects() []string { return s.projects() }

// hubTitle is what a Hub calls its own pages: its name, followed by "Hub" when that is not said.
func hubTitle(name string) string {
	name = firstOr(name, "Configmagic")
	if strings.HasSuffix(strings.ToLower(name), "hub") {
		return name
	}
	return name + " Hub"
}
