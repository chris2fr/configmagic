package adminsrv

// /www/ made from a project: a Hub Admin names one project, and its committed Markdown files and
// images are the website, always as they are on trunk. Nothing of the project is run: raw HTML
// and unsafe links are left out, and only pages and ordinary images are served. Since the pages
// carry the hub's own address, the project is used only while nobody but Hub Admins may change
// its files.
//
//	index.md            the home page of a folder
//	menu.md             a list of links, shown on every page (without it, the home page alone)
//	en/ fr/ es/         languages, at /www/en/…; a page missing in one is read in en/

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

const (
	sitePageLimit  = 400 << 10
	siteImageLimit = 5 << 20
)

var siteLangs = []string{"en", "fr", "es"}

var siteImages = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".avif": "image/avif", ".ico": "image/x-icon", ".svg": "image/svg+xml",
}

var siteMarkdown = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithAutoHeadingID()))

// siteCache is what has been read of the project's trunk; stamp tells when the repository
// changed. Its maps and reader are not changed once it is shared, but for data, under mu.
type siteCache struct {
	stamp  string
	reader *repoReader
	files  map[string]bool
	mu     sync.Mutex
	data   map[string][]byte
}

// read gives a committed file, asking Fossil only the first time: these pages are public.
func (c *siteCache) read(name string, limit int) ([]byte, error) {
	if !c.files[name] {
		return nil, errNotFound
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	b, ok := c.data[name]
	if !ok {
		var err error
		if b, err = siteRead(c.reader, name, limit); err != nil {
			return nil, err
		}
		c.data[name] = b
	}
	return b, nil
}

func (s *Server) siteProjectFile() string {
	if s.cfg.EmailsDir == "" {
		return ""
	}
	return filepath.Join(s.cfg.EmailsDir, ".site-project")
}

// siteProjectName is the project /www/ is made from; "" when there is none.
func (s *Server) siteProjectName() string {
	if f := s.siteProjectFile(); f != "" {
		if b, err := os.ReadFile(f); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}

// siteWriters are the accounts that may change the project's files and are no Hub Admin's.
// The key account is left out: keys are issued by the project's administrators.
func (s *Server) siteWriters(project string) ([]string, error) {
	us, err := s.users(project)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, u := range us {
		login := strings.ToLower(u.Login)
		switch login {
		case "developer", "reader", keyWriter: // Fossil's categories, not people
			continue
		}
		if strings.ContainsAny(u.Caps, "asiv") && !s.isGlobalAdmin(login) {
			out = append(out, u.Login)
		}
	}
	return out, nil
}

// siteFiles lists what is committed on trunk, read again only when the repository has changed.
func (s *Server) siteFiles(project string) (*siteCache, error) {
	file, err := s.repoFile(project)
	if err != nil {
		return nil, err
	}
	stamp := project
	for _, f := range []string{file, file + "-wal"} {
		if st, err := os.Stat(f); err == nil {
			stamp += fmt.Sprintf(" %d %d", st.Size(), st.ModTime().UnixNano())
		}
	}
	s.mu.Lock()
	c := s.site
	s.mu.Unlock()
	if c != nil && c.stamp == stamp {
		return c, nil
	}
	r, err := s.reader(project)
	if err != nil {
		return nil, err
	}
	list, err := r.files("trunk")
	if err != nil {
		return nil, err
	}
	c = &siteCache{stamp: stamp, reader: r, files: map[string]bool{}, data: map[string][]byte{}}
	for _, f := range list {
		c.files[f] = true
	}
	s.mu.Lock()
	s.site = c
	s.mu.Unlock()
	return c, nil
}

func siteRead(r *repoReader, name string, limit int) ([]byte, error) {
	id, err := r.fileID("trunk", name)
	if err != nil {
		return nil, err
	}
	var size []int
	if err := r.rows("SELECT json_quote(length(content("+sqlText(id)+"))) AS j", &size); err != nil || len(size) == 0 {
		return nil, errors.New("unexpected answer from Fossil")
	}
	if size[0] > limit {
		return nil, errTooBig
	}
	dir, err := os.MkdirTemp("", "configmagic-site-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "file")
	if _, err := core.RunFossil(r.dir, "artifact", id, out, "-R", r.file); err != nil {
		return nil, err
	}
	return os.ReadFile(out)
}

// renderSite turns Markdown into HTML. base, when given, is put before relative links (the
// menu is shown at every depth). The first heading, when it opens the page, is the title.
func renderSite(src []byte, base string, takeTitle bool) (title, body string, err error) {
	doc := siteMarkdown.Parser().Parse(text.NewReader(src))
	if h, ok := doc.FirstChild().(*ast.Heading); ok && takeTitle && h.Level == 1 {
		var b strings.Builder
		_ = ast.Walk(h, func(n ast.Node, in bool) (ast.WalkStatus, error) {
			if t, ok := n.(*ast.Text); ok && in {
				b.Write(t.Segment.Value(src))
			}
			return ast.WalkContinue, nil
		})
		title = b.String()
		doc.RemoveChild(doc, h)
	}
	if base != "" {
		_ = ast.Walk(doc, func(n ast.Node, in bool) (ast.WalkStatus, error) {
			if l, ok := n.(*ast.Link); ok && in {
				if u, err := url.Parse(string(l.Destination)); err == nil && u.Scheme == "" && u.Host == "" && u.Path != "" && !strings.HasPrefix(u.Path, "/") {
					l.Destination = []byte(base + string(l.Destination))
				}
			}
			return ast.WalkContinue, nil
		})
	}
	var out bytes.Buffer
	if err := siteMarkdown.Renderer().Render(&out, src, doc); err != nil {
		return "", "", err
	}
	return title, out.String(), nil
}

const siteStyle = `<style>main>*{max-width:48rem}.site-menu ul{display:flex;flex-wrap:wrap;gap:.25rem 1rem;list-style:none;padding:0;margin:0}.site-menu{border-bottom:1px solid var(--line);padding-bottom:.6rem;margin-bottom:1rem}.site-langs{float:right}.site-page img{max-width:100%;height:auto}.site-page pre{overflow-x:auto;background:var(--card);border:1px solid var(--line);border-radius:8px;padding:.6rem}.site-page table{border-collapse:collapse;display:block;overflow-x:auto}.site-page th,.site-page td{border:1px solid var(--line);padding:.3rem .6rem;text-align:start}@media print{.cm-bar,.site-menu,.site-langs{display:none!important}}</style>`

// wwwRoot serves /www/: the site project when one is chosen and fit to be used, else the built
// folder (--www-dir), else nothing. It sees the whole path.
func (s *Server) wwwRoot() http.Handler {
	var built http.Handler = http.NotFoundHandler()
	if s.cfg.WWWDir != "" {
		built = wwwHandler(s.cfg.WWWDir)
	}
	built = http.StripPrefix("/www", built)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		project := s.siteProjectName()
		if project == "" {
			built.ServeHTTP(w, r)
			return
		}
		writers, err := s.siteWriters(project)
		if err != nil || len(writers) > 0 {
			log.Printf("hub: /www/ does not use %s: %d account(s) that are no Hub Admin's may change it %v", project, len(writers), err)
			built.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Read only.", http.StatusMethodNotAllowed)
			return
		}
		c, err := s.siteFiles(project)
		if err != nil {
			s.failed(project, "read the site project", err, "")
			http.Error(w, "The website could not be read.", http.StatusBadGateway)
			return
		}
		s.sitePage(w, r, project, c)
	})
}

func (s *Server) sitePage(w http.ResponseWriter, r *http.Request, project string, c *siteCache) {
	files := c.files
	rest := strings.TrimPrefix(path.Clean("/"+strings.TrimPrefix(r.URL.Path, "/www/")), "/")
	folder := rest == "" || strings.HasSuffix(r.URL.Path, "/")

	var langs []string
	for _, l := range siteLangs {
		for f := range files {
			if strings.HasPrefix(f, l+"/") {
				langs = append(langs, l)
				break
			}
		}
	}
	lang := ""
	if first, after, _ := strings.Cut(rest, "/"); slices.Contains(langs, first) {
		lang, rest = first, after
		if rest == "" && !strings.HasSuffix(r.URL.Path, "/") {
			http.Redirect(w, r, "/www/"+lang+"/", http.StatusMovedPermanently)
			return
		}
		folder = folder || rest == ""
	}
	if lang == "" && rest == "" && len(langs) > 0 {
		pick := pagestyle.LangFor(w, r)
		if !slices.Contains(langs, pick) {
			pick = langs[0]
		}
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, "/www/"+pick+"/", http.StatusFound)
		return
	}
	// find looks in the language, then in English, then (without a language) at the top
	find := func(name string) string {
		tries := []string{name}
		if lang != "" {
			tries = []string{lang + "/" + name, "en/" + name}
		}
		for _, t := range tries {
			if files[t] {
				return t
			}
		}
		return ""
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	if kind := siteImages[strings.ToLower(path.Ext(rest))]; kind != "" && !folder {
		at := find(rest)
		if at == "" && files[rest] { // images shared by all languages
			at = rest
		}
		b, err := c.read(at, siteImageLimit)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
		w.Header().Set("Cache-Control", "public, max-age=60")
		_, _ = w.Write(b)
		return
	}

	name := rest
	switch {
	case folder:
		name = path.Join(rest, "index.md")
	case !strings.HasSuffix(name, ".md"):
		name += ".md"
	}
	at := find(name)
	if at == "" && !folder && find(path.Join(rest, "index.md")) != "" {
		http.Redirect(w, r, (&url.URL{Path: r.URL.Path + "/"}).EscapedPath(), http.StatusMovedPermanently)
		return
	}
	shown := lang
	if shown == "" {
		shown = pagestyle.LangFor(w, r)
	}
	base := "/www/"
	if lang != "" {
		base += lang + "/"
	}

	code, title, body := http.StatusOK, "", ""
	src, err := []byte(nil), errNotFound
	if at != "" {
		src, err = c.read(at, sitePageLimit)
	}
	if err == nil {
		title, body, err = renderSite(src, "", true)
	}
	if err != nil {
		code, title = http.StatusNotFound, "404"
		body = `<p>` + map[string]string{"en": "There is no such page.", "fr": "Cette page n’existe pas.", "es": "Esta página no existe.", "ru": "Такой страницы нет."}[shown] + `</p>`
	}
	if title == "" {
		title = s.urlName(project)
	}

	menu := `<ul><li><a href="` + base + `">` + map[string]string{"en": "Home", "fr": "Accueil", "es": "Inicio", "ru": "Главная"}[shown] + `</a></li></ul>`
	if m := find("menu.md"); m != "" || files["menu.md"] {
		if m == "" {
			m = "menu.md"
		}
		if b, err := c.read(m, sitePageLimit); err == nil {
			if _, out, err := renderSite(b, base, false); err == nil {
				menu = out
			}
		}
	}
	others := ""
	if lang != "" && len(langs) > 1 {
		others = `<span class="site-langs">`
		for _, l := range langs {
			if l == lang {
				others += ` <b>` + strings.ToUpper(l) + `</b>`
				continue
			}
			to := "/www/" + l + "/" + rest
			if folder && rest != "" {
				to += "/"
			}
			others += ` <a hreflang="` + l + `" href="` + html.EscapeString((&url.URL{Path: to}).EscapedPath()) + `">` + strings.ToUpper(l) + `</a>`
		}
		others += `</span>`
	}

	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(pagestyle.Page(r.Host, r.URL.Path, shown, title, siteStyle+others+`<nav class="site-menu">`+menu+`</nav><article class="site-page">`+body+`</article>`)))
}

// siteRoutes are Hub Admin's setting: which project /www/ is made from.
func (s *Server) siteRoutes(mux *http.ServeMux, who func(http.ResponseWriter, *http.Request) (string, bool)) {
	mux.HandleFunc("/api/www", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := who(w, r)
		if !ok {
			return
		}
		fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
		if r.Method == http.MethodPost {
			var c struct {
				Project string `json:"project"`
			}
			if r.Header.Get("X-Requested-With") != "configmagic" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&c) != nil {
				fail(http.StatusBadRequest, "bad request")
				return
			}
			if s.siteProjectFile() == "" || !s.hub {
				fail(http.StatusConflict, "this server has no folder to keep the setting in")
				return
			}
			full := ""
			if c.Project != "" {
				full = s.fullName(c.Project)
				if _, err := s.repoFile(full); err != nil {
					fail(http.StatusNotFound, "unknown project")
					return
				}
				writers, err := s.siteWriters(full)
				if err != nil {
					s.failed(full, "read the accounts", err, "")
					fail(http.StatusBadGateway, "could not read the project’s accounts")
					return
				}
				if len(writers) > 0 {
					fail(http.StatusConflict, "only Hub Admins may change the website’s project; take the rights of these accounts away first: "+strings.Join(writers, ", "))
					return
				}
			}
			writeMu.Lock()
			err := os.WriteFile(s.siteProjectFile(), []byte(full+"\n"), 0o640)
			writeMu.Unlock()
			if err != nil {
				s.failed("", "save the site project", err, "")
				fail(http.StatusInternalServerError, "could not save the setting (details in the server log)")
				return
			}
			s.audit(actor, full, "site-project", c.Project)
		}
		chosen, writers := s.siteProjectName(), []string{}
		if chosen != "" {
			if list, err := s.siteWriters(chosen); err == nil {
				writers = list
			}
		}
		names := []string{}
		for _, p := range s.projects() {
			names = append(names, s.urlName(p))
		}
		name := ""
		if chosen != "" {
			name = s.urlName(chosen)
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": name, "projects": names, "writers": writers, "editable": s.hub && s.siteProjectFile() != ""})
	})
}
