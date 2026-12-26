package adminsrv

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

// The project's website (--website-origin) shows who is signed in and their projects. It is
// another address than the hub's, so the browser asks here with the person's session; only the
// websites named may read the answer.

// websiteRoutes are /api/site, the answer, and /site/login, which signs in and goes back.
func (s *Server) websiteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/site", s.siteAccount)
	mux.HandleFunc("/site/login", s.siteLogin)
}

type siteProject struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Visibility string `json:"visibility"`
}

func (s *Server) siteAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Origin")
	if origin := r.Header.Get("Origin"); origin != "" && slices.Contains(s.cfg.WebsiteOrigins, origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	email, ok := s.identity(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"signed_in": false})
		return
	}
	list := []siteProject{}
	for _, e := range s.Directory(email) {
		// a protected project one is not a member of cannot be opened: it is left out
		if e.Role == "visitor" && e.Visibility != Public {
			continue
		}
		list = append(list, siteProject{Name: s.urlName(e.Name), Path: FossilPrefix + "/" + s.urlName(e.Name), Visibility: s.visibility(e.Name)})
	}
	answer := map[string]any{"signed_in": true, "name": email, "projects": list, "hub_admin": s.isGlobalAdmin(email)}
	// the skin's gear: whether this person administers the project whose page they are on
	if at := r.URL.Query().Get("at"); at != "" {
		name := strings.Trim(strings.TrimPrefix(at, FossilPrefix+"/"), "/")
		answer["project_admin"] = projectPage("/"+name) && s.isProject(name) && s.MayAdminister(email, s.fullName(name))
	}
	writeJSON(w, http.StatusOK, answer)
}

// ownOrigin says whether u is an address of the hub itself, which serves a website too (/www/).
func (s *Server) ownOrigin(u *url.URL) bool {
	own, err := url.Parse(s.cfg.PublicURL)
	return err == nil && own.Host != "" && u.Scheme == own.Scheme && strings.EqualFold(u.Host, own.Host)
}

// siteLogin sends a signed-in person back to the page of the website they came from.
func (s *Server) siteLogin(w http.ResponseWriter, r *http.Request) {
	back := r.URL.Query().Get("back")
	u, err := url.Parse(back)
	// only to a page of this server (where its projects' pages are) or of a website that was
	// named, or this would send people anywhere
	here := err == nil && u.Scheme == "" && u.Host == "" && strings.HasPrefix(back, "/") && !strings.HasPrefix(back, "//")
	if err != nil || u.User != nil || strings.ContainsAny(back, "\\\r\n") || (!here && !s.ownOrigin(u) && !slices.Contains(s.cfg.WebsiteOrigins, u.Scheme+"://"+u.Host)) {
		http.Error(w, "This address is not one of the project's websites.", http.StatusBadRequest)
		return
	}
	if _, ok := s.identity(r); !ok {
		if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
			return
		}
		http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
		return
	}
	http.Redirect(w, r, u.String(), http.StatusFound)
}
