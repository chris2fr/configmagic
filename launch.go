package main

import (
	"os"
	"runtime"
)

// Run with no arguments, the program opens the desktop app where it is installed; else the
// graphical interface in the browser when it was double-clicked, and its help in a terminal.

// launchedFromDesktop says, away from Windows, whether nothing but a desktop started the
// program: none of its three streams is a terminal and there is a screen to show a page on.
// (macOS opens a Terminal for a double-clicked program, so there it is the help that shows.)
func launchedFromDesktop(goos string, anyTerminal bool, getenv func(string) string) bool {
	if anyTerminal {
		return false
	}
	return goos == "darwin" || getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != ""
}

const startHint = "\nTo open the graphical interface: configmagic webapp (in your browser). Alone, \"configmagic\" opens the desktop app where it is installed.\n"

// launched marks a program this one started, which must not start another in turn: two copies
// of this program on the PATH would otherwise call each other for ever.
const launched = "CONFIGMAGIC_LAUNCHED"

// graphical reports whether there is a screen to open a window on.
func graphical() bool {
	if runtime.GOOS == "linux" {
		return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
	}
	return true
}

// noArguments is what "configmagic" alone does: the desktop app where there is one and a screen;
// else the browser after a double click, and the list of commands in a terminal.
func noArguments(help func()) {
	if graphical() && os.Getenv(launched) == "" && openDesktop(nil) == nil {
		return
	}
	if doubleClicked() {
		if runtime.GOOS == "windows" {
			println("Configmagic is open in your browser. This window closes when you close that page.")
		}
		runGUI([]string{"--auto-stop"})
		return
	}
	help()
}
