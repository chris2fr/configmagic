package adminsrv

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// Live updates without a socket: GET /api/repo/wait?project=P&since=STAMP is answered when the
// project's repository is no longer as the stamp says, or after a while. The caller then asks
// again, and reads what it shows only when the stamp changed. A held request is an ordinary one,
// so it passes whatever stands in front of the hub.
var (
	waitHold = 25 * time.Second // under the apps' and the proxies' own time limits
	waitTick = 500 * time.Millisecond
)

const (
	maxWaiters       = 200
	maxWaitersPerson = 8
)

type waiters struct {
	mu    sync.Mutex
	total int
	by    map[string]int
}

var held waiters

func (w *waiters) take(who string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.total >= maxWaiters || w.by[who] >= maxWaitersPerson {
		return false
	}
	if w.by == nil {
		w.by = map[string]int{}
	}
	w.total++
	w.by[who]++
	return true
}

func (w *waiters) give(who string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.total--
	if w.by[who]--; w.by[who] <= 0 {
		delete(w.by, who)
	}
}

// stamp changes when anything is written to the repository: a chat message, a ticket, a page.
func (s *Server) stamp(project string) string {
	f, err := s.repoFile(project)
	if err != nil {
		return ""
	}
	out := ""
	for _, p := range []string{f, f + "-wal"} {
		if st, err := os.Stat(p); err == nil {
			out += fmt.Sprintf("%x.%x-", st.ModTime().UnixNano(), st.Size()) // no ";": it would not survive an address
		}
	}
	return out
}

func (s *Server) serveWait(w http.ResponseWriter, req *http.Request, email, project, since string) {
	now := s.stamp(project)
	busy := false
	if since != "" && now == since {
		if !held.take(email) {
			busy = true // answered at once: the caller rests before it asks again
		} else {
			defer held.give(email)
			end, tick := time.NewTimer(waitHold), time.NewTicker(waitTick)
			defer end.Stop()
			defer tick.Stop()
		hold:
			for now == since {
				select {
				case <-req.Context().Done():
					return
				case <-end.C:
					break hold
				case <-tick.C:
					now = s.stamp(project)
				}
			}
		}
	}
	out := map[string]any{"stamp": now, "busy": busy}
	if s.cfg.AlphaSocket {
		out["socket"] = true // alpha: the app may connect instead of asking again
	}
	writeJSON(w, http.StatusOK, out)
}
