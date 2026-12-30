package adminsrv

// The Hub chat hook: when somebody writes in the Hub's chat, the Hub calls one address set in
// its configuration, so that a program (an assistant, a bridge to another service) learns of it
// without asking again and again. Only the fact is sent, never the message or who wrote it.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

// ChatHook says what to call. Empty URL: nothing is called.
type ChatHook struct {
	URL       string
	TokenFile string            // sent as "Authorization: Bearer"; the token is only ever in this file
	Headers   map[string]string // what else the address wants
	Every     time.Duration     // at most one call in this time (default 10 minutes)
	From      []string          // whose messages call; empty: the Hub Admins'
}

const chatHookText = "There is a new message in the Hub chat."

// chatHookState is what one run of the watch remembers.
type chatHookState struct {
	seen    int // the last message looked at
	waiting bool
	called  time.Time
}

// look reads the chat and says whether to call now.
func (s *Server) lookChat(st *chatHookState, now time.Time) bool {
	r, err := s.reader(HubProject)
	if err != nil {
		return false
	}
	list, err := r.chat()
	if err != nil {
		return false
	}
	from := s.cfg.ChatHook.From
	if len(from) == 0 {
		from = s.globalAdmins()
	}
	for _, m := range list {
		if m.ID > st.seen {
			st.seen = m.ID
			st.waiting = st.waiting || slices.ContainsFunc(from, func(a string) bool { return strings.EqualFold(a, m.User) })
		}
	}
	every := s.cfg.ChatHook.Every
	if every <= 0 {
		every = 10 * time.Minute
	}
	if !st.waiting || now.Sub(st.called) < every {
		return false
	}
	st.waiting, st.called = false, now
	return true
}

func (h ChatHook) call(ctx context.Context) error {
	body, _ := json.Marshal(map[string]string{"text": chatHookText})
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range h.Headers {
		req.Header.Set(k, v)
	}
	if h.TokenFile != "" {
		b, err := os.ReadFile(h.TokenFile)
		if err != nil {
			return fmt.Errorf("the hook's token file cannot be read")
		}
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(b)))
	}
	// never follow: the token is for this address only
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("the hook answered %s", res.Status)
	}
	return nil
}

// WatchChat looks at the Hub chat until ctx is done. What was written before it started is
// not called about.
func (s *Server) WatchChat(ctx context.Context, look time.Duration) {
	var st chatHookState
	if r, err := s.reader(HubProject); err == nil {
		st.seen = r.lastMessage()
	}
	t := time.NewTicker(look)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if s.lookChat(&st, now) {
				if err := s.cfg.ChatHook.call(ctx); err != nil {
					log.Printf("hub: chat hook: %v", err)
				}
			}
		}
	}
}
