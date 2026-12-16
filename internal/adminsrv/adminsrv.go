// Package adminsrv is the server-side administration site: one web page for all
// projects hosted on a machine. It sits behind the team's single sign-on and
// learns who is asking from a header set by the proxy.
//
// Who may do what:
//   - global administrators (an e-mail per line in a file) see every project;
//   - a project's own administrators, the Fossil users whose login is their
//     e-mail and who hold Fossil's admin ("a") or setup ("s") right in that
//     project, see only that project.
//
// It lists and edits users and the allowed e-mails; changes are audited.
package adminsrv

import (
	"bufio"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"
)

// Config says where things are on the server.
type Config struct {
	ReposDir      string // folder holding <project>.fossil
	EmailsDir     string // folder holding <project>.txt, the allowed e-mails (one per line)
	AdminsFile    string // global administrators, one e-mail per line
	SkinSSOLogout string // sign-out address written into applied skins (optional)
	AuditFile     string // optional: every change is appended here
	UserHeader    string // header the proxy fills with the signed-in e-mail
}

// Server serves the administration site.
type Server struct {
	cfg Config

	mu    sync.Mutex
	cache map[string]cachedUsers
}

type cachedUsers struct {
	at    time.Time
	users []User
}

// User is a Fossil account, without anything secret.
type User struct {
	Login   string `json:"login"`
	Caps    string `json:"caps"`
	Contact string `json:"contact"`
}

// New returns a server for cfg.
func New(cfg Config) *Server {
	if cfg.UserHeader == "" {
		cfg.UserHeader = "X-Forwarded-Email"
	}
	return &Server{cfg: cfg, cache: map[string]cachedUsers{}}
}

var projectRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ---- who is asking ----

// Identity is the e-mail the proxy says is signed in, lower-cased.
func (s *Server) identity(r *http.Request) (string, bool) {
	e := strings.ToLower(strings.TrimSpace(r.Header.Get(s.cfg.UserHeader)))
	if e == "" || len(e) > 254 || !strings.Contains(e, "@") || strings.ContainsAny(e, " \t\r\n,;<>\"'") {
		return "", false
	}
	return e, true
}

func readList(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		l := strings.ToLower(strings.TrimSpace(sc.Text()))
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		out = append(out, l)
	}
	return out
}

func (s *Server) isGlobalAdmin(email string) bool {
	for _, a := range readList(s.cfg.AdminsFile) {
		if a == email {
			return true
		}
	}
	return false
}

// ---- projects ----

func (s *Server) projects() []string {
	ents, err := os.ReadDir(s.cfg.ReposDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".fossil") {
			continue
		}
		p := strings.TrimSuffix(n, ".fossil")
		if projectRe.MatchString(p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func (s *Server) repoFile(project string) (string, error) {
	if !projectRe.MatchString(project) {
		return "", errors.New("unknown project")
	}
	p := filepath.Join(s.cfg.ReposDir, project+".fossil")
	if st, err := os.Stat(p); err != nil || st.IsDir() {
		return "", errors.New("unknown project")
	}
	return p, nil
}

// users reads the project's Fossil accounts (never their passwords).
func (s *Server) users(project string) ([]User, error) {
	s.mu.Lock()
	if c, ok := s.cache[project]; ok && time.Since(c.at) < 5*time.Second {
		s.mu.Unlock()
		return c.users, nil
	}
	s.mu.Unlock()
	file, err := s.repoFile(project)
	if err != nil {
		return nil, err
	}
	out, err := core.RunFossil(s.cfg.ReposDir, "sql", "--readonly", "-R", file,
		"SELECT json_group_array(json_object('login',login,'caps',cap,'contact',info)) FROM user ORDER BY login")
	if err != nil {
		return nil, err
	}
	// `fossil sql` prints the value in SQL quote style: '...' with ' doubled.
	out = strings.TrimSpace(out)
	if len(out) >= 2 && out[0] == '\'' && out[len(out)-1] == '\'' {
		out = strings.ReplaceAll(out[1:len(out)-1], "''", "'")
	}
	var us []User
	if err := json.Unmarshal([]byte(out), &us); err != nil {
		return nil, errors.New("unexpected answer from Fossil")
	}
	sort.Slice(us, func(i, j int) bool { return us[i].Login < us[j].Login })
	s.mu.Lock()
	s.cache[project] = cachedUsers{at: time.Now(), users: us}
	s.mu.Unlock()
	return us, nil
}

func isProjectAdmin(us []User, email string) bool {
	for _, u := range us {
		if strings.ToLower(u.Login) == email && strings.ContainsAny(u.Caps, "as") {
			return true
		}
	}
	return false
}

// visible lists the projects this person may administer.
func (s *Server) visible(email string) (list []string, global bool) {
	global = s.isGlobalAdmin(email)
	for _, p := range s.projects() {
		if global {
			list = append(list, p)
			continue
		}
		if us, err := s.users(p); err == nil && isProjectAdmin(us, email) {
			list = append(list, p)
		}
	}
	return
}

func (s *Server) allowedEmails(project string) []string {
	if !projectRe.MatchString(project) || s.cfg.EmailsDir == "" {
		return nil
	}
	return readList(filepath.Join(s.cfg.EmailsDir, project+".txt"))
}

// ---- HTTP ----

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// Handler is the whole site.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	auth := func(h func(w http.ResponseWriter, r *http.Request, email string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			email, ok := s.identity(r)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
				return
			}
			h(w, r, email)
		}
	}
	// project endpoints: the person must administer that project
	proj := func(h func(w http.ResponseWriter, project string, us []User)) http.HandlerFunc {
		return auth(func(w http.ResponseWriter, r *http.Request, email string) {
			project := r.URL.Query().Get("project")
			if _, err := s.repoFile(project); err != nil {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown project"})
				return
			}
			us, err := s.users(project)
			if err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
				return
			}
			if !s.isGlobalAdmin(email) && !isProjectAdmin(us, email) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "not an administrator of this project"})
				return
			}
			h(w, project, us)
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if _, ok := s.identity(r); !ok {
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(web.Admin)
	})
	// installable on a phone's home screen; static, nothing private in them
	mux.HandleFunc("/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		_, _ = w.Write([]byte(`{"name":"ConfigMagic administration","short_name":"ConfigMagic","start_url":"/","display":"standalone","background_color":"#f6f7f9","theme_color":"#5b3fd1","icons":[{"src":"/icon.svg","sizes":"any","type":"image/svg+xml","purpose":"any"}]}`))
	})
	mux.HandleFunc("/icon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(web.AdminIcon)
	})
	mux.HandleFunc("/api/whoami", auth(func(w http.ResponseWriter, r *http.Request, email string) {
		list, global := s.visible(email)
		if list == nil {
			list = []string{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"email": email, "global": global, "projects": list})
	}))
	mux.HandleFunc("/api/users", proj(func(w http.ResponseWriter, project string, us []User) {
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "users": us})
	}))
	mux.HandleFunc("/api/emails", proj(func(w http.ResponseWriter, project string, us []User) {
		have := map[string]bool{}
		for _, u := range us {
			have[strings.ToLower(u.Login)] = true
		}
		type row struct {
			Email      string `json:"email"`
			HasAccount bool   `json:"has_account"`
		}
		rows := []row{}
		for _, e := range s.allowedEmails(project) {
			rows = append(rows, row{e, have[e]})
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "emails": rows})
	}))
	mux.HandleFunc("/api/skin", proj(func(w http.ResponseWriter, project string, us []User) {
		f, _ := s.repoFile(project)
		st, err := core.SkinStatus(filepath.Dir(f), f, core.SkinOptions{})
		if err != nil {
			s.failed(project, "read skin", err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the skin (details in the server log)"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "skin": st})
	}))
	s.writeRoutes(mux)
	return mux
}
