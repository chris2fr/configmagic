package adminsrv

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

// The hub's API is under /api/, one project's part under /api/projects/<id>/:
//
//	/api/me                      who is signed in; /api/me/tokens their tokens
//	/api/www                     what the website shows of who is signed in
//	/api/projects                the list
//	/api/projects/<id>/users     also access/…, settings/…, wiki, tickets, forum, chat, downloads
//	/api/hub/…                   Configmagic itself: admins, trash, requests, the website
//	/api/connect/…               installed apps
//	/api/console/…               files on the server
//
// Sign-in is under /auth/: /auth/connect for an app, /auth/login?back= for a website. The
// earlier addresses answer as before, for the apps and pages that know only those, so each
// address here is rewritten to the one that serves it.

var (
	// what one project has, by the word after its name; anything else is in its repository
	projectAccess   = []string{"emails", "visibility", "requests", "keys"}
	projectSettings = []string{"details", "skin", "search"}
	hubAPI          = []string{"admins", "trash", "project-requests", "request", "build", "www"}
)

// apiAddresses answers the addresses above with next, which serves the earlier ones.
func (s *Server) apiAddresses(console bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		at, project := "", ""
		switch {
		case p == "/auth/handoff":
			s.handoffPage(w, r)
			return
		case p == "/auth/connect":
			email, ok := s.identity(r)
			if !ok {
				s.signInFirst(w, r)
				return
			}
			s.connectPage(w, r, email)
			return
		case p == "/auth/login" && r.URL.Query().Get("back") != "":
			at = "/site/login"
		case p == "/api/me":
			at = "/admin/api/whoami"
		case p == "/api/www":
			at = "/api/site"
		case p == "/api/me/tokens" || strings.HasPrefix(p, "/api/me/tokens/"):
			at = "/admin/api" + strings.TrimPrefix(p, "/api/me")
		case strings.HasPrefix(p, "/api/connect/"):
			at = "/admin" + p
		case strings.HasPrefix(p, "/auth/api/connect/"): // an installed app, told to sign in at /auth/connect
			at = "/admin" + strings.TrimPrefix(p, "/auth")
		case console && strings.HasPrefix(p, "/api/console/"):
			at = "/console/api/" + strings.TrimPrefix(p, "/api/console/")
		case strings.HasPrefix(p, "/api/hub/"):
			rest := strings.TrimPrefix(p, "/api/hub/")
			if first, _, _ := strings.Cut(rest, "/"); slices.Contains(hubAPI, first) {
				at = "/admin/api/" + rest
			}
		case strings.HasPrefix(p, "/api/projects/"):
			name, rest := s.splitProject(strings.TrimPrefix(p, "/api/projects/"))
			if name == "" {
				writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown project"})
				return
			}
			at, project = "/admin/api/"+projectAPI(rest), name
		}
		if at == "" {
			next.ServeHTTP(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = at, ""
		if project != "" {
			if !inProject(w, r2, project) {
				return
			}
		}
		next.ServeHTTP(w, r2)
	})
}

// signInFirst sends a browser to sign in and back to the address it asked for.
func (s *Server) signInFirst(w http.ResponseWriter, r *http.Request) {
	if c, ok := s.cfg.Auth.(auth.Challenger); ok && c.Challenge(w, r) {
		return
	}
	http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
}

// splitProject takes a project's name, which may hold a folder, off the front of a path.
func (s *Server) splitProject(path string) (name, rest string) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i := len(parts) - 1; i > 0; i-- {
		n := strings.Join(parts[:i], "/")
		if projectPage("/"+n) && s.isProject(n) {
			return s.fullName(n), strings.Join(parts[i:], "/")
		}
	}
	return "", ""
}

// projectAPI is the earlier name, under /admin/api/, of what follows a project's name.
func projectAPI(rest string) string {
	first, after, _ := strings.Cut(rest, "/")
	second, _, _ := strings.Cut(after, "/")
	switch {
	case first == "users":
		return rest
	case first == "access" && slices.Contains(projectAccess, second):
		return after
	case first == "settings" && slices.Contains(projectSettings, second):
		return after
	case first == "downloads":
		return "repo/uv" + strings.TrimPrefix(rest, "downloads")
	}
	return "repo/" + rest
}

// inProject names the project in the request, as the handlers read it: in the address for
// what is read, in the JSON for a change. The address decides, whatever the body says.
func inProject(w http.ResponseWriter, r *http.Request, project string) bool {
	q := r.URL.Query()
	q.Set("project", project)
	r.URL.RawQuery = q.Encode()
	if r.Method != http.MethodPost || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return true
	}
	body := map[string]json.RawMessage{}
	// the largest thing sent is a download of 20 MB, in base64
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 30<<20)).Decode(&body); err != nil || body == nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
		return false
	}
	for k := range body { // the decoder of a handler would take "Project" for "project"
		if strings.EqualFold(k, "project") {
			delete(body, k)
		}
	}
	name, _ := json.Marshal(project)
	body["project"] = name
	out, err := json.Marshal(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
		return false
	}
	r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(out)), int64(len(out))
	r.Header.Set("Content-Length", strconv.Itoa(len(out)))
	return true
}
