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
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/web"
)

// The public "ask for access" page. It is for a person the front door has just refused:
// they sign in (so the e-mail is proven, never typed), name the project and leave a
// message. It writes the request file the administration site already reads.
//
// It lists the public and protected projects to whoever is signed in, and a private one only
// to its own people: anyone else asks for it by typing its name.
//
// What it will not do: say anything about other people's access, accept an e-mail from the
// form, or write without limit.
const (
	maxWaitingPerPerson = 10
	maxSendsPerHour     = 5
	maxRequestBody      = 8 << 10
)

var serviceNameRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$`)

type sendLog struct {
	mu sync.Mutex
	at map[string][]time.Time
}

func (l *sendLog) allow(who string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.at == nil {
		l.at = map[string][]time.Time{}
	}
	var keep []time.Time
	for _, t := range l.at[who] {
		if now.Sub(t) < time.Hour {
			keep = append(keep, t)
		}
	}
	if len(keep) >= maxSendsPerHour {
		l.at[who] = keep
		return false
	}
	l.at[who] = append(keep, now)
	if len(l.at) > 5000 { // forget the quiet ones
		for k, v := range l.at {
			if len(v) == 0 || now.Sub(v[len(v)-1]) >= time.Hour {
				delete(l.at, k)
			}
		}
	}
	return true
}

// RequestHandler is the request page and its two endpoints.
func (s *Server) RequestHandler() http.Handler {
	mux := http.NewServeMux()
	if m, ok := s.cfg.Auth.(auth.Router); ok {
		m.Mount(mux)
	}
	s.discoveryRoutes(mux)
	signedIn := func(h func(w http.ResponseWriter, r *http.Request, email string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			email, ok := s.identity(r)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
				return
			}
			h(w, r, email)
		}
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !(r.URL.Path == "/new" && s.mayCreateProjects()) {
			http.NotFound(w, r)
			return
		}
		if _, ok := s.identity(r); !ok {
			if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
				return
			}
			http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(web.Request)
	})
	mux.HandleFunc("/icon.svg", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(web.AdminIcon)
	})
	mux.HandleFunc("/api/request/who", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		administers := false
		if s.hub {
			list, global := s.visible(email)
			administers = global || len(list) > 0
		}
		writeJSON(w, http.StatusOK, map[string]any{"email": email, "new_url": s.newProjectURL(), "version": s.cfg.Version, "admin": administers})
	}))
	mux.HandleFunc("/api/request/projects", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		writeJSON(w, http.StatusOK, map[string]any{"projects": s.requestable(email)})
	}))
	mux.HandleFunc("/api/request/mine", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		writeJSON(w, http.StatusOK, map[string]any{"requests": s.myRequests(email), "may_create": s.mayCreateProjects()})
	}))
	mux.HandleFunc("/api/request/pending", signedIn(func(w http.ResponseWriter, _ *http.Request, email string) {
		decide, mine := s.pending(email)
		writeJSON(w, http.StatusOK, map[string]any{"decide": decide, "mine": mine})
	}))
	mux.HandleFunc("/api/request/match", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		writeJSON(w, http.StatusOK, map[string]any{"match": s.match(email, r.URL.Query().Get("code"))})
	}))
	mux.HandleFunc("/api/request", signedIn(func(w http.ResponseWriter, r *http.Request, email string) {
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return
		}
		var in struct{ Project, Service, Message string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBody)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unreadable request"})
			return
		}
		in.Project = s.fullName(strings.TrimSpace(in.Project))
		if !validProject(in.Project) || (in.Project != strings.ToLower(in.Project) && !slices.Contains(s.projects(), in.Project)) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "the project name is not valid"})
			return
		}
		if !s.sends.allow(email, time.Now()) {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests: try again later"})
			return
		}
		if err := s.fileRequest(email, in.Project, in.Service, in.Message); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}))
	s.newProjectRoutes(mux, signedIn)
	return mux
}

// cleanMessage keeps plain text: no control characters but the line break, 500 characters.
func cleanMessage(m string) string {
	var b strings.Builder
	for _, r := range m {
		if r == '\n' || (!unicode.IsControl(r) && r != '\u2028' && r != '\u2029') {
			b.WriteRune(r)
		}
	}
	rs := []rune(strings.TrimSpace(b.String()))
	if len(rs) > maxMessageRunes {
		rs = rs[:maxMessageRunes]
	}
	return string(rs)
}

// fileRequest writes the request, unless it would be pointless or abusive. Everything it
// declines to do still looks like success to the person (no enumeration of projects or lists).
func (s *Server) fileRequest(email, project, service, message string) error {
	if s.cfg.RequestsDir == "" {
		return errors.New("access requests are not configured on this server")
	}
	if _, err := s.repoFile(project); err != nil {
		return nil // no such project: say nothing
	}
	for _, e := range s.allowedEmails(project) {
		if entryAllows(e, email) {
			return nil // already allowed: the refusal is not about the list
		}
	}
	waiting, mine := 0, 0
	for _, q := range s.requests() {
		if q.Status != statWaiting || q.Email != email {
			continue
		}
		waiting++
		if q.Project == project {
			mine++
		}
	}
	if mine > 0 || waiting >= maxWaitingPerPerson {
		return nil // already asked, or asking everywhere
	}
	if len(s.requests()) >= maxRequestFiles-100 {
		return errors.New("the request box is full: tell an administrator")
	}
	service = strings.ToLower(strings.TrimSpace(service))
	if !serviceNameRe.MatchString(service) {
		service = ""
	}
	now := time.Now().UTC()
	rnd := make([]byte, 4)
	_, _ = rand.Read(rnd)
	id := now.Format("2006-01-02") + "-" + hex.EncodeToString(rnd)
	req := accessRequest{ID: id, Date: now.Format(time.RFC3339), Email: email, Project: project, Service: service, Message: cleanMessage(message), Status: statWaiting}
	body, _ := json.Marshal(req)
	final := filepath.Join(s.cfg.RequestsDir, id+".json")
	tmp := final + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o660)
	if err != nil {
		s.failed(project, "write request", err, "")
		return errors.New("the request could not be saved: tell an administrator")
	}
	_, werr := f.Write(body)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(tmp, final)
	}
	if werr != nil {
		os.Remove(tmp)
		s.failed(project, "write request", werr, "")
		return errors.New("the request could not be saved: tell an administrator")
	}
	s.audit(email, project, "request-create", id)
	s.notifyRequest(req)
	return nil
}

// requestableProject is one line of the request page's list.
type requestableProject struct {
	Name        string `json:"name"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Allowed     bool   `json:"allowed"` // already on its list
	Asked       bool   `json:"asked"`   // a request of theirs is waiting
	Refused     bool   `json:"refused"` // their last request was answered no
	URL         string `json:"url,omitempty"`
}

// requestable lists every project, with where this person stands.
func (s *Server) requestable(email string) []requestableProject {
	asked := map[string]bool{}
	last := map[string]string{} // project: the date and answer of their newest request
	for _, q := range s.requests() {
		if v := q.Date + " " + q.Status; q.Email == email && v > last[q.Project] {
			last[q.Project] = v
		}
		if q.Status == statWaiting && q.Email == email {
			asked[q.Project] = true
		}
	}
	out := []requestableProject{}
	for _, p := range s.projects() {
		e := requestableProject{Name: p, Allowed: s.mayReach(email, p), Asked: asked[p]}
		// the Hub's own project is open to read: there is nothing to ask for
		if p == s.hubProject() && !e.Allowed {
			continue
		}
		// a private project is named only to its own people; others ask by typing its name
		if !e.Allowed && !e.Asked && last[p] == "" && s.visibility(p) == Private {
			continue
		}
		if s.hub && e.Allowed {
			e.URL = FossilPrefix + "/" + s.urlName(p) + "/"
		}
		e.Refused = !e.Allowed && !e.Asked && strings.HasSuffix(last[p], " "+statRefused)
		if e.Allowed || s.visibility(p) != Private {
			e.Title, e.Description = s.projectTitle(p), s.projectDescription(p)
		}
		out = append(out, e)
	}
	return out
}
