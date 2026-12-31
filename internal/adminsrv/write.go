package adminsrv

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
)

// defaultCaps is Fossil's developer category: what it may do is written on the project's
// "developer" account (core.FillCategories).
const defaultCaps = "v"

// Everyone is the one wildcard a list may hold: whoever the sign-in lets through.
// Only a global administrator may add it, and it is only the list's wish: a gate that
// reads a list of exact addresses must be told what to do with it (see the docs).
const Everyone = "*@*"

// A list may also hold domain patterns, "*@example.org": whoever the sign-in lets through with an
// address at that domain (exactly that domain, not its subdomains). Like Everyone, only a global
// administrator may add one, and they make no account: the accounts service skips them.
var domainRe = regexp.MustCompile(`^\*@[a-z0-9.-]+\.[a-z]{2,}$`)

// isWildcard says whether a list entry is Everyone or a domain pattern (not one address).
func isWildcard(e string) bool { return e == Everyone || domainRe.MatchString(e) }

// entryAllows says whether one list entry lets this address in.
func entryAllows(entry, email string) bool {
	if email == "" {
		return false
	}
	if entry == email || entry == Everyone {
		return true
	}
	if domainRe.MatchString(entry) {
		if i := strings.LastIndexByte(email, '@'); i >= 0 {
			return email[i+1:] == entry[2:]
		}
	}
	return false
}

var (
	emailRe = regexp.MustCompile(`^[a-z0-9._%+'-]+@[a-z0-9.-]+\.[a-z]{2,}$`)
	capsRe  = regexp.MustCompile(`^[a-zA-Z0-9]{0,40}$`)
	writeMu sync.Mutex // one change at a time; changes are rare
)

// runFossil and retryPause are variables so tests can make a step fail.
var (
	runFossil  = core.RunFossil
	retryPause = 300 * time.Millisecond
)

// createAccount makes a Fossil account with the given rights. Fossil gives a new account
// only its default rights, so setting ours is part of creating it: try twice, and if that
// fails take the account away again, so no half-made account is left behind. On failure it
// returns the audit event to record and an error fit to show.
func (s *Server) createAccount(project, email, caps, pw string) (event, detail string, err error) {
	f, _ := s.repoFile(project)
	d := filepath.Dir(f)
	if err := categoriesFor(f, caps); err != nil {
		return "user-create-failed", " categories", s.failed(project, "prepare the categories", err, "could not create the account")
	}
	if _, err := runFossil(d, "user", "new", email, email, pw, "-R", f); err != nil {
		return "user-create-failed", " create", s.failed(project, "create account", err, "could not create the account", pw)
	}
	var rerr error
	for try := 0; try < 2; try++ {
		if try > 0 {
			time.Sleep(retryPause)
		}
		if _, rerr = runFossil(d, "user", "capabilities", email, caps, "-R", f); rerr == nil {
			return "", "", nil
		}
	}
	s.failed(project, "set rights", rerr, "")
	q := strings.ReplaceAll(email, "'", "''")
	if _, derr := runFossil(d, "sql", "-R", f, "DELETE FROM user WHERE login='"+q+"'"); derr != nil {
		s.failed(project, "remove half-made account", derr, "")
		return "user-create-incomplete", "", errors.New("could not set the rights, and the new account could not be removed: it exists with minimal rights. Delete it or set its rights from the list (details in the server log)")
	}
	return "user-create-failed", " rights", errors.New("could not set the rights, so the account was not created. Try again (details in the server log)")
}

func randomPassword() string {
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (s *Server) audit(actor, project, action, target string) {
	if s.cfg.AuditFile == "" {
		return
	}
	f, err := os.OpenFile(s.cfg.AuditFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s\t%s\t%s\t%s\t%s\n", time.Now().UTC().Format(time.RFC3339), actor, project, action, target)
}

// failed logs the real Fossil error to the service log (the journal) with any
// secret blanked out, and returns the short message for the page.
func (s *Server) failed(project, what string, err error, msg string, secrets ...string) error {
	e := err.Error()
	for _, x := range secrets {
		if x != "" {
			e = strings.ReplaceAll(e, x, "***")
		}
	}
	log.Printf("admin: %s on %s failed: %s", what, project, e)
	if strings.Contains(e, "readonly database") {
		msg += ": the repository file is read-only for this service (check its mode and group on the server)"
	}
	return errors.New(msg + " (details in the server log)")
}

func countAdmins(us []User) int {
	n := 0
	for _, u := range us {
		if strings.ContainsAny(u.Caps, "as") {
			n++
		}
	}
	return n
}

func (s *Server) invalidate(project string) {
	s.mu.Lock()
	delete(s.cache, project)
	s.mu.Unlock()
}

// saveEmails rewrites the project's list (<emails-dir>/<project>.txt, "/" written "~") atomically.
func (s *Server) saveEmails(project string, list []string) error {
	if s.cfg.EmailsDir == "" {
		return errors.New("the allowed-e-mail list is not configured")
	}
	p := s.emailsFile(project)
	tmp := p + ".tmp"
	body := "# managed by configmagic admin\n" + strings.Join(list, "\n")
	if len(list) > 0 {
		body += "\n"
	}
	if err := os.WriteFile(tmp, []byte(body), 0o640); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		return err
	}
	if err := s.SyncHostList(); err != nil {
		return fmt.Errorf("the list was saved, but the host list for the sign-in gate could not be written: %v", err)
	}
	return nil
}

// hostListBody is the union file for a gate that reads a single list: the global
// administrators and everyone on the list of a project that lives in a subfolder
// (team/beta), lower-cased, sorted, one per line. Lists of flat projects are not
// in it: their own hosts have their own gates and lists.
func (s *Server) hostListBody() string {
	seen := map[string]bool{}
	add := func(list []string) {
		for _, e := range list {
			if emailRe.MatchString(e) || isWildcard(e) {
				seen[e] = true
			}
		}
	}
	add(s.globalAdmins())
	for _, p := range s.projects() {
		if strings.Contains(p, "/") {
			add(s.allowedEmails(p))
		}
	}
	all := make([]string, 0, len(seen))
	for e := range seen {
		all = append(all, e)
	}
	sort.Strings(all)
	body := "# managed by configmagic admin: the administrators and the lists of the projects in subfolders. Do not edit by hand.\n"
	if len(all) > 0 {
		body += strings.Join(all, "\n") + "\n"
	}
	return body
}

// SyncHostList rewrites the host list when it differs (atomically, and not at all when
// nothing changed, so whatever watches the file is not woken for nothing). It does
// nothing when no host list is configured.
func (s *Server) SyncHostList() error {
	if s.cfg.HostList == "" {
		return nil
	}
	s.hostMu.Lock()
	defer s.hostMu.Unlock()
	body := s.hostListBody()
	if old, err := os.ReadFile(s.cfg.HostList); err == nil && string(old) == body {
		return nil
	}
	tmp := s.cfg.HostList + ".tmp"
	if err := os.WriteFile(tmp, []byte(body), 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, s.cfg.HostList)
}

type change struct {
	Project     string   `json:"project"`
	Name        string   `json:"name"` // the project's details
	Description string   `json:"description"`
	Email       string   `json:"email"`
	Caps        string   `json:"caps"`
	Lang        string   `json:"lang"`
	Wiki        bool     `json:"wiki"`
	DryRun      bool     `json:"dry_run"`
	IndexPage   string   `json:"index_page"`
	Visibility  string   `json:"visibility"`
	ID          string   `json:"id"`
	Write       bool     `json:"write"` // access keys
	More        []string `json:"more"`  // the other projects a key opens
	On          bool     `json:"on"`    // a switch
	Hours       int      `json:"hours"`
	Label       string   `json:"label"`
	Color       string   `json:"color"` // of the project's icon
	Logo        *string  `json:"logo"`  // the picture, in base64; "" for none
}

// post wraps a state-changing endpoint: POST only, custom header (CSRF), a
// project the caller administers, one change at a time.
func (s *Server) post(h func(c change, actor string, global bool, us []User) (any, int, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := s.identity(r)
		if !ok {
			writeJSON(w, 401, map[string]any{"error": "not signed in"})
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" {
			writeJSON(w, 400, map[string]any{"error": "bad request"})
			return
		}
		var c change
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&c); err != nil {
			writeJSON(w, 400, map[string]any{"error": "bad request"})
			return
		}
		c.Email = strings.ToLower(strings.TrimSpace(c.Email))
		if _, err := s.repoFile(c.Project); err != nil {
			writeJSON(w, 404, map[string]any{"error": "unknown project"})
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		s.invalidate(c.Project)
		us, err := s.users(c.Project)
		if err != nil {
			writeJSON(w, 502, map[string]any{"error": err.Error()})
			return
		}
		global := s.isGlobalAdmin(email)
		if !global && !isProjectAdmin(us, email) {
			writeJSON(w, 403, map[string]any{"error": "not an administrator of this project"})
			return
		}
		res, code, err := h(c, email, global, us)
		s.invalidate(c.Project)
		if err != nil {
			writeJSON(w, code, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	}
}

func (s *Server) writeRoutes(mux *http.ServeMux) {
	valid := func(c change) error {
		if isWildcard(c.Email) {
			return nil
		}
		if !emailRe.MatchString(c.Email) || len(c.Email) > 254 {
			return errors.New("invalid e-mail")
		}
		return nil
	}
	find := func(us []User, login string) *User {
		for i := range us {
			if strings.ToLower(us[i].Login) == login {
				return &us[i]
			}
		}
		return nil
	}
	capsOK := func(c change, global bool) error {
		if !capsRe.MatchString(c.Caps) {
			return errors.New("invalid rights")
		}
		if !global && strings.Contains(c.Caps, "s") {
			return errors.New("only global administrators may grant the setup right")
		}
		return nil
	}
	file := func(p string) string { f, _ := s.repoFile(p); return f }

	mux.HandleFunc("/api/skin/apply", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		if c.Lang != "" && c.Lang != "fr" && c.Lang != "en" && c.Lang != "ar" {
			return nil, 400, errors.New("language must be fr, en or ar")
		}
		if c.IndexPage != "" && !core.ValidIndexPage(c.IndexPage) {
			return nil, 400, errors.New("the home page must be a path on the project starting with a single / (for example /wiki?name=en/Index)")
		}
		f := file(c.Project)
		msg, err := core.ApplySkin(filepath.Dir(f), f, s.skinOpts(c.Project, core.SkinOptions{Lang: c.Lang, SSOLogout: s.cfg.SkinSSOLogout, Wiki: c.Wiki, DryRun: c.DryRun, IndexPage: c.IndexPage}))
		if err != nil {
			return nil, 500, s.failed(c.Project, "apply skin", err, "could not apply the skin")
		}
		if c.DryRun {
			return map[string]any{"ok": true, "message": msg, "dry_run": true}, 200, nil
		}
		s.audit(actor, c.Project, "skin-apply", c.Lang+" "+c.IndexPage)
		return map[string]any{"ok": true, "message": msg}, 200, nil
	}))
	mux.HandleFunc("/api/skin/restore", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		f := file(c.Project)
		msg, err := core.SkinRestore(filepath.Dir(f), f)
		if err != nil {
			if strings.HasPrefix(err.Error(), "there is no backup") {
				return nil, 400, err
			}
			return nil, 500, s.failed(c.Project, "restore skin", err, "could not restore the skin")
		}
		s.audit(actor, c.Project, "skin-restore", "")
		return map[string]any{"ok": true, "message": msg}, 200, nil
	}))
	mux.HandleFunc("/api/visibility/set", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		if c.Visibility != Private && c.Visibility != Protected && c.Visibility != Public {
			return nil, 400, errors.New("visibility must be private, protected or public")
		}
		if c.Project == s.hubProject() && c.Visibility != Public {
			return nil, 400, errors.New("the Hub’s own project stays public")
		}
		if c.Visibility == Public && !g {
			return nil, 403, errors.New("only a global administrator may make a project public")
		}
		// a project left open by Fossil's defaults may be closed by its own administrator
		if listed := s.isListed(c.Project); c.Visibility != Public && !g && visibilityOf(us, listed) == Public && !publicByDefault(us, listed) {
			return nil, 403, errors.New("only a global administrator may take a public project back")
		}
		if err := s.setVisibility(c.Project, c.Visibility); err != nil {
			return nil, 500, s.failed(c.Project, "set visibility", err, "could not change who may see the project")
		}
		s.audit(actor, c.Project, "visibility", c.Visibility)
		return map[string]any{"ok": true, "visibility": c.Visibility}, 200, nil
	}))
	mux.HandleFunc("/api/emails/add", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		if err := valid(c); err != nil {
			return nil, 400, err
		}
		if isWildcard(c.Email) && !g {
			return nil, 403, errors.New("only a global administrator may open a list to everyone or to a whole domain")
		}
		list := s.allowedEmails(c.Project)
		present := false
		for _, e := range list {
			present = present || e == c.Email
		}
		if !present {
			if err := s.saveEmails(c.Project, append(list, c.Email)); err != nil {
				return nil, 500, err
			}
			s.audit(actor, c.Project, "email-add", c.Email)
		}
		// one person gets their account in Fossil at once; a pattern names nobody in particular
		if !isWildcard(c.Email) && s.local == nil && !s.ensureAccount(c.Project, c.Email, actor, us) {
			return nil, 500, errors.New("the address was added, but its account could not be created: create it under Users")
		}
		return map[string]any{"ok": true}, 200, nil
	}))
	mux.HandleFunc("/api/emails/remove", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		var keep []string
		for _, e := range s.allowedEmails(c.Project) {
			if e != c.Email {
				keep = append(keep, e)
			}
		}
		if err := s.saveEmails(c.Project, keep); err != nil {
			return nil, 500, err
		}
		s.audit(actor, c.Project, "email-remove", c.Email)
		return map[string]any{"ok": true}, 200, nil
	}))
	// create an account; the generated password is shown once
	mux.HandleFunc("/api/users/create", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		if err := valid(c); err != nil {
			return nil, 400, err
		}
		if c.Caps == "" {
			c.Caps = defaultCaps
		}
		if err := capsOK(c, g); err != nil {
			return nil, 400, err
		}
		if find(us, c.Email) != nil {
			return nil, 409, errors.New("this account already exists")
		}
		pw := randomPassword()
		if ev, detail, err := s.createAccount(c.Project, c.Email, c.Caps, pw); err != nil {
			s.audit(actor, c.Project, ev, c.Email+detail)
			return nil, 500, err
		}
		s.audit(actor, c.Project, "user-create", c.Email+" "+c.Caps)
		return map[string]any{"ok": true, "login": c.Email, "password": pw}, 200, nil
	}))
	mux.HandleFunc("/api/users/caps", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		if err := capsOK(c, g); err != nil {
			return nil, 400, err
		}
		u := find(us, c.Email)
		if u == nil {
			return nil, 404, errors.New("unknown account")
		}
		if strings.ContainsAny(u.Caps, "as") && !strings.ContainsAny(c.Caps, "as") && countAdmins(us) <= 1 {
			return nil, 409, errors.New("this is the last administrator of the project")
		}
		if !g && strings.Contains(u.Caps, "s") {
			return nil, 403, errors.New("only global administrators may change a setup account")
		}
		if err := categoriesFor(file(c.Project), c.Caps); err != nil {
			return nil, 500, s.failed(c.Project, "prepare the categories", err, "could not set the rights")
		}
		if _, err := core.RunFossil(filepath.Dir(file(c.Project)), "user", "capabilities", u.Login, c.Caps, "-R", file(c.Project)); err != nil {
			return nil, 500, s.failed(c.Project, "set rights", err, "could not set the rights")
		}
		s.audit(actor, c.Project, "user-caps", u.Login+" "+c.Caps)
		return map[string]any{"ok": true}, 200, nil
	}))
	mux.HandleFunc("/api/users/password", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		u := find(us, c.Email)
		if u == nil {
			return nil, 404, errors.New("unknown account")
		}
		if !g && strings.Contains(u.Caps, "s") {
			return nil, 403, errors.New("only global administrators may change a setup account")
		}
		pw := randomPassword()
		if _, err := core.RunFossil(filepath.Dir(file(c.Project)), "user", "password", u.Login, pw, "-R", file(c.Project)); err != nil {
			return nil, 500, s.failed(c.Project, "set password", err, "could not set the password", pw)
		}
		s.audit(actor, c.Project, "user-password", u.Login)
		return map[string]any{"ok": true, "login": u.Login, "password": pw}, 200, nil
	}))
	mux.HandleFunc("/api/users/delete", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		u := find(us, c.Email)
		if u == nil {
			return nil, 404, errors.New("unknown account")
		}
		if u.Login == "anonymous" || u.Login == "nobody" || u.Login == "reader" || u.Login == "developer" {
			return nil, 400, errors.New("built-in account")
		}
		if strings.ContainsAny(u.Caps, "as") && countAdmins(us) <= 1 {
			return nil, 409, errors.New("this is the last administrator of the project")
		}
		if !g && strings.Contains(u.Caps, "s") {
			return nil, 403, errors.New("only global administrators may change a setup account")
		}
		// the login is validated e-mail text here, but quote it anyway
		q := strings.ReplaceAll(u.Login, "'", "''")
		if _, err := core.RunFossil(filepath.Dir(file(c.Project)), "sql", "-R", file(c.Project), "DELETE FROM user WHERE login='"+q+"'"); err != nil {
			return nil, 500, s.failed(c.Project, "delete account", err, "could not delete the account")
		}
		s.audit(actor, c.Project, "user-delete", u.Login)
		return map[string]any{"ok": true}, 200, nil
	}))
}

// categoriesFor fills the project's category accounts before rights that rest on them are given.
func categoriesFor(repo, caps string) error {
	if !strings.ContainsAny(caps, "uv") {
		return nil
	}
	return core.FillCategories(repo)
}
