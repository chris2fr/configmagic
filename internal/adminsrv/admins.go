package adminsrv

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Who administers ConfigMagic itself (every project), as opposed to the administrators of one
// project, who are accounts of that repository. Two lists are read: the server's file
// (--admins), written by whoever runs the server and never by this site, so nobody can be
// locked out from the web; and the people added on the site, kept beside the allowed lists,
// where the console reads them too. No project can be called like that file (it starts with a dot).

func (s *Server) addedAdminsFile() string {
	if s.cfg.EmailsDir == "" {
		return ""
	}
	return filepath.Join(s.cfg.EmailsDir, ".administrators")
}

// globalAdmins is both lists together.
func (s *Server) globalAdmins() []string {
	out := append(readList(s.cfg.AdminsFile), readList(s.addedAdminsFile())...)
	slices.Sort(out)
	return slices.Compact(out)
}

func (s *Server) saveAddedAdmins(list []string) error {
	path := s.addedAdminsFile()
	body := "# managed by configmagic admin: administrators added on the site. Do not edit by hand.\n"
	if len(list) > 0 {
		body += strings.Join(list, "\n") + "\n"
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".administrators-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(body)
	if err == nil {
		err = tmp.Chmod(0o640)
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (s *Server) adminRoutes(mux *http.ServeMux) {
	// only an administrator of ConfigMagic, signed in as a person: never through a sync token
	who := func(w http.ResponseWriter, r *http.Request) (string, bool) {
		id, err := s.cfg.Auth.Identity(r)
		if err != nil || id == nil || id.Email == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
			return "", false
		}
		email := strings.ToLower(id.Email)
		if id.Source == "token" || !s.isGlobalAdmin(email) {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "only an administrator of ConfigMagic may see or change this"})
			return "", false
		}
		return email, true
	}
	s.projectRequestRoutes(mux, who)
	s.siteRoutes(mux, who)
	s.buildRoute(mux, who)
	mux.HandleFunc("/api/admins", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := who(w, r); !ok {
			return
		}
		permanent := readList(s.cfg.AdminsFile)
		added := []string{}
		for _, a := range readList(s.addedAdminsFile()) {
			if !slices.Contains(permanent, a) {
				added = append(added, a)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"permanent": append([]string{}, permanent...), "added": added, "editable": s.addedAdminsFile() != ""})
	})
	change := func(add bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
			actor, ok := who(w, r)
			if !ok {
				return
			}
			var c struct {
				Email string `json:"email"`
			}
			if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" ||
				json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&c) != nil {
				fail(http.StatusBadRequest, "bad request")
				return
			}
			email := strings.ToLower(strings.TrimSpace(c.Email))
			if !emailRe.MatchString(email) {
				fail(http.StatusBadRequest, "this is not an e-mail address")
				return
			}
			if s.addedAdminsFile() == "" {
				fail(http.StatusConflict, "this server has no folder to keep the list in")
				return
			}
			writeMu.Lock()
			defer writeMu.Unlock()
			if _, err := os.Stat(s.addedAdminsFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
				s.failed("", "read administrators", err, "")
				fail(http.StatusInternalServerError, "could not read the list (details in the server log)")
				return
			}
			before := s.globalAdmins()
			added := readList(s.addedAdminsFile())
			if add {
				if slices.Contains(before, email) {
					fail(http.StatusConflict, "this person is already an administrator")
					return
				}
				added = append(added, email)
			} else {
				switch {
				case slices.Contains(readList(s.cfg.AdminsFile), email):
					fail(http.StatusConflict, "this administrator is named in the server's own file: only whoever runs the server can remove them")
					return
				case !slices.Contains(added, email):
					fail(http.StatusNotFound, "this person is not on the list")
					return
				case len(before) < 2:
					fail(http.StatusConflict, "this is the last administrator")
					return
				}
				added = slices.DeleteFunc(added, func(a string) bool { return a == email })
			}
			if err := s.saveAddedAdmins(added); err != nil {
				s.failed("", "save administrators", err, "")
				fail(http.StatusInternalServerError, "could not save the list (details in the server log)")
				return
			}
			event := "admin-remove"
			if add {
				event = "admin-add"
			}
			s.audit(actor, "", event, email)
			if err := s.SyncHostList(); err != nil {
				s.failed("", "rewrite the host list", err, "")
			}
			s.hubAdminsChanged()
			// the others are told, the one concerned included
			s.notifyAdmins(append(before, email), actor, email, add)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		}
	}
	mux.HandleFunc("/api/admins/add", change(true))
	mux.HandleFunc("/api/admins/remove", change(false))
}

func (s *Server) notifyAdmins(to []string, actor, email string, added bool) {
	if s.cfg.Notify.SMTP == "" {
		return
	}
	en, fr := "removed", "retiré"
	if added {
		en, fr = "added", "ajouté"
	}
	body := []byte(actor + " " + en + " " + email + " as an administrator of ConfigMagic.\n" +
		actor + " a " + fr + " " + email + " comme administrateur de ConfigMagic.\n")
	slices.Sort(to)
	to = slices.Compact(to)
	s.mail.Add(1)
	go func() {
		defer s.mail.Done()
		for _, a := range to {
			if a == actor || !emailRe.MatchString(a) {
				continue
			}
			if err := s.cfg.Notify.send(a, mailMessage(s.cfg.Notify.From, a, "ConfigMagic: administrators / administrateurs", body, time.Now())); err != nil {
				log.Printf("admin: e-mail about the administrators was not sent: %v", err)
				return
			}
		}
	}()
}
