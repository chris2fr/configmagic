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

	// the limits: so many calls for one writer in an hour, and in a day in all
	s.cfg.ChatHook = ChatHook{From: []string{"bob@example.org", "ann@example.org"}, Every: time.Second, PerHour: 2, PerDay: 4}
	st = &chatHookState{seen: st.seen}
	now = now.Add(48 * time.Hour)
	at := func(minute int, who string) bool {
		say(who)
		return s.lookChat(st, now.Add(time.Duration(minute)*time.Minute))
	}
	for minute, want := range []bool{true, true, false} {
		if at(minute, "bob@example.org") != want {
			t.Fatal("per hour, message", minute)
		}
	}
	if !at(3, "ann@example.org") || !at(70, "bob@example.org") {
		t.Fatal("another person, or an hour later, calls")
	}
	if at(200, "ann@example.org") {
		t.Fatal("past the day's limit")
	}
	if !at(25*60, "ann@example.org") {
		t.Fatal("a day later")
	}
	want := "There is a new message in the Hub chat. Limit: at most 2 answers to one person per hour. Limit: at most 4 messages in any 24 hours."
	if got := s.cfg.ChatHook.text(); got != want {
		t.Fatal(got)
	}
}
