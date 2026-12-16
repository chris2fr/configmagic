// Package fossilbin locates the Fossil executable ConfigMagic drives.
//
// Order: $CONFIGMAGIC_FOSSIL, the copy bundled into this binary (builds made
// with -tags bundled), then "fossil" on PATH.
package fossilbin

import (
	"os"
	"sync"
)

var (
	once sync.Once
	path string
)

// Path returns the Fossil to run, or "" when none is known (caller falls
// back to PATH). home is the ConfigMagic data directory.
func Path(home string) string {
	if p := os.Getenv("CONFIGMAGIC_FOSSIL"); p != "" {
		return p
	}
	once.Do(func() { path, _ = extract(home) })
	return path
}

// Bundled reports whether this build carries a Fossil for this platform.
func Bundled(home string) bool {
	return os.Getenv("CONFIGMAGIC_FOSSIL") == "" && Path(home) != ""
}
