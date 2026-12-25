package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func TestLiveSocketClient(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := r.Context()
		_ = wsjson.Write(ctx, c, map[string]any{"stamp": "one"})
		var m struct {
			ID   int
			Send string
		}
		if wsjson.Read(ctx, c, &m) != nil {
			return
		}
		_ = wsjson.Write(ctx, c, map[string]any{"id": m.ID, "code": 200})
		_ = wsjson.Write(ctx, c, map[string]any{"stamp": "two:" + m.Send})
		_ = wsjson.Read(ctx, c, &m) // until the app says something more: then the hub goes away
	}))
	defer hub.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, hub.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &liveSocket{c: c, change: make(chan struct{}), acks: map[int]chan socketAck{}, used: time.Now()}
	go l.read(ServerRepo{Site: hub.URL, Project: "p"})
	if b, ok := l.wait(""); !ok || !strings.Contains(string(b), `"one"`) {
		t.Fatalf("first: %s %v", b, ok)
	}
	if ack, sent, err := l.send(ctx, "hello"); err != nil || !sent || ack.Code != 200 {
		t.Fatalf("send: %+v %v %v", ack, sent, err)
	}
	if b, ok := l.wait("one"); !ok || !strings.Contains(string(b), `"two:hello"`) {
		t.Fatalf("change: %s %v", b, ok)
	}
	// the hub goes without answering: the app is told, and the plain requests take over
	if _, sent, err := l.send(ctx, "bye"); !sent || err == nil {
		t.Errorf("lost message: %v %v", sent, err)
	}
	if _, ok := l.wait("two:hello"); ok {
		t.Error("still answering after the connection ended")
	}
	if _, sent, _ := l.send(ctx, "late"); sent {
		t.Error("sent on a closed connection")
	}
}
