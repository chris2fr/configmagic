package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Recent is a project the person opened lately: one of this computer's, or one that is only on
// the server (Server is then its path there).
type Recent struct {
	Name   string `json:"name"`
	Server string `json:"server,omitempty"`
}

const recentMax = 8

var recentMu sync.Mutex

func recentFile() string { return filepath.Join(HomeDir(), "recent.json") }

// ForgetRecent takes one project off the list of those opened lately, or all of them. Nothing
// else of theirs is touched.
func ForgetRecent(gone Recent, all bool) ([]Recent, error) {
	recentMu.Lock()
	defer recentMu.Unlock()
	var old []Recent
	if b, err := os.ReadFile(recentFile()); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	out := []Recent{}
	for _, r := range old {
		if !all && !(r.Name == gone.Name && r.Server == gone.Server) {
			out = append(out, r)
		}
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return nil, err
	}
	return out, os.WriteFile(recentFile(), b, 0o600)
}

// RecentProjects puts opened (if it has a name) at the head of the list and returns the list,
// newest first. A project of this computer that has left the list of projects is left out.
func RecentProjects(opened Recent) ([]Recent, error) {
	recentMu.Lock()
	defer recentMu.Unlock()
	var old []Recent
	if b, err := os.ReadFile(recentFile()); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	regMu.Lock()
	here := LoadRegistry()
	regMu.Unlock()
	out := []Recent{}
	if opened.Name != "" {
		out = append(out, opened)
	}
	for _, r := range old {
		_, local := here[r.Name]
		// the same project, opened from the server and then from here, is listed once
		if r.Name == opened.Name && (r.Server == opened.Server || r.Server == "" || opened.Server == "") {
			continue
		}
		if len(out) < recentMax && (r.Server != "" || local) {
			out = append(out, r)
		}
	}
	if opened.Name == "" {
		return out, nil
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return nil, err
	}
	return out, os.WriteFile(recentFile(), b, 0o600)
}
