package adminsrv

// The project's chat (Fossil's own, /chat) for the apps: the last messages, and saying
// something. It follows Fossil's chat right (C). A message goes through Fossil's /chat-send,
// run once as that person, so that Fossil stores it as if it came from a browser.

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
)

const (
	chatShown  = 100  // messages sent to an app
	maxMessage = 4000 // bytes of one message
)

type chatMessage struct {
	ID   int    `json:"id"`
	User string `json:"user"`
	Date string `json:"date"` // UTC
	Text string `json:"text"` // Markdown, as written
	File string `json:"file"` // the name of what was attached, if anything
}

// chat lists the last messages, oldest first. Fossil makes the table with the first one.
func (r *repoReader) chat() ([]chatMessage, error) {
	var t []string
	if err := r.rows("SELECT json_quote(name) AS j FROM sqlite_master WHERE name='chat'", &t); err != nil || len(t) == 0 {
		return []chatMessage{}, err
	}
	list := []chatMessage{}
	err := r.rows("SELECT json_object('id',msgid,'user',coalesce(xfrom,''),'date',strftime('%Y-%m-%d %H:%M',mtime),"+
		"'text',coalesce(xmsg,''),'file',coalesce(fname,'')) AS j FROM chat WHERE mdel IS NULL ORDER BY msgid DESC LIMIT "+strconv.Itoa(chatShown), &list)
	slices.Reverse(list)
	return list, err
}

func (r *repoReader) lastMessage() int {
	list, err := r.chat()
	if err != nil || len(list) == 0 {
		return 0
	}
	return list[len(list)-1].ID
}

func (s *Server) sendChat(ctx context.Context, repo, login, text string) error {
	bin, err := core.FossilPath()
	if err != nil {
		return err
	}
	home, err := os.MkdirTemp("", "configmagic-chat-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	body := url.Values{"msg": {text}, "lmtime": {time.Now().UTC().Format("2006-01-02T15:04:05")}}.Encode()
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "http", repo, "--nossl", "--ipaddr", "127.0.0.1")
	cmd.Env = append(os.Environ(), "REMOTE_USER="+login, "HOME="+home, "FOSSIL_HOME="+home)
	cmd.Stdin = strings.NewReader("POST /chat-send HTTP/1.1\r\nHost: localhost\r\nReferer: http://localhost/chat\r\n" +
		"Content-Type: application/x-www-form-urlencoded\r\nContent-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n" + body)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return err
	}
	if strings.Contains(out.String(), "isError") {
		return errors.New("Fossil did not take the message")
	}
	return nil
}

func (s *Server) chatRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/repo/chat/send", func(w http.ResponseWriter, req *http.Request) {
		fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
		var c struct {
			Project string `json:"project"`
			Text    string `json:"text"`
		}
		who, ok := s.writer(w, req, &c, func() string { return c.Project })
		if !ok {
			return
		}
		c.Text = strings.TrimSpace(strings.ReplaceAll(c.Text, "\r\n", "\n"))
		switch {
		case !who.may.Chat:
			fail(http.StatusForbidden, "your account on this project may not use the chat")
			return
		case c.Text == "" || len(c.Text) > maxMessage || strings.ContainsRune(c.Text, 0):
			fail(http.StatusBadRequest, "write a message, of 4000 characters at most")
			return
		}
		if hits := core.ScanText("text", c.Text); len(hits) > 0 {
			fail(http.StatusForbidden, "Not saved: this looks like a password or key ("+hits[0]+"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		r, err := s.reader(c.Project)
		before := 0
		if err == nil {
			before = r.lastMessage()
			err = s.allowRemoteUser(r, who, c.Project)
		}
		if err == nil {
			err = s.sendChat(req.Context(), who.repo, who.login, c.Text)
		}
		if err == nil && r.lastMessage() == before {
			err = errors.New("Fossil did not take the message")
		}
		if err != nil {
			s.failed(c.Project, "send chat message", err, "", c.Text)
			fail(http.StatusInternalServerError, "could not send the message (details in the server log)")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
}
