package adminsrv

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chris2fr/configmagic/internal/core"
)

// Posting to the forum for someone who has no copy of the project: start a thread or answer
// one. Fossil has no command for it, so the post goes through Fossil's own web form, run once
// as that person: Fossil's rights and moderation decide, exactly as in a browser.

const maxPostTitle = 125 // the length Fossil's own form takes

type forumChange struct {
	Project string `json:"project"`
	Reply   string `json:"reply"` // the post answered; empty: a new thread
	Title   string `json:"title"`
	Text    string `json:"text"`
}

// postForum submits one post as login and says whether Fossil took it.
func (s *Server) postForum(ctx context.Context, repo, login, path string, form url.Values) error {
	bin, err := core.FossilPath()
	if err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "configmagic-forum-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	body := form.Encode()
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "http", repo, "--nossl", "--ipaddr", "127.0.0.1")
	cmd.Env = append(os.Environ(), "REMOTE_USER="+login, "HOME="+home, "FOSSIL_HOME="+home)
	cmd.Stdin = strings.NewReader("POST " + path + " HTTP/1.1\r\nHost: localhost\r\nReferer: http://localhost/forum\r\n" +
		"Content-Type: application/x-www-form-urlencoded\r\nContent-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n" + body)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return err
	}
	head, _, _ := strings.Cut(out.String(), "\r\n\r\n")
	for _, l := range strings.Split(head, "\r\n") {
		// taken: Fossil sends the browser to the new post
		if to, ok := strings.CutPrefix(l, "Location: "); ok && (strings.Contains(to, "/forumpost/") || strings.HasSuffix(strings.TrimSpace(to), "/forum")) {
			return nil
		}
	}
	return errors.New("Fossil did not take the post")
}

// forumViewer is who looks at the forum, with what their own account on the project may do
// there. (Fossil looks at that account only, so a global administrator's rights do not count.)
type forumViewer struct {
	login                   string
	write, moderator, admin bool
}

func viewerOf(us []User, email string) forumViewer {
	may := rightsOf(us, email, false)
	v := forumViewer{write: may.ForumPost, moderator: may.moderatesForum, admin: may.admin}
	for _, u := range us {
		if strings.ToLower(u.Login) == email {
			v.login = u.Login
		}
	}
	if v.login == "" {
		return forumViewer{}
	}
	return v
}

func (v forumViewer) wrote(p forumPost) bool { return v.login != "" && p.art.User == v.login }

// postRights is what the viewer may do to one post, as Fossil's own page offers it.
type postRights struct {
	Reply   bool `json:"reply"`
	Edit    bool `json:"edit"`
	Delete  bool `json:"delete"`
	Approve bool `json:"approve"`
	Reject  bool `json:"reject"` // refuse a waiting post, or take back one's own
}

func (v forumViewer) may(p forumPost) postRights {
	if !v.write {
		return postRights{}
	}
	if p.Waiting != 0 {
		return postRights{Approve: v.moderator, Reject: v.moderator || v.wrote(p)}
	}
	open := !p.closed || v.admin
	own := open && (v.admin || v.wrote(p))
	return postRights{Reply: open, Edit: own, Delete: own && p.art.Text != ""}
}

type forumAct struct {
	Project string `json:"project"`
	Post    string `json:"post"`
	Action  string `json:"action"` // edit, delete, approve, reject
	Title   string `json:"title"`
	Text    string `json:"text"`
}

// act changes one post. Fossil's form does not itself check who wrote what is edited (its page
// only shows the buttons to the right people), so that is decided here before Fossil is asked.
func (s *Server) forumActRoute(w http.ResponseWriter, req *http.Request) {
	fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
	var c forumAct
	who, ok := s.writer(w, req, &c, func() string { return c.Project })
	if !ok {
		return
	}
	c.Text = strings.TrimSpace(strings.ReplaceAll(c.Text, "\r\n", "\n"))
	c.Title = strings.Join(strings.Fields(c.Title), " ")

	writeMu.Lock()
	defer writeMu.Unlock()
	us, err := s.users(c.Project)
	var r *repoReader
	if err == nil {
		r, err = s.reader(c.Project)
	}
	var list []forumPost
	if err == nil {
		r.viewer = viewerOf(us, who.email)
		list, err = r.posts()
	}
	if err != nil {
		s.failed(c.Project, "read forum", err, "")
		fail(http.StatusInternalServerError, "could not read the forum (details in the server log)")
		return
	}
	var post forumPost
	for _, p := range list {
		if p.ID == c.Post {
			post = p
		}
	}
	if post.ID == "" || !who.may.Forum {
		fail(http.StatusNotFound, "this post is no longer there")
		return
	}
	may := r.viewer.may(post)
	allowed := map[string]bool{"edit": may.Edit, "delete": may.Delete, "approve": may.Approve, "reject": may.Reject}[c.Action]
	if !allowed {
		fail(http.StatusForbidden, "your account on this project may not do that to this post")
		return
	}
	form := url.Values{"fpid": {post.ID}, "csrf": {""}}
	switch c.Action {
	case "approve", "reject":
		form.Set(c.Action, "1")
	case "delete": // Fossil keeps the history: a new, empty version
		form.Set("nullout", "1")
		form.Set("mimetype", "text/x-fossil-wiki")
		form.Set("content", "")
		form.Set("submit", "Submit")
		if post.Parent == 0 {
			form.Set("title", post.art.Title)
		}
	case "edit":
		if post.Parent == 0 && (c.Title == "" || utf8.RuneCountInString(c.Title) > maxPostTitle) {
			fail(http.StatusBadRequest, "a title is 1 to 125 characters")
			return
		}
		if c.Text == "" || len(c.Text) > maxComment || strings.ContainsRune(c.Text, 0) {
			fail(http.StatusBadRequest, "write a message, of 20000 characters at most")
			return
		}
		if hits := append(core.ScanText("title", c.Title), core.ScanText("text", c.Text)...); len(hits) > 0 {
			fail(http.StatusForbidden, "Not saved: this looks like a password or key ("+hits[0]+"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
			return
		}
		form.Set("edit", "1")
		form.Set("mimetype", "text/x-markdown")
		form.Set("content", c.Text)
		form.Set("submit", "Submit")
		if post.Parent == 0 {
			form.Set("title", c.Title)
		}
	}
	waiting := r.waiting()
	if err := s.allowRemoteUser(r, who, c.Project); err == nil {
		err = s.postForum(req.Context(), who.repo, who.login, "/forume2", form)
	}
	if err != nil {
		s.failed(c.Project, "change forum post", err, "", c.Text, c.Title)
		fail(http.StatusInternalServerError, "could not do that (details in the server log)")
		return
	}
	s.audit(who.email, c.Project, "forum-"+c.Action, post.ID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pending": c.Action == "edit" && r.waiting() > waiting})
}

// waiting counts what a moderator has yet to approve.
func (r *repoReader) waiting() int {
	var n []int
	if err := r.rows("SELECT count(*) AS j FROM modreq", &n); err != nil || len(n) == 0 {
		return 0
	}
	return n[0]
}

// allowRemoteUser: Fossil reads REMOTE_USER only where the repository says so (the doors set it already).
func (s *Server) allowRemoteUser(r *repoReader, who author, project string) error {
	on, err := r.setting("remote_user_ok")
	if err != nil || on {
		return err
	}
	_, err = core.RunFossil(s.cfg.ReposDir, "sql", "-R", who.repo, "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('remote_user_ok','1',now())")
	s.audit(who.email, project, "remote-user-enable", "")
	return err
}

func (s *Server) forumRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/repo/forum/act", s.forumActRoute)
	mux.HandleFunc("/api/repo/forum/save", func(w http.ResponseWriter, req *http.Request) {
		fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
		var c forumChange
		who, ok := s.writer(w, req, &c, func() string { return c.Project })
		if !ok {
			return
		}
		c.Text = strings.TrimSpace(strings.ReplaceAll(c.Text, "\r\n", "\n"))
		c.Title = strings.Join(strings.Fields(c.Title), " ")
		switch {
		case !who.may.ForumPost:
			fail(http.StatusForbidden, "your account on this project may not post to the forum")
			return
		case c.Reply == "" && (c.Title == "" || utf8.RuneCountInString(c.Title) > maxPostTitle):
			fail(http.StatusBadRequest, "a title is 1 to 125 characters")
			return
		case c.Text == "" || len(c.Text) > maxComment || strings.ContainsRune(c.Text, 0):
			fail(http.StatusBadRequest, "write a message, of 20000 characters at most")
			return
		}
		if hits := append(core.ScanText("title", c.Title), core.ScanText("text", c.Text)...); len(hits) > 0 {
			fail(http.StatusForbidden, "Not saved: this looks like a password or key ("+hits[0]+"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
			return
		}

		writeMu.Lock()
		defer writeMu.Unlock()
		us, err := s.users(c.Project)
		var r *repoReader
		if err == nil {
			r, err = s.reader(c.Project)
		}
		if err == nil {
			r.viewer = viewerOf(us, who.email)
		}
		if err != nil {
			s.failed(c.Project, "read forum", err, "")
			fail(http.StatusInternalServerError, "could not read the forum (details in the server log)")
			return
		}
		form := url.Values{"mimetype": {"text/x-markdown"}, "content": {c.Text}, "submit": {"Submit"}, "csrf": {""}} // the empty field must be there
		path := "/forume1"
		if c.Reply == "" {
			form.Set("title", c.Title)
		} else {
			list, err := r.posts()
			if err != nil {
				s.failed(c.Project, "read forum", err, "")
				fail(http.StatusInternalServerError, "could not read the forum (details in the server log)")
				return
			}
			// only a post this project shows: never an id as it was sent
			found := false
			for _, p := range list {
				found = found || (p.ID == c.Reply && p.Waiting == 0)
			}
			if !found {
				fail(http.StatusNotFound, "this post is no longer there")
				return
			}
			path = "/forume2"
			form.Set("fpid", c.Reply)
			form.Set("reply", "1")
		}
		before := r.waiting()
		err = s.allowRemoteUser(r, who, c.Project)
		if err == nil {
			err = s.postForum(req.Context(), who.repo, who.login, path, form)
		}
		if err != nil {
			s.failed(c.Project, "post to forum", err, "", c.Text, c.Title)
			fail(http.StatusInternalServerError, "could not post (details in the server log)")
			return
		}
		s.audit(who.email, c.Project, "forum-post", c.Title+c.Reply)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pending": r.waiting() > before})
	})
}
