package adminsrv

// A project's name and description, read and changed by its administrators, as the desktop app
// does for the copy on the person's computer.

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

func (s *Server) detailsOf(project string) (core.Project, error) {
	f, err := s.repoFile(project)
	if err != nil {
		return core.Project{}, err
	}
	out, err := core.RunFossil(filepath.Dir(f), "sql", "--readonly", "-R", f,
		"SELECT json_array(coalesce((SELECT value FROM config WHERE name='project-name'),''), coalesce((SELECT value FROM config WHERE name='project-description'),''))")
	if err != nil {
		return core.Project{}, err
	}
	var v [2]string
	if err := json.Unmarshal([]byte(unquoteSQL(out)), &v); err != nil {
		return core.Project{}, err
	}
	return core.Project{Name: v[0], Description: v[1]}, nil
}

func (s *Server) detailsRoutes(mux *http.ServeMux, proj func(func(http.ResponseWriter, string, []User)) http.HandlerFunc) {
	mux.HandleFunc("/api/details", proj(func(w http.ResponseWriter, project string, _ []User) {
		p, err := s.detailsOf(project)
		if err != nil {
			s.failed(project, "read details", err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the project’s details"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": project, "name": p.Name, "description": p.Description})
	}))
	mux.HandleFunc("/api/details/set", s.post(func(c change, actor string, _ bool, _ []User) (any, int, error) {
		f, err := s.repoFile(c.Project)
		if err != nil {
			return nil, 404, err
		}
		if err := core.SetProjectFile(filepath.Dir(f), f, core.Project{Name: c.Name, Description: c.Description}); err != nil {
			return nil, 400, s.failed(c.Project, "change details", err, "could not change the project’s details")
		}
		s.mu.Lock()
		delete(s.descs, c.Project)
		s.mu.Unlock()
		s.audit(actor, c.Project, "details", c.Name)
		return map[string]any{"ok": true}, 200, nil
	}))
}

// unquoteSQL undoes the quoting fossil sql puts around a text answer.
func unquoteSQL(out string) string {
	out = strings.TrimSpace(out)
	if len(out) >= 2 && out[0] == '\'' && out[len(out)-1] == '\'' {
		out = strings.ReplaceAll(out[1:len(out)-1], "''", "'")
	}
	return out
}
