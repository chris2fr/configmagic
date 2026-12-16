package core

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// GetOpener returns the user's chosen file-manager command ("" = system default).
func GetOpener() string { return LoadPrefs().Opener }

// SetOpener stores the command used to open folders. Empty restores the default.
func SetOpener(cmd string) error {
	p := LoadPrefs()
	p.Opener = cmd
	return SetPrefs(p)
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
