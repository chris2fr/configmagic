package adminsrv

import (
	"bytes"
	"html/template"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// The website is compiled from the Hub's project: once per check-in on trunk, every Markdown
// page under src/hub/www/ (or, without that folder, under the top) is rendered and its links
// are checked. The sources are laid out by whom they serve:
//
//	src/hub/www/     the website's pages
//	src/hub/static/  the Hub's images, fonts and stylesheets, at /static/…
//	src/static/      what the Hub and the projects share, at /static/… too
//	src/app/static/  what is for the projects' pages, at /static/app/…
//	src/hub/skin/, src/app/skin/  the themes, built on request (skinsrc.go)

const (
	siteSource    = "src/hub/www/"
	siteHubStatic = "src/hub/static/"
	siteShared    = "src/static/"
	siteAppStatic = "src/app/static/"
	sitePages     = 500 // the most pages that are compiled ahead
)

// A page is Markdown (.md) or a Go template (.tmpl), which Go's html/template escapes and
// which is filled in for each reader. {{define "title"}}…{{end}} gives it its title.

// siteData is what a template page may show: the reader and the projects they may see.
type siteData struct {
	Lang, Email string
	Projects    []pageProject
}

type pageProject struct{ Name, Description, Visibility, Role, URL string }

// compileTemplate parses one template page.
func (c *siteCache) compileTemplate(name string) {
	src, err := c.read(name, sitePageLimit)
	if err == nil {
		var t *template.Template
		if t, err = template.New("page").Parse(string(src)); err == nil {
			c.templates[name] = t
			return
		}
	}
	c.problems = append(c.problems, name+": "+err.Error())
}

// execute fills a template page in.
func execute(t *template.Template, data siteData) (title, body string, err error) {
	var out bytes.Buffer
	if err := t.Execute(&out, data); err != nil {
		return "", "", err
	}
	body = out.String()
	if t.Lookup("title") != nil {
		var head bytes.Buffer
		if err := t.ExecuteTemplate(&head, "title", data); err != nil {
			return "", "", err
		}
		title = strings.TrimSpace(head.String())
	}
	return title, body, nil
}

// sitePaged is one compiled Markdown page.
type sitePaged struct{ title, body string }

// siteTypes are what static/ may hold besides images: nothing that a browser would run.
var siteTypes = map[string]string{".css": "text/css; charset=utf-8", ".woff": "font/woff", ".woff2": "font/woff2"}

// staticFile is the project's file served at /static/<rest>: the Hub's own before the shared
// one of the same name.
func staticFile(all map[string]bool, rest string) string {
	if app, ok := strings.CutPrefix(rest, "app/"); ok {
		return siteAppStatic + app
	}
	if all[siteHubStatic+rest] {
		return siteHubStatic + rest
	}
	return siteShared + rest
}

// sourceOf says which folder the website is written in, and lists its files from there.
func sourceOf(all map[string]bool) (string, map[string]bool) {
	under := map[string]bool{}
	for f := range all {
		if n, ok := strings.CutPrefix(f, siteSource); ok {
			under[n] = true
		}
	}
	for _, folder := range append([]string{""}, siteLangs...) {
		if siteHome(under, folder) != "" {
			return siteSource, under
		}
	}
	return "", all
}

// compile renders every page and notes the links that lead nowhere.
func (c *siteCache) compile() {
	c.pages = map[string]sitePaged{}
	c.templates = map[string]*template.Template{}
	var names []string
	for f := range c.files {
		if strings.HasSuffix(f, ".tmpl") {
			c.compileTemplate(f)
		}
		if strings.HasSuffix(f, ".md") && f != "menu.md" && !strings.HasSuffix(f, "/menu.md") {
			names = append(names, f)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		if len(c.pages) >= sitePages {
			c.problems = append(c.problems, "only the first pages were compiled: there are too many")
			break
		}
		src, err := c.read(name, sitePageLimit)
		if err != nil {
			c.problems = append(c.problems, name+": "+err.Error())
			continue
		}
		title, body, err := renderSite(src, "", true)
		if err != nil {
			c.problems = append(c.problems, name+": "+err.Error())
			continue
		}
		c.pages[name] = sitePaged{title, body}
		for _, to := range c.broken(name, src) {
			c.problems = append(c.problems, name+" → "+to)
		}
	}
}

// broken lists the links and images of a page that name a file of the project that is not there.
func (c *siteCache) broken(name string, src []byte) []string {
	var out []string
	lang, _, _ := strings.Cut(name, "/")
	if !slices.Contains(siteLangs, lang) {
		lang = ""
	}
	has := func(at string) bool {
		tries := []string{at}
		if lang != "" { // a page that one language lacks is read in English
			if rest, ok := strings.CutPrefix(at, lang+"/"); ok {
				tries = append(tries, "en/"+rest)
			}
		}
		for _, t := range tries {
			if c.files[t] || c.files[t+".md"] || c.files[t+".tmpl"] || siteHome(c.files, t) != "" {
				return true
			}
		}
		return false
	}
	doc := siteMarkdown.Parser().Parse(text.NewReader(src))
	_ = ast.Walk(doc, func(n ast.Node, in bool) (ast.WalkStatus, error) {
		var to []byte
		switch l := n.(type) {
		case *ast.Link:
			to = l.Destination
		case *ast.Image:
			to = l.Destination
		}
		if !in || len(to) == 0 {
			return ast.WalkContinue, nil
		}
		u, err := url.Parse(string(to))
		if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" {
			return ast.WalkContinue, nil
		}
		ok := true
		switch {
		case strings.HasPrefix(u.Path, "/static/"):
			ok = c.all[staticFile(c.all, strings.TrimPrefix(path.Clean(u.Path), "/static/"))]
		case !strings.HasPrefix(u.Path, "/"): // other addresses of the Hub are not the site's to check
			at := path.Join(path.Dir(name), u.Path)
			if at == "." {
				at = ""
			}
			ok = has(at)
		}
		if !ok {
			out = append(out, string(to))
		}
		return ast.WalkContinue, nil
	})
	return out
}

// siteStatic serves /static/ from the Hub's project: images, stylesheets and fonts.
func (s *Server) siteStatic(w http.ResponseWriter, r *http.Request) {
	c, _, _ := s.siteState()
	rest, under := strings.CutPrefix(path.Clean("/"+r.URL.Path), "/static/")
	var name string
	if c != nil {
		name = staticFile(c.all, rest)
	}
	ext := strings.ToLower(path.Ext(name))
	kind := siteImages[ext]
	if kind == "" {
		kind = siteTypes[ext]
	}
	if c == nil || kind == "" || !under || !c.all[name] || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		http.NotFound(w, r)
		return
	}
	b, err := c.readFile(name, siteImageLimit)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	h.Set("Cache-Control", "public, max-age=60")
	_, _ = w.Write(b)
}
