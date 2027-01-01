package adminsrv

import (
	"encoding/json"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
)

// Discovery is what a server says about itself at /.well-known/configmagic, so an app that
// was given only a server's address can find the rest. Everything in it is public by
// nature: addresses and the public client id of the device sign-in, never a secret.
type Discovery struct {
	Name       string // the server's name, for people ("Configmagic")
	AdminURL   string // where its administration site is
	RequestURL string // where to ask for access
	SignInType string // "oidc" (browser and device sign-in at an issuer), "bearer" (apps bring a token), "none" or ""
	Issuer     string
	ClientID   string // the public client id the apps use for the device flow
}

// DiscoveryVersion is the version of the discovery document and of the /api/projects answer.
const DiscoveryVersion = "1"

func (s *Server) discoveryDoc() map[string]any {
	d := s.cfg.Discovery
	signin := map[string]any{"type": "none"}
	if d.SignInType != "" {
		signin["type"] = d.SignInType
	}
	if d.Issuer != "" {
		signin["issuer"] = d.Issuer
	}
	if d.ClientID != "" {
		signin["client_id"] = d.ClientID
	}
	doc := map[string]any{
		"name":     firstOr(d.Name, "Configmagic"),
		"server":   "configmagic-server",
		"version":  s.cfg.Version,
		"api":      []string{DiscoveryVersion},
		"signin":   signin,
		"projects": "/api/projects",
	}
	if d.AdminURL != "" {
		doc["admin"] = d.AdminURL
	}
	if d.RequestURL != "" {
		doc["request_access"] = d.RequestURL
	}
	if s.cfg.AlphaSocket {
		doc["websocket"] = true // alpha: live updates and the chat over a WebSocket
	}
	if u := s.appSignIn(); u != "" {
		doc["app_signin"] = u
	}
	return doc
}

func firstOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// discoveryRoutes adds the public discovery document to a mux.
func (s *Server) discoveryRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/.well-known/configmagic", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_ = json.NewEncoder(w).Encode(s.discoveryDoc())
	})
}

// ---- the project directory ----

// DirectoryEntry is one project a person may reach.
type DirectoryEntry struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"` // Fossil's project name, when it says more than the id
	Description string `json:"description,omitempty"`
	Role        string `json:"role"` // "administrator", "contributor" or "reader"
	Account     bool   `json:"account"`
	CloneURL    string `json:"clone_url,omitempty"`
	Secondary   bool   `json:"secondary"`
	Visibility  string `json:"visibility"`     // "private", "protected" or "public"
	Mine        string `json:"mine,omitempty"` // on the person's team: which heading of "My Projects" (myGroupNames)
	Color       string `json:"color,omitempty"`
	Logo        string `json:"logo,omitempty"` // a data: address
	Size        int64  `json:"size,omitempty"` // of the repository file, in bytes; not told to a visitor
}

// Directory lists the projects this person may reach, and those that are protected or public (as visitor): every project for a global
// administrator, otherwise those whose allowed list names them or holds the wildcard. A project they cannot reach
// is not mentioned at all (an account without a place on a list is not looked for: the
// accounts service only makes accounts for people on lists).
func (s *Server) Directory(email string) []DirectoryEntry {
	global := s.isGlobalAdmin(email)
	out := []DirectoryEntry{}
	for _, p := range s.projects() {
		if p == s.hubProject() && s.visibility(p) != Public {
			continue // the Hub's own project is one of the list only once it is public
		}
		listed := false
		for _, e := range s.allowedEmails(p) {
			if entryAllows(e, email) {
				listed = true
				break
			}
		}
		vis := Private
		if !global && !listed {
			// not named anywhere: only a protected or public project is mentioned, as one they may ask about
			if vis = s.visibility(p); vis == Private {
				continue // not mentioned, and no Fossil is asked about them
			}
			out = append(out, DirectoryEntry{Name: p, Title: s.projectTitle(p), Description: s.projectDescription(p), Role: "visitor", CloneURL: s.projectURL(p), Visibility: vis})
			continue
		}
		role, account := "reader", false
		if global {
			role = "administrator"
		}
		if us, err := s.users(p); err == nil {
			all := map[string]string{}
			for _, u := range us {
				all[u.Login] = u.Caps
			}
			for _, u := range us {
				if strings.ToLower(u.Login) != email || u.Caps == "" {
					continue
				}
				account = true
				caps := u.Caps
				if strings.Contains(caps, "u") {
					caps += all["reader"]
				}
				if strings.Contains(u.Caps, "v") {
					caps += all["developer"]
				}
				switch {
				case strings.ContainsAny(caps, "as"):
					role = "administrator"
				case strings.ContainsAny(caps, "cikwnfm"):
					if role != "administrator" {
						role = "contributor"
					}
				}
			}
		}
		out = append(out, DirectoryEntry{Name: p, Title: s.projectTitle(p), Description: s.projectDescription(p), Role: role, Account: account, CloneURL: s.projectURL(p), Visibility: s.visibility(p), Size: s.projectSize(p)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	for i := range out {
		v := s.lookOf(out[i].Name)
		out[i].Color, out[i].Logo = v.Color, v.Logo
	}
	return out
}

type cachedText struct {
	at   time.Time
	text string
}

// projectDescription reads Fossil's own project description.
func (s *Server) projectDescription(project string) string {
	return s.projectText(project, "project-description")
}

// About is a project's long name and what it is for, both "" where it says neither.
func (s *Server) About(project string) (title, description string) {
	return s.projectTitle(project), s.projectText(project, "project-description")
}

// projectTitle is Fossil's project name, the long one; "" when it is only the id again.
func (s *Server) projectTitle(project string) string {
	if t := s.projectText(project, "project-name"); t != project[strings.LastIndex(project, "/")+1:] {
		return t
	}
	return ""
}

// projectText reads one of the project's own settings (cached for a minute).
func (s *Server) projectText(project, setting string) string {
	key := project + "\x00" + setting
	s.mu.Lock()
	if c, ok := s.descs[key]; ok && time.Since(c.at) < time.Minute {
		s.mu.Unlock()
		return c.text
	}
	s.mu.Unlock()
	f, err := s.repoFile(project)
	if err != nil {
		return ""
	}
	out, err := core.RunFossil(s.cfg.ReposDir, "sql", "--readonly", "-R", f,
		"SELECT json_quote(coalesce((SELECT value FROM config WHERE name='"+setting+"'),''))")
	text := ""
	if err == nil {
		out = strings.TrimSpace(out)
		if len(out) >= 2 && out[0] == '\'' && out[len(out)-1] == '\'' {
			out = strings.ReplaceAll(out[1:len(out)-1], "''", "'")
		}
		var v string
		if json.Unmarshal([]byte(out), &v) == nil {
			text = strings.Join(strings.Fields(v), " ")
			if r := []rune(text); len(r) > 300 {
				text = string(r[:300])
			}
		}
	}
	s.mu.Lock()
	if s.descs == nil {
		s.descs = map[string]cachedText{}
	}
	s.descs[key] = cachedText{time.Now(), text}
	s.mu.Unlock()
	return text
}

// projectSize is the size of a project's repository file, or 0 when it cannot be read.
func (s *Server) projectSize(project string) int64 {
	f, err := s.repoFile(project)
	if err != nil {
		return 0
	}
	st, err := os.Stat(f)
	if err != nil {
		return 0
	}
	return st.Size()
}
