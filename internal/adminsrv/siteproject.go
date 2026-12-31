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

var siteLangs = []string{"en", "fr", "es", "ru", "ar"}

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

const siteStyle = `<style>main>*{max-width:48rem}.site-menu ul{display:flex;flex-wrap:wrap;gap:.25rem 1rem;list-style:none;padding:0;margin:0}.site-menu{border-bottom:1px solid var(--line);padding-bottom:.6rem;margin-bottom:1rem}.cm-head .site-menu{flex-basis:100%;border:0;margin:0;padding:0 0 .2rem}.cm-head .site-menu a{color:#fff}.site-page img{max-width:100%;height:auto}.site-page pre{overflow-x:auto;background:var(--card);border:1px solid var(--line);border-radius:8px;padding:.6rem}.site-page table{border-collapse:collapse;display:block;overflow-x:auto}.site-page th,.site-page td{border:1px solid var(--line);padding:.3rem .6rem;text-align:start}@media print{.cm-bar,.site-menu,}</style>`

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
		case c == nil && r.URL.Path == "/www/": // no website here: the menu's home is the Hub's
			forward(w, r, "/hub/")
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
	if r.URL.Query().Get("lang") != "" {
		pagestyle.LangFor(w, r) // remember what was just chosen, for the other pages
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
			data.Projects = append(data.Projects, pageProject{s.urlName(p.Name), p.Description, p.Visibility, p.Role, "/p/" + (&url.URL{Path: s.urlName(p.Name)}).EscapedPath()})
		}
		var err error
		if title, body, err = execute(t, data); err != nil {
			log.Printf("hub: /www/: %s: %v", at, err)
		} else {
			found = true
		}
	}
	if !found {
		s.notFound(w, r)
		return
	}
	if title == "" {
		title = "Configmagic Hub"
	}

	menu := `<ul><li><a href="` + base + `">` + map[string]string{"en": "Home", "fr": "Accueil", "es": "Inicio", "ru": "Главная", "ar": "الرئيسية"}[shown] + `</a></li></ul>`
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
	// the website ends with a footer in columns: its own pages, the Hub's, and what is around them
	foot := s.siteFooter(shown, base, email, func(page string) bool {
		return find(page+".md") != "" || find(page+".tmpl") != "" || find(page+"/index.md") != "" || find(page+"/index.tmpl") != "" || find(page+"/README.md") != ""
	})
	own := ""
	if c.all[staticFile(c.all, "site.css")] {
		own = `<link rel="stylesheet" href="/static/site.css">`
	}
	// the front page is also the Hub's: the projects this person may see. A template has them
	// itself (.Projects) and lays them out its own way.
	hub := ""
	if folder && rest == "" && code == http.StatusOK && t == nil {
		hub = homeCSS + s.waysIn(shown, email)
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	if email != "" {
		h.Set("Cache-Control", "no-store") // it names this person's projects
	}
	h.Set("Content-Security-Policy", "default-src 'none'; script-src "+copyHash+"; style-src 'unsafe-inline' 'self'; font-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	w.WriteHeader(code)
	page := pagestyle.PageFor(r, shown, title, siteStyle+own+s.hubMenu("/www/", email, shown)+`<article class="site-page">`+body+`</article>`+copyButtons(body)+hub, pagestyle.Account{Email: email, SignIn: "/?signin=1", Offer: langs})
	// the front page follows its own logic: its text opens with the title, so it has no band. The
	// other pages have the website's menu in the band, under their title.
	nav := `<nav class="site-menu">` + menu + `</nav>`
	if folder && rest == "" && code == http.StatusOK {
		page = strings.Replace(page, `<article class="site-page">`, nav+`<article class="site-page">`, 1)
		if strings.Contains(body, "<h1") {
			page = pagestyle.NoBand(page)
		}
	} else {
		page = pagestyle.InBand(pagestyle.Trail(page, pagestyle.Crumb{Label: title, To: r.URL.Path}), nav)
	}
	_, _ = w.Write([]byte(withFooter(page, foot)))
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

// siteFootWords: start here, download and install, documentation, source code on GitHub, the
// Hub's home, its public projects, and the heading of the last column
var siteFootWords = map[string][7]string{
	"en": {"Start Here", "Download and install", "Documentation", "Source code on GitHub", "Home of the Hub", "Public Projects", "Around it"},
	"fr": {"Commencer ici", "Télécharger et installer", "Documentation", "Code source sur GitHub", "Accueil du Hub", "Projets publics", "Autour"},
	"es": {"Empiece aquí", "Descargar e instalar", "Documentación", "Código fuente en GitHub", "Inicio del Hub", "Proyectos públicos", "Alrededor"},
	"ru": {"С чего начать", "Скачать и установить", "Документация", "Исходный код на GitHub", "Главная Hub", "Публичные проекты", "Вокруг"},
	"ar": {"ابدأ من هنا", "التنزيل والتثبيت", "التوثيق", "الشيفرة المصدرية على GitHub", "صفحة الـHub", "المشاريع العامة", "حول المشروع"},
}

const footerCSS = `<style>footer.cm-foot.site-foot{display:block;padding-top:1.4rem;padding-bottom:1rem}.site-foot .cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(13rem,100%),1fr));gap:1.2rem;max-width:60rem;margin:0 auto}.site-foot h2{font-size:.9rem;margin:0 0 .4rem;color:#fff}.site-foot ul{list-style:none;margin:0;padding:0}.site-foot a{display:inline-block;padding:.25rem 0;color:#fff;text-decoration:none}.site-foot a:hover,.site-foot a:focus-visible{text-decoration:underline}.site-foot .end{max-width:60rem;margin:1rem auto 0;padding-top:.7rem;border-top:1px solid #ffffff40;font-size:.85rem}@media print{.site-foot{display:none!important}}</style>`

// siteFooter is the website's footer. has says whether the website has a page.
func (s *Server) siteFooter(lang, base, email string, has func(string) bool) string {
	w, ok := siteFootWords[lang]
	if !ok {
		w = siteFootWords["en"]
	}
	column := func(head string, links ...string) string {
		return `<nav aria-label="` + head + `"><h2>` + head + `</h2><ul><li>` + strings.Join(links, `</li><li>`) + `</li></ul></nav>`
	}
	link := func(to, label string) string { return `<a href="` + to + `">` + label + `</a>` }
	var mine []string
	for i, page := range []string{"start", "download", "documentation"} {
		if has(page) {
			mine = append(mine, link(base+page, w[i]))
		}
	}
	mine = append(mine, link("https://github.com/chris2fr/configmagic", githubMark+w[3]))
	hub := []string{link("/hub/", w[4]), link("/hub/p/public/", w[5])}
	if p := s.hubProject(); p != "" && (email != "" || s.visibility(p) == Public) {
		hub = append(hub, link(HubUI+"/", "Hub Fossil UI"))
	}
	return footerCSS + `<footer class="cm-bar cm-foot site-foot"><div class="cols">` + column("Configmagic", mine...) + column("Hub", hub...) +
		column(w[6], link("https://resdigita.com/", "Resdigita"), link("https://fossil-scm.org/", "Fossil SCM")) +
		`</div><p class="end">Configmagic · <a href="https://resdigita.com/">Resdigita</a></p></footer>`
}

// withFooter puts foot in place of the page's own footer.
func withFooter(page, foot string) string {
	from := strings.LastIndex(page, `<footer class="cm-bar cm-foot">`)
	if from < 0 {
		return page
	}
	n := strings.Index(page[from:], `</footer>`)
	if n < 0 {
		return page
	}
	return page[:from] + foot + page[from+n+len(`</footer>`):]
}

// githubMark is GitHub's mark, where the source code is.
const githubMark = `<svg viewBox="0 0 16 16" width="16" height="16" fill="currentColor" aria-hidden="true" style="vertical-align:-3px;margin-inline-end:.35em"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z"/></svg>`
