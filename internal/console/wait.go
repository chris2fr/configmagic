package console

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Live updates: "has this working copy, or its project, changed since STAMP?" is answered when it
// has, or after a while. Nothing is locked while the question is held.
var (
	waitHold = 25 * time.Second
	waitTick = 500 * time.Millisecond
)

const maxWaiters = 100

// changed records that the console has changed something in the copy.
func (c *Console) changed(r copyRef) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seq == nil {
		c.seq = map[string]int{}
	}
	c.seq[r.base]++
}

func (c *Console) stamp(r copyRef) string {
	c.mu.Lock()
	out := fmt.Sprint(c.seq[r.base])
	c.mu.Unlock()
	for _, p := range []string{r.repo, r.repo + "-wal", filepath.Join(r.dir, ".fslckout")} {
		if st, err := os.Stat(p); err == nil {
			out += fmt.Sprintf("-%x.%x", st.ModTime().UnixNano(), st.Size())
		}
	}
	return out
}

func (c *Console) wait(ctx context.Context, r copyRef, since string) string {
	now := c.stamp(r)
	if since == "" || now != since {
		return now
	}
	c.mu.Lock()
	if c.waiting >= maxWaiters {
		c.mu.Unlock()
		return now
	}
	c.waiting++
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.waiting--
		c.mu.Unlock()
	}()
	end, tick := time.NewTimer(waitHold), time.NewTicker(waitTick)
	defer end.Stop()
	defer tick.Stop()
	for now == since {
		select {
		case <-ctx.Done():
			return now
		case <-end.C:
			return now
		case <-tick.C:
			now = c.stamp(r)
		}
	}
	return now
}
