package adminsrv

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
)

// Access keys on the administration site (see auth/keys.go). At the door a key becomes one of
// two Fossil accounts of the project, so that Fossil itself refuses what a reader may not do.
const (
	keyReader = "cm-key-read"
	keyWriter = "cm-key-write"
)

var keyCaps = map[string]string{keyReader: "ghjor2", keyWriter: "fghijkmnorwc234C"} // the forum too (2, 3, 4) and the chat (C); never admin or setup

func (s *Server) keyStore() *auth.KeyStore {
	if t := auth.FindTokens(s.cfg.Auth); t != nil {
		return t.Keys()
	}
	return nil
}

// keyAccount makes sure the project has the account a key acts as, with its rights and no more.
func (s *Server) keyAccount(project string, write bool, us []User) error {
	login := keyReader
	if write {
		login = keyWriter
	}
	f, err := s.repoFile(project)
	if err != nil {
		return err
	}
	d := filepath.Dir(f)
	have := false
	for _, u := range us {
		have = have || u.Login == login
	}
	if !have {
		pw := make([]byte, 24) // nobody ever signs in with it
		if _, err := rand.Read(pw); err != nil {
			return err
		}
		if _, err := core.RunFossil(d, "user", "new", login, "access keys", hex.EncodeToString(pw), "-R", f); err != nil {
			return errors.New("could not create the account for the key")
		}
	}
	if _, err := core.RunFossil(d, "user", "capabilities", login, keyCaps[login], "-R", f); err != nil {
		return errors.New("could not set the rights of the key")
	}
	return nil
}

// accessKey is the access key a request carries, if any: as a bearer token, or as the password
// of HTTP Basic (all that Fossil itself can send), where the user name means nothing.
func accessKey(r *http.Request) (string, bool) {
	if t, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && strings.HasPrefix(t, auth.KeyPrefix) {
		return t, true
	}
	if _, p, ok := r.BasicAuth(); ok && strings.HasPrefix(p, auth.KeyPrefix) {
		return p, true
	}
	return "", false
}

// checkKey answers the gate for a request that carries an access key.
func (s *Server) checkKey(w http.ResponseWriter, r *http.Request, key string) {
	login, _, code := s.keyLogin(key, r.Header.Get("X-Original-URI"))
	if code != 0 {
		if code == http.StatusUnauthorized {
			w.Header().Set("WWW-Authenticate", `Basic realm="configmagic", charset="UTF-8"`)
		}
		http.Error(w, s.keyRefusal(key), code)
		return
	}
	w.Header().Set("X-Auth-Request-Email", login)
	w.WriteHeader(http.StatusNoContent)
}

// keyLogin says what a key may do at the address asked for: the account it acts as there and
// its project, or the status to refuse with (401 unknown key, 403 elsewhere).
func (s *Server) keyLogin(key, path string) (login, project string, refused int) {
	store := s.keyStore()
	if store == nil {
		return "", "", http.StatusUnauthorized
	}
	k, ok := store.Find(key)
	if !ok {
		return "", "", http.StatusUnauthorized
	}
	// a path that says one project and could be read as another is refused outright
	p := path
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if p == "" || strings.ContainsAny(p, `%\`) || strings.Contains(p, "//") || strings.Contains(p+"/", "/../") || strings.Contains(p+"/", "/./") {
		return "", "", http.StatusForbidden
	}
	if project = s.projectOfPath(p); !k.Opens(project) || !s.keyBacked(k) {
		return "", "", http.StatusForbidden
	}
	if k.Write {
		return keyWriter, project, 0
	}
	return keyReader, project, 0
}

// keyBacked says whether the person who made the key still may: a key stops with their rights.
// One for several projects takes an administrator of every project.
func (s *Server) keyBacked(k auth.AccessKey) bool {
	if s.isGlobalAdmin(k.By) {
		return true
	}
	if len(k.More) > 0 {
		return false
	}
	us, err := s.users(k.Project)
	return err == nil && isProjectAdmin(us, k.By)
}

// keyRefusal is what a refused key is told. Only somebody who holds a live key learns what it
// opens, so that a key saved for the wrong place shows itself at once.
func (s *Server) keyRefusal(key string) string {
	const no = "This access key does not open this address."
	store := s.keyStore()
	if store == nil {
		return no
	}
	k, ok := store.Find(key)
	switch {
	case !ok:
		return "This access key is unknown or has expired."
	case !s.keyBacked(k):
		return "This access key no longer works: the person who made it has lost the right to."
	}
	opens := []string{}
	for _, p := range k.Projects() {
		if u := s.projectURL(p); u != "" {
			p = u
		}
		opens = append(opens, p)
	}
	rights := "read only"
	if k.Write {
		rights = "read and write"
	}
	return no + " It opens " + strings.Join(opens, ", ") + " (" + rights + ")."
}

func (s *Server) keyRoutes(mux *http.ServeMux) {
	store := s.keyStore()
	// administrators of the project, signed in as themselves: a sync token makes no key
	human := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if store == nil {
				writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "keys": []any{}})
				return
			}
			if id, err := s.cfg.Auth.Identity(r); err == nil && id != nil && id.Source == "token" {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "a sync token cannot create or list access keys; sign in with your account"})
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/api/keys", human(func(w http.ResponseWriter, r *http.Request) {
		email, ok := s.identity(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
			return
		}
		project := r.URL.Query().Get("project")
		if _, err := s.repoFile(project); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown project"})
			return
		}
		us, err := s.users(project)
		if err != nil || (!s.isGlobalAdmin(email) && !isProjectAdmin(us, email)) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "not an administrator of this project"})
			return
		}
		l, err := store.List(project)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the access keys (details in the server log)"})
			s.failed(project, "list keys", err, "")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"enabled": true, "keys": l, "url": s.projectURL(project)})
	}))
	mux.HandleFunc("/api/keys/new", human(s.post(func(c change, actor string, global bool, us []User) (any, int, error) {
		if len(c.More) > 0 && !global {
			return nil, 403, errors.New("only a Hub Admin makes a key for several projects")
		}
		if len(c.More) >= auth.MaxKeyProjects {
			return nil, 400, errors.New("one key opens ten projects at most")
		}
		// every project is looked at before anything is made in any of them
		users := map[string][]User{c.Project: us}
		for _, p := range c.More {
			if _, err := s.repoFile(p); err != nil {
				return nil, 404, errors.New("unknown project")
			}
			if _, done := users[p]; done {
				continue
			}
			u, err := s.users(p)
			if err != nil {
				return nil, 502, err
			}
			users[p] = u
		}
		for p, u := range users {
			if err := s.keyAccount(p, c.Write, u); err != nil {
				return nil, 500, err
			}
			s.invalidate(p)
		}
		key, rec, err := store.Mint(c.Project, c.Write, c.Hours, c.Label, actor, c.More...)
		if err != nil {
			return nil, 400, err
		}
		what := "read"
		if rec.Write {
			what = "write"
		}
		for _, p := range rec.Projects() {
			s.audit(actor, p, "key-new", rec.ID+" "+what+" until "+time.Unix(rec.Expires, 0).UTC().Format(time.RFC3339))
		}
		// the only time the key is shown
		return map[string]any{"key": key, "id": rec.ID, "expires": rec.Expires, "url": s.projectURL(c.Project)}, 200, nil
	})))
	mux.HandleFunc("/api/keys/revoke", human(s.post(func(c change, actor string, _ bool, _ []User) (any, int, error) {
		found, err := store.Revoke(c.Project, c.ID)
		if err != nil {
			return nil, 500, s.failed(c.Project, "revoke key", err, "could not revoke the access key")
		}
		if !found {
			return nil, 404, errors.New("unknown access key")
		}
		s.audit(actor, c.Project, "key-revoke", c.ID)
		return map[string]any{"ok": true}, 200, nil
	})))
}
