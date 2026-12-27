package adminsrv

// The hub's /hub/public/ and /www/: what anyone may read without signing in.

import (
	"bytes"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// PublicPrefix is where the hub shows the published projects, read only. earlierPublic is
// where it did: programs that know it, a clone among them, are still answered there.
const (
	PublicPrefix  = "/hub/public"
	earlierPublic = "/public"
)

// publicRefused are Fossil's pages that sign in or administer: none has a place here.
var publicRefused = regexp.MustCompile(`/(login|logout|register|forgot|resetpw|reqpwreset|ckout|setup[a-z_]*|admin_[a-z_]*|user_[a-z_]*|sqlr?|test[a-z_-]*)$`)

// published says whether somebody decided everyone may read the project: "nobody" holds
// exactly the read rights and "anonymous" none. Plain Fossil's defaults do not count.
func (s *Server) published(project string) bool {
	us, err := s.users(project)
	if err != nil {
		return false
	}
	nobody := false
	for _, u := range us {
		switch u.Login {
		case "nobody":
			nobody = u.Caps == publicCaps || u.Caps == oldPublicCaps
		case "anonymous":
			if u.Caps != "" {
				return false
			}
		}
	}
	return nobody
}

// publicHandler serves PublicPrefix or earlierPublic, given as at: the list, and Fossil as
// "nobody" for each published project, whoever asks. It sees the whole path.
func (s *Server) publicHandler(bin, at string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodPost {
			http.Error(w, "Read only.", http.StatusMethodNotAllowed)
			return
		}
		rest := strings.TrimPrefix(r.URL.Path, at)
		if rest == "/" {
			s.publicPage(w, r)
			return
		}
		project := s.projectOfPath(FossilPrefix + rest)
		if project == "" || !s.published(project) {
			http.NotFound(w, r) // the same for a project that is private and one that is not there
			return
		}
		if publicRefused.MatchString(path.Clean(rest)) {
			http.Error(w, "Read only.", http.StatusForbidden)
			return
		}
		r2 := r.Clone(r.Context())
		r2.Header.Del("Cookie")
		s.serveFossilAt(w, r2, bin, project, "", at+"/"+s.urlName(project))
	})
}

func (s *Server) publicPage(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	b.WriteString(`<p class="muted">Read only, without signing in. / Lecture seule, sans connexion. / Только чтение, без входа. / Solo lectura, sin iniciar sesión.</p><ul class="list">`)
	n := 0
	for _, p := range s.projects() {
		if p == s.hubProject() || !s.published(p) {
			continue
		}
		n++
		name := s.urlName(p)
		href := (&url.URL{Path: name}).EscapedPath()
		b.WriteString(`<li><a href="` + PublicPrefix + "/" + href + `/">` + html.EscapeString(name) + `</a> <small><a href="` + FossilPrefix + "/" + href + `/">sign in to write / se connecter pour écrire / войти, чтобы писать / iniciar sesión para escribir</a></small></li>`)
	}
	if n == 0 {
		b.WriteString(`<li>No public project yet. / Aucun projet public pour l’instant. / Публичных проектов пока нет. / Todavía no hay proyectos públicos. / لا توجد مشاريع عامة بعد.</li>`)
	}
	b.WriteString(`</ul>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	email, _ := s.identity(r)
	_, _ = w.Write([]byte(pagestyle.PageFor(r, pagestyle.LangFor(w, r), "Public", b.String(), pagestyle.Account{Email: email, SignIn: "/?signin=1"})))
}

// wwwHandler serves a built static site: files only, no folder listings, its own 404 page.
// It sees paths without /www.
func wwwHandler(dir string) http.Handler {
	site := os.DirFS(dir)
	files := http.FileServerFS(site)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Read only.", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "."
		}
		st, err := fs.Stat(site, name)
		if err == nil && st.IsDir() {
			_, err = fs.Stat(site, path.Join(name, "index.html"))
		}
		if err != nil {
			if page, e := fs.ReadFile(site, "404.html"); e == nil {
				// it is shown at any depth, so it names its files from the root of the site's host
				for _, lang := range []string{"en", "fr"} {
					page = bytes.ReplaceAll(page, []byte(`="/`+lang+`/`), []byte(`="/www/`+lang+`/`))
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(page)
				return
			}
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})
}
