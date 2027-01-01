// Package guiserver is the local web interface: the same pages and API are
// served by `configmagic gui` and by the desktop app's "Open in browser".
package guiserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"
)

type server struct {
	token string
	host  string
	embed bool // shown in an editor's frame

	mu       sync.Mutex
	lastPing time.Time // last heartbeat from an open page
	byeAt    time.Time // last "page closed" notice
}

func (s *server) ping() { s.mu.Lock(); s.lastPing = time.Now(); s.mu.Unlock() }
func (s *server) bye()  { s.mu.Lock(); s.byeAt = time.Now(); s.mu.Unlock() }

// guard blocks DNS rebinding (Host check), cross-site requests (cookie is
// SameSite=Strict, POSTs need a custom header) and anyone without the token.
func (s *server) guard(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("cm")
		byCookie := err == nil && c.Value == s.token
		// in an editor's frame no cookie is sent: the page sends the token itself, which
		// another site can neither know nor add to a request
		byHeader := s.embed && r.Header.Get("X-CM-Token") == s.token
		// a cookie counts only on our own address (DNS rebinding); the header may come through
		// an editor's proxy, which keeps its own name in Host
		if r.Host != s.host && !byHeader {
			http.Error(w, "bad host", http.StatusForbidden)
			return
		}
		if !byCookie && !byHeader {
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
		proxied := s.embed && r.URL.Query().Get("t") == s.token
		if (r.Host != s.host && !proxied) || r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if t := r.URL.Query().Get("t"); t == s.token {
			http.SetCookie(w, &http.Cookie{Name: "cm", Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		} else if c, err := r.Cookie("cm"); err != nil || c.Value != s.token {
			http.Error(w, "open the address Configmagic gave you", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(web.Index)
	})
	// A page tells the server it is open (ping) and when it is closing (bye);
	// only servers started with AutoStop act on this.
	mux.HandleFunc("/api/ping", s.guard(func(w http.ResponseWriter, r *http.Request) { s.ping(); writeJSON(w, map[string]any{"ok": true}, nil) }))
	mux.HandleFunc("/api/bye", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) { s.bye(); writeJSON(w, map[string]any{"ok": true}, nil) })))
	s.baseRoutes(mux)
	mux.HandleFunc("/api/track", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		var c struct {
			Files []string `json:"files"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&c); err != nil {
			return nil, err
		}
		return map[string]any{"text": ""}, core.TrackFiles(d, c.Files)
	}))))
	mux.HandleFunc("/api/untrack", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		return map[string]any{"text": ""}, core.UntrackFile(d, r.URL.Query().Get("file"))
	}))))
	mux.HandleFunc("/api/groups", s.guard(s.groups))
	mux.HandleFunc("/api/init", s.guard(s.initH))
	mux.HandleFunc("/api/status", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		ch, err := core.ChangedFiles(d)
		added, missing := core.AddedAndMissing(d)
		return map[string]any{"changes": ch, "extras": core.ExtraFiles(d), "added": added, "missing": missing}, err
	})))
	mux.HandleFunc("/api/diff", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.RunFossil(d, "diff")
		return map[string]any{"text": out}, err
	})))
	mux.HandleFunc("/api/log", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		out, err := core.RunFossil(d, "timeline", "-n", "50")
		return map[string]any{"text": out}, err
	})))
	mux.HandleFunc("/api/largefiles", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		big, err := core.LargeFiles(d)
		return map[string]any{"files": big}, err
	})))
	mux.HandleFunc("/api/commit", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.CommitTracked(d, r.URL.Query().Get("message"))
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
	mux.HandleFunc("/api/fossilui", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		u, err := core.StartFossilUI(d)
		return map[string]any{"url": u}, err
	}))))
	mux.HandleFunc("/api/autosynccheck", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return map[string]any{"steps": core.AutosyncCheck(d)}, nil
	}))))
	mux.HandleFunc("/api/activity", s.guard(s.withGroup(func(d string, r *http.Request) (any, error) {
		list := core.Activity
		if r.URL.Query().Get("where") == "server" {
			list = core.ServerActivity
		}
		entries, err := list(d)
		return map[string]any{"entries": entries}, err
	})))
	mux.HandleFunc("/api/entry", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		u, err := core.EntryURL(d, r.URL.Query().Get("id"), r.URL.Query().Get("where") == "server")
		return map[string]any{"url": u}, err
	}))))
	mux.HandleFunc("/api/account", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return core.AccountFor(d), nil
	})))
	mux.HandleFunc("/api/syncmode", s.guard(s.withGroup(func(d string, r *http.Request) (any, error) {
		if r.Method == http.MethodPost {
			if _, err := core.SetSyncMode(d, r.URL.Query().Get("mode")); err != nil {
				return nil, err
			}
		}
		return map[string]any{"mode": core.SyncMode(d)}, nil
	})))
	mux.HandleFunc("/api/autosync", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		out, err := core.SetAutosync(d, r.URL.Query().Get("value") == "on")
		return map[string]any{"text": out}, err
	}))))
	mux.HandleFunc("/api/adminui", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		u, err := core.AdminUIURL(d)
		return map[string]any{"url": u}, err
	})))
	mux.HandleFunc("/api/remoteui", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		u, err := core.RemoteUIURL(d)
		if err == nil {
			u = core.BrowserLink(u)
		}
		return map[string]any{"url": u}, err
	})))
	mux.HandleFunc("/api/project", s.guard(s.withGroup(func(d string, r *http.Request) (any, error) {
		if r.Method == http.MethodPost {
			q := r.URL.Query()
			if err := core.SetProject(d, core.Project{Name: q.Get("name"), Description: q.Get("description")}); err != nil {
				return nil, err
			}
		}
		return core.GetProject(d)
	})))
	mux.HandleFunc("/api/look", s.guard(func(w http.ResponseWriter, r *http.Request) {
		group := r.URL.Query().Get("group")
		if r.Method != http.MethodPost {
			v, err := core.GroupLook(group)
			writeJSON(w, v, err)
			return
		}
		var c struct {
			Color string  `json:"color"`
			Logo  *string `json:"logo"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2*core.LogoMax)).Decode(&c); err != nil {
			writeJSON(w, nil, err)
			return
		}
		v, err := core.SetGroupLook(group, c.Color, c.Logo)
		writeJSON(w, v, err)
	}))
	// The project's skin: status, apply (or preview with dry=1) and restore.
	mux.HandleFunc("/api/skin", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return core.SkinStatus(d, "", core.SkinOptions{})
	})))
	mux.HandleFunc("/api/skinapply", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		q := r.URL.Query()
		msg, err := core.ApplySkin(d, "", core.SkinOptions{Lang: q.Get("lang"), Wiki: q.Get("wiki") == "1", IndexPage: q.Get("index_page"), DryRun: q.Get("dry") == "1"})
		return map[string]any{"text": msg}, err
	}))))
	mux.HandleFunc("/api/skinrestore", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		msg, err := core.SkinRestore(d, "")
		return map[string]any{"text": msg}, err
	}))))
	// the accounts panel talks to the administration site with the stored SSO login
	mux.HandleFunc("/api/admin", s.guard(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		op := q.Get("op")
		known, write := core.AdminWrites(op)
		if !known {
			writeJSON(w, nil, errors.New("unknown administration operation"))
			return
		}
		if write && r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		args := map[string]string{"project": q.Get("project"), "email": q.Get("email"), "caps": q.Get("caps"), "id": q.Get("id"),
			"lang": q.Get("lang"), "wiki": q.Get("wiki"), "dry_run": q.Get("dry_run"), "index_page": q.Get("index_page"),
			"name": q.Get("name"), "description": q.Get("description"), "value": q.Get("value"),
			"color": q.Get("color"), "logo": q.Get("logo")}
		out, err := core.AdminOp(op, args)
		var v any
		if err == nil {
			_ = json.Unmarshal(out, &v)
		}
		writeJSON(w, v, err)
	}))
	mux.HandleFunc("/api/language", s.guard(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			core.SaveLanguage(r.URL.Query().Get("lang"))
		}
		writeJSON(w, map[string]any{"lang": core.SavedLanguage()}, nil)
	}))
	mux.HandleFunc("/api/startlink", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"link": core.TakeStartLink()}, nil)
	}))
	// signing in (the device authorization grant), the same as `configmagic login`
	mux.HandleFunc("/api/ssohosts", s.guard(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, core.SSOHosts(), nil) }))
	mux.HandleFunc("/api/fossilaccount", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		var b struct {
			User     string `json:"user"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&b); err != nil {
			return nil, errors.New("could not read the sign-in form")
		}
		if err := core.SetFossilAccount(core.AccountFor(d).Host, b.User, b.Password); err != nil {
			return nil, err
		}
		return core.AccountFor(d), nil
	}))))
	mux.HandleFunc("/api/ssologin", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Address        string `json:"address"`
			Issuer         string `json:"issuer"`
			ClientID       string `json:"client_id"`
			FossilUser     string `json:"fossil_user"`
			FossilPassword string `json:"fossil_password"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&b); err != nil {
			writeJSON(w, nil, errors.New("could not read the sign-in form"))
			return
		}
		v, err := core.StartLogin(b.Address, b.Issuer, b.ClientID, b.FossilUser, b.FossilPassword)
		writeJSON(w, v, err)
	})))
	mux.HandleFunc("/api/ssoprogress", s.guard(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, core.LoginProgress(), nil) }))
	mux.HandleFunc("/api/ssoopen", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		core.ReopenLoginPage()
		writeJSON(w, map[string]any{"ok": true}, nil)
	})))
	mux.HandleFunc("/api/ssocancel", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, core.CancelLogin(), nil) })))
	mux.HandleFunc("/api/ssologout", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		err := core.SSOLogout(r.URL.Query().Get("host"))
		writeJSON(w, map[string]any{"ok": err == nil}, err)
	})))
	mux.HandleFunc("/api/clone", s.guard(mustPost(s.cloneH)))
	// the list of projects (groups.json): rename, point at another folder, forget
	mux.HandleFunc("/api/group/rename", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		writeJSON(w, map[string]any{"ok": true}, core.RenameGroup(q.Get("group"), q.Get("name")))
	})))
	mux.HandleFunc("/api/group/move", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		writeJSON(w, map[string]any{"ok": true}, core.MoveGroup(q.Get("group"), q.Get("dir")))
	})))
	mux.HandleFunc("/api/group/forget", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true}, core.ForgetGroup(r.URL.Query().Get("group")))
	})))
	mux.HandleFunc("/api/serverfossil", s.guard(func(w http.ResponseWriter, r *http.Request) {
		v, err := core.ProjectFossil(r.URL.Query().Get("group"), r.URL.Query().Get("path"))
		writeJSON(w, v, err)
	}))
	mux.HandleFunc("/api/syncstatus", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return core.SyncStatus(d), nil
	})))
	mux.HandleFunc("/api/addfields", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, core.AddFields(r.URL.Query().Get("kind"), r.URL.Query().Get("lang")), nil)
	}))
	mux.HandleFunc("/api/addentry", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		var c struct {
			Kind, Lang, Name string
			Values           []string
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<14)).Decode(&c); err != nil {
			return nil, err
		}
		p, err := core.AddEntry(d, c.Kind, c.Lang, c.Name, c.Values)
		return map[string]any{"path": p}, err
	}))))
	mux.HandleFunc("/api/inventory", s.guard(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return core.Inventory(d, time.Now())
	})))
	mux.HandleFunc("/api/editentry", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		var c struct {
			Path   string
			Values []string
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&c); err != nil {
			return nil, err
		}
		return map[string]any{}, core.EditEntry(d, c.Path, c.Values)
	}))))
	mux.HandleFunc("/api/templates", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, core.Templates(r.URL.Query().Get("lang")), nil)
	}))
	mux.HandleFunc("/api/newversion", s.guard(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("now") == "1" {
			v, err := core.LatestRelease(Version)
			writeJSON(w, map[string]any{"version": v}, err)
			return
		}
		writeJSON(w, map[string]any{"version": core.NewerVersion(Version)}, nil)
	}))
	mux.HandleFunc("/api/selfupdate", s.guard(mustPost(func(w http.ResponseWriter, _ *http.Request) {
		u, err := core.SelfUpdate(Version, false)
		writeJSON(w, u, err)
	})))
	mux.HandleFunc("/api/sync", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		verb := r.URL.Query().Get("verb")
		if verb == "" {
			verb = "sync"
		}
		out, err := core.Transfer(d, verb)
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
	mux.HandleFunc("/api/serverprojects", s.guard(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, core.ListServerProjects(), nil)
	}))
	mux.HandleFunc("/api/cloneserver", s.guard(mustPost(func(w http.ResponseWriter, r *http.Request) {
		err := core.SetCloneServer(r.URL.Query().Get("url"))
		writeJSON(w, map[string]any{"server": core.CloneBase()}, err)
	})))
	mux.HandleFunc("/api/askcreate", s.guard(mustPost(s.withGroup(func(d string, r *http.Request) (any, error) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = r.URL.Query().Get("group")
		}
		page, err := core.AskOnServer(d, name)
		return map[string]any{"url": page}, err
	}))))
	mux.HandleFunc("/api/opener", s.guard(s.withGroup(func(d string, r *http.Request) (any, error) {
		if r.Method == http.MethodPost {
			if err := core.SetFolderOpener(d, r.URL.Query().Get("command")); err != nil {
				return nil, err
			}
		}
		return map[string]any{"command": core.FolderOpener(d), "default": core.GetOpener()}, nil
	})))
	mux.HandleFunc("/api/openfolder", s.guard(mustPost(s.withGroup(func(d string, _ *http.Request) (any, error) {
		return map[string]any{"text": "Opened " + d}, core.OpenFolder(d)
	}))))
	mux.HandleFunc("/api/socketoffer", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"offered": core.SocketOffered()}, nil)
	}))
	mux.HandleFunc("/api/prefs", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var err error
		if r.Method == http.MethodPost {
			q := r.URL.Query()
			minutes, _ := strconv.Atoi(q.Get("sync_minutes"))
			warn, _ := strconv.Atoi(q.Get("code_warn_mb"))
			most, _ := strconv.Atoi(q.Get("code_max_mb"))
			err = core.SetPrefs(core.Prefs{SyncMinutes: minutes, NoUpdateCheck: q.Get("no_update_check") == "1", Inventory: q.Get("inventory") == "1", Orders: q.Get("orders") == "1", WebSocket: q.Get("websocket") == "1", Console: q.Get("console") == "1", Opener: q.Get("opener"), WorkRoot: q.Get("work_root"), FossilPath: q.Get("fossil_path"), HubDomain: q.Get("hub_domain"), CodeWarnMB: warn, CodeMaxMB: most})
		}
		writeJSON(w, PrefsView(), err)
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
		body := map[string]any{"error": err.Error()}
		var ae *core.AccessError
		if errors.As(err, &ae) {
			body["access"] = ae.Info() // the page words it in the person's language
		}
		v = body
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
	q := r.URL.Query()
	d, err := core.InitProject(q.Get("group"), dir, q.Get("template"), q.Get("lang"), q.Get("title"), q.Get("description"))
	writeJSON(w, map[string]any{"dir": d}, err)
}

// Running is a started web interface.
type Running struct {
	// URL is the full address, including the one-time token.
	URL  string
	Port int
	srv  *http.Server
	done chan struct{}
	err  error
}

// Options for StartWith.
type Options struct {
	// Port to listen on. 0 = any free port.
	Port int
	// FallbackToFree: if Port is taken, use any free port instead of failing.
	FallbackToFree bool
	// AutoStop stops the server when the page is closed: no heartbeat for
	// IdleTimeout, or a closing notice not followed by a new heartbeat within
	// Grace (so a reload does not stop it).
	AutoStop    bool
	IdleTimeout time.Duration // default 2 minutes
	Grace       time.Duration // default 5 seconds
	// Embed lets the page, shown in an editor's frame, send the token in a header.
	Embed bool
}

// Start serves the interface on 127.0.0.1 (port 0 = any free port) until stopped.
func Start(port int) (*Running, error) { return StartWith(Options{Port: port}) }

// StartWith serves the interface on 127.0.0.1 behind a random one-time token.
func StartWith(o Options) (*Running, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", o.Port))
	if err != nil && o.Port != 0 && o.FallbackToFree {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return nil, fmt.Errorf("cannot listen on port %d: %w", o.Port, err)
	}
	tb := make([]byte, 16)
	_, _ = rand.Read(tb)
	s := &server{token: hex.EncodeToString(tb), host: ln.Addr().String(), embed: o.Embed}
	r := &Running{
		URL:  fmt.Sprintf("http://%s/?t=%s", s.host, s.token),
		Port: ln.Addr().(*net.TCPAddr).Port,
		srv:  &http.Server{Handler: s.routes()},
		done: make(chan struct{}),
	}
	if o.Embed {
		r.URL += "&embed=1"
	}
	go func() { r.err = r.srv.Serve(ln); close(r.done) }()
	go core.SyncLoop(r.done)
	if o.AutoStop {
		idle, grace := o.IdleTimeout, o.Grace
		if idle <= 0 {
			idle = 2 * time.Minute
		}
		if grace <= 0 {
			grace = 5 * time.Second
		}
		go s.watch(r, idle, grace)
	}
	return r, nil
}

// watch stops the server once the page that was opened for it is gone.
func (s *server) watch(r *Running, idle, grace time.Duration) {
	started := time.Now()
	tick := time.NewTicker(grace / 5)
	defer tick.Stop()
	for {
		select {
		case <-r.done:
			return
		case now := <-tick.C:
			s.mu.Lock()
			last, bye := s.lastPing, s.byeAt
			s.mu.Unlock()
			switch {
			case last.IsZero() && now.Sub(started) > idle: // the page never opened
				r.Stop()
			case !last.IsZero() && now.Sub(last) > idle: // heartbeats stopped
				r.Stop()
			case !bye.IsZero() && bye.After(last) && now.Sub(bye) > grace: // closed, not reloaded
				r.Stop()
			}
		}
	}
}

// Wait blocks until the server stops.
func (r *Running) Wait() error { <-r.done; return r.err }

// Done is closed when the server has stopped.
func (r *Running) Done() <-chan struct{} { return r.done }

// Stop shuts the server down.
func (r *Running) Stop() { _ = r.srv.Close() }

// Version is shown in the About box; the programs set it at start-up.
var Version = "dev"

// PrefsView is what the settings window shows: the stored settings, the Fossil
// in use and the defaults that apply when a setting is empty.
func adminSite() string {
	u, _ := core.AdminSite()
	return u
}

func PrefsView() map[string]any {
	def := core.DefaultDir("")
	return map[string]any{
		"prefs":        core.LoadPrefs(),
		"fossil":       core.WhichFossil(),
		"default_root": filepath.Clean(def),
		"home":         core.HomeDir(),
		"version":      Version,
		"defaults":     core.Defaults(),
		"clone_base":   core.CloneBase(),
		"admin_site":   adminSite(),
		"slug_hint":    "a-z 0-9 . _ -",
	}
}
