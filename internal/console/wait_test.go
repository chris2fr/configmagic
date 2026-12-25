package console

import (
	"context"
	"testing"
	"time"
)

func TestWaitSeesAChange(t *testing.T) {
	defer func(h, k time.Duration) { waitHold, waitTick = h, k }(waitHold, waitTick)
	waitHold, waitTick = 2*time.Second, 20*time.Millisecond
	c := &Console{}
	r := copyRef{base: t.TempDir(), repo: t.TempDir() + "/none.fossil"}
	first := c.wait(context.Background(), r, "")
	start := time.Now()
	if got := c.wait(context.Background(), r, first); got != first || time.Since(start) < waitHold {
		t.Errorf("unchanged: %q after %v", got, time.Since(start))
	}
	waitHold = 20 * time.Second
	go func() {
		time.Sleep(100 * time.Millisecond)
		c.changed(r)
	}()
	start = time.Now()
	if got := c.wait(context.Background(), r, first); got == first || time.Since(start) > 10*time.Second {
		t.Errorf("changed: %q after %v", got, time.Since(start))
	}
}
