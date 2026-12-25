package adminsrv

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestSocket(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = auth.TrustEveryone("X-Forwarded-Email")
	repo, _ := s.repoFile("sviatlana")
	rights := func(caps string) {
		fossil(t, "user", "capabilities", "boss@example.org", caps, "-R", repo)
		s.invalidate("sviatlana")
	}
	rights("Cjo")
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	dial := func(email, origin string) (*websocket.Conn, int, error) {
		h := http.Header{"X-Forwarded-Email": {email}}
		if origin != "" {
			h.Set("Origin", origin)
		}
		c, resp, err := websocket.Dial(ctx, srv.URL+"/api/repo/socket?project=sviatlana", &websocket.DialOptions{HTTPHeader: h})
		code := 0
		if resp != nil {
			code = resp.StatusCode
		}
		return c, code, err
	}
	if _, code, err := dial("boss@example.org", ""); err == nil || code != 404 {
		t.Errorf("offered while off: %d %v", code, err)
	}
	s.cfg.AlphaSocket = true
	if s.discoveryDoc()["websocket"] != true {
		t.Error("not told in discovery")
	}
	if w := get(s, "/api/repo/wait?project=sviatlana&since=", "boss@example.org"); !strings.Contains(w.Body.String(), `"socket":true`) {
		t.Errorf("not offered: %s", w.Body)
	}
	if _, code, err := dial("stranger@example.org", ""); err == nil || code != 403 {
		t.Errorf("a stranger connected: %d %v", code, err)
	}
	if _, code, err := dial("boss@example.org", "https://elsewhere.example"); err == nil || code != 403 {
		t.Errorf("another site's page connected: %d %v", code, err)
	}
	c, _, err := dial("boss@example.org", "")
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	type msg struct {
		Stamp, Error string
		ID, Code     int
	}
	read := func() (m msg) {
		if err := wsjson.Read(ctx, c, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	first := read().Stamp
	if first == "" {
		t.Fatal("no stamp at the start")
	}
	if err := wsjson.Write(ctx, c, map[string]any{"id": 7, "send": "over the socket"}); err != nil {
		t.Fatal(err)
	}
	acked, changed := false, false
	for !acked || !changed {
		m := read()
		if m.ID == 7 {
			if m.Code != 200 {
				t.Fatalf("not sent: %d %s", m.Code, m.Error)
			}
			acked = true
		}
		changed = changed || (m.Stamp != "" && m.Stamp != first)
	}
	if w := get(s, "/api/repo/chat?project=sviatlana", "boss@example.org"); !strings.Contains(w.Body.String(), "over the socket") {
		t.Errorf("not in the chat: %s", w.Body)
	}
	rights("jo") // no chat any more
	for {
		_ = wsjson.Write(ctx, c, map[string]any{"id": 8, "send": "again"})
		if m := read(); m.ID == 8 {
			if m.Code != 403 {
				t.Errorf("sent without the right: %d", m.Code)
			}
			break
		}
	}
}
