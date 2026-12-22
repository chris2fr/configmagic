package adminsrv

import (
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// Renaming and deleting wiki pages. Fossil has neither. A page is renamed by writing its
// text under the new name, correcting the links in the project's other pages, then emptying
// the old one; it is deleted by emptying it. Fossil hides an emptied page and keeps its
// history. "Moving" is renaming: a folder is only the first part of a name (Servers/web1).

type wikiMove struct {
	Project string `json:"project"`
	Name    string `json:"name"`
	To      string `json:"to"`      // the new name, to rename
	Base    string `json:"base"`    // the version the person was looking at
	DryRun  bool   `json:"dry_run"` // change nothing: check, and say which pages link here
}

// attachedRe is the name of a page that Fossil shows with a commit, branch, tag or ticket.
var attachedRe = regexp.MustCompile(`^(checkin|branch|tag|ticket)/`)

// homePages are the pages the project opens on: the one its settings name, and the one
// called like the project, which Fossil's /home shows.
func (r *repoReader) homePages() (map[string]bool, error) {
	var list []struct{ Name, Value string }
	if err := r.rows("SELECT json_object('Name',name,'Value',value) AS j FROM config WHERE name IN ('index-page','project-name')", &list); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, c := range list {
		if c.Name == "project-name" {
			out[c.Value] = true
		} else if n, _, _, ok := linkedPage(c.Value); ok {
			out[n] = true
		}
	}
	return out, nil
}

// linkedPage reads the address of a wiki page as it is written in a link: "wiki?name=X",
// "/wiki?name=X", "/wiki/X" or "wiki:X". It returns the page and what is before and after it.
func linkedPage(dest string) (name, before, after string, ok bool) {
	for _, p := range []string{"/wiki?name=", "wiki?name=", "/wiki/", "wiki:"} {
		if !strings.HasPrefix(dest, p) {
			continue
		}
		before, name = p, dest[len(p):]
		if p != "wiki:" {
			if i := strings.IndexAny(name, "&#"); i >= 0 {
				name, after = name[:i], name[i:]
			}
			unescape := url.QueryUnescape
			if p == "/wiki/" {
				unescape = url.PathUnescape
			}
			n, err := unescape(name)
			if err != nil {
				return "", "", "", false
			}
			name = n
		}
		return name, before, after, true
	}
	return "", "", "", false
}

func escapePage(name string) string {
	return strings.NewReplacer("+", "%20", "%2F", "/").Replace(url.QueryEscape(name))
}

// relink turns the address of page old into that of page to; ok is false for any other address.
func relink(dest, old, to string) (string, bool) {
	if dest == old {
		if strings.ContainsAny(to, "()<>\"#?&%[]|") { // these would end or change a plain link
			return "/wiki?name=" + escapePage(to), true
		}
		return to, true
	}
	n, before, after, ok := linkedPage(dest)
	if !ok || n != old {
		return "", false
	}
	if before == "wiki:" {
		return before + to, true
	}
	return before + escapePage(to) + after, true
}

var (
	mdLinkRe = regexp.MustCompile(`(\]\(\s*<?)([^<>()"\n]+?)(>?(?:\s+"[^"\n]*")?\s*\))`)
	mdRefRe  = regexp.MustCompile(`(^ {0,3}\[[^\]\n]+\]:\s*<?)([^<>"\n]+?)(>?(?:\s+"[^"\n]*")?\s*$)`)
	hrefRe   = regexp.MustCompile(`(?i)(\bhref\s*=\s*["'])([^"'\n]+)(["'])`)
	wikiRe   = regexp.MustCompile(`(\[)([^\[\]|\n]+?)(\s*(?:\|[^\]\n]*)?\])`)
)

// relinkText corrects the links to page old in one page's text. Text shown as code is left alone.
func relinkText(text, mimetype, old, to string) (string, int) {
	if mimetype == "text/plain" {
		return text, 0
	}
	n := 0
	markdown := mimetype == "text/x-markdown" || mimetype == "text/markdown"
	res := []*regexp.Regexp{hrefRe, wikiRe}
	if markdown {
		res = []*regexp.Regexp{mdLinkRe, mdRefRe, hrefRe}
	}
	lines := strings.Split(text, "\n")
	fence := ""
	for i, line := range lines {
		if t := strings.TrimSpace(line); markdown && (strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")) {
			if fence == "" {
				fence = t[:3]
			} else if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		for _, re := range res {
			var b strings.Builder
			at := 0
			for _, m := range re.FindAllStringSubmatchIndex(line, -1) {
				if markdown && strings.Count(line[:m[0]], "`")%2 == 1 {
					continue
				}
				if dest, ok := relink(line[m[4]:m[5]], old, to); ok {
					b.WriteString(line[at:m[4]] + dest)
					at = m[5]
					n++
				}
			}
			line = b.String() + line[at:]
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n"), n
}

type linkingPage struct {
	name    string
	version wikiVersion
	text    string // corrected
}

// linking finds the other pages that link to a page, with their links corrected.
func (r *repoReader) linking(old, to string) ([]linkingPage, error) {
	pages, err := r.wikiPages()
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	rids := []string{}
	for n, rid := range pages {
		if n != old {
			names[strconv.Itoa(rid)] = n
			rids = append(rids, strconv.Itoa(rid))
		}
	}
	if len(rids) == 0 {
		return nil, nil
	}
	// only pages in which the name appears at all, plain or encoded, are read
	var forms []string
	for _, f := range []string{old, url.QueryEscape(old), url.PathEscape(old), escapePage(old)} {
		for _, f := range []string{f, strings.ToLower(f)} {
			forms = append(forms, "instr(lower(CAST(content(uuid) AS TEXT)),lower("+sqlText(f)+"))>0")
		}
	}
	var hits []int
	if err := r.rows("SELECT rid AS j FROM blob WHERE rid IN ("+strings.Join(rids, ",")+") AND size<="+strconv.Itoa(textLimit)+" AND ("+strings.Join(forms, " OR ")+")", &hits); err != nil {
		return nil, err
	}
	var out []linkingPage
	for _, rid := range hits {
		a, err := r.artifactOf(rid)
		if err != nil {
			return nil, err
		}
		text, n := relinkText(a.Text, a.Mimetype, old, to)
		if n == 0 {
			continue
		}
		name := names[strconv.Itoa(rid)]
		v, err := r.wikiVersion(name)
		if err != nil {
			return nil, err
		}
		out = append(out, linkingPage{name, v, text})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, nil
}

func (s *Server) wikiMoveRoutes(mux *http.ServeMux) {
	move := func(rename bool) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
			var c wikiMove
			who, ok := s.writer(w, req, &c, func() string { return c.Project })
			if !ok {
				return
			}
			if !who.may.WikiEdit {
				fail(http.StatusForbidden, "your account on this project may not change wiki pages")
				return
			}
			if rename {
				switch {
				case !who.may.WikiNew: // Fossil asks for this right to write under a new name
					fail(http.StatusForbidden, "renaming makes a page with the new name, and your account on this project may not create wiki pages")
					return
				case !wikiName(c.To):
					fail(http.StatusBadRequest, "a page name is 1 to 100 characters, without double spaces or a leading dash")
					return
				case c.To == c.Name:
					fail(http.StatusBadRequest, "this is already the name of the page")
					return
				case attachedRe.MatchString(c.To):
					fail(http.StatusBadRequest, "Fossil keeps names beginning with checkin/, branch/, tag/ and ticket/ for its own use")
					return
				}
				if hits := core.ScanText("name", c.To); len(hits) > 0 {
					fail(http.StatusForbidden, "Not renamed: this name looks like a password or key.")
					return
				}
			}

			writeMu.Lock()
			defer writeMu.Unlock()
			broken := func(what string, err error) {
				s.failed(c.Project, what, err, "")
				fail(http.StatusInternalServerError, "could not change the wiki (details in the server log)")
			}
			r, err := s.reader(c.Project)
			var page, target wikiVersion
			var moderated bool
			var homes map[string]bool
			if err == nil {
				page, err = r.wikiVersion(c.Name)
			}
			if err == nil {
				moderated, err = r.setting("modreq-wiki")
			}
			if err == nil {
				homes, err = r.homePages()
			}
			if err == nil && rename {
				target, err = r.wikiVersion(c.To)
			}
			var attached []int
			if err == nil && rename {
				err = r.rows("SELECT attachid AS j FROM attachment WHERE target="+sqlText(c.Name)+" AND isLatest AND src<>'' LIMIT 1", &attached)
			}
			if err != nil {
				broken("read wiki", err)
				return
			}
			switch {
			case page.Size == 0:
				fail(http.StatusNotFound, "not found")
				return
			case page.ID != c.Base:
				fail(http.StatusConflict, "someone else changed this page while you were looking at it: read it again first")
				return
			case moderated && !who.may.moderatesWiki:
				fail(http.StatusForbidden, "this project checks changes before showing them: this cannot be done here")
				return
			case homes[c.Name]:
				fail(http.StatusConflict, "the project opens on this page: an administrator must choose another home page first")
				return
			case attachedRe.MatchString(c.Name) && rename:
				fail(http.StatusConflict, "Fossil shows this page with a commit, branch, tag or ticket: it would lose its place under another name")
				return
			case rename && target.Size > 0:
				fail(http.StatusConflict, "a page with this name already exists")
				return
			case rename && page.Size > textLimit:
				fail(http.StatusConflict, "this page is too long to be renamed here")
				return
			case len(attached) > 0:
				fail(http.StatusConflict, "files are attached to this page and would not follow it to another name")
				return
			}
			linking, err := r.linking(c.Name, c.To)
			if err != nil {
				broken("read wiki links", err)
				return
			}
			links := []string{}
			for _, l := range linking {
				links = append(links, l.name)
			}
			if c.DryRun {
				writeJSON(w, http.StatusOK, map[string]any{"ok": true, "links": links})
				return
			}

			failed := []string{}
			if rename {
				pages, err := r.wikiPages()
				var a artifact
				if err == nil {
					a, err = r.artifactOf(pages[c.Name])
				}
				if err != nil || a.Text == "" {
					broken("read wiki page", err)
					return
				}
				mime := a.Mimetype
				if mime == "" {
					mime = "text/x-fossil-wiki"
				}
				text, _ := relinkText(a.Text, a.Mimetype, c.Name, c.To)
				if err := s.putWiki(who, c.To, text, mime, target); err != nil {
					broken("write wiki", err)
					return
				}
				for _, l := range linking {
					if err := s.putWiki(who, l.name, l.text, "", l.version); err != nil {
						s.failed(c.Project, "correct wiki link", err, "")
						failed = append(failed, l.name)
					}
				}
			}
			// last, so that whatever fails before this leaves the text in place
			if err := s.putWiki(who, c.Name, "", "", page); err != nil {
				s.failed(c.Project, "empty wiki page", err, "")
				msg := "could not delete the page (details in the server log)"
				if rename {
					msg = "the page now exists under both names: the old one could not be removed (details in the server log)"
				}
				fail(http.StatusInternalServerError, msg)
				return
			}
			if rename {
				s.audit(who.email, c.Project, "wiki-rename", c.Name+" -> "+c.To)
				writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": c.To, "links": links, "failed": failed})
				return
			}
			s.audit(who.email, c.Project, "wiki-delete", c.Name)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "links": links})
		}
	}
	mux.HandleFunc("/api/repo/wiki/rename", move(true))
	mux.HandleFunc("/api/repo/wiki/delete", move(false))
}
