package adminsrv

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/chris2fr/configmagic/internal/core"
)

// Writing wiki pages for someone who has no copy of the project: create a page or change
// one. The person's own Fossil rights decide, the change is recorded under their name, text
// that looks like a secret is refused, and so is saving over someone else's newer version.

const maxWikiName = 100

// wikiName tells whether a page can be called that: Fossil's own rules, and no leading "-"
// that its command line could read as an option.
func wikiName(n string) bool {
	if n == "" || utf8.RuneCountInString(n) > maxWikiName || n != strings.TrimSpace(n) || strings.HasPrefix(n, "-") || strings.Contains(n, "  ") {
		return false
	}
	return !strings.ContainsFunc(n, func(r rune) bool { return r < 0x20 })
}

type wikiChange struct {
	Project string `json:"project"`
	Name    string `json:"name"`
	Text    string `json:"text"`
	Base    string `json:"base"` // the version that was edited; empty: a new page
}

func (s *Server) wikiRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/repo/wiki/save", func(w http.ResponseWriter, req *http.Request) {
		fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
		var c wikiChange
		who, ok := s.writer(w, req, &c, func() string { return c.Project })
		if !ok {
			return
		}
		c.Text = strings.ReplaceAll(c.Text, "\r\n", "\n")
		switch {
		case !wikiName(c.Name):
			fail(http.StatusBadRequest, "a page name is 1 to 100 characters, without double spaces or a leading dash")
			return
		case strings.TrimSpace(c.Text) == "":
			fail(http.StatusBadRequest, "a page cannot be saved empty")
			return
		case len(c.Text) > textLimit || strings.ContainsRune(c.Text, 0):
			fail(http.StatusBadRequest, "the page is too long")
			return
		}
		if hits := append(core.ScanText("name", c.Name), core.ScanText("text", c.Text)...); len(hits) > 0 {
			fail(http.StatusForbidden, "Not saved: this looks like a password or key ("+hits[0]+"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
			return
		}

		writeMu.Lock()
		defer writeMu.Unlock()
		r, err := s.reader(c.Project)
		var page wikiVersion
		var moderated bool
		if err == nil {
			page, err = r.wikiVersion(c.Name)
		}
		if err == nil {
			moderated, err = r.setting("modreq-wiki")
		}
		if err != nil {
			s.failed(c.Project, "read wiki", err, "")
			fail(http.StatusInternalServerError, "could not read the wiki (details in the server log)")
			return
		}
		exists := page.Size > 0
		switch {
		case c.Base == "" && !who.may.WikiNew:
			fail(http.StatusForbidden, "your account on this project may not create wiki pages")
			return
		case c.Base != "" && !who.may.WikiEdit:
			fail(http.StatusForbidden, "your account on this project may not change wiki pages")
			return
		case c.Base == "" && exists:
			fail(http.StatusConflict, "a page with this name already exists")
			return
		case c.Base != "" && (!exists || page.ID != c.Base):
			fail(http.StatusConflict, "someone else changed this page while you were editing: your text was not saved")
			return
		case page.Size > textLimit:
			fail(http.StatusConflict, "this page is too long to be edited here")
			return
		case moderated && !who.may.moderatesWiki:
			// Fossil's command line would publish it without the approval the project asks for
			fail(http.StatusForbidden, "this project checks changes before showing them: write this page in Fossil's web interface")
			return
		}

		mime := ""
		if !exists {
			mime = "text/x-markdown"
		}
		if err := s.putWiki(who, c.Name, c.Text, mime, page); err != nil {
			s.failed(c.Project, "write wiki", err, "", c.Text, c.Name)
			fail(http.StatusInternalServerError, "could not save the page (details in the server log)")
			return
		}
		s.audit(who.email, c.Project, "wiki-save", c.Name)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": c.Name})
	})
}

// putWiki writes one version of a page under the person's name; empty text hides the page.
// page is its present version. An empty mimetype keeps the format the page has.
func (s *Server) putWiki(who author, name, text, mimetype string, page wikiVersion) error {
	dir, err := os.MkdirTemp("", "configmagic-wiki-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "page")
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		return err
	}
	// a page that was once emptied is still known to Fossil: it is changed, not created
	verb := "create"
	if page.ID != "" {
		verb = "commit"
	}
	args := []string{"wiki", verb, name, file, "-R", who.repo, "--user", who.login}
	if mimetype != "" {
		args = append(args, "--mimetype", mimetype)
	}
	_, err = core.RunFossil(s.cfg.ReposDir, args...)
	return err
}
