package core

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var errNotViewable = errors.New("this kind of file can only be saved")

// Kinds of file that the system's viewer shows without running anything in them.
var viewable = map[string]bool{".pdf": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".txt": true, ".md": true, ".csv": true, ".odt": true, ".ods": true, ".odp": true, ".docx": true, ".xlsx": true, ".pptx": true}

// Viewable says whether a file of a project may be handed to the system to open. Anything else
// is only saved: a project's file must not be run by a click.
func Viewable(name string) bool { return viewable[strings.ToLower(filepath.Ext(name))] }

// OpenDocument opens a copy of a viewable file with the system's own program for it.
func OpenDocument(name string, data []byte) error {
	if !Viewable(name) {
		return errNotViewable
	}
	dir, err := os.MkdirTemp("", "configmagic-view-")
	if err != nil {
		return err
	}
	file := filepath.Join(dir, filepath.Base(name))
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return err
	}
	argv := openerArgv(runtime.GOOS, "", file)
	cmd := exec.Command(argv[0], argv[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
