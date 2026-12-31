package adminsrv

import (
	"testing"
	"time"
)

func TestVaultLock(t *testing.T) {
	l, now := &vaultLocks{}, time.Now()
	id, ok := l.take("p", "a@example.org", now)
	if !ok {
		t.Fatal("not taken")
	}
	if _, ok := l.take("p", "b@example.org", now); ok {
		t.Error("taken twice")
	}
	l.release("p", "b@example.org", id)
	if _, ok := l.take("p", "a@example.org", now); ok {
		t.Error("released by another, or taken again by a second computer")
	}
	if _, ok := l.take("p", "b@example.org", now.Add(vaultLockLife+time.Second)); !ok {
		t.Error("does not end by itself")
	}
	s := setup(t)
	for _, c := range []struct {
		email, body string
		want        int
	}{
		{"", `{"project":"sviatlana"}`, 401},
		{"nobody-here@example.org", `{"project":"sviatlana"}`, 403},
		{"boss@example.org", `{"project":"../x"}`, 403},
	} {
		if w := post(s, "/api/vault/lock", c.email, c.body, true); w.Code != c.want {
			t.Errorf("%q %s: %d %s", c.email, c.body, w.Code, w.Body)
		}
	}
	if w := post(s, "/api/vault/lock", "boss@example.org", `{"project":"sviatlana"}`, true); w.Code != 200 {
		t.Errorf("an administrator: %d %s", w.Code, w.Body)
	}
	if w := post(s, "/api/vault/lock", "boss@example.org", `{"project":"sviatlana"}`, true); w.Code != 409 {
		t.Errorf("held: %d %s", w.Code, w.Body)
	}
}
