//go:build unix

package auth

import (
	"os"
	"syscall"
)

// lockFile holds off another program changing path until the returned func is called.
func lockFile(path string) (func(), error) {
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, fileMode(path))
	if err != nil {
		return nil, err
	}
	_ = f.Chmod(fileMode(path)) // only its maker can, and that is when it is needed
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}
