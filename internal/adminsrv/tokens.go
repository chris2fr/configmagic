package adminsrv

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
)

// Sync tokens (see auth/tokens.go): a signed-in person mints one for plain Fossil. A token cannot
// mint another token (a stolen one would then never run out), and /auth/check lets a gate in
// front of Fossil (nginx auth_request, Caddy forward_auth) accept them.

func (s *Server) tokenRoutes(mux *http.ServeMux) {
	store := auth.FindTokens(s.cfg.Auth)
	if store == nil {
		return
	}
	// who, but not through a token
	human := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		id, err := s.cfg.Auth.Identity(r)
		if err != nil || id == nil || id.Email == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
			return "", false
		}
		if id.Source == "token" {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "a sync token cannot create or list tokens; sign in with your account"})
			return "", false
		}
		return id.Email, true
	}
	mux.HandleFunc("/api/tokens", func(w http.ResponseWriter, r *http.Request) {
		email, ok := human(w, r)
		if !ok {
			return
		}
		l, err := store.List(email)
		if err != nil {
			s.failed("", "list tokens", err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the tokens (details in the server log)"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tokens": l})
	})
	body := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return false
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(v); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return false
		}
		return true
	}
	mux.HandleFunc("/api/tokens/new", func(w http.ResponseWriter, r *http.Request) {
		email, ok := human(w, r)
		if !ok {
			return
		}
		var c struct {
			Label string `json:"label"`
			Days  int    `json:"days"`
		}
		if !body(w, r, &c) {
			return
		}
		if c.Days == 0 {
			c.Days = 90
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		tok, rec, err := store.MintFor(email, s.sub(r), c.Label, c.Days)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.audit(email, "", "token-new", rec.ID+" "+rec.Label)
		// the only time the token is shown
		writeJSON(w, http.StatusOK, map[string]any{"token": tok, "id": rec.ID, "label": rec.Label, "expires": rec.Expires, "user": email})
	})
	mux.HandleFunc("/api/tokens/revoke", func(w http.ResponseWriter, r *http.Request) {
		email, ok := human(w, r)
		if !ok {
			return
		}
		var c struct {
			ID string `json:"id"`
		}
		if !body(w, r, &c) {
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		found, err := store.Revoke(email, c.ID)
		if err != nil {
			s.failed("", "revoke token", err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not revoke the token (details in the server log)"})
			return
		}
		if !found {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown token"})
			return
		}
		s.audit(email, "", "token-revoke", c.ID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
}

// authCheckRoute is for a gate in front of Fossil that asks "is this request allowed?" before
// passing it on (nginx auth_request, Caddy forward_auth). It answers 204 with the e-mail in
// X-Auth-Request-Email when the request carries a valid credential this server understands
// (a sync token as HTTP Basic, a bearer token...) and, when X-Original-URI names a project,
// that person may reach it; 401 with a Basic challenge when there is no valid credential; 403
// when they may not reach the project. It changes nothing and says nothing else.
func (s *Server) authCheckRoute(mux *http.ServeMux) {
	mux.HandleFunc("/auth/check", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if _, pw, ok := r.BasicAuth(); ok && strings.HasPrefix(pw, auth.KeyPrefix) {
			s.checkKey(w, r, pw)
			return
		}
		id, err := s.cfg.Auth.Identity(r)
		// a gate calls this for requests that carry a credential of their own: the e-mail header a
		// proxy fills in (what the person sent, or what an earlier gate said) proves nothing here
		if err != nil || id == nil || id.Email == "" || id.Source == "header" {
			if auth.HasBasic(s.cfg.Auth) {
				w.Header().Set("WWW-Authenticate", `Basic realm="configmagic", charset="UTF-8"`)
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if orig := r.Header.Get("X-Original-URI"); orig != "" {
			p := orig
			if i := strings.IndexAny(p, "?#"); i >= 0 {
				p = p[:i]
			}
			if project := s.projectOfPath(p); project != "" && !s.mayReach(id.Email, project) && s.visibility(project) != Public {
				w.WriteHeader(http.StatusForbidden)
				return
			}
		}
		w.Header().Set("X-Auth-Request-Email", id.Email)
		w.WriteHeader(http.StatusNoContent)
	})
}
