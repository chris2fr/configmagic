package adminsrv

import (
	"net/http"
	"path/filepath"

	"github.com/chris2fr/configmagic/internal/core"
)

// The search of a project's Fossil pages: whether it is on, and turning it on.
func (s *Server) searchRoutes(mux *http.ServeMux, proj func(func(http.ResponseWriter, string, []User)) http.HandlerFunc) {
	mux.HandleFunc("/api/search", proj(func(w http.ResponseWriter, project string, _ []User) {
		f, err := s.repoFile(project)
		on := false
		if err == nil {
			on, err = core.SearchOn(filepath.Dir(f), f)
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the search settings"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"on": on})
	}))
	mux.HandleFunc("/api/search/enable", s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
		f, err := s.repoFile(c.Project)
		if err == nil {
			err = core.EnableSearch(filepath.Dir(f), f)
		}
		if err != nil {
			return nil, 500, s.failed(c.Project, "enable search", err, "could not turn the search on")
		}
		s.audit(actor, c.Project, "search-enable", "")
		return map[string]any{"ok": true}, 200, nil
	}))
}
