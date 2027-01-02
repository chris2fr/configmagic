package adminsrv

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

// The hub's addresses: a project's name is never at the top level.
//
//	/www/ the website          /hub/ the front page        /f/<name> the Fossil project
//	/p/<name> the app        /p/<name>/admin/ its accounts  /hub/admin/ Configmagic itself
//	/admin/ the way in to the administrations
//	/console/  /api/  /auth/  /.well-known/
//
// Earlier addresses go on working: the apps use those under /admin/.

// adminOwn are the words under /admin/ that are pages of the hub, not projects.
var adminOwn = map[string]bool{"p": true, "api": true, "connect": true, "permissions": true, "access": true, "app": true}

// adminProject says whether /admin/<name> is the page of a project.
func (s *Server) adminProject(name string) bool {
	if name == "" || adminOwn[firstSegment("/"+name)] && !s.isProject(name) || adminOwn[name] || !projectPage("/"+name) {
		return false
	}
	_, err := s.repoFile(s.fullName(name))
	return err == nil
}

// adminPath is where a project's accounts and rights are administered (Project Admin).
func (s *Server) adminPath(name string) string {
	return "/p/" + (&url.URL{Path: name}).EscapedPath() + "/admin/"
}

// appOrAdmin serves /p/<name>/admin/, the administration of one project, and leaves the
// rest of /p/ to the app. admin is the handler of /admin/, whose page and API it is.
func (s *Server) appOrAdmin(admin, console http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/p/"), "/")
		if n, v := strings.CutSuffix(path, "/mcp"); v && !s.isProject(path) && projectPage("/"+n) && s.isProject(n) {
			s.serveMCP(w, r, n)
			return
		}
		if n, v := strings.CutSuffix(path, "/console"); v && console != nil && !s.isProject(path) && projectPage("/"+n) && s.isProject(n) {
			s.consolePage(console, s.fullName(n))(w, r)
			return
		}
		if i := strings.LastIndex(path, "/console/"); i > 0 && console != nil && !s.isProject(path) {
			n := path[:i]
			if at, v := consoleView(path[i+len("/console/"):]); v && projectPage("/"+n) && s.isProject(n) {
				forward(w, r, FossilPrefix+"/"+(&url.URL{Path: n}).EscapedPath()+at)
				return
			}
		}
		name, ok := strings.CutSuffix(path, "/admin")
		// downloads are content, handled in the project itself
		if n, v := strings.CutSuffix(path, "/admin/downloads"); v && !s.isProject(path) && projectPage("/"+n) {
			forward(w, r, "/p/"+(&url.URL{Path: n}).EscapedPath()+"/uv")
			return
		}
		for _, view := range []string{"users", "access", "general"} {
			if n, v := strings.CutSuffix(path, "/admin/"+view); v {
				name, ok = n, true
			}
		}
		if !ok || !projectPage("/"+name) || s.isProject(path) { // a project may end in "admin"
			s.appPage(w, r)
			return
		}
		email, signed := s.identity(r)
		if !signed {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		// the same answer for a project that is not there as for one that is not theirs
		if !s.isProject(name) || !s.MayAdminister(email, s.fullName(name)) {
			http.Redirect(w, r, "/hub/p/access/?project="+url.QueryEscape(name), http.StatusFound)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = "/", ""
		page := &buffered{header: http.Header{}, code: http.StatusOK}
		admin.ServeHTTP(page, r2)
		page.send(w, "/admin/")
	}
}

func (s *Server) isProject(name string) bool {
	_, err := s.repoFile(s.fullName(name))
	return err == nil
}

// browses says whether a person's browser is asking for a page: programs keep the old answers.
func browses(r *http.Request) bool {
	_, _, basic := r.BasicAuth()
	_, key := accessKey(r)
	return !basic && !key && (r.Method == http.MethodGet || r.Method == http.MethodHead) && strings.Contains(r.Header.Get("Accept"), "text/html")
}

func forward(w http.ResponseWriter, r *http.Request, at string) {
	if r.URL.RawQuery != "" {
		at += "?" + r.URL.RawQuery
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, at, http.StatusFound)
}

// earlierAdmin sends a browser from the earlier pages of /admin/ to where they are now.
func (s *Server) earlierAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if browses(r) {
			name := strings.TrimPrefix(r.URL.Path, "/admin/")
			name = strings.Trim(strings.TrimPrefix(name, "p/"), "/")
			if !strings.HasSuffix(name, "/permissions") && s.adminProject(name) {
				forward(w, r, s.adminPath(name))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// hubRoot is /: a person signed in goes to their projects, a visitor to the website.
func (s *Server) hubRoot(front http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" && browses(r) {
			at := "/hub/"
			// the Hub's own website has the projects on its front page, so it serves those signed in too
			_, signed := s.identity(r)
			if r.URL.Query().Get("tab") == "" && (signed && s.hasSiteProject() || !signed && s.hasWebsite() && r.URL.Query().Get("signin") == "") {
				at = "/www/"
			}
			forward(w, r, at)
			return
		}
		front.ServeHTTP(w, r)
	})
}

// llmsText tells a program that reads for someone what this is and where to look.
func (s *Server) llmsText(w http.ResponseWriter, _ *http.Request) {
	at := s.cfg.PublicURL
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(`# Configmagic Hub

> Shareable notebooks for projects. Each project is one Fossil-SCM file its people own: wiki, tickets, forum, chat, files and their history. Notebooks say where secrets are kept, never the secrets.

- What this hub offers, as JSON: ` + at + `/.well-known/configmagic
- Projects anyone may read, as JSON: ` + at + `/api/public
- A project: ` + at + `/f/<name> (Fossil's own pages; also what fossil clone takes)
- Documentation: https://www.configmagic.com/en/start/agents/

Anything that is not public needs an access key: a person issues one for a single project and gives it to you.
Read what you were asked to read. Change something only when that person asked for the change.
`))
}
