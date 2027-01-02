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
	PerHour   int               // at most this many calls for one writer in an hour; 0: no limit
	PerDay    int               // at most this many calls in 24 hours; 0: no limit
}

// text is what a call says: that there is a message, and the limits the Hub is set to, for
// the program to keep its answers within.
func (h ChatHook) text() string {
	text := chatHookText
	if h.PerHour > 0 {
		text += fmt.Sprintf(" Limit: at most %d answers to one person per hour.", h.PerHour)
	}
	if h.PerDay > 0 {
		text += fmt.Sprintf(" Limit: at most %d messages in any 24 hours.", h.PerDay)
	}
	return text
}

const chatHookText = "There is a new message in the Hub chat."

// chatHookState is what one run of the watch remembers.
type chatHookState struct {
	seen    int      // the last message looked at
	waiting []string // who has written since the last call
	called  time.Time
	calls   []chatCall // those of the last 24 hours, for the limits
}

type chatCall struct {
	at      time.Time
	writers []string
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
			who := strings.ToLower(m.User)
			if !slices.Contains(st.waiting, who) && slices.ContainsFunc(from, func(a string) bool { return strings.EqualFold(a, who) }) {
				st.waiting = append(st.waiting, who)
			}
		}
	}
	every := s.cfg.ChatHook.Every
	if every <= 0 {
		every = 10 * time.Minute
	}
	if len(st.waiting) == 0 || now.Sub(st.called) < every {
		return false
	}
	st.calls = slices.DeleteFunc(st.calls, func(c chatCall) bool { return now.Sub(c.at) >= 24*time.Hour })
	// a writer who has had their hour's share is not called for, nor is anyone past the day's
	writers := st.waiting
	st.waiting = nil
	if most := s.cfg.ChatHook.PerHour; most > 0 {
		writers = slices.DeleteFunc(writers, func(who string) bool {
			n := 0
			for _, c := range st.calls {
				if now.Sub(c.at) < time.Hour && slices.Contains(c.writers, who) {
					n++
				}
			}
			return n >= most
		})
	}
	if most := s.cfg.ChatHook.PerDay; len(writers) == 0 || most > 0 && len(st.calls) >= most {
		return false
	}
	st.called, st.calls = now, append(st.calls, chatCall{now, writers})
	return true
}

func (h ChatHook) call(ctx context.Context) error {
	body, _ := json.Marshal(map[string]string{"text": h.text()})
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
