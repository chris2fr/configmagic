package adminsrv

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Access requests: a request page (a separate program) leaves one JSON file per request
// in the requests folder; the project's administrators accept or refuse them here.
//
//	<requests-dir>/<date>-<id>.json
//	{"id":"…","date":"…","courriel":"a@b.example","projet":"team/beta","service":"host","message":"…","statut":"attente"}
//
// "attente" = waiting, "acceptee" = accepted, "refusee" = refused. The message is free
// text written by the person: it is returned as data and must be escaped when shown.

const (
	maxRequestFiles = 2000
	maxMessageRunes = 500
	statWaiting     = "attente"
	statAccepted    = "acceptee"
	statRefused     = "refusee"
)

var requestIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,79}$`)

type accessRequest struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Email   string `json:"courriel"`
	Project string `json:"projet"`
	Service string `json:"service"`
	Message string `json:"message"`
	Status  string `json:"statut"`

	file string
}

// readRequest parses and checks one file; a file that does not fit the format is ignored.
func readRequest(path string) (*accessRequest, bool) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 16<<10 {
		return nil, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var r accessRequest
	if json.Unmarshal(b, &r) != nil {
		return nil, false
	}
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if !requestIDRe.MatchString(r.ID) || !emailRe.MatchString(r.Email) || len(r.Email) > 254 || !validProject(r.Project) {
		return nil, false
	}
	if r.Status != statWaiting && r.Status != statAccepted && r.Status != statRefused {
		return nil, false
	}
	if rs := []rune(r.Message); len(rs) > maxMessageRunes {
		r.Message = string(rs[:maxMessageRunes])
	}
	if len(r.Service) > 253 || len(r.Date) > 40 {
		r.Service, r.Date = "", ""
	}
	r.file = path
	return &r, true
}

// requests reads the requests folder (names only ever come from the folder listing).
func (s *Server) requests() []*accessRequest {
	if s.cfg.RequestsDir == "" {
		return nil
	}
	ents, err := os.ReadDir(s.cfg.RequestsDir)
	if err != nil {
		return nil
	}
	var out []*accessRequest
	for _, e := range ents {
		if len(out) >= maxRequestFiles {
			break
		}
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		if r, ok := readRequest(filepath.Join(s.cfg.RequestsDir, e.Name())); ok {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date+out[i].ID < out[j].Date+out[j].ID })
	return out
}

// waitingFor lists the requests still waiting for a project.
func (s *Server) waitingFor(project string) []*accessRequest {
	var out []*accessRequest
	for _, r := range s.requests() {
		if r.Project == project && r.Status == statWaiting {
			out = append(out, r)
		}
	}
	return out
}

func (s *Server) findRequest(project, id string) (*accessRequest, error) {
	if s.cfg.RequestsDir == "" {
		return nil, errors.New("access requests are not configured")
	}
	if !requestIDRe.MatchString(id) {
		return nil, errors.New("unknown request")
	}
	for _, r := range s.requests() {
		if r.ID == id && r.Project == project {
			return r, nil
		}
	}
	return nil, errors.New("unknown request")
}

// setStatus rewrites the file with a new status (temporary file, then rename).
func (r *accessRequest) setStatus(status string) error {
	b, err := os.ReadFile(r.file)
	if err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	raw["statut"] = status
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false) // the message keeps its characters as written
	enc.SetIndent("", "  ")
	if err := enc.Encode(raw); err != nil {
		return err
	}
	tmp := r.file + ".tmp"
	if err := os.WriteFile(tmp, out.Bytes(), 0o660); err != nil {
		return err
	}
	return os.Rename(tmp, r.file)
}

type requestView struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Email   string `json:"email"`
	Project string `json:"project"`
	Service string `json:"service"`
	Message string `json:"message"`
}

// ensureAccount gives an accepted person their Fossil account at once: without it, the
// project they were just let into answers with Fossil's own sign-in page. An account that
// exists is left as it is. It is called from post, which holds writeMu. A failure does not
// undo the acceptance: the accounts service or an administrator can still make the account.
func (s *Server) ensureAccount(project, email, actor string, us []User) bool {
	for _, u := range us {
		if strings.EqualFold(u.Login, email) {
			return true
		}
	}
	if ev, detail, err := s.createAccount(project, email, defaultCaps, randomPassword()); err != nil {
		s.audit(actor, project, ev, email+detail)
		return false
	}
	s.audit(actor, project, "user-create", email+" "+defaultCaps)
	return true
}

func (s *Server) requestRoutes(mux *http.ServeMux, proj func(func(http.ResponseWriter, string, []User)) http.HandlerFunc) {
	mux.HandleFunc("/api/requests", proj(func(w http.ResponseWriter, project string, _ []User) {
		list := []requestView{}
		for _, r := range s.waitingFor(project) {
			list = append(list, requestView{r.ID, r.Date, r.Email, r.Project, r.Service, r.Message})
		}
		writeJSON(w, http.StatusOK, map[string]any{"requests": list, "configured": s.cfg.RequestsDir != ""})
	}))
	decide := func(accept bool) http.HandlerFunc {
		return s.post(func(c change, actor string, g bool, us []User) (any, int, error) {
			r, err := s.findRequest(c.Project, c.ID)
			if err != nil {
				return nil, 404, err
			}
			if r.Status != statWaiting {
				return nil, 409, errors.New("this request has already been answered")
			}
			if accept {
				list := s.allowedEmails(c.Project)
				present := false
				for _, e := range list {
					if e == r.Email {
						present = true
					}
				}
				if !present {
					if err := s.saveEmails(c.Project, append(list, r.Email)); err != nil {
						return nil, 500, err
					}
					s.audit(actor, c.Project, "email-add", r.Email)
				}
				if err := r.setStatus(statAccepted); err != nil {
					return nil, 500, s.failed(c.Project, "mark the request accepted", err, "the address was added, but the request could not be marked as accepted: answer it again")
				}
				s.audit(actor, c.Project, "request-accept", r.Email)
				s.notifyAnswer(*r, true)
				return map[string]any{"ok": true, "account": s.ensureAccount(c.Project, r.Email, actor, us)}, 200, nil
			}
			if err := r.setStatus(statRefused); err != nil {
				return nil, 500, s.failed(c.Project, "mark the request refused", err, "could not mark the request as refused")
			}
			s.audit(actor, c.Project, "request-refuse", r.Email)
			s.notifyAnswer(*r, false)
			return map[string]any{"ok": true}, 200, nil
		})
	}
	mux.HandleFunc("/api/requests/accept", decide(true))
	mux.HandleFunc("/api/requests/refuse", decide(false))
}
