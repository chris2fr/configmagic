//go:build !windows

package main

import (
	"os"
	"runtime"

	"golang.org/x/term"
)

func doubleClicked() bool {
	tty := term.IsTerminal(int(os.Stdin.Fd())) || term.IsTerminal(int(os.Stdout.Fd())) || term.IsTerminal(int(os.Stderr.Fd()))
	return launchedFromDesktop(runtime.GOOS, tty, os.Getenv)
}
