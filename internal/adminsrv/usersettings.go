package adminsrv

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// What a person chose for themselves, whatever the project: kept by the Hub, in two tables of its
// own project's file (hub.fossil). Fossil leaves tables named fx_ alone, and neither a clone nor a
// sync carries them, so they stay on the server.
const (
	usersTable    = "fx_configmagic_hub_users"
	settingsTable = "fx_configmagic_hub_usersettings"
)

var zoneRe = regexp.MustCompile(`^(UTC|[A-Za-z_]+(/[A-Za-z0-9_+\-]+){1,2})$`)

// userSettings are the settings there are. For each, what its value may be and where it travels
// besides this Hub: apps says the person's desktop and phone are given it. Copying between Hubs
// does not exist; it would be another field here, and the time each row changed says which wins.
var userSettings = map[string]struct {
	shape *regexp.Regexp
	apps  bool
}{"timezone": {zoneRe, true}}

var errNoHubProject = errors.New("this server keeps no settings: it has no project of its own")

// hubRepo is the Hub's own project's file and the folder to run Fossil in.
func (s *Server) hubRepo() (dir, repo string, err error) {
	p := s.hubProject()
	if p == "" {
		return "", "", errNoHubProject
	}
	repo, err = s.repoFile(p)
	return s.cfg.ReposDir, repo, err
}

func (s *Server) readUserSettings(email string) (map[string]string, error) {
	out := map[string]string{}
	dir, repo, err := s.hubRepo()
	if err != nil {
		return out, err
	}
	// nobody has saved anything yet: there is no table to read
	r := &repoReader{dir: dir, file: repo}
	var there []string
	if err := r.rows("SELECT json_quote(name) AS j FROM sqlite_schema WHERE name="+sqlText(settingsTable), &there); err != nil || len(there) == 0 {
		return out, err
	}
	var rows []struct{ Name, Value string }
	if err := r.rows("SELECT json_object('name',name,'value',value) AS j FROM "+settingsTable+" WHERE email="+sqlText(strings.ToLower(email)), &rows); err != nil {
		return out, err
	}
	for _, x := range rows {
		if userSettings[x.Name].apps {
			out[x.Name] = x.Value
		}
	}
	return out, nil
}

func (s *Server) writeUserSetting(email, name, value string) error {
	dir, repo, err := s.hubRepo()
	if err != nil {
		return err
	}
	who := sqlText(strings.ToLower(email))
	writeMu.Lock()
	defer writeMu.Unlock()
	_, err = core.RunFossil(dir, "sql", "-R", repo,
		"CREATE TABLE IF NOT EXISTS "+usersTable+"(email TEXT PRIMARY KEY, ctime INTEGER, mtime INTEGER);"+
			"CREATE TABLE IF NOT EXISTS "+settingsTable+"(email TEXT, name TEXT, value TEXT, mtime INTEGER, PRIMARY KEY(email,name));"+
			"INSERT OR IGNORE INTO "+usersTable+" VALUES("+who+",strftime('%s','now'),strftime('%s','now'));"+
			"UPDATE "+usersTable+" SET mtime=strftime('%s','now') WHERE email="+who+";"+
			"REPLACE INTO "+settingsTable+" VALUES("+who+","+sqlText(name)+","+sqlText(value)+",strftime('%s','now'));")
	return err
}

// userSettingsRoutes: each signed-in person reads and writes their own settings, and no one else's.
func (s *Server) userSettingsRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/me/settings", func(w http.ResponseWriter, r *http.Request) {
		email, ok := s.identity(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
			return
		}
		if r.Method == http.MethodPost {
			var c struct{ Name, Value string }
			if r.Header.Get("X-Requested-With") != "configmagic" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&c) != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
				return
			}
			shape := userSettings[c.Name].shape
			if shape == nil || len(c.Value) > 64 || !shape.MatchString(c.Value) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "no such setting or value"})
				return
			}
			if err := s.writeUserSetting(email, c.Name, c.Value); err != nil {
				s.failed("", "keep a person's setting", err, "")
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not keep the setting (details in the server log)"})
				return
			}
		}
		settings, err := s.readUserSettings(email)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, errNoHubProject) {
				status = http.StatusNotImplemented
			} else {
				s.failed("", "read a person's settings", err, "")
			}
			writeJSON(w, status, map[string]any{"error": "could not read the settings"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"settings": settings})
	})
}
