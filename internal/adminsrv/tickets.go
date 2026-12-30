package adminsrv

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// author is who is writing: a signed-in person on the project's list, with a Fossil login.
type author struct {
	email, login, repo string
	may                rights
}

// writer checks a request that writes into a project and reads its body into c. It has
// already answered when it says no.
func (s *Server) writer(w http.ResponseWriter, req *http.Request, c any, project func() string) (author, bool) {
	return s.writerUpTo(w, req, c, project, 2*textLimit+4096)
}

// writerUpTo is writer for a request whose body may be up to limit bytes.
func (s *Server) writerUpTo(w http.ResponseWriter, req *http.Request, c any, project func() string, limit int64) (author, bool) {
	fail := func(code int, msg string) (author, bool) {
		writeJSON(w, code, map[string]any{"error": msg})
		return author{}, false
	}
	email, ok := s.identity(req)
	if !ok {
		return fail(http.StatusUnauthorized, "not signed in")
	}
	// a page of another site cannot send this header without permission it will not get
	if req.Method != http.MethodPost || req.Header.Get("X-Requested-With") != "configmagic" {
		return fail(http.StatusBadRequest, "bad request")
	}
	email = strings.ToLower(email)
	if err := json.NewDecoder(http.MaxBytesReader(w, req.Body, limit)).Decode(c); err != nil {
		return fail(http.StatusBadRequest, "bad request")
	}
	out, code, msg := s.author(email, project())
	if code != 0 {
		return fail(code, msg)
	}
	return out, true
}

// author is the person as they may write in the project; code is 0, or says why they may not.
func (s *Server) author(email, project string) (author, int, string) {
	no := func(code int, msg string) (author, int, string) { return author{}, code, msg }
	repo, err := s.repoFile(project)
	// writing is for the people on the project's list, and in a published project for signed-in
	// visitors, whose own few rights (tickets, forum) then decide
	if err != nil || (!s.mayView(email, project) && s.visitor(project, email) == "") {
		return no(http.StatusForbidden, "no access to this project")
	}
	if project == s.hubProject() {
		s.hubLogin(email)
	}
	us, err := s.users(project)
	if err != nil {
		return no(http.StatusForbidden, "no access to this project")
	}
	out := author{email: email, repo: repo, may: rightsOf(us, email, s.isGlobalAdmin(email))}
	for _, u := range us {
		if strings.ToLower(u.Login) == email {
			out.login = u.Login
		}
	}
	if out.login == "" {
		return no(http.StatusForbidden, "you have no Fossil account on this project: an administrator can create it")
	}
	return out, 0, ""
}

// Writing tickets for someone who has no copy of the project: create one, comment on it,
// change its title, status or type. The person's own Fossil rights decide, the change is
// recorded under their name, and text that looks like a secret is refused.

const (
	maxTitle   = 200
	maxComment = 20000
)

// Fossil's own states and Configmagic's types; what a project already uses is offered too.
var (
	ticketStatus = []string{"Open", "Verified", "Review", "Deferred", "Fixed", "Tested", "Closed"}
	ticketType   = []string{"Change", "Problem", "Incident", "Support Request", "Other"}
	addedRe      = regexp.MustCompile(`ticket add succeeded for ([0-9a-f]{40,64})`)
)

var typeChoicesRe = regexp.MustCompile(`(?s)set\s+type_choices\s+\{((?:[^{}]|\{[^{}]*\})*)\}`)
var categoryChoicesRe = regexp.MustCompile(`(?s)set\s+subsystem_choices\s+\{((?:[^{}]|\{[^{}]*\})*)\}`)
var listWordRe = regexp.MustCompile(`\{([^{}]*)\}|(\S+)`)

// ownTicketTypes are the types this project has chosen in Fossil's ticket settings.
func (r *repoReader) ownTicketTypes() []string { return r.ownList(typeChoicesRe) }

func (r *repoReader) ownList(re *regexp.Regexp) []string {
	var conf []string
	_ = r.rows("SELECT json_quote(value) AS j FROM config WHERE name='ticket-common'", &conf)
	out := []string{}
	for _, c := range conf {
		if m := re.FindStringSubmatch(c); m != nil {
			for _, w := range listWordRe.FindAllStringSubmatch(m[1], -1) {
				if v := strings.TrimSpace(w[1] + w[2]); v != "" {
					out = append(out, v)
				}
			}
		}
	}
	return out
}

func (r *repoReader) choices() map[string][]string {
	out := map[string][]string{}
	types := ticketType
	if own := r.ownTicketTypes(); len(own) > 0 {
		types = own
	}
	for field, base := range map[string][]string{"status": ticketStatus, "type": types} {
		list := append([]string{}, base...)
		var used []string
		// a project without this column simply offers the usual values
		_ = r.rows("SELECT json_quote("+field+") AS j FROM ticket WHERE coalesce("+field+",'')<>'' GROUP BY "+field+" LIMIT 50", &used)
		for _, v := range used {
			if !slices.Contains(list, v) {
				list = append(list, v)
			}
		}
		out[field] = list
	}
	// the categories are Fossil's "subsystem", offered when the project lists some
	if list := r.ownList(categoryChoicesRe); len(list) > 0 {
		out["subsystem"] = list
	}
	return out
}

// quoteValue is Fossil's "--quote" form, in which no value can be read as an option.
func quoteValue(v string) string {
	q := strings.NewReplacer(`\`, `\\`, " ", `\s`, "\n", `\n`, "\r", `\r`, "\t", `\t`, "\f", `\f`, "\v", `\v`).Replace(v)
	if strings.HasPrefix(q, "-") {
		q = `\` + q
	}
	return q
}

type ticketChange struct {
	Project  string `json:"project"`
	ID       string `json:"id"` // empty: a new ticket
	Title    string `json:"title"`
	Status   string `json:"status"`
	Type     string `json:"type"`
	Category string `json:"subsystem"`
	Comment  string `json:"comment"`
}

func (s *Server) ticketRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/repo/ticket/attach", s.ticketAttach)
	mux.HandleFunc("/api/repo/ticket/save", func(w http.ResponseWriter, req *http.Request) {
		fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
		var c ticketChange
		who, ok := s.writer(w, req, &c, func() string { return c.Project })
		if !ok {
			return
		}
		email, login, repo, may := who.email, who.login, who.repo, who.may
		c.Title, c.Comment = strings.TrimSpace(c.Title), strings.TrimSpace(strings.ReplaceAll(c.Comment, "\r\n", "\n"))
		if len(c.Title) > maxTitle || len(c.Comment) > maxComment || strings.ContainsRune(c.Title+c.Comment, 0) || strings.ContainsAny(c.Title, "\r\n") {
			fail(http.StatusBadRequest, "the title or the comment is too long")
			return
		}
		if hits := append(core.ScanText("title", c.Title), core.ScanText("comment", c.Comment)...); len(hits) > 0 {
			fail(http.StatusForbidden, "Not saved: this looks like a password or key. Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
			return
		}

		writeMu.Lock()
		defer writeMu.Unlock()
		r, err := s.reader(c.Project)
		var cols []string
		var choices map[string][]string
		if err == nil {
			cols, err = r.ticketColumns()
			choices = r.choices()
		}
		if err != nil {
			s.failed(c.Project, "read tickets", err, "")
			fail(http.StatusInternalServerError, "could not read the tickets (details in the server log)")
			return
		}
		old := map[string]any{}
		if c.ID != "" {
			one, err := r.ticket(c.ID)
			if errors.Is(err, errNotFound) {
				fail(http.StatusNotFound, "not found")
				return
			}
			if err != nil {
				s.failed(c.Project, "read ticket", err, "")
				fail(http.StatusInternalServerError, "could not read the ticket (details in the server log)")
				return
			}
			old, _ = one["ticket"].(map[string]any)
		}
		moderated, err := r.setting("modreq-tkt")
		if err != nil {
			s.failed(c.Project, "read tickets", err, "")
			fail(http.StatusInternalServerError, "could not read the tickets (details in the server log)")
			return
		}
		// Fossil's command line would publish it without the approval the project asks for
		if moderated && !may.moderatesTickets {
			fail(http.StatusForbidden, "this project checks changes before showing them: write this ticket in Fossil's web interface")
			return
		}
		var pairs []string
		set := func(field, value string) {
			if slices.Contains(cols, field) {
				pairs = append(pairs, field, quoteValue(value))
			}
		}
		changed := false
		for _, f := range [][2]string{{"title", c.Title}, {"status", c.Status}, {"type", c.Type}, {"subsystem", c.Category}} {
			now, _ := old[f[0]].(string)
			if f[1] == "" || f[1] == now {
				continue
			}
			if list, chosen := choices[f[0]]; chosen && !slices.Contains(list, f[1]) {
				fail(http.StatusBadRequest, "unknown "+f[0])
				return
			}
			set(f[0], f[1])
			changed = true
		}
		if c.ID == "" {
			switch {
			case !may.NewTicket:
				fail(http.StatusForbidden, "your account on this project may not create tickets")
				return
			case c.Title == "":
				fail(http.StatusBadRequest, "a ticket needs a title")
				return
			}
			if c.Status == "" {
				set("status", "Open")
			}
			if c.Comment != "" {
				set("comment", c.Comment)
			}
		} else {
			switch {
			case changed && !may.EditTicket:
				fail(http.StatusForbidden, "your account on this project may not change tickets")
				return
			case c.Comment != "" && !may.CommentTicket && !may.EditTicket:
				fail(http.StatusForbidden, "your account on this project may not comment on tickets")
				return
			case !changed && c.Comment == "":
				fail(http.StatusBadRequest, "nothing to save")
				return
			}
			if c.Comment != "" {
				var has []string
				if err := r.rows("SELECT json_quote(name) AS j FROM pragma_table_info('ticketchng')", &has); err != nil || !slices.Contains(has, "icomment") {
					fail(http.StatusConflict, "this project's tickets do not take comments")
					return
				}
				for _, f := range [][2]string{{"icomment", c.Comment}, {"username", login}, {"login", login}, {"mimetype", "text/x-markdown"}} {
					if slices.Contains(has, f[0]) {
						pairs = append(pairs, f[0], quoteValue(f[1]))
					}
				}
			}
		}

		args := []string{"ticket", "add", "-R", repo, "--user", login, "--quote"}
		if c.ID != "" {
			args = []string{"ticket", "set", "-R", repo, "--user", login, "--quote", c.ID}
		}
		out, err := core.RunFossil(s.cfg.ReposDir, append(args, pairs...)...)
		if err != nil {
			s.failed(c.Project, "write ticket", err, "", c.Comment, c.Title)
			fail(http.StatusInternalServerError, "could not save the ticket (details in the server log)")
			return
		}
		if c.ID == "" {
			if m := addedRe.FindStringSubmatch(out); m != nil {
				c.ID = m[1]
			}
		}
		s.audit(email, c.Project, "ticket-save", c.ID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": c.ID})
	})
}
