package auth

import (
	"os"
	"path/filepath"
)

// The token and key files may be shared by two servers on one machine (the separate
// administration site and the hub): in a folder its group may write to, they are kept
// readable and writable by that group. Anywhere else they are for their owner alone.

func fileMode(path string) os.FileMode {
	if d, err := os.Stat(filepath.Dir(path)); err == nil && d.Mode()&os.ModeSetgid != 0 && d.Mode()&0o020 != 0 {
		return 0o660
	}
	return 0o600
}

// writeShared replaces path with b in one step.
func writeShared(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Chmod(fileMode(path)) // said outright: the umask does not decide
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
