package adminsrv

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// Alpha, off unless the server is started with --alpha-websocket: one connection that carries
// both ways what "wait" and "chat/send" carry. The server says when the project changed
// ({"stamp":…}); the person's program may say something in the chat ({"id":1,"send":"…"}) and is
// answered ({"id":1,"code":200}). Sign-in, rights and limits are those of the plain requests.
var (
	socketCheck = 30 * time.Second // the sign-in and the rights are looked at again this often
	socketPause = 500 * time.Millisecond
)

type socketIn struct {
	ID   int    `json:"id"`
	Send string `json:"send"`
}

func (s *Server) serveSocket(w http.ResponseWriter, req *http.Request, email, project string) {
	if !held.take(email) {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "too many open connections"})
		return
	}
	defer held.give(email)
	// Accept refuses a page of another site: its Origin is not this one
	c, err := websocket.Accept(w, req, nil)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(64 << 10)
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()

	in := make(chan socketIn)
	go func() {
		defer cancel()
		for {
			var m socketIn
			if wsjson.Read(ctx, c, &m) != nil {
				return
			}
			select {
			case in <- m:
			case <-ctx.Done():
				return
			}
			time.Sleep(socketPause) // nobody types faster
		}
	}()
	send := func(v any) bool {
		wctx, done := context.WithTimeout(ctx, 10*time.Second)
		defer done()
		return wsjson.Write(wctx, c, v) == nil
	}
	// the token may have run out, the person may have been taken off the list
	still := func() bool {
		now, ok := s.identity(req)
		return ok && strings.ToLower(now) == email && (s.mayReach(email, project) || s.visibility(project) == Public)
	}

	stamp := s.stamp(project)
	if !send(map[string]any{"stamp": stamp}) {
		return
	}
	tick, check := time.NewTicker(waitTick), time.NewTicker(socketCheck)
	defer tick.Stop()
	defer check.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if now := s.stamp(project); now != stamp {
				stamp = now
				// rights first: a change may be the one that takes them away
				if !still() || !send(map[string]any{"stamp": stamp}) {
					c.Close(websocket.StatusPolicyViolation, "sign in again")
					return
				}
			}
		case <-check.C:
			pctx, done := context.WithTimeout(ctx, 10*time.Second)
			err := c.Ping(pctx)
			done()
			if err != nil || !still() {
				c.Close(websocket.StatusPolicyViolation, "sign in again")
				return
			}
		case m := <-in:
			if !still() {
				c.Close(websocket.StatusPolicyViolation, "sign in again")
				return
			}
			code, msg := http.StatusForbidden, ""
			who, c2, m2 := s.author(email, project)
			if c2 != 0 {
				code, msg = c2, m2
			} else {
				code, msg = s.postChat(ctx, who, project, m.Send)
			}
			if !send(map[string]any{"id": m.ID, "code": code, "error": msg}) {
				return
			}
		}
	}
}
