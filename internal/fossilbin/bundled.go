//go:build bundled

package fossilbin

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Only the blob for the target platform is put in blobs/ at build time
// (see scripts/dist.sh), so each binary carries a single Fossil.
//
//go:embed blobs/fossil-*
var blobs embed.FS

func extract(home string) (string, error) {
	name := "fossil-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	data, err := blobs.ReadFile("blobs/" + name)
	if err != nil {
		return "", nil // no bundled Fossil for this platform
	}
	sum := sha256.Sum256(data)
	dir := filepath.Join(home, "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// The hash in the file name means a changed blob never reuses a stale copy.
	dst := filepath.Join(dir, "fossil-"+hex.EncodeToString(sum[:6]))
	if runtime.GOOS == "windows" {
		dst += ".exe"
	}
	if st, err := os.Stat(dst); err == nil && st.Size() == int64(len(data)) {
		return dst, nil
	}
	tmp := dst + fmt.Sprintf(".%d.tmp", os.Getpid())
	if err := os.WriteFile(tmp, data, 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return dst, nil
}
