package adminsrv

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A project put in the trash keeps everything it holds: its file moves, under another name, to
// the folder ".trash" of the repositories folder, where nothing looks for projects. It can be put
// back. Nothing here deletes a project for good: that is done by hand on the server.

type trashed struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	By      string `json:"by"`
	Date    string `json:"date"`
}

var trashIDRe = regexp.MustCompile(`^[0-9]{1,20}-[0-9a-f]{8}$`)

// what SQLite may keep beside a repository: it goes wherever the repository goes
var repoBeside = []string{"", "-wal", "-shm", "-journal"}

func (s *Server) trashDir() string { return filepath.Join(s.cfg.ReposDir, ".trash") }

func (s *Server) inTrash() []trashed {
	ents, err := os.ReadDir(s.trashDir())
	if err != nil {
		return []trashed{}
	}
	out := []trashed{}
	for _, e := range ents {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !trashIDRe.MatchString(id) {
			continue
		}
		var t trashed
		if b, err := os.ReadFile(filepath.Join(s.trashDir(), e.Name())); err == nil && json.Unmarshal(b, &t) == nil && t.ID == id && validProject(t.Project) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date > out[j].Date })
	return out
}

// trashedName says whether a project in the trash has this name: it stays its own until it is
// put back, so that no new project inherits its keys, copies or clones.
func (s *Server) trashedName(project string) bool {
	return slices.ContainsFunc(s.inTrash(), func(t trashed) bool { return t.Project == project })
}

func moveRepo(from, to string) error {
	for _, beside := range repoBeside {
		if err := os.Rename(from+beside, to+beside); err != nil && !(beside != "" && errors.Is(err, os.ErrNotExist)) {
			return err
		}
	}
	return nil
}

// putInTrash moves a project away. The caller holds writeMu.
func (s *Server) putInTrash(project, by string) (trashed, error) {
	file, err := s.repoFile(project)
	if err != nil {
		return trashed{}, err
	}
	if err := os.MkdirAll(s.trashDir(), 0o770); err != nil {
		return trashed{}, err
	}
	var tag [4]byte
	if _, err := rand.Read(tag[:]); err != nil {
		return trashed{}, err
	}
	t := trashed{ID: strconv.FormatInt(time.Now().UnixNano(), 10) + "-" + hex.EncodeToString(tag[:]), Project: project, By: by, Date: time.Now().UTC().Format(time.RFC3339)}
	b, err := json.Marshal(t)
	if err != nil {
		return t, err
	}
	// the note first: a file without one could not be put back from the page
	note := filepath.Join(s.trashDir(), t.ID+".json")
	if err := os.WriteFile(note, b, 0o660); err != nil {
		return t, err
	}
	if err := moveRepo(file, filepath.Join(s.trashDir(), t.ID+".trashed")); err != nil {
		_ = os.Remove(note)
		return t, err
	}
	s.invalidate(project)
	return t, nil
}

var errNameInUse = errors.New("there is a project of that name again: it cannot be put back over it")

// takeFromTrash puts a project back where it was. The caller holds writeMu.
func (s *Server) takeFromTrash(id string) (trashed, error) {
	i := slices.IndexFunc(s.inTrash(), func(t trashed) bool { return t.ID == id })
	if i < 0 {
		return trashed{}, errors.New("nothing of that name in the trash")
	}
	t := s.inTrash()[i]
	to := filepath.Join(s.cfg.ReposDir, filepath.FromSlash(t.Project)+".fossil")
	if _, err := os.Lstat(to); err == nil {
		return t, errNameInUse
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o770); err != nil {
		return t, err
	}
	if err := moveRepo(filepath.Join(s.trashDir(), t.ID+".trashed"), to); err != nil {
		return t, err
	}
	_ = os.Remove(filepath.Join(s.trashDir(), t.ID+".json"))
	s.invalidate(t.Project)
	return t, nil
}

// trashRoutes are for the administrators of ConfigMagic only.
func (s *Server) trashRoutes(mux *http.ServeMux) {
	admin := func(method string, h func(w http.ResponseWriter, r *http.Request, email string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			email, ok := s.identity(r)
			switch {
			case !ok:
				writeJSON(w, 401, map[string]any{"error": "not signed in"})
			case r.Method != method || method == http.MethodPost && r.Header.Get("X-Requested-With") != "configmagic":
				writeJSON(w, 400, map[string]any{"error": "bad request"})
			case s.local != nil || !s.isGlobalAdmin(email):
				writeJSON(w, 403, map[string]any{"error": "for the administrators of ConfigMagic only"})
			default:
				h(w, r, email)
			}
		}
	}
	mux.HandleFunc("/api/trash", admin(http.MethodGet, func(w http.ResponseWriter, _ *http.Request, _ string) {
		writeJSON(w, 200, map[string]any{"trash": s.inTrash()})
	}))
	mux.HandleFunc("/api/trash/put", admin(http.MethodPost, func(w http.ResponseWriter, r *http.Request, email string) {
		var c struct{ Project, Confirm string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&c) != nil {
			writeJSON(w, 400, map[string]any{"error": "bad request"})
			return
		}
		switch {
		case c.Confirm != c.Project:
			writeJSON(w, 400, map[string]any{"error": "type the project’s name to confirm"})
			return
		case c.Project == s.hubProject():
			writeJSON(w, 400, map[string]any{"error": "the Hub’s own project stays"})
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		if _, err := s.putInTrash(c.Project, email); err != nil {
			writeJSON(w, 404, map[string]any{"error": "unknown project"})
			return
		}
		s.audit(email, c.Project, "project-trash", "")
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/trash/restore", admin(http.MethodPost, func(w http.ResponseWriter, r *http.Request, email string) {
		var c struct{ ID string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&c) != nil {
			writeJSON(w, 400, map[string]any{"error": "bad request"})
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		t, err := s.takeFromTrash(c.ID)
		if errors.Is(err, errNameInUse) {
			writeJSON(w, 409, map[string]any{"error": err.Error()})
			return
		}
		if err != nil {
			writeJSON(w, 404, map[string]any{"error": "it could not be put back"})
			return
		}
		s.audit(email, t.Project, "project-restore", "")
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
}
