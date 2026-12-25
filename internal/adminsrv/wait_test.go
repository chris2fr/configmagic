package adminsrv

import (
	"encoding/json"
	"testing"
	"time"
)

func TestWaitForChange(t *testing.T) {
	s, _ := newFront(t)
	defer func(h, k time.Duration) { waitHold, waitTick = h, k }(waitHold, waitTick)
	waitHold, waitTick = 2*time.Second, 20*time.Millisecond
	ask := func(who, since string) (int, string, time.Duration) {
		start := time.Now()
		w := get(s, "/api/repo/wait?project=sviatlana&since="+since, who)
		var a struct{ Stamp string }
		_ = json.Unmarshal(w.Body.Bytes(), &a)
		return w.Code, a.Stamp, time.Since(start)
	}
	code, first, took := ask("boss@example.org", "")
	if code != 200 || first == "" || took > time.Second {
		t.Fatalf("first: %d %q %v", code, first, took)
	}
	if _, again, took := ask("boss@example.org", first); again != first || took < waitHold {
		t.Errorf("unchanged: %q %v", again, took)
	}
	waitHold = 20 * time.Second
	changed := make(chan struct{})
	go func() {
		defer close(changed) // the answer may come before the writing is over
		time.Sleep(200 * time.Millisecond)
		if err := s.setVisibility("sviatlana", Protected); err != nil {
			t.Error(err)
		}
	}()
	if _, after, took := ask("boss@example.org", first); after == first || took > 10*time.Second {
		t.Errorf("changed: %q %v", after, took)
	}
	<-changed
	if code, _, _ := ask("stranger@example.org", ""); code != 403 {
		t.Errorf("a stranger watched it: %d", code)
	}
}
