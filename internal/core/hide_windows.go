//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps a console program from flashing a window over the app.
func hideWindow(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
