package guiserver

import (
	"encoding/json"
	"net/http"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/repoview"
)

// The "Base" views, as in the desktop app (desktop/base.go).
func (s *server) baseRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/baseinfo", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return repoview.Info(d), nil
	})))
	mux.HandleFunc("/api/base", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		var call repoview.Call
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&call); err != nil {
			return nil, err
		}
		return repoview.Do(d, call)
	}))))
	// a download link of the page: always something to save, never shown on this address
	mux.HandleFunc("/api/basefile", s.guard(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		d, err := core.GroupDir(q.Get("group"))
		var data []byte
		var name string
		if err == nil {
			data, name, err = repoview.File(d, q.Get("where"), q.Get("ref"), q.Get("name"))
		}
		if err != nil {
			writeJSON(w, nil, err)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Disposition", repoview.Attachment(name))
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "sandbox")
		_, _ = w.Write(data)
	}))
}
