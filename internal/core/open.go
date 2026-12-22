package core

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// GetOpener returns the user's chosen file-manager command ("" = system default).
func GetOpener() string { return LoadPrefs().Opener }

// SetOpener stores the command used to open folders. Empty restores the default.
func SetOpener(cmd string) error {
	p := LoadPrefs()
	p.Opener = cmd
	return SetPrefs(p)
}

// A project may open its folder with its own program; the others use the one in Settings.
var openersMu sync.Mutex

func openersFile() string { return filepath.Join(HomeDir(), "openers.json") }

func loadOpeners() map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(openersFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// FolderOpener is the program chosen for this project's folder; "" = the default.
func FolderOpener(dir string) string {
	openersMu.Lock()
	defer openersMu.Unlock()
	return loadOpeners()[filepath.Clean(dir)]
}

// SetFolderOpener chooses the program for this project's folder; "" returns to the default.
func SetFolderOpener(dir, cmd string) error {
	cmd = strings.TrimSpace(cmd)
	if strings.ContainsAny(cmd, "\r\n") {
		return errors.New("settings must be a single line")
	}
	openersMu.Lock()
	defer openersMu.Unlock()
	m := loadOpeners()
	if cmd == "" {
		delete(m, filepath.Clean(dir))
	} else {
		m[filepath.Clean(dir)] = cmd
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(openersFile(), b, 0o644)
}

// openerArgv builds the command line: the chosen program (whitespace-split,
// no shell) plus the folder, or the platform default.
func openerArgv(goos, custom, dir string) []string {
	// a program given by its full path may have spaces in it (C:\Program Files\...)
	if st, err := os.Stat(custom); err == nil && st.Mode().IsRegular() {
		return []string{custom, dir}
	}
	if f := strings.Fields(custom); len(f) > 0 {
		return append(f, dir)
	}
	switch goos {
	case "darwin":
		return []string{"open", dir}
	case "windows":
		return []string{"explorer", dir}
	}
	return []string{"xdg-open", dir}
}

// OpenFolder opens the group's working folder in the file manager.
func OpenFolder(dir string) error {
	custom := FolderOpener(dir)
	if custom == "" {
		custom = GetOpener()
	}
	argv := openerArgv(runtime.GOOS, custom, dir)
	cmd := exec.Command(argv[0], argv[1:]...)
	if err := cmd.Start(); err != nil {
		return errors.New("cannot start " + argv[0] + ": " + err.Error() + " (set another program in the folder-opener field)") // the Settings dialog or the project's Settings tab
	}
	go cmd.Wait() // explorer.exe exits non-zero normally; just reap it
	return nil
}
