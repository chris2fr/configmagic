package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// The app's end of the hub's alpha WebSocket. A hub that offers it says so in its answer to
// "wait"; from then on "wait" is answered from the connection, and chat messages go through it.
// When it closes, the plain requests take over until the hub offers it again.
var (
	socketHold = 25 * time.Second
	socketIdle = time.Minute // nobody is looking any more: the connection is closed
)

type liveSocket struct {
	c      *websocket.Conn
	mu     sync.Mutex
	stamp  string
	change chan struct{} // closed, and replaced, when the stamp changes or the connection ends
	acks   map[int]chan socketAck
	next   int
	used   time.Time
	closed bool
}

type socketAck struct {
	Code  int    `json:"code"`
	Error string `json:"error"`
}

var liveSockets sync.Map // site and project: *liveSocket

// openSocket connects in the background; a failure leaves the plain requests in use.
func (r ServerRepo) openSocket(ctx context.Context) error {
	if !LoadPrefs().WebSocket { // the person has not asked for it
		return nil
	}
	u, err := url.Parse(r.Site)
	if err != nil {
		return err
	}
	tok, _, err := TokenFor(ctx, u.Host)
	if err != nil {
		return err
	}
	dctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(dctx, r.Site+"/api/repo/socket?project="+url.QueryEscape(r.Project), &websocket.DialOptions{
		HTTPClient: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		HTTPHeader: http.Header{"Authorization": {"Bearer " + tok}},
	})
	if err != nil {
		return err
	}
	l := &liveSocket{c: c, change: make(chan struct{}), acks: map[int]chan socketAck{}, used: time.Now()}
	if _, loaded := liveSockets.LoadOrStore(r, l); loaded {
		c.CloseNow()
		return nil
	}
	go l.read(r)
	return nil
}

func (l *liveSocket) read(key ServerRepo) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { // close what nobody watches
		t := time.NewTicker(socketIdle / 4)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				l.mu.Lock()
				idle := time.Since(l.used) > socketIdle
				l.mu.Unlock()
				if idle {
					l.c.Close(websocket.StatusNormalClosure, "")
					return
				}
			}
		}
	}()
	for {
		var m struct {
			Stamp string `json:"stamp"`
			ID    int    `json:"id"`
			socketAck
		}
		if wsjson.Read(ctx, l.c, &m) != nil {
			break
		}
		l.mu.Lock()
		if m.Stamp != "" && m.Stamp != l.stamp {
			l.stamp = m.Stamp
			close(l.change)
			l.change = make(chan struct{})
		}
		if ch := l.acks[m.ID]; ch != nil {
			delete(l.acks, m.ID)
			ch <- m.socketAck
		}
		l.mu.Unlock()
	}
	liveSockets.CompareAndDelete(key, l)
	l.c.CloseNow()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	close(l.change)
	for _, ch := range l.acks {
		close(ch)
	}
}

// wait answers as GET /api/repo/wait does; false when the connection has ended.
func (l *liveSocket) wait(since string) ([]byte, bool) {
	end := time.NewTimer(socketHold)
	defer end.Stop()
	for {
		l.mu.Lock()
		l.used = time.Now()
		stamp, change, closed := l.stamp, l.change, l.closed
		l.mu.Unlock()
		if closed {
			return nil, false
		}
		if stamp != "" && stamp != since {
			b, _ := json.Marshal(map[string]any{"stamp": stamp, "socket": true})
			return b, true
		}
		select {
		case <-change:
		case <-end.C:
			b, _ := json.Marshal(map[string]any{"stamp": since, "socket": true})
			return b, true
		}
	}
}

// send says something in the chat. sent is false when nothing left: the plain request may be used.
func (l *liveSocket) send(ctx context.Context, text string) (ack socketAck, sent bool, err error) {
	ch := make(chan socketAck, 1)
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return ack, false, nil
	}
	l.next++
	id := l.next
	l.acks[id] = ch
	l.mu.Unlock()
	wctx, cancel := context.WithTimeout(ctx, socketHold)
	defer cancel()
	if wsjson.Write(wctx, l.c, map[string]any{"id": id, "send": text}) != nil {
		return ack, false, nil
	}
	lost := errors.New("the server did not say whether the message arrived: look before sending it again")
	select {
	case a, ok := <-ch:
		if !ok {
			return ack, true, lost
		}
		return a, true, nil
	case <-wctx.Done():
		return ack, true, lost
	}
}

// live serves what it can of a request from the WebSocket; done is false for the plain way.
func (r ServerRepo) live(what string, params url.Values, body map[string]any) (status int, data []byte, done bool, err error) {
	v, ok := liveSockets.Load(r)
	if !ok {
		return 0, nil, false, nil
	}
	l := v.(*liveSocket)
	u, err := url.Parse(r.Site)
	if err != nil {
		return 0, nil, false, nil
	}
	// switched off in Settings, or signed out since: the connection goes too
	if !LoadPrefs().WebSocket {
		l.c.CloseNow()
		return 0, nil, false, nil
	}
	if _, _, err := TokenFor(context.Background(), u.Host); err != nil {
		l.c.CloseNow()
		return 0, nil, false, nil
	}
	switch {
	case what == "wait" && body == nil:
		if data, ok := l.wait(params.Get("since")); ok {
			return http.StatusOK, data, true, nil
		}
	case what == "chat/send" && body != nil:
		text, _ := body["text"].(string)
		ack, sent, err := l.send(context.Background(), text)
		if !sent {
			return 0, nil, false, nil
		}
		if err != nil {
			return 0, nil, true, err
		}
		b, _ := json.Marshal(map[string]any{"ok": ack.Code == http.StatusOK, "error": ack.Error})
		return ack.Code, b, true, nil
	}
	return 0, nil, false, nil
}

// SocketOffered says whether the server set in Settings offers the alpha WebSocket.
func SocketOffered() bool {
	info, err := Discover(CloneBase())
	return err == nil && info.WebSocket
}
