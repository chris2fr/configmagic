package adminsrv

import (
	"net/http"
	"path/filepath"

	"github.com/chris2fr/configmagic/internal/core"
)

// The console is a beta feature, off by default: its links are shown to a person who switched
// it on for themselves, or in a project whose administrator switched it on.

// consoleSetting is the project's own switch, kept in its repository.
const consoleSetting = "configmagic-console"

// consoleCookie is a person's own switch, in their browser. When preferences get a home of
// their own, consoleWanted is the one place that reads it.
const consoleCookie = "cm_console"

func (s *Server) consoleForProject(project string) bool {
	return project != "" && s.projectText(project, consoleSetting) == "1"
}

func (s *Server) consoleWanted(r *http.Request, project string) bool {
	if !s.console {
		return false
	}
	if c, err := r.Cookie(consoleCookie); err == nil && c.Value == "1" {
		return true
	}
	return s.consoleForProject(project)
}

func (s *Server) consoleBetaRoutes(mux *http.ServeMux, proj func(func(http.ResponseWriter, string, []User)) http.HandlerFunc) {
	mux.HandleFunc("/api/console-beta", proj(func(w http.ResponseWriter, project string, _ []User) {
		writeJSON(w, http.StatusOK, map[string]any{"available": s.console, "on": s.consoleForProject(project)})
	}))
	mux.HandleFunc("/api/console-beta/set", s.post(func(c change, actor string, _ bool, _ []User) (any, int, error) {
		f, err := s.repoFile(c.Project)
		if err != nil {
			return nil, 404, err
		}
		value := "0"
		if c.On {
			value = "1"
		}
		sql := "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('" + consoleSetting + "','" + value + "',now())"
		if _, err := core.RunFossil(filepath.Dir(f), "sql", "-R", f, sql); err != nil {
			return nil, 500, s.failed(c.Project, "switch the console", err, "could not change the setting")
		}
		s.mu.Lock()
		delete(s.descs, c.Project+"\x00"+consoleSetting)
		delete(s.descs, c.Project)
		s.mu.Unlock()
		s.audit(actor, c.Project, "console-beta", value)
		return map[string]any{"ok": true}, 200, nil
	}))
}
