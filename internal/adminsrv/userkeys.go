package adminsrv

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"filippo.io/age"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
)

// The public keys of a person's devices (design/vault-keys.md), kept like the settings in the Hub's
// own project file, where neither a clone nor a sync takes them. They are not in a project's
// files, where whoever may write could put their own key under another's name.
const userKeysTable = "fx_configmagic_hub_userkeys"

const maxUserKeys = 10

var errTooManyKeys = errors.New("an account has room for ten device keys: remove one first")

func (s *Server) readUserKeys(email string) ([]core.PublishedKey, error) {
	out := []core.PublishedKey{}
	dir, repo, err := s.hubRepo()
	if err != nil {
		return out, err
	}
	r := &repoReader{dir: dir, file: repo}
	var there []string
	if err := r.rows("SELECT json_quote(name) AS j FROM sqlite_schema WHERE name="+sqlText(userKeysTable), &there); err != nil || len(there) == 0 {
		return out, err
	}
	err = r.rows("SELECT json_object('id',id,'name',name,'recipient',recipient,'signer',signer,'added',ctime) AS j FROM "+
		userKeysTable+" WHERE email="+sqlText(strings.ToLower(email)), &out)
	sort.Slice(out, func(i, j int) bool { return out[i].Added < out[j].Added })
	return out, err
}

func (s *Server) addUserKey(email, name, recipient, signer string) error {
	dir, repo, err := s.hubRepo()
	if err != nil {
		return err
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	have, err := s.readUserKeys(email)
	if err != nil {
		return err
	}
	id := core.Fingerprint(recipient, signer)
	for _, k := range have {
		if k.ID == id {
			return nil
		}
	}
	if len(have) >= maxUserKeys {
		return errTooManyKeys
	}
	_, err = core.RunFossil(dir, "sql", "-R", repo,
		"CREATE TABLE IF NOT EXISTS "+userKeysTable+"(email TEXT, id TEXT, name TEXT, recipient TEXT, signer TEXT, ctime INTEGER, PRIMARY KEY(email,id));"+
			"INSERT INTO "+userKeysTable+" VALUES("+sqlText(strings.ToLower(email))+","+sqlText(id)+","+sqlText(name)+","+
			sqlText(recipient)+","+sqlText(signer)+",CAST(strftime('%s','now') AS INTEGER));")
	return err
}

func (s *Server) removeUserKey(email, id string) error {
	dir, repo, err := s.hubRepo()
	if err != nil {
		return err
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	if have, err := s.readUserKeys(email); err != nil || len(have) == 0 {
		return err
	}
	_, err = core.RunFossil(dir, "sql", "-R", repo,
		"DELETE FROM "+userKeysTable+" WHERE email="+sqlText(strings.ToLower(email))+" AND id="+sqlText(id))
	return err
}

// keyOwner is who may change their own keys: a person signed in, or the app they connected. A sync
// token, which is handed to scripts and other programs, may not.
func (s *Server) keyOwner(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, err := s.cfg.Auth.Identity(r)
	if err != nil || id == nil || id.Email == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
		return "", false
	}
	if id.Source == "token" {
		store := auth.FindTokens(s.cfg.Auth)
		tok, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		app := false
		if store != nil && bearer {
			rec, found := store.Lookup(tok)
			app = found && strings.HasPrefix(rec.Label, appTokenLabel)
		}
		if !app {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "a sync token cannot manage device keys; sign in with your account"})
			return "", false
		}
	}
	return id.Email, true
}

func (s *Server) userKeysRoutes(mux *http.ServeMux) {
	answer := func(w http.ResponseWriter, email string) {
		keys, err := s.readUserKeys(email)
		if err != nil {
			s.keyFailed(w, "read a person's keys", err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"keys": keys})
	}
	body := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" ||
			json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(v) != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return false
		}
		return true
	}
	mux.HandleFunc("/api/me/keys", func(w http.ResponseWriter, r *http.Request) {
		email, ok := s.keyOwner(w, r)
		if !ok {
			return
		}
		if r.Method == http.MethodPost {
			var c struct{ Name, Recipient, Signer string }
			if !body(w, r, &c) {
				return
			}
			rcpt, err := age.ParseX25519Recipient(c.Recipient)
			sig, serr := base64.StdEncoding.DecodeString(c.Signer)
			if err != nil || serr != nil || len(sig) != 32 || rcpt.String() != c.Recipient ||
				len(c.Name) > 64 || strings.IndexFunc(c.Name, func(x rune) bool { return !unicode.IsPrint(x) }) >= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "this is not a device key"})
				return
			}
			if err := s.addUserKey(email, c.Name, c.Recipient, base64.StdEncoding.EncodeToString(sig)); err != nil {
				s.keyFailed(w, "keep a person's key", err)
				return
			}
			s.audit(email, "", "key-add", strconv.Quote(c.Name)+" "+core.Fingerprint(c.Recipient, c.Signer))
		}
		answer(w, email)
	})
	mux.HandleFunc("/api/me/keys/remove", func(w http.ResponseWriter, r *http.Request) {
		email, ok := s.keyOwner(w, r)
		if !ok {
			return
		}
		var c struct{ ID string }
		if !body(w, r, &c) {
			return
		}
		if err := s.removeUserKey(email, c.ID); err != nil {
			s.keyFailed(w, "remove a person's key", err)
			return
		}
		s.audit(email, "", "key-remove", strconv.Quote(c.ID))
		answer(w, email)
	})
}

func (s *Server) keyFailed(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, errTooManyKeys):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
	case errors.Is(err, errNoHubProject):
		writeJSON(w, http.StatusNotImplemented, map[string]any{"error": "this server keeps no keys: it has no project of its own"})
	default:
		s.failed("", what, err, "")
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not keep or read the keys (details in the server log)"})
	}
}
