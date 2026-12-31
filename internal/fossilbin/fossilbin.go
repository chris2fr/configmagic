// Package fossilbin locates the Fossil executable Configmagic drives.
//
// A build that carries a Fossil (-tags bundled, as released) runs that one and no other.
// The rest run $CONFIGMAGIC_FOSSIL, or "fossil" on PATH.
package fossilbin

import (
	"os"
	"sync"
)

var (
	once sync.Once
	path string

	sealedOnce sync.Once
	sealedPath string
)

// Carried reports whether this build holds a Fossil for this platform.
func Carried() bool { return carried() }

// Path returns the Fossil to run. In a build that carries one it is that one, or "" when it
// could not be unpacked: nothing else may then stand in for it. Otherwise it is
// $CONFIGMAGIC_FOSSIL, or "" (the caller looks on the PATH). home is the data directory.
func Path(home string) string {
	if !carried() {
		return os.Getenv("CONFIGMAGIC_FOSSIL")
	}
	once.Do(func() { path, _ = extract(home) })
	return path
}

// Sealed returns the fossipher this build carries, unpacked, or "" when it carries none.
func Sealed(home string) string {
	sealedOnce.Do(func() { sealedPath, _ = unpack(home, "fossipher") })
	return sealedPath
}
