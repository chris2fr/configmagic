package adminsrv

// The files attached to a ticket: listed with it, handed over as something to save, and added
// by those who may attach, for someone who has no copy of the project.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chris2fr/configmagic/internal/core"
)

type ticketFile struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	Date    string `json:"date"`
	User    string `json:"user"`
	Comment string `json:"comment"`
	Src     string `json:"src,omitempty"` // the content's name in the repository: never sent
}

// attached lists a ticket's files. One that waits for a moderator is not shown.
func (r *repoReader) attached(id string) ([]ticketFile, error) {
	list := []ticketFile{}
	var table []string
	if err := r.rows("SELECT json_quote(name) AS j FROM sqlite_master WHERE name IN ('attachment','modreq')", &table); err != nil {
		return list, err
	}
	have := strings.Join(table, " ")
	if !strings.Contains(have, "attachment") {
		return list, nil
	}
	waiting := ""
	if strings.Contains(have, "modreq") {
		waiting = " AND a.attachid NOT IN (SELECT objid FROM modreq)"
	}
	err := r.rows("SELECT json_object('name',a.filename,'size',b.size,'date',datetime(a.mtime),'user',coalesce(a.user,''),"+
		"'comment',coalesce(a.comment,''),'src',a.src) AS j FROM attachment a JOIN blob b ON b.uuid=a.src "+
		"WHERE a.isLatest AND a.target="+sqlText(id)+waiting+" ORDER BY a.mtime LIMIT 200", &list)
	return list, err
}

// sendAttached hands one of a ticket's files over as something to save, never to be shown here.
func (r *repoReader) sendAttached(w http.ResponseWriter, id, name string) error {
	list, err := r.attached(id)
	if err != nil {
		return err
	}
	for _, f := range list {
		if f.Name != name {
			continue
		}
		if f.Size > uvMax {
			return errTooBig
		}
		dir, err := os.MkdirTemp("", "configmagic-tkt-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		out := filepath.Join(dir, "file")
		if _, err := core.RunFossil(dir, "artifact", f.Src, out, "-R", r.file); err != nil {
			return err
		}
		data, err := os.ReadFile(out)
		if err != nil {
			return err
		}
		h := w.Header()
		h.Set("Content-Type", "application/octet-stream")
		h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "sandbox")
		_, _ = w.Write(data)
		return nil
	}
	return errNotFound
}

// fileName says whether n can name an attached file: one name, with no folder, and nothing
// that could break out of the line of the form it travels in.
func fileName(n string) bool {
	return uvName(n) && !strings.ContainsAny(n, `/"`)
}

// attachToTicket gives Fossil its own "Add Attachment" form, as login.
func attachToTicket(ctx context.Context, repo, login, id, name string, data []byte) error {
	bin, err := core.FossilPath()
	if err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "configmagic-tkt-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	mark := make([]byte, 24)
	if _, err := rand.Read(mark); err != nil {
		return err
	}
	edge := "configmagic-" + hex.EncodeToString(mark)
	var body bytes.Buffer
	part := func(head string, value []byte) {
		body.WriteString("--" + edge + "\r\nContent-Disposition: form-data; " + head + "\r\n\r\n")
		body.Write(value)
		body.WriteString("\r\n")
	}
	part(`name="tkt"`, []byte(id))
	part(`name="f"; filename="`+name+"\"\r\nContent-Type: application/octet-stream", data)
	part(`name="ok"`, []byte("Add Attachment"))
	part(`name="csrf"`, nil) // the empty field must be there
	body.WriteString("--" + edge + "--\r\n")

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "http", repo, "--nossl", "--ipaddr", "127.0.0.1")
	cmd.Env = append(os.Environ(), "REMOTE_USER="+login, "HOME="+home, "FOSSIL_HOME="+home)
	head := "POST /attachadd HTTP/1.1\r\nHost: localhost\r\nReferer: http://localhost/attachadd\r\n" +
		"Content-Type: multipart/form-data; boundary=" + edge + "\r\nContent-Length: " + strconv.Itoa(body.Len()) + "\r\n\r\n"
	cmd.Stdin = bytes.NewReader(append([]byte(head), body.Bytes()...))
	return cmd.Run()
}

type attachChange struct {
	Project string `json:"project"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Data    string `json:"data"` // the file, in base64
}

func (s *Server) ticketAttach(w http.ResponseWriter, req *http.Request) {
	fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
	var c attachChange
	who, ok := s.writerUpTo(w, req, &c, func() string { return c.Project }, uvMax*4/3+4096)
	if !ok {
		return
	}
	if !who.may.Attach {
		fail(http.StatusForbidden, "your account on this project may not attach files to tickets")
		return
	}
	if !fileName(c.Name) {
		fail(http.StatusBadRequest, `a file name is at most 200 characters, without / \ : * ? " [ ] or a leading dash`)
		return
	}
	data, err := base64.StdEncoding.DecodeString(c.Data)
	if err != nil || len(data) == 0 || len(data) > uvMax {
		fail(http.StatusBadRequest, "the file is empty or too big: 20 MB at most")
		return
	}
	hits := core.ScanText("name", c.Name)
	if len(data) <= textLimit && utf8.Valid(data) {
		hits = append(hits, core.ScanText(c.Name, string(data))...)
	}
	if len(hits) > 0 {
		fail(http.StatusForbidden, "Not saved: this looks like a password or key ("+hits[0]+"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
		return
	}

	writeMu.Lock()
	defer writeMu.Unlock()
	broken := func(what string, err error) {
		s.failed(c.Project, what, err, "", c.Name)
		fail(http.StatusInternalServerError, "could not attach the file (details in the server log)")
	}
	r, err := s.reader(c.Project)
	if err != nil {
		broken("read tickets", err)
		return
	}
	// only a ticket this project has: never an id as it was sent
	if _, err := r.ticket(c.ID); errors.Is(err, errNotFound) {
		fail(http.StatusNotFound, "not found")
		return
	} else if err != nil {
		broken("read ticket", err)
		return
	}
	moderated, err := r.setting("modreq-tkt")
	if err != nil {
		broken("read tickets", err)
		return
	}
	if moderated && !who.may.moderatesTickets {
		fail(http.StatusForbidden, "this project checks changes before showing them: attach the file in Fossil's web interface")
		return
	}
	before, err := r.attached(c.ID)
	if err == nil {
		err = s.allowRemoteUser(r, who, c.Project)
	}
	if err == nil {
		err = attachToTicket(req.Context(), who.repo, who.login, c.ID, c.Name, data)
	}
	if err != nil {
		broken("attach to ticket", err)
		return
	}
	// Fossil answers a refusal and a success alike: what is there now tells
	after, err := r.attached(c.ID)
	if err == nil && !newFile(before, after, c.Name) {
		err = errors.New("Fossil did not take the file")
	}
	if err != nil {
		broken("attach to ticket", err)
		return
	}
	s.audit(who.email, c.Project, "ticket-attach", c.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// newFile says whether name was attached, or attached again, between the two lists.
func newFile(before, after []ticketFile, name string) bool {
	has := func(list []ticketFile) (ticketFile, bool) {
		for _, f := range list {
			if f.Name == name {
				return f, true
			}
		}
		return ticketFile{}, false
	}
	a, ok := has(after)
	b, was := has(before)
	return ok && (!was || a != b)
}
