package adminsrv

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// The lock of a project's vault (design/vault.md): held by one computer while it replaces the
// Hub's copy, so that two do not do it at once. It is kept in memory and ends by itself. It is
// agreed between Configmagic's apps: Fossil itself does not ask for it.

const vaultLockLife = 2 * time.Minute

type vaultHold struct {
	id    string
	email string
	until time.Time
}

type vaultLocks struct {
	mu   sync.Mutex
	held map[string]vaultHold
}

func (l *vaultLocks) take(project, email string, now time.Time) (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if h, ok := l.held[project]; ok && now.Before(h.until) {
		return "", false
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", false
	}
	if l.held == nil {
		l.held = map[string]vaultHold{}
	}
	id := hex.EncodeToString(b)
	l.held[project] = vaultHold{id, email, now.Add(vaultLockLife)}
	return id, true
}

func (l *vaultLocks) release(project, email, id string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if h, ok := l.held[project]; ok && h.id == id && h.email == email {
		delete(l.held, project)
	}
}

// mayWriteFiles says whether this person may change the project's vault: an administrator,
// who may change its unversioned files.
func (s *Server) mayWriteFiles(email, project string) bool {
	if _, err := s.repoFile(project); err != nil || !s.mayReach(email, project) {
		return false
	}
	us, err := s.users(project)
	if err != nil {
		return false
	}
	may := rightsOf(us, email, s.isGlobalAdmin(email))
	return may.UvWrite && may.Admin
}

func (s *Server) vaultLockRoutes(mux *http.ServeMux) {
	locks := &s.vaultLocks
	handle := func(path string, do func(w http.ResponseWriter, email, project, id string)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			email, ok := s.identity(r)
			if !ok {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"})
				return
			}
			var c struct{ Project, ID string }
			if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" ||
				json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&c) != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
				return
			}
			// one answer for a project that is not there and one that is not theirs
			if !s.mayWriteFiles(email, c.Project) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "you may not change this project's vault"})
				return
			}
			do(w, email, c.Project, c.ID)
		})
	}
	handle("/api/vault/lock", func(w http.ResponseWriter, email, project, _ string) {
		id, ok := locks.take(project, email, time.Now())
		if !ok {
			writeJSON(w, http.StatusConflict, map[string]any{"error": "someone else is changing this vault on the Hub right now: try again in a few minutes"})
			return
		}
		s.audit(email, project, "vault-lock", "")
		writeJSON(w, http.StatusOK, map[string]any{"id": id})
	})
	handle("/api/vault/unlock", func(w http.ResponseWriter, email, project, id string) {
		locks.release(project, email, id)
		s.audit(email, project, "vault-unlock", "")
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
}
