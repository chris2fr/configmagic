package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/chris2fr/configmagic/internal/server"
)

// There is one program. "configmagic hub" is the server; called by a name of an earlier program
// (a copy or a link: configmagic-hub, configmagic-server) it behaves as that one did.
func asNamed(name string, args []string) (code int, was bool) {
	base := strings.ToLower(filepath.Base(name))
	base = strings.TrimSuffix(base, ".exe")
	switch {
	case strings.HasPrefix(base, "configmagic-hub"):
		return server.HubMain(version, args, os.Stdout, os.Stderr), true
	case strings.HasPrefix(base, "configmagic-server"):
		return server.Main(version, args, os.Stdout, os.Stderr), true
	}
	return 0, false
}

// cliArgs takes "cli" off the front: "configmagic cli ..." is the command line itself, which
// never opens a window, and "cmcli" (a link to this program) is its short name.
func cliArgs(name string, args []string) (rest []string, cli bool) {
	if strings.TrimSuffix(strings.ToLower(filepath.Base(name)), ".exe") == "cmcli" {
		if len(args) > 0 && args[0] == "cli" {
			args = args[1:]
		}
		return args, true
	}
	if len(args) > 0 && args[0] == "cli" {
		return args[1:], true
	}
	return args, false
}

// openDesktop starts the desktop window, which is a program of its own: it needs the system's
// graphical libraries, that a server does not have.
func openDesktop(args []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	mine, _ := os.Stat(self)
	name := "ConfigMagic"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	places := []string{filepath.Join(filepath.Dir(self), name)}
	if p, err := exec.LookPath(name); err == nil {
		places = append(places, p)
	}
	switch runtime.GOOS {
	case "darwin":
		places = append(places, "/Applications/ConfigMagic.app/Contents/MacOS/ConfigMagic")
	case "windows":
		for _, dir := range []string{os.Getenv("ProgramFiles"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs")} {
			places = append(places, filepath.Join(dir, "ConfigMagic", name))
		}
	}
	for _, p := range places {
		// where file names ignore case, "ConfigMagic" may be this very program
		if st, err := os.Stat(p); err != nil || st.IsDir() || mine != nil && os.SameFile(st, mine) {
			continue
		}
		c := exec.Command(p, args...)
		c.Env = append(os.Environ(), launched+"=1")
		if err := c.Start(); err != nil {
			return err
		}
		return c.Process.Release()
	}
	return errors.New("the desktop app is not installed here: get it from https://www.configmagic.com/www/en/download, or use \"configmagic webapp\"")
}
