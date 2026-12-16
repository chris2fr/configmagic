// Package guiserver is the local web interface: the same pages and API are
// served by `configmagic gui` and by the desktop app's "Open in browser".
package guiserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"
)

type server struct {
	token string
	host  string
}

// guard blocks DNS rebinding (Host check), cross-site requests (cookie is
// SameSite=Strict, POSTs need a custom header) and anyone without the token.
func (s *server) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.host {
			http.Error(w, "bad host", http.StatusForbidden)
			return
		}
		c, err := r.Cookie("cm")
		if err != nil || c.Value != s.token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("X-Requested-With") != "configmagic" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.host || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if t := r.URL.Query().Get("t"); t == s.token {
			http.SetCookie(w, &http.Cookie{Name: "cm", Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		} else if c, err := r.Cookie("cm"); err != nil || c.Value != s.token {
			http.Error(w, "open the address ConfigMagic gave you", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(web.Index)
	})
	mux.HandleFunc("/api/groups", s.guard(s.groups))
	mux.HandleFunc("/api/init", s.guard(s.initH))
	mux.HandleFunc("/api/status", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		ch, err := core.ChangedFiles(d)
		return map[string]any{"changes": ch, "extras": core.ExtraFiles(d)}, err
	})))
	mux.HandleFunc("/api/diff", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.RunFossil(d, "diff")
		return map[string]any{"text": out}, err
	})))
	mux.HandleFunc("/api/log", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.RunFossil(d, "timeline", "-n", "50")
		return map[string]any{"text": out}, err
	})))
	mux.HandleFunc("/api/commit", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.Snapshot(d, r.URL.Query().Get("message"))
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/rollback", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.Rollback(d, r.URL.Query().Get("version"))
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/update", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.RunFossil(d, "update")
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/branches", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return core.ListBranches(d)
	})))
	mux.HandleFunc("/api/branch", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.NewBranch(d, r.URL.Query().Get("name"))
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/switch", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.SwitchBranch(d, r.URL.Query().Get("name"))
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/merge", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.Merge(d, r.URL.Query().Get("name"), r.URL.Query().Get("integrate") == "1")
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/undo", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.Undo(d)
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/adopt", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		d, kind, err := core.OpenExisting(q.Get("group"), q.Get("dir"))
		writeJSON(w, map[string]any{"dir": d, "kind": kind, "group": core.GroupNameFor(q.Get("group"), q.Get("dir"))}, err)
	})))
	mux.HandleFunc("/api/clone", s.guard(mustPost(s.cloneH)))
	mux.HandleFunc("/api/sync", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.SyncGroup(d)
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/remote", s.guard(s.withGroup(func(d string, r *http.Request) (any, error) {
		if r.Method == http.MethodPost {
			out, err := core.SetRemote(d, r.URL.Query().Get("url"))
			return map[string]any{"text": out}, err
		}
		out, err := core.GetRemote(d)
		return map[string]any{"text": out}, err
	})))
	mux.HandleFunc("/api/setting", s.guard(s.withGroup(func(d string, r *http.Request) (any, error) {
		q := r.URL.Query()
		var out string
		var err error
		if r.Method == http.MethodPost {
			out, err = core.SetSetting(d, q.Get("name"), q.Get("value"))
		} else {
			out, err = core.GetSetting(d, q.Get("name"))
		}
		return map[string]any{"text": out}, err
	})))
	mux.HandleFunc("/api/openfolder", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return map[string]any{"text": "Opened " + d}, core.OpenFolder(d)
	}))))
	mux.HandleFunc("/api/opener", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var err error
		if r.Method == http.MethodPost {
			err = core.SetOpener(r.URL.Query().Get("value"))
		}
		writeJSON(w, map[string]any{"text": core.GetOpener()}, err)
	}))
	return mux
}

func (s *server) cloneH(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dir := q.Get("dir")
	if dir == "" {
		dir = core.DefaultDir(q.Get("group"))
	}
	d, err := core.CloneGroup(q.Get("group"), q.Get("url"), dir)
	writeJSON(w, map[string]any{"dir": d}, err)
}

func mustPost(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		h(w, r)
	}
}

func writeJSON(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		v = map[string]any{"error": err.Error()}
	}
	_ = json.NewEncoder(w).Encode(v)
}

// withGroup resolves ?group= through the registry; the client never supplies a path.
func (s *server) withGroup(f func(dir string, r *http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, err := core.GroupDir(r.URL.Query().Get("group"))
		if err != nil {
			writeJSON(w, nil, err)
			return
		}
		v, err := f(d, r)
		writeJSON(w, v, err)
	}
}

func (s *server) groups(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, core.Groups(), nil)
}

func (s *server) initH(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	dir := r.URL.Query().Get("dir")
	if dir == "" {
		dir = core.DefaultDir(r.URL.Query().Get("group"))
	}
	d, err := core.InitGroup(r.URL.Query().Get("group"), dir)
	writeJSON(w, map[string]any{"dir": d}, err)
}

// Running is a started web interface.
type Running struct {
	// URL is the full address, including the one-time token.
	URL string
	srv *http.Server
	err chan error
}

// Start serves the interface on 127.0.0.1 (port 0 = any free port) behind a random one-time token.
func Start(port int) (*Running, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, err
	}
	tb := make([]byte, 16)
	_, _ = rand.Read(tb)
	s := &server{token: hex.EncodeToString(tb), host: ln.Addr().String()}
	r := &Running{
		URL: fmt.Sprintf("http://%s/?t=%s", s.host, s.token),
		srv: &http.Server{Handler: s.routes()},
		err: make(chan error, 1),
	}
	go func() { r.err <- r.srv.Serve(ln) }()
	return r, nil
}

// Wait blocks until the server stops.
func (r *Running) Wait() error { return <-r.err }

// Stop shuts the server down.
func (r *Running) Stop() { _ = r.srv.Close() }
