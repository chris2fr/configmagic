package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func openerFile() string { return filepath.Join(HomeDir(), "opener") }

// GetOpener returns the user's chosen file-manager command ("" = system default).
func GetOpener() string {
	b, _ := os.ReadFile(openerFile())
	return strings.TrimSpace(string(b))
}

// SetOpener stores the command used to open folders. Empty restores the default.
func SetOpener(cmd string) error {
	cmd = strings.TrimSpace(cmd)
	if strings.ContainsAny(cmd, "\r\n") {
		return errors.New("opener must be a single line")
	}
	if cmd == "" {
		if err := os.Remove(openerFile()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(openerFile(), []byte(cmd+"\n"), 0o644)
}

// openerArgv builds the command line: the chosen program (whitespace-split,
// no shell) plus the folder, or the platform default.
func openerArgv(goos, custom, dir string) []string {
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
	argv := openerArgv(runtime.GOOS, GetOpener(), dir)
	cmd := exec.Command(argv[0], argv[1:]...)
	if err := cmd.Start(); err != nil {
		return errors.New("cannot start " + argv[0] + ": " + err.Error() + " (set another program in the folder-opener field)")
	}
	go cmd.Wait() // explorer.exe exits non-zero normally; just reap it
	return nil
}
