package adminsrv

// /www/ is made from the Hub's own project (hubproject.go): its committed Markdown files and
// images, in src/hub/www/ or at the top, are the website (sitecompile.go), always as they are on trunk, once there is a README.md or an
// index.md. Nothing of the project is run: raw HTML and unsafe links are left out, and only
// pages and ordinary images are served. Since the pages carry the hub's own address, the
// project is used only while nobody but Hub Admins may change its files. What the project does
// not have is looked for in the built folder (--www-dir), so its files keep their addresses.
//
//	README.md, index.md  the home page of a folder (index.md first)
//	menu.md              a list of links, shown on every page
//	en/ fr/ es/          languages, at /www/en/…; a page missing in one is read in en/

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"html/template"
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
	stamp     string
	reader    *repoReader
	root      string          // the folder the pages are written in: "src/hub/www/" or ""
	files     map[string]bool // the site's files, named from root
	all       map[string]bool // everything on trunk
	pages     map[string]sitePaged
	templates map[string]*template.Template
	problems  []string // what the compilation found wrong
	mu        sync.Mutex
	data      map[string][]byte
}

// read gives a committed file, asking Fossil only the first time: these pages are public.
func (c *siteCache) read(name string, limit int) ([]byte, error) {
	if !c.files[name] {
		return nil, errNotFound
	}
	return c.readFile(c.root+name, limit)
}

// readFile is read for a file named from the top of the project.
func (c *siteCache) readFile(name string, limit int) ([]byte, error) {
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

// siteHome is the page of a folder that the project has: index.md, else README.md; "" if none.
func siteHome(files map[string]bool, folder string) string {
	for _, n := range []string{"index.md", "index.tmpl", "README.md"} {
		if files[path.Join(folder, n)] {
			return path.Join(folder, n)
		}
	}
	return ""
}

// siteState is what /www/ is made from: nil when the Hub's project is not used, with the
// accounts that keep it from being used.
func (s *Server) siteState() (c *siteCache, writers []string, err error) {
	project := s.hubProject()
	if project == "" {
		return nil, nil, nil
	}
	if writers, err = s.siteWriters(project); err != nil || len(writers) > 0 {
		return nil, writers, err
	}
	if c, err = s.siteFiles(project); err != nil {
		return nil, nil, err
	}
	for _, folder := range append([]string{""}, siteLangs...) {
		if siteHome(c.files, folder) != "" {
			return c, nil, nil
		}
	}
	return nil, nil, nil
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
	c = &siteCache{stamp: stamp, reader: r, all: map[string]bool{}, data: map[string][]byte{}}
	for _, f := range list {
		c.all[f] = true
	}
	c.root, c.files = sourceOf(c.all)
	c.compile()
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

// wwwRoot serves /www/: the Hub's project when it has a page and may be used, else the built
// folder (--www-dir), else nothing. It sees the whole path.
func (s *Server) wwwRoot() http.Handler {
	var built http.Handler
	if s.cfg.WWWDir != "" {
		built = http.StripPrefix("/www", wwwHandler(s.cfg.WWWDir))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, writers, err := s.siteState()
		if err != nil || len(writers) > 0 {
			log.Printf("hub: /www/ does not use the Hub's project: %d account(s) that are no Hub Admin's may change it (%v)", len(writers), err)
		}
		switch {
		case c == nil && built != nil:
			built.ServeHTTP(w, r)
		case c == nil:
			http.NotFound(w, r)
		case r.Method != http.MethodGet && r.Method != http.MethodHead:
			http.Error(w, "Read only.", http.StatusMethodNotAllowed)
		default:
			s.sitePage(w, r, c, built)
		}
	})
}

// inBuilt says whether the built folder has what is asked for.
func (s *Server) inBuilt(rest string) bool {
	if s.cfg.WWWDir == "" {
		return false
	}
	name := strings.TrimPrefix(path.Clean("/"+rest), "/")
	st, err := os.Stat(filepath.Join(s.cfg.WWWDir, filepath.FromSlash(name)))
	return name != "" && err == nil && (!st.IsDir() || fileExists(filepath.Join(s.cfg.WWWDir, filepath.FromSlash(name), "index.html")))
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func (s *Server) sitePage(w http.ResponseWriter, r *http.Request, c *siteCache, built http.Handler) {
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
			if built != nil {
				built.ServeHTTP(w, r)
				return
			}
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
		w.Header().Set("Cache-Control", "public, max-age=60")
		_, _ = w.Write(b)
		return
	}

	home := func(dir string) string {
		for _, n := range []string{"index.md", "index.tmpl"} {
			if at := find(path.Join(dir, n)); at != "" {
				return at
			}
		}
		return find(path.Join(dir, "README.md"))
	}
	name := rest
	if !folder && !strings.HasSuffix(name, ".md") {
		name += ".md"
	}
	at := ""
	if folder {
		at = home(rest)
	} else {
		if at = find(name); at == "" {
			at = find(strings.TrimSuffix(name, ".md") + ".tmpl")
		}
	}
	if at == "" && !folder && home(rest) != "" {
		http.Redirect(w, r, (&url.URL{Path: r.URL.Path + "/"}).EscapedPath(), http.StatusMovedPermanently)
		return
	}
	// what the project does not have keeps its address in the built folder (install.sh, …)
	if at == "" && built != nil {
		full := rest
		if lang != "" {
			full = path.Join(lang, rest)
		}
		if s.inBuilt(full) {
			built.ServeHTTP(w, r)
			return
		}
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
	email, _ := s.identity(r)
	var list []DirectoryEntry
	t := c.templates[at]
	if t != nil || folder && rest == "" {
		list = s.Directory(email)
	}
	found := false
	if page, ok := c.pages[at]; ok && at != "" {
		title, body, found = page.title, page.body, true
	} else if t != nil {
		data := siteData{Lang: shown, Email: email}
		for _, p := range list {
			data.Projects = append(data.Projects, pageProject{s.urlName(p.Name), p.Description, p.Visibility, p.Role, s.fossilHref(s.urlName(p.Name))})
		}
		var err error
		if title, body, err = execute(t, data); err != nil {
			log.Printf("hub: /www/: %s: %v", at, err)
		} else {
			found = true
		}
	}
	if !found {
		code, title = http.StatusNotFound, "404"
		body = `<p>` + map[string]string{"en": "There is no such page.", "fr": "Cette page n’existe pas.", "es": "Esta página no existe.", "ru": "Такой страницы нет."}[shown] + `</p>`
	}
	if title == "" {
		title = "ConfigMagic Hub"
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

	own := ""
	if c.all[staticFile(c.all, "site.css")] {
		own = `<link rel="stylesheet" href="/static/site.css">`
	}
	// the front page is also the Hub's: the projects this person may see. A template has them
	// itself (.Projects) and lays them out its own way.
	hub := ""
	if folder && rest == "" && code == http.StatusOK && t == nil {
		hub = homeCSS + s.hubListing(shown, email, list, r.URL.Query().Get("tab"), base)
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	if email != "" {
		h.Set("Cache-Control", "no-store") // it names this person's projects
	}
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline' 'self'; font-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(pagestyle.PageFor(r, shown, title, siteStyle+own+s.hubMenu("/www/", email, shown)+others+`<nav class="site-menu">`+menu+`</nav><article class="site-page">`+body+`</article>`+hub, pagestyle.Account{Email: email, SignIn: "/?signin=1"})))
}

// hasWebsite says whether /www/ has something to show.
func (s *Server) hasWebsite() bool {
	if s.cfg.WWWDir != "" {
		return true
	}
	c, _, _ := s.siteState()
	return c != nil
}

// hasSiteProject says whether /www/ is made from the Hub's project.
func (s *Server) hasSiteProject() bool {
	c, _, _ := s.siteState()
	return c != nil
}

// siteRoutes tell Hub Admin what /www/ is made from, and why it might not be.
func (s *Server) siteRoutes(mux *http.ServeMux, who func(http.ResponseWriter, *http.Request) (string, bool)) {
	mux.HandleFunc("/api/www", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := who(w, r); !ok {
			return
		}
		c, writers, err := s.siteState()
		if err != nil {
			s.failed(HubProject, "read the website", err, "")
		}
		problems := []string{}
		if c != nil {
			problems = append(problems, c.problems...)
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": s.hubProject(), "used": c != nil, "writers": append([]string{}, writers...), "problems": problems})
	})
}
