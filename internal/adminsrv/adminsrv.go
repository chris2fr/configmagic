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
	"github.com/chris2fr/configmagic/internal/auth"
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
	ReposDir          string             // folder holding <project>.fossil
	RootFolder        string             // hub: the folder of ReposDir whose projects are at /<name>
	Brand             Brand              // hub: its own name and looks on the pages
	WWWDir            string             // hub: a built static site served at /www/
	ProjectTemplates  bool               // offer a starting template when a new project is asked for
	WebsiteOrigins    []string           // hub: websites that may ask who is signed in, such as https://www.example.org
	PublicURL         string             // hub: the address people reach it at
	NewProjects       bool               // projects may be asked for and are made here
	AlphaSocket       bool               // hub, alpha: live updates and the chat over a WebSocket
	FileeditGlob      string             // files of a new project that may be edited in the browser
	EmailsDir         string             // folder holding <project>.txt, the allowed e-mails (one per line)
	AdminsFile        string             // global administrators, one e-mail per line
	RequestsDir       string             // optional: folder of access requests (one JSON file each) left by a request page
	HostList          string             // optional: one file for a sign-in gate that can read only one list: the union of the lists of projects in subfolders and the administrators
	SkinSSOLogout     string             // sign-out address written into applied skins (optional)
	AuditFile         string             // optional: every change is appended here
	UserHeader        string             // used only when Auth is nil: header the proxy fills with the signed-in e-mail
	Auth              auth.Authenticator // who is asking; nil means the header, trusted from this machine only
	Version           string             // the server's version, said in the discovery document
	Discovery         Discovery          // what the server says about itself
	FrontListen       string             // when set, the front door is served on this address
	FrontHTTPS        bool               // the front door is reached over https (tell Fossil so its links say https)
	FrontMaxProcs     int                // most Fossil processes at once (default 16)
	StateDir          string             // a folder the front door may write: Fossil scripts and home
	RequestPageListen string             // when set, the public request page is served on this address
	HostListEvery     time.Duration      // > 0: the host list is rewritten at this period (it always is at start and after a change)
	AccountsEvery     time.Duration      // > 0: the accounts service runs at start and then this often
	AccountsRevoke    bool               // the accounts service also removes the rights of people who left a list
	ProjectURLs       []string           // optional rules PATTERN=URL giving each project's public address (see projecturl.go)
	ConsoleURLs       []string           // the same, for its page in the console
	Notify            Notify             // optional: e-mail the administrators about access requests
	ChatHook          ChatHook           // hub: optional: what to call when somebody writes in the Hub chat
}

// Server serves the administration site.
type Server struct {
	cfg Config

	vaultLocks vaultLocks

	mu       sync.Mutex
	hostMu   sync.Mutex // one rewrite of the host list at a time
	cache    map[string]cachedUsers
	hubOwn   bool       // this server made, and may use, the Hub's own project
	site     *siteCache // the /www/ project's trunk, as last read
	descs    map[string]cachedText
	looks    map[string]cachedLook
	handoffs connectCodes // one-time links an app opens the Hub with
	codes    sync.Map     // repository file: its project code

	urlRules, consoleRules ProjectURLRules
	console                bool // hub: the console is part of it
	front                  *frontState
	hub                    bool           // served as Configmagic Hub (hub.go)
	local                  *localRepo     // set when serving one repository to the desktop app (local.go)
	sends                  sendLog        // how often each person used the request page
	mail                   sync.WaitGroup // e-mails on their way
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
	// Fossil is run from other folders, so every folder it is given must be absolute.
	for _, p := range []*string{&cfg.ReposDir, &cfg.StateDir} {
		if *p != "" {
			if abs, err := filepath.Abs(*p); err == nil {
				*p = abs
			}
		}
	}
	if cfg.Auth == nil {
		cfg.Auth = &auth.Header{Header: cfg.UserHeader, Trusted: auth.Loopback}
	}
	rules, _ := ParseProjectURLRules(cfg.ProjectURLs) // the command line has already refused bad ones
	consoles, _ := ParseProjectURLRules(cfg.ConsoleURLs)
	return &Server{cfg: cfg, cache: map[string]cachedUsers{}, urlRules: rules, consoleRules: consoles}
}

// A project is a Fossil file under the repositories folder, named by its path without
// ".fossil": "sviatlana", or "team/beta" for team/beta.fossil, up to three levels deep.
// Every part must look like a plain name (no dot first, so no ".." and no hidden folders).
var projectPartRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

const (
	maxProjectDepth = 3
	maxProjects     = 5000
)

func validProject(p string) bool {
	if p == "" || len(p) > 200 {
		return false
	}
	parts := strings.Split(p, "/")
	if len(parts) > maxProjectDepth {
		return false
	}
	for _, x := range parts {
		if !projectPartRe.MatchString(x) {
			return false
		}
	}
	return true
}

// emailsFile is the allowed-e-mail list of a project: its path with "/" written "~"
// (which a project name cannot contain), so team/beta is team~beta.txt.
func (s *Server) emailsFile(project string) string {
	return filepath.Join(s.cfg.EmailsDir, strings.ReplaceAll(project, "/", "~")+".txt")
}

// ---- who is asking ----

// identity is the e-mail of the person asking, lower-cased, from the configured backend.
func (s *Server) identity(r *http.Request) (string, bool) {
	id, err := s.cfg.Auth.Identity(r)
	if err != nil || id == nil || id.Email == "" {
		return "", false
	}
	return id.Email, true
}

// sub is the sign-in service's identifier of who asks, or "" when it gives none.
func (s *Server) sub(r *http.Request) string {
	id, err := s.cfg.Auth.Identity(r)
	if err != nil || id == nil {
		return ""
	}
	return id.Sub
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
	for _, a := range s.globalAdmins() {
		if a == email {
			return true
		}
	}
	return false
}

// ---- projects ----

func (s *Server) projects() []string {
	var out []string
	var walk func(dir, prefix string, depth int)
	walk = func(dir, prefix string, depth int) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if len(out) >= maxProjects {
				return
			}
			n := e.Name()
			switch {
			case e.IsDir(): // a link to a folder is not a folder here: it is never followed
				if depth < maxProjectDepth && projectPartRe.MatchString(n) {
					walk(filepath.Join(dir, n), prefix+n+"/", depth+1)
				}
			case strings.HasSuffix(n, ".fossil"):
				if p := prefix + strings.TrimSuffix(n, ".fossil"); validProject(p) {
					out = append(out, p)
				}
			}
		}
	}
	walk(s.cfg.ReposDir, "", 1)
	sort.Strings(out)
	return out
}

func (s *Server) repoFile(project string) (string, error) {
	if s.local != nil {
		return s.local.file, nil
	}
	if !validProject(project) {
		return "", errors.New("unknown project")
	}
	// the folders on the way must be real folders of the repositories folder, not links out of it
	dir := s.cfg.ReposDir
	parts := strings.Split(project, "/")
	for _, d := range parts[:len(parts)-1] {
		dir = filepath.Join(dir, d)
		if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
			return "", errors.New("unknown project")
		}
	}
	p := filepath.Join(dir, parts[len(parts)-1]+".fossil")
	if st, err := os.Stat(p); err != nil || st.IsDir() {
		return "", errors.New("unknown project")
	}
	return p, nil
}

// users reads the project's Fossil accounts (never their passwords).
func (s *Server) users(project string) ([]User, error) {
	if s.local != nil {
		// whoever has the file may do everything in it
		return []User{{Login: s.local.login, Caps: "s"}}, nil
	}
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

// MayAdminister says whether this person sees the project on the administration site.
func (s *Server) MayAdminister(email, project string) bool {
	email = strings.ToLower(email)
	if s.isGlobalAdmin(email) {
		return true
	}
	us, err := s.users(project)
	return err == nil && isProjectAdmin(us, email)
}

func (s *Server) allowedEmails(project string) []string {
	if !validProject(project) || s.cfg.EmailsDir == "" {
		return nil
	}
	return readList(s.emailsFile(project))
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
	signedIn := func(h func(w http.ResponseWriter, r *http.Request, email string)) http.HandlerFunc {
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
		return signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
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
	s.requestRoutes(mux, proj)
	s.searchRoutes(mux, proj)
	s.discoveryRoutes(mux)
	s.trashRoutes(mux)
	mux.HandleFunc("/api/projects", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		writeJSON(w, http.StatusOK, map[string]any{"api": DiscoveryVersion, "projects": s.withMine(email, s.Directory(email))})
	}))
	if m, ok := s.cfg.Auth.(auth.Router); ok {
		m.Mount(mux) // a backend with sign-in pages of its own
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !projectPage(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		if _, ok := s.identity(r); !ok {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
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
		_, _ = w.Write([]byte(`{"name":"Configmagic administration","short_name":"Configmagic","start_url":"./","display":"standalone","background_color":"#f6f7f9","theme_color":"#5b3fd1","icons":[{"src":"icon.svg","sizes":"any","type":"image/svg+xml","purpose":"any"}]}`))
	})
	mux.HandleFunc("/icon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(web.AdminIcon)
	})
	mux.HandleFunc("/api/whoami", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		list, global := s.visible(email)
		if list == nil {
			list = []string{}
		}
		urls, consoles := map[string]string{}, map[string]string{}
		for _, p := range list {
			if u := s.projectURL(p); u != "" {
				urls[p] = u
			}
			// only for those the console would let in: an administrator may lack the right to write
			if u := s.consoleRules.For(p); u != "" {
				if _, _, ok := s.CheckinRight(email, p); ok && s.consoleWanted(r, p) {
					consoles[p] = u
				}
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"email": email, "global": global, "projects": list, "urls": urls, "consoles": consoles, "console_beta": s.console,
			"version": s.cfg.Version, "skin_version": core.BundledSkinVersion(), "hub": s.hub})
	}))
	mux.HandleFunc("/api/users", proj(func(w http.ResponseWriter, project string, us []User) {
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "users": us})
	}))
	mux.HandleFunc("/api/visibility", proj(func(w http.ResponseWriter, project string, us []User) {
		listed := s.isListed(project)
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "visibility": visibilityOf(us, listed), "by_default": publicByDefault(us, listed)})
	}))
	mux.HandleFunc("/api/emails", proj(func(w http.ResponseWriter, project string, us []User) {
		have := map[string]bool{}
		for _, u := range us {
			have[strings.ToLower(u.Login)] = true
		}
		type row struct {
			Email      string `json:"email"`
			HasAccount bool   `json:"has_account"`
			Everyone   bool   `json:"everyone,omitempty"`
			Pattern    bool   `json:"pattern,omitempty"`
		}
		rows := []row{}
		for _, e := range s.allowedEmails(project) {
			rows = append(rows, row{e, have[e], e == Everyone, domainRe.MatchString(e)})
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "emails": rows})
	}))
	mux.HandleFunc("/api/skin", proj(func(w http.ResponseWriter, project string, us []User) {
		f, _ := s.repoFile(project)
		st, err := core.SkinStatus(filepath.Dir(f), f, s.skinOpts(project, core.SkinOptions{}))
		if err != nil {
			s.failed(project, "read skin", err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the skin (details in the server log)"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "skin": st})
	}))
	s.detailsRoutes(mux, proj)
	s.lookRoutes(mux, proj)
	s.consoleBetaRoutes(mux, proj)
	s.readRoutes(mux)
	s.ticketRoutes(mux)
	s.wikiRoutes(mux)
	s.forumRoutes(mux)
	s.chatRoutes(mux)
	s.wikiMoveRoutes(mux)
	s.uvRoutes(mux)
	s.writeRoutes(mux)
	s.tokenRoutes(mux)
	s.userSettingsRoutes(mux)
	s.userKeysRoutes(mux)
	s.vaultLockRoutes(mux)
	s.adminRoutes(mux)
	s.authCheckRoute(mux)
	s.keyRoutes(mux)
	s.connectRoutes(mux)
	s.handoffRoutes(mux)
	return mux
}

// projectPage says whether path may name a project (/<name>): the page is then served and
// opens on it. It is served whether or not the project exists, so it tells nothing about that.
func projectPage(path string) bool {
	name := strings.Trim(path, "/")
	first, _, _ := strings.Cut(name, "/")
	return name != "" && first != "api" && first != "auth" && !strings.Contains(name, ".")
}
