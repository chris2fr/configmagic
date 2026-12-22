package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// SyncState is what is known about the last synchronisations of one project.
type SyncState struct {
	Tried time.Time `json:"tried,omitzero"`
	OK    time.Time `json:"ok,omitzero"`
	Error string    `json:"error,omitempty"` // of the last try; empty when it worked
}

var syncMu sync.Mutex

func syncFile() string { return filepath.Join(HomeDir(), "sync.json") }

func loadSyncStates() map[string]SyncState {
	m := map[string]SyncState{}
	if b, err := os.ReadFile(syncFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// SyncStatus says when the project in dir was last synchronised.
func SyncStatus(dir string) SyncState {
	syncMu.Lock()
	defer syncMu.Unlock()
	return loadSyncStates()[filepath.Clean(dir)]
}

func recordSync(dir string, err error, now time.Time) {
	syncMu.Lock()
	defer syncMu.Unlock()
	m := loadSyncStates()
	k := filepath.Clean(dir)
	s := m[k]
	s.Tried, s.Error = now.UTC(), ""
	if err != nil {
		s.Error = maskURL(err.Error())
		if len(s.Error) > 600 {
			s.Error = strings.ToValidUTF8(s.Error[:600], "")
		}
	} else {
		s.OK = s.Tried
	}
	m[k] = s
	b, _ := json.MarshalIndent(m, "", "  ")
	if os.MkdirAll(HomeDir(), 0o755) == nil {
		_ = os.WriteFile(syncFile(), b, 0o600)
	}
}

// autosyncOn says whether the person turned auto-sync on for the project.
func autosyncOn(dir string) bool {
	out, err := GetSetting(dir, "autosync")
	f := strings.Fields(strings.ToLower(out))
	if err != nil || len(f) < 2 {
		return false
	}
	switch f[len(f)-1] {
	case "on", "1", "true", "all":
		return true
	}
	return false
}

// A project may keep its own interval for the two-way sync; without one it follows Settings.
func syncEveryFile() string { return filepath.Join(HomeDir(), "syncevery.json") }

func loadSyncEvery() map[string]int {
	m := map[string]int{}
	if b, err := os.ReadFile(syncEveryFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// SyncMode is how a project synchronises: "off", "commit", or the minutes between two-way syncs.
func SyncMode(dir string) string {
	if !autosyncOn(dir) {
		return "off"
	}
	syncMu.Lock()
	m, own := loadSyncEvery()[filepath.Clean(dir)]
	syncMu.Unlock()
	if !own {
		m = LoadPrefs().SyncMinutes
	}
	if m <= 0 {
		return "commit"
	}
	return strconv.Itoa(m)
}

// SetSyncMode chooses it. Anything but "off" turns auto-sync on (with a sync token behind a
// sign-in gate), and nothing is remembered when that fails.
func SetSyncMode(dir, mode string) (string, error) {
	minutes := 0
	if mode != "off" && mode != "commit" {
		n, err := strconv.Atoi(mode)
		if err != nil || n < 1 || n > 1440 {
			return "", errors.New("unknown synchronisation choice")
		}
		minutes = n
	}
	out, err := SetAutosync(dir, mode != "off")
	if err != nil {
		return "", err
	}
	syncMu.Lock()
	defer syncMu.Unlock()
	m := loadSyncEvery()
	if mode == "off" {
		delete(m, filepath.Clean(dir))
	} else {
		m[filepath.Clean(dir)] = minutes
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return "", err
	}
	return out, os.WriteFile(syncEveryFile(), b, 0o600)
}

// SyncDue synchronises every project with auto-sync on whose interval has passed: its own,
// else every (0: none).
func SyncDue(every time.Duration, now time.Time) {
	syncMu.Lock()
	own := loadSyncEvery()
	syncMu.Unlock()
	for _, g := range Groups() {
		wait := every
		if m, ok := own[filepath.Clean(g.Dir)]; ok {
			wait = time.Duration(m) * time.Minute
		}
		if g.Missing || wait <= 0 || now.Sub(SyncStatus(g.Dir).Tried) < wait || !autosyncOn(g.Dir) {
			continue
		}
		if r, err := RunFossil(g.Dir, "remote"); err != nil || strings.TrimSpace(r) == "" || strings.TrimSpace(r) == "off" {
			continue
		}
		_, _ = SyncGroup(g.Dir) // the outcome is recorded for the project view
	}
}

// SyncLoop runs while the program is open and does the interval synchronisation the settings
// ask for. A full sync, so that wiki pages, tickets and forum posts go up too.
func SyncLoop(stop <-chan struct{}) {
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case now := <-tick.C:
			SyncDue(time.Duration(LoadPrefs().SyncMinutes)*time.Minute, now)
		}
	}
}
