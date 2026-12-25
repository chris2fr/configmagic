package console

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"regexp"

	"github.com/chris2fr/configmagic/web"
)

// the page itself: "/", or "/<project>" to open on that project (the page checks the name)
var pageRe = regexp.MustCompile(`^/$|^(/[A-Za-z0-9][A-Za-z0-9._-]*){1,3}$`)

type request struct {
	Project string `json:"project"`
	Area    string `json:"area"`
	Path    string `json:"path"`
	To      string `json:"to"`
	Text    string `json:"text"`
	Base    string `json:"base"`
	Message string `json:"message"`
	Force   bool   `json:"force"`
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	var u userError
	if errors.As(err, &u) {
		reply(w, u.code, map[string]any{"error": u.text})
		return
	}
	// what Fossil or the system said may name folders of the server: it goes to the log only
	log.Printf("console: %v", err)
	reply(w, 500, map[string]any{"error": "this did not work (details in the server log)"})
}

// Handler serves the page and what it calls. who gives the signed-in e-mail of a request.
func (c *Console) Handler(who func(*http.Request) (string, bool)) http.Handler {
	mux := http.NewServeMux()

	signed := func(h func(w http.ResponseWriter, r *http.Request, email string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			email, ok := who(r)
			if !ok {
				reply(w, 401, map[string]any{"error": "not signed in"})
				return
			}
			h(w, r, email)
		}
	}
	// reading: the person's rights, then the copy, locked while it is looked at
	get := func(h func(w http.ResponseWriter, r *http.Request, ref copyRef) (any, error)) http.HandlerFunc {
		return signed(func(w http.ResponseWriter, r *http.Request, email string) {
			q := r.URL.Query()
			ref, err := c.ref(email, q.Get("project"), q.Get("area"))
			if err != nil {
				fail(w, err)
				return
			}
			defer c.lock(ref)()
			if err := c.need(ref); err != nil {
				fail(w, err)
				return
			}
			v, err := h(w, r, ref)
			if err != nil {
				fail(w, err)
			} else if v != nil {
				reply(w, 200, v)
			}
		})
	}
	// changing: also a header that another site's page cannot send
	forged := func(r *http.Request) bool {
		site := r.Header.Get("Sec-Fetch-Site")
		return r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" || (site != "" && site != "same-origin")
	}
	post := func(needCopy bool, h func(ref copyRef, q request) (any, error)) http.HandlerFunc {
		return signed(func(w http.ResponseWriter, r *http.Request, email string) {
			var q request
			if forged(r) || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2*textLimit+4096)).Decode(&q) != nil {
				reply(w, 400, map[string]any{"error": "bad request"})
				return
			}
			ref, err := c.ref(email, q.Project, q.Area)
			if err != nil {
				fail(w, err)
				return
			}
			defer c.lock(ref)()
			if needCopy {
				if err := c.need(ref); err != nil {
					fail(w, err)
					return
				}
			}
			v, err := h(ref, q)
			c.changed(ref)
			if err != nil {
				fail(w, err)
				return
			}
			if v == nil {
				v = map[string]any{"ok": true}
			}
			reply(w, 200, v)
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !pageRe.MatchString(r.URL.Path) || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(web.Console)
	})
	mux.HandleFunc("/api/", http.NotFound)
	mux.HandleFunc("/api/projects", signed(func(w http.ResponseWriter, r *http.Request, email string) {
		reply(w, 200, map[string]any{"email": email, "projects": c.projects(email), "version": c.cfg.Version})
	}))
	mux.HandleFunc("/api/open", post(false, func(ref copyRef, _ request) (any, error) { return nil, c.open(ref) }))
	mux.HandleFunc("/api/wait", signed(func(w http.ResponseWriter, r *http.Request, email string) {
		q := r.URL.Query()
		ref, err := c.ref(email, q.Get("project"), q.Get("area"))
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, 200, map[string]any{"stamp": c.wait(r.Context(), ref, q.Get("since"))})
	}))
	mux.HandleFunc("/api/files", get(func(_ http.ResponseWriter, _ *http.Request, ref copyRef) (any, error) {
		c.refresh(ref)
		return c.status(ref)
	}))
	mux.HandleFunc("/api/file", get(func(_ http.ResponseWriter, r *http.Request, ref copyRef) (any, error) {
		return c.read(ref, r.URL.Query().Get("path"))
	}))
	mux.HandleFunc("/api/diff", get(func(_ http.ResponseWriter, r *http.Request, ref copyRef) (any, error) {
		d, err := c.diff(ref, r.URL.Query().Get("path"))
		return map[string]any{"diff": d}, err
	}))
	mux.HandleFunc("/api/download", get(func(w http.ResponseWriter, r *http.Request, ref copyRef) (any, error) {
		p := r.URL.Query().Get("path")
		full, err := ref.inside(p)
		if err != nil {
			return nil, err
		}
		st, err := os.Lstat(full)
		if err != nil || !st.Mode().IsRegular() {
			return nil, refuse(404, "no such file")
		}
		b, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		// a file of a project is never shown by this site, only handed over
		h := w.Header()
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(p)}))
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "sandbox")
		_, _ = io.Copy(w, bytes.NewReader(b))
		return nil, nil
	}))
	mux.HandleFunc("/api/save", post(true, func(ref copyRef, q request) (any, error) {
		if len(q.Text) > textLimit {
			return nil, refuse(413, "the text is too large")
		}
		if err := c.write(ref, q.Path, []byte(q.Text), q.Base, true); err != nil {
			return nil, err
		}
		t, err := c.read(ref, q.Path)
		return map[string]any{"ok": true, "base": t.Base}, err
	}))
	mux.HandleFunc("/api/upload", signed(func(w http.ResponseWriter, r *http.Request, email string) {
		if forged(r) {
			reply(w, 400, map[string]any{"error": "bad request"})
			return
		}
		q := r.URL.Query()
		ref, err := c.ref(email, q.Get("project"), q.Get("area"))
		if err != nil {
			fail(w, err)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, c.cfg.MaxFile))
		if err != nil {
			fail(w, refuse(413, "the file is too large"))
			return
		}
		defer c.lock(ref)()
		if err := c.need(ref); err != nil {
			fail(w, err)
			return
		}
		p, base := q.Get("path"), ""
		if q.Get("replace") == "1" {
			full, err := ref.inside(p)
			if err != nil {
				fail(w, err)
				return
			}
			if old, err := os.ReadFile(full); err == nil {
				base = hashOf(old)
			}
		}
		if err := c.write(ref, p, data, base, false); err != nil {
			fail(w, err)
			return
		}
		reply(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/rename", post(true, func(ref copyRef, q request) (any, error) { return nil, c.rename(ref, q.Path, q.To) }))
	mux.HandleFunc("/api/delete", post(true, func(ref copyRef, q request) (any, error) { return nil, c.remove(ref, q.Path) }))
	mux.HandleFunc("/api/discard", post(true, func(ref copyRef, q request) (any, error) { return nil, c.discard(ref, q.Path) }))
	mux.HandleFunc("/api/commit", post(true, func(ref copyRef, q request) (any, error) { return nil, c.commit(ref, q.Message) }))
	mux.HandleFunc("/api/update", post(true, func(ref copyRef, _ request) (any, error) {
		out, err := c.update(ref)
		return map[string]any{"output": out}, err
	}))
	mux.HandleFunc("/api/close", post(false, func(ref copyRef, q request) (any, error) { return nil, c.close(ref, q.Force) }))
	return mux
}
