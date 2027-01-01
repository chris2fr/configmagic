package core

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/chris2fr/configmagic/internal/fossilbin"
)

// Prefs are the user's application settings, kept in ~/.configmagic/prefs.json.
// (Language and theme are display choices and live in the interface itself.)
type Prefs struct {
	Opener     string `json:"opener,omitempty"`      // file-manager command; empty = system default
	WorkRoot   string `json:"work_root,omitempty"`   // parent of new working folders; empty = ~/ConfigMagic
	FossilPath string `json:"fossil_path,omitempty"` // Fossil program to use; empty = bundled or PATH
	HubDomain  string `json:"hub_domain,omitempty"`  // the Hub's domain name; empty = DefaultHubDomain
	// SyncMinutes > 0: while the program is open, projects with auto-sync on are synchronised this often.
	SyncMinutes   int  `json:"sync_minutes"`              // never chosen: DefaultSyncMinutes; 0: off
	NoUpdateCheck bool `json:"no_update_check,omitempty"` // do not say when a newer release is out
	Inventory     bool `json:"inventory,omitempty"`       // alpha: show "Add…" and the inventory in the app
	Orders        bool `json:"orders,omitempty"`          // alpha: offer orders among what the inventory keeps
	Console       bool `json:"console,omitempty"`         // beta, off by default: show a project’s console
	WebSocket     bool `json:"websocket,omitempty"`       // alpha, off by default: use the server's WebSocket when it offers one
	// A file over CodeWarnMB goes into a project's code only after the person confirms; one over
	// CodeMaxMB does not. Never chosen (0): DefaultCodeWarnMB and DefaultCodeMaxMB.
	CodeWarnMB int `json:"code_warn_mb,omitempty"`
	CodeMaxMB  int `json:"code_max_mb,omitempty"`
}

var prefsMu sync.Mutex

func prefsFile() string { return filepath.Join(HomeDir(), "prefs.json") }

// DefaultSyncMinutes is how often projects synchronise both ways until the person chooses.
const DefaultSyncMinutes = 15

// The sizes, in MB, from which a file is confirmed, and refused, in a project's code.
const (
	DefaultCodeWarnMB = 2
	DefaultCodeMaxMB  = 10
)

// codeLimits is p's sizes with the defaults for those never chosen.
func codeLimits(p Prefs) (warn, most int) {
	warn, most = p.CodeWarnMB, p.CodeMaxMB
	if most == 0 {
		most = DefaultCodeMaxMB
	}
	if warn == 0 {
		warn = min(DefaultCodeWarnMB, most)
	}
	return warn, most
}

// LoadPrefs reads the settings; a missing file gives the defaults.
func LoadPrefs() Prefs {
	p := Prefs{SyncMinutes: DefaultSyncMinutes}
	if b, err := os.ReadFile(prefsFile()); err == nil {
		_ = json.Unmarshal(b, &p)
	}
	if p.Opener == "" { // settings from before prefs.json
		if b, err := os.ReadFile(filepath.Join(HomeDir(), "opener")); err == nil {
			p.Opener = strings.TrimSpace(string(b))
		}
	}
	p.CodeWarnMB, p.CodeMaxMB = codeLimits(p)
	return p
}

func savePrefs(p Prefs) error {
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(p, "", "  ")
	_ = os.Remove(filepath.Join(HomeDir(), "opener")) // now stored in prefs.json
	return os.WriteFile(prefsFile(), b, 0o644)
}

// SetPrefs validates and stores the settings.
func SetPrefs(p Prefs) error {
	prefsMu.Lock()
	defer prefsMu.Unlock()
	p.Opener = strings.TrimSpace(p.Opener)
	p.WorkRoot = strings.TrimSpace(p.WorkRoot)
	p.FossilPath = strings.TrimSpace(p.FossilPath)
	for _, v := range []string{p.Opener, p.WorkRoot, p.FossilPath} {
		if strings.ContainsAny(v, "\r\n") {
			return errors.New("settings must be a single line")
		}
	}
	if p.SyncMinutes < 0 || p.SyncMinutes > 1440 {
		return errors.New("the synchronisation interval must be between 0 and 1440 minutes")
	}
	p.CodeWarnMB, p.CodeMaxMB = codeLimits(p)
	if p.CodeWarnMB < 1 || p.CodeWarnMB > p.CodeMaxMB || p.CodeMaxMB > 1000 {
		return errors.New("the file sizes for Code must be from 1 to 1000 MB, the confirmation not above the refusal")
	}
	hub, err := HubDomain(p.HubDomain)
	if err != nil {
		return err
	}
	p.HubDomain = hub
	if p.WorkRoot != "" {
		r, err := expandHome(p.WorkRoot)
		if err != nil || !filepath.IsAbs(r) {
			return errors.New("working folder must be a full path (or start with ~)")
		}
		if st, err := os.Stat(r); err == nil && !st.IsDir() {
			return errors.New(r + " is not a folder")
		}
		p.WorkRoot = r
	}
	if p.FossilPath != "" {
		if _, err := exec.LookPath(p.FossilPath); err != nil {
			return errors.New("Fossil program not found: " + p.FossilPath)
		}
		cmd := exec.Command(p.FossilPath, "version")
		hideWindow(cmd)
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(strings.ToLower(string(out)), "fossil") {
			return errors.New(p.FossilPath + " does not look like Fossil")
		}
	}
	return savePrefs(p)
}

func expandHome(p string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(h, strings.TrimPrefix(p, "~")), nil
	}
	return p, nil
}

// FossilInfo says which Fossil is used and its version line.
type FossilInfo struct {
	Source  string `json:"source"` // "environment", "settings", "bundled", "system" or "missing"
	Path    string `json:"path"`
	Version string `json:"version"`
}

// WhichFossil reports the Fossil that RunFossil would run.
func WhichFossil() FossilInfo {
	path, src := fossilBinary()
	if path == "" {
		return FossilInfo{Source: "missing"}
	}
	cmd := exec.Command(path, "version")
	hideWindow(cmd)
	out, _ := cmd.CombinedOutput()
	return FossilInfo{Source: src, Path: path, Version: strings.TrimSpace(string(out))}
}

// fossilBinary picks the program. A build that carries a Fossil runs that one only. The others:
// $CONFIGMAGIC_FOSSIL, the Settings choice, then PATH.
func fossilBinary() (path, source string) {
	if fossilbin.Carried() {
		if b := fossilbin.Path(HomeDir()); b != "" {
			return b, "bundled"
		}
		return "", "missing"
	}
	if e := os.Getenv("CONFIGMAGIC_FOSSIL"); e != "" {
		return e, "environment"
	}
	if p := LoadPrefs().FossilPath; p != "" {
		return p, "settings"
	}
	if p, err := exec.LookPath("fossil"); err == nil {
		return p, "system"
	}
	return "", "missing"
}

// Slug turns a project name into a plain file-name-friendly one: lower case, accents
// removed, letters, digits and single - . _ only (nothing that needs %-encoding).
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if f, ok := slugFold[r]; ok {
			r = f
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '.':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-._")
}

var slugFold = func() map[rune]rune {
	m := map[rune]rune{}
	for _, g := range []string{"aàáâãäå", "cç", "eèéêë", "iìíîï", "nñ", "oòóôõö", "uùúûü", "yýÿ"} {
		rs := []rune(g)
		for _, r := range rs[1:] {
			m[r] = rs[0]
		}
	}
	return m
}()
