package guiserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/repoview"
)

// The "Base" views, as in the desktop app (desktop/base.go).
func (s *server) baseRoutes(mux *http.ServeMux) {
	target := func(r *http.Request) (repoview.Target, error) {
		return repoview.Resolve(r.URL.Query().Get("group"), r.URL.Query().Get("server"))
	}
	mux.HandleFunc("/api/baseinfo", s.guard(func(w http.ResponseWriter, r *http.Request) {
		t, err := target(r)
		if err != nil {
			writeJSON(w, nil, err)
			return
		}
		writeJSON(w, repoview.Info(t), nil)
	}))
	mux.HandleFunc("/api/base", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		var call repoview.Call
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 28<<20)).Decode(&call); err != nil {
			writeJSON(w, nil, err)
			return
		}
		t, err := target(r)
		var out any
		if err == nil {
			out, err = repoview.Do(t, call)
		}
		writeJSON(w, out, err)
	})))
	mux.HandleFunc("/api/work", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		var args map[string]string
		// no body when there is nothing to say
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 64<<10)).Decode(&args); err != nil && !errors.Is(err, io.EOF) {
			writeJSON(w, nil, err)
			return
		}
		out, err := core.Work(r.URL.Query().Get("group"), r.URL.Query().Get("op"), args)
		writeJSON(w, out, err)
	})))
	// a download link of the page: always something to save, never shown on this address
	mux.HandleFunc("/api/basefile", s.guard(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		t, err := target(r)
		var data []byte
		var name string
		if err == nil {
			data, name, err = repoview.File(t, q.Get("where"), q.Get("ref"), q.Get("name"))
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
