//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

// createNoWindow is Windows' CREATE_NO_WINDOW: the console program gets no window at all.
const createNoWindow = 0x08000000

// hideWindow keeps a console program from opening a window over the app: the desktop app has no
// console, so each one would otherwise get its own. Hiding alone is not enough where Windows
// Terminal is the default.
func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
