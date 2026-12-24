package main

import "runtime"

// Run with no arguments, the program opens the graphical interface when it was double-clicked
// and prints its help when it was typed in a terminal.

// launchedFromDesktop says, away from Windows, whether nothing but a desktop started the
// program: none of its three streams is a terminal and there is a screen to show a page on.
// (macOS opens a Terminal for a double-clicked program, so there it is the help that shows.)
func launchedFromDesktop(goos string, anyTerminal bool, getenv func(string) string) bool {
	if anyTerminal {
		return false
	}
	return goos == "darwin" || getenv("DISPLAY") != "" || getenv("WAYLAND_DISPLAY") != ""
}

const startHint = "\nTo open the graphical interface: configmagic gui (or double-click the program).\n"

// noArguments is what "configmagic" alone does.
func noArguments(help func()) {
	if doubleClicked() {
		if runtime.GOOS == "windows" {
			println("ConfigMagic is open in your browser. This window closes when you close that page.")
		}
		runGUI([]string{"--auto-stop"})
		return
	}
	help()
}
