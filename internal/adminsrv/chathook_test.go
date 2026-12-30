package adminsrv

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The hook is told that something was said, with its token, and nothing of what was said.
func TestChatHookCall(t *testing.T) {
	var auth, extra, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/away" {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		b, _ := io.ReadAll(r.Body)
		auth, extra, body = r.Header.Get("Authorization"), r.Header.Get("X-Version"), string(b)
	}))
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("tok\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := ChatHook{URL: srv.URL, TokenFile: file, Headers: map[string]string{"X-Version": "1"}}
	if err := h.call(context.Background()); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer tok" || extra != "1" || body != `{"text":"There is a new message in the Hub chat."}` {
		t.Fatal(auth, extra, body)
	}
	h.URL = srv.URL + "/away"
	if h.call(context.Background()) == nil {
		t.Fatal("a redirection was followed")
	}
}

// An administrator's message in the Hub chat calls, once in a while; anyone else's does not.
func TestChatHookWatch(t *testing.T) {
	s := setup(t)
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	repo, err := s.repoFile(HubProject)
	if err != nil {
		t.Fatal(err)
	}
	made := map[string]bool{}
	say := func(who string) {
		if !made[who] {
			fossil(t, "user", "new", who, "", "x", "-R", repo)
			made[who] = true
		}
		fossil(t, "user", "capabilities", who, "Cjo", "-R", repo)
		author := author{login: who, repo: repo}
		author.may.Chat = true
		if code, msg := s.postChat(context.Background(), author, HubProject, "hello"); code != http.StatusOK {
			t.Fatal(code, msg)
		}
	}
	st := &chatHookState{}
	now := time.Now()
	say("visitor@example.org")
	if s.lookChat(st, now) {
		t.Fatal("called for a visitor")
	}
	s.cfg.ChatHook.From = []string{"ann@example.org"}
	say("ann@example.org")
	if !s.lookChat(st, now) {
		t.Fatal("not called")
	}
	say("bob@example.org")
	if s.lookChat(st, now.Add(time.Hour)) {
		t.Fatal("called again for someone else")
	}
	s.cfg.ChatHook.From = []string{"bob@example.org"}
	say("bob@example.org")
	if s.lookChat(st, now.Add(time.Minute)) {
		t.Fatal("called again too soon")
	}
	if !s.lookChat(st, now.Add(time.Hour)) {
		t.Fatal("the waiting message was forgotten")
	}
}
