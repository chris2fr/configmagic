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

// Only the blobs for the target platform are put in blobs/ at build time
// (see scripts/dist.sh): a Fossil, and a fossipher where one was built (Fossil with SQLCipher).
//
//go:embed blobs/*foss*-*
var blobs embed.FS

func blobName() string { return platformBlob("fossil") }

func platformBlob(program string) string {
	name := "blobs/" + program + "-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func carried() bool {
	f, err := blobs.Open(blobName())
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func extract(home string) (string, error) { return unpack(home, "fossil") }

// unpack writes the carried program of that name into the data directory, once.
func unpack(home, program string) (string, error) {
	data, err := blobs.ReadFile(platformBlob(program))
	if err != nil {
		return "", nil // none for this platform
	}
	sum := sha256.Sum256(data)
	dir := filepath.Join(home, "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// The hash in the file name means a changed blob never reuses a stale copy.
	dst := filepath.Join(dir, program+"-"+hex.EncodeToString(sum[:6]))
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
