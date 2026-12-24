package adminsrv

import (
	"bytes"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

// ConfigMagic Hub: every part of the server behind one address. The front door answers at the
// root (the list of projects, and Fossil itself at /<project>/), the administration site under
// /admin/ (one project: /admin/p/<project>) and "access" under /access/. One sign-in covers
// them all. The console is not part of it: it stays a service of its own.

// HubReserved are the names the hub answers itself: a project of the same name cannot be
// reached through it.
var HubReserved = []string{"admin", "access", "api", "auth", "logout"}

// Shadowed lists the projects the hub cannot serve because of their names.
func (s *Server) Shadowed() []string {
	var out []string
	for _, p := range s.projects() {
		if slices.Contains(HubReserved, firstSegment("/"+p)) {
			out = append(out, p)
		}
	}
	return out
}

// HubHandler serves the whole hub.
func (s *Server) HubHandler() (http.Handler, error) {
	s.hub = true
	front, err := s.FrontHandler()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	section := func(prefix string, inner http.Handler, isPage func(rest string) bool) {
		mux.Handle(prefix+"/", s.hubSection(prefix, inner, isPage))
		mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
			to := prefix + "/"
			if r.URL.RawQuery != "" {
				to += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, to, http.StatusMovedPermanently)
		})
	}
	admin := s.Handler()
	section("/admin", s.adminByName(admin), func(rest string) bool {
		return rest == "/" || (strings.HasPrefix(rest, "/p/") && projectPage(strings.TrimPrefix(rest, "/p")))
	})
	// the address the programs ask a new project at, with its name in "project"
	mux.HandleFunc("/access/nouveau", func(w http.ResponseWriter, r *http.Request) {
		to := "/access/new"
		if r.URL.RawQuery != "" {
			to += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, to, http.StatusFound)
	})
	section("/access", s.RequestHandler(), func(rest string) bool { return rest == "/" || (rest == "/new" && s.mayCreateProjects()) })
	mux.Handle("/", front)
	return mux, nil
}

// adminByName sends /admin/<project>, the address clients make by adding a project's name to
// the administration site's, to that project's page. It sees paths without /admin.
func (s *Server) adminByName(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.Trim(r.URL.Path, "/")
		if r.Method == http.MethodGet && name != "" && projectPage("/"+name) {
			if _, err := s.repoFile(s.fullName(name)); err == nil {
				http.Redirect(w, r, "/admin/p/"+(&url.URL{Path: name}).EscapedPath(), http.StatusFound)
				return
			}
		}
		inner.ServeHTTP(w, r)
	})
}

// hubSection serves one part under prefix. Its own handler sees paths without the prefix; its
// page is told where it is (<base>), and a visitor who is not signed in is sent to sign in and
// back to the address that was asked for.
func (s *Server) hubSection(prefix string, inner http.Handler, isPage func(string) bool) http.Handler {
	stripped := http.StripPrefix(prefix, inner)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !isPage(strings.TrimPrefix(r.URL.Path, prefix)) {
			stripped.ServeHTTP(w, r)
			return
		}
		if _, ok := s.identity(r); !ok {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = "/", ""
		if rest := strings.TrimPrefix(r.URL.Path, prefix); rest == "/new" {
			r2.URL.Path = rest
		}
		page := &buffered{header: http.Header{}, code: http.StatusOK}
		inner.ServeHTTP(page, r2)
		for k, v := range page.header {
			w.Header()[k] = v
		}
		w.Header().Del("Content-Length")
		w.WriteHeader(page.code)
		_, _ = w.Write(bytes.Replace(page.body.Bytes(), []byte(`<base href="/">`), []byte(`<base href="`+html.EscapeString(prefix)+`/">`), 1))
	})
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
