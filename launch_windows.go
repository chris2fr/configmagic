package main

import (
	"syscall"
	"unsafe"
)

// doubleClicked: Explorer gives a console program a console of its own, so it is the only
// process attached to it. Typed in a terminal, the shell is attached too.
func doubleClicked() bool {
	var ids [2]uint32
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleProcessList").Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return n == 1
}
