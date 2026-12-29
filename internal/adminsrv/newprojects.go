package adminsrv

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
)

// New projects, asked for and made (what services/acces-demandes.py and
// services/acces-projets-creer.py do on a server without the hub; the files are the same, see
// projectrequests.go). A signed-in person asks on the access page; a global administrator's
// own request is accepted at once, anyone else's waits on the administration site. The
// accepted ones are then made by CreateProjects.

const (
	maxProjectsWaitingPerPerson = 3
	maxProjectsWaiting          = 200
	maxDescriptionRunes         = 300
)

var reservedProjectNames = map[string]bool{"admin": true, "access": true, "permissions": true, "api": true, "auth": true, "oauth2": true, "ping": true,
	"static": true, "doc": true, "index": true, "login": true, "logout": true, "xfer": true, "mes-depots": true,
	"nouveau": true, "projets": true, "fossil": true, "f": true, "public": true, "www": true, "console": true, "robots": true, "favicon": true,
	"hub": true, "app": true, "wiki": true, "tickets": true, "forum": true, "chat": true, "install": true, "hub-admin": true, "connect": true, "site": true, "llms": true}

var templateIDRe = regexp.MustCompile(`^[a-z]{1,20}$`)

func (s *Server) mayCreateProjects() bool { return s.cfg.NewProjects && s.projectRequestsDir() != "" }

// newProjectsFolder is where new repositories are born.
func (s *Server) newProjectsFolder() string {
	return filepath.Join(s.cfg.ReposDir, filepath.FromSlash(s.cfg.RootFolder))
}

// nameTaken says whether a repository or a live request already has this name.
func (s *Server) nameTaken(name string) bool {
	if _, err := os.Lstat(filepath.Join(s.newProjectsFolder(), name+".fossil")); err == nil {
		return true
	}
	if s.trashedName(path.Join(s.cfg.RootFolder, name)) {
		return true
	}
	for _, q := range s.projectRequests() {
		if q.Name == name && (q.Status == statWaiting || q.Status == "accepte" || q.Status == "cree") {
			return true
		}
	}
	return false
}

// writeSharedFile replaces a file by a new one the group may write: whoever watches the folder
// never sees half of it.
func writeSharedFile(path string, body []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(body)
	if err == nil {
		err = tmp.Chmod(0o660)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (s *Server) newProjectRoutes(mux *http.ServeMux, signedIn func(func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc) {
	mux.HandleFunc("/api/request/new-project", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		fail := func(code int, key string) { writeJSON(w, code, map[string]any{"error": key}) }
		admin := s.isGlobalAdmin(email)
		if r.Method == http.MethodGet {
			lang := r.URL.Query().Get("lang")
			if lang != "fr" && lang != "ru" {
				lang = "en"
			}
			list := []map[string]string{}
			if s.cfg.ProjectTemplates {
				for _, t := range core.Templates(lang) {
					list = append(list, map[string]string{"id": t.ID, "name": t.Name, "about": t.About})
				}
			}
			writeJSON(w, http.StatusOK, map[string]any{"enabled": s.mayCreateProjects(), "admin": admin, "templates": list})
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" {
			fail(http.StatusBadRequest, "bad request")
			return
		}
		if !s.mayCreateProjects() {
			fail(http.StatusNotFound, "off")
			return
		}
		var in struct{ Name, Title, Description, Visibility, Template, Lang string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody)).Decode(&in); err != nil {
			fail(http.StatusBadRequest, "bad request")
			return
		}
		name := strings.ToLower(strings.TrimSpace(in.Name))
		switch {
		case !validNewName(name):
			fail(http.StatusBadRequest, "name")
			return
		case reservedProjectNames[name]:
			fail(http.StatusBadRequest, "reserved")
			return
		case in.Visibility != Private && in.Visibility != Protected && in.Visibility != Public:
			fail(http.StatusBadRequest, "bad request")
			return
		}
		if !s.cfg.ProjectTemplates || !templateIDRe.MatchString(in.Template) {
			in.Template = ""
		}
		if in.Lang != "fr" && in.Lang != "ru" {
			in.Lang = "en"
		}
		desc := []rune(strings.Join(strings.Fields(cleanMessage(in.Description)), " "))
		if len(desc) > maxDescriptionRunes {
			desc = desc[:maxDescriptionRunes]
		}
		if len(desc) == 0 {
			fail(http.StatusBadRequest, "description")
			return
		}
		title := strings.Join(strings.Fields(cleanMessage(in.Title)), " ")
		if len([]rune(title)) > core.MaxTitle {
			fail(http.StatusBadRequest, "title")
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		if s.nameTaken(name) {
			fail(http.StatusConflict, "taken")
			return
		}
		all := s.projectRequests()
		waiting, mine := 0, 0
		for _, q := range all {
			if q.Status == statWaiting {
				waiting++
				if q.Email == email {
					mine++
				}
			}
		}
		if len(all) >= maxRequestFiles-10 || (!admin && (mine >= maxProjectsWaitingPerPerson || waiting >= maxProjectsWaiting || !s.sends.allow(email, time.Now()))) {
			fail(http.StatusTooManyRequests, "many")
			return
		}
		status := statWaiting
		if admin {
			status = "accepte"
		}
		rnd := make([]byte, 8)
		_, _ = rand.Read(rnd)
		id := hex.EncodeToString(rnd)
		now := time.Now().UTC()
		body, _ := json.Marshal(map[string]string{"id": id, "date": now.Format("2006-01-02T15:04:05Z"), "courriel": email, "nom": name, "titre": title,
			"description": string(desc), "visibilite": in.Visibility, "modele": in.Template, "langue": in.Lang, "statut": status})
		if err := writeSharedFile(filepath.Join(s.projectRequestsDir(), now.Format("2006-01-02T150405Z")+"-"+id+".json"), body); err != nil {
			s.failed("", "write project request", err, "")
			fail(http.StatusServiceUnavailable, "save")
			return
		}
		s.audit(email, name, "project-request", id)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "accepted": admin})
	}))
}

// CreateProjects makes the accepted projects and records in each request how it went. It
// returns how many were made. A failure is not tried again until an administrator asks.
func (s *Server) CreateProjects() int {
	if !s.mayCreateProjects() {
		return 0
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	made := 0
	for _, q := range s.projectRequests() {
		if q.Status != "accepte" {
			continue
		}
		raw := map[string]any{}
		b, err := os.ReadFile(q.file)
		if err != nil || json.Unmarshal(b, &raw) != nil {
			continue
		}
		title, _ := raw["titre"].(string)
		template, _ := raw["modele"].(string)
		lang, _ := raw["langue"].(string)
		problem := s.createProject(q, title, template, lang)
		raw["statut"], raw["traite_le"] = "cree", time.Now().UTC().Format("2006-01-02T15:04:05Z")
		if problem != nil {
			raw["statut"], raw["erreur"] = "erreur", problem.Error()
			s.failed(q.Name, "create project", problem, "")
		} else {
			made++
			s.audit(q.Email, q.Name, "project-create", q.ID)
		}
		out, _ := json.Marshal(raw)
		if err := writeSharedFile(q.file, out); err != nil {
			s.failed(q.Name, "record the project's creation", err, "")
		}
	}
	if made > 0 {
		if err := s.SyncHostList(); err != nil {
			s.failed("", "write the host list", err, "")
		}
	}
	return made
}

// createProject makes one repository. The request's file may be written by others of its
// group: the name and the address are checked again.
func (s *Server) createProject(q *projectRequest, title, template, lang string) error {
	if !validNewName(q.Name) || reservedProjectNames[q.Name] {
		return errors.New("invalid name")
	}
	if !emailRe.MatchString(q.Email) {
		return errors.New("invalid address")
	}
	dir := s.newProjectsFolder()
	repo := filepath.Join(dir, q.Name+".fossil")
	if _, err := os.Lstat(repo); err == nil {
		return errors.New("the repository already exists")
	}
	if _, err := core.RunFossil(dir, "new", "--admin-user", q.Email, repo); err != nil {
		return errors.New("fossil new failed")
	}
	if err := os.Chmod(repo, 0o660); err != nil { // SQLite makes it 0644 whatever the umask
		return err
	}
	// the same meaning of visibility as visibility.go; a new repository lets visitors read
	nobody := ""
	if q.Visibility == Public {
		nobody = publicCaps
	}
	for user, caps := range map[string]string{"nobody": nobody, "anonymous": ""} {
		if _, err := core.RunFossil(dir, "user", "capabilities", user, caps, "-R", repo); err != nil {
			return fmt.Errorf("the rights of %s could not be set", user)
		}
	}
	if err := core.FillCategories(repo); err != nil {
		s.failed(q.Name, "fill the reader and developer categories", err, "") // done again when such a right is given
	}
	// without it nothing can be found in the project
	_, _ = core.RunFossil(dir, "fts-config", "enable", "check-in", "document", "ticket", "wiki", "technote", "forum", "-R", repo)
	if templateIDRe.MatchString(template) { // a failure here leaves the project empty, not undone
		if err := core.FillRepository(repo, q.Email, core.Project{Name: q.Name, Description: q.Description}, template, lang); err != nil {
			s.failed(q.Name, "fill from template "+template, err, "")
		}
	}
	if strings.TrimSpace(title) == "" {
		title = q.Name
	}
	address := ""
	if s.cfg.PublicURL != "" {
		address = s.cfg.PublicURL + FossilPrefix + "/" + q.Name
	}
	if err := core.DressProject("", repo, core.NewProject{Title: title, Description: q.Description, Lang: lang, URL: address, User: q.Email,
		Skin: s.skinOpts(q.Name, core.SkinOptions{Lang: core.SkinLang(lang), SSOLogout: s.cfg.SkinSSOLogout})}); err != nil {
		s.failed(q.Name, "name the project and apply the skin", err, "") // the project is there; the skin can be applied again
	}
	if s.cfg.FileeditGlob != "" {
		if _, err := core.RunFossil(dir, "settings", "fileedit-glob", s.cfg.FileeditGlob, "-R", repo); err != nil {
			return errors.New("fileedit-glob could not be set")
		}
	}
	if s.cfg.EmailsDir != "" {
		name := q.Name
		if s.cfg.RootFolder != "" {
			name = s.cfg.RootFolder + "/" + name
		}
		list := s.emailsFile(name)
		if _, err := os.Lstat(list); errors.Is(err, os.ErrNotExist) {
			text := q.Email + "\n"
			if err := writeSharedFile(list, []byte(text)); err != nil {
				return errors.New("the list of allowed addresses could not be written")
			}
		}
	}
	return nil
}
