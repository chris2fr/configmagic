package adminsrv

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Requests for a new project: the "New project" page (services/acces-demandes.py) leaves one
// JSON file per request in the folder "projets" beside the access requests' "demandes".
// An administrator of ConfigMagic accepts or refuses them here; the creation service
// (services/acces-projets-creer.py) then makes the accepted ones.
//
//	{"id":"…","date":"…","courriel":"a@b.example","nom":"name","description":"…",
//	 "visibilite":"private","modele":"","statut":"attente"}
//
// "attente" = waiting, "accepte" = to be created, "refuse", "cree" = made, "erreur" = it could
// not be made (and why, in "erreur"), "efface" = such a failure an administrator has cleared.

var projectNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{1,30}[a-z0-9]$`)

// validNewName says whether a new project may be called this: 3 to 32 of a-z, 0-9, ".", "_"
// and "-", starting and ending with a letter or digit, and not looking like a path or a file.
func validNewName(n string) bool {
	return projectNameRe.MatchString(n) && !strings.Contains(n, "..") && !strings.HasSuffix(n, ".fossil")
}

type projectRequest struct {
	ID          string `json:"id"`
	Date        string `json:"date"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Visibility  string `json:"visibility"`
	Template    string `json:"template"`
	Status      string `json:"status"`
	Problem     string `json:"problem"`

	file string
}

func (s *Server) projectRequestsDir() string {
	if filepath.Base(s.cfg.RequestsDir) != "demandes" {
		return ""
	}
	d := filepath.Join(filepath.Dir(s.cfg.RequestsDir), "projets")
	if st, err := os.Stat(d); err != nil || !st.IsDir() {
		return ""
	}
	return d
}

// readProjectRequest parses and checks one file; a file that does not fit is ignored.
func readProjectRequest(path string) (*projectRequest, bool) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 16<<10 {
		return nil, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var raw struct {
		ID, Date, Courriel, Nom, Description, Visibilite, Modele, Statut, Erreur string
	}
	if json.Unmarshal(b, &raw) != nil {
		return nil, false
	}
	r := &projectRequest{ID: raw.ID, Date: raw.Date, Email: strings.ToLower(strings.TrimSpace(raw.Courriel)), Name: raw.Nom,
		Description: raw.Description, Visibility: raw.Visibilite, Template: raw.Modele, Status: raw.Statut, Problem: raw.Erreur, file: path}
	if !requestIDRe.MatchString(r.ID) || !emailRe.MatchString(r.Email) || len(r.Email) > 254 || !projectNameRe.MatchString(r.Name) || len(r.Date) > 40 {
		return nil, false
	}
	if rs := []rune(r.Description); len(rs) > maxMessageRunes {
		r.Description = string(rs[:maxMessageRunes])
	}
	return r, true
}

func (s *Server) projectRequests() []*projectRequest {
	dir := s.projectRequestsDir()
	if dir == "" {
		return nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []*projectRequest
	for _, e := range ents {
		if len(out) >= maxRequestFiles {
			break
		}
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if r, ok := readProjectRequest(filepath.Join(dir, e.Name())); ok {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date+out[i].ID < out[j].Date+out[j].ID })
	return out
}

// decide records the answer in the request's file, keeping what else it holds.
func (r *projectRequest) decide(status, by string) error {
	b, err := os.ReadFile(r.file)
	if err != nil {
		return err
	}
	raw := map[string]any{}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	raw["statut"], raw["decide_par"], raw["decide_le"] = status, by, time.Now().UTC().Format("2006-01-02T15:04:05Z")
	out, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	// the creation service watches the folder
	return writeSharedFile(r.file, out)
}

func (s *Server) projectRequestRoutes(mux *http.ServeMux, who func(http.ResponseWriter, *http.Request) (string, bool)) {
	mux.HandleFunc("/api/project-requests", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := who(w, r); !ok {
			return
		}
		list := []*projectRequest{}
		for _, q := range s.projectRequests() {
			// waiting ones, and those accepted that are not made
			if q.Status == statWaiting || q.Status == "accepte" || q.Status == "erreur" {
				list = append(list, q)
			}
		}
		access := s.cfg.Discovery.RequestURL
		if s.hub {
			access = "" // the hub has no separate page for these: they are answered here
		}
		writeJSON(w, http.StatusOK, map[string]any{"requests": list, "configured": s.projectRequestsDir() != "", "access": access})
	})
	// from is the state the request must be in
	decide := func(from, status, action string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
			actor, ok := who(w, r)
			if !ok {
				return
			}
			var c struct {
				ID string `json:"id"`
			}
			if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" ||
				json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&c) != nil {
				fail(http.StatusBadRequest, "bad request")
				return
			}
			writeMu.Lock()
			defer writeMu.Unlock()
			all := s.projectRequests()
			var q *projectRequest
			for _, x := range all {
				if x.ID == c.ID {
					q = x
				}
			}
			switch {
			case q == nil:
				fail(http.StatusNotFound, "unknown request")
				return
			case q.Status != from:
				fail(http.StatusConflict, "this request has already been answered")
				return
			}
			if status == "accepte" {
				for _, x := range all {
					if x != q && x.Name == q.Name && (x.Status == "accepte" || x.Status == "cree") {
						fail(http.StatusConflict, "this name is already taken")
						return
					}
				}
			}
			if err := q.decide(status, actor); err != nil {
				s.failed("", action, err, "")
				fail(http.StatusInternalServerError, "the answer could not be recorded (details in the server log)")
				return
			}
			s.audit(actor, q.Name, action, q.Email)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		}
	}
	mux.HandleFunc("/api/project-requests/accept", decide(statWaiting, "accepte", "project-accept"))
	mux.HandleFunc("/api/project-requests/refuse", decide(statWaiting, "refuse", "project-refuse"))
	// one that could not be made: try again, or take it off the list (the file stays)
	mux.HandleFunc("/api/project-requests/retry", decide("erreur", "accepte", "project-retry"))
	mux.HandleFunc("/api/project-requests/dismiss", decide("erreur", "efface", "project-dismiss"))
}
