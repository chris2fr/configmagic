package adminsrv

import (
	"bytes"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

// The console works on one project at a time, so its page is under it: /app/<id>/console,
// and /hub/console for the Hub's own. Its API stays at /console/api/.

func (s *Server) consolePath(name string) string {
	if name == s.hubProject() {
		return "/hub/console"
	}
	return "/app/" + (&url.URL{Path: name}).EscapedPath() + "/console"
}

// consolePage serves the console's page for one project, to somebody signed in; what they
// may do there is decided by the console's API, as before.
func (s *Server) consolePage(console http.Handler, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, signed := s.identity(r); !signed {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = "/", ""
		page := &buffered{header: http.Header{}, code: http.StatusOK}
		console.ServeHTTP(page, r2)
		if page.code == http.StatusOK {
			// the page reads here which project it is for
			doc := bytes.Replace(page.body.Bytes(), []byte("<head>"), []byte(`<head><meta name="cm-project" content="`+html.EscapeString(name)+`">`), 1)
			page.body = *bytes.NewBuffer(doc)
		}
		page.send(w, "/console/")
	}
}

// earlierConsole sends a browser from /console/<id> to the page under the project, and from
// /console/, which belonged to none, to the projects.
func (s *Server) earlierConsole(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			name := strings.Trim(strings.TrimPrefix(r.URL.Path, "/console/"), "/")
			if name == "" {
				forward(w, r, "/hub/app/")
				return
			}
			if projectPage("/"+name) && s.isProject(name) {
				forward(w, r, s.consolePath(name))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// consoleView is Fossil's page for one of the console's views: the console links to them,
// and /app/<id>/console/<view> leads there.
func consoleView(view string) (string, bool) {
	page, ok := hubPages[view]
	return page, ok && view != "chat"
}

// hubConsole is /hub/console/ and /hub/console/<view>.
func (s *Server) hubConsole(console http.Handler) http.HandlerFunc {
	page := s.consolePage(console, s.hubProject())
	return func(w http.ResponseWriter, r *http.Request) {
		view := strings.Trim(strings.TrimPrefix(r.URL.Path, "/hub/console/"), "/")
		if view == "" {
			page(w, r)
			return
		}
		if at, ok := consoleView(view); ok {
			forward(w, r, HubUI+at)
			return
		}
		s.notFound(w, r)
	}
}
