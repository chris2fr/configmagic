package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Fossil keeps every version of a file of the code for good, and every clone carries them all;
// Downloads keeps the latest copy only. So a large file is confirmed, and a very large one refused
// (Settings).

// over lists those of names larger than mb.
func over(dir string, names []string, mb int) []string {
	var big []string
	for _, n := range names {
		// a link is kept as its address, and a deleted file is not there
		if fi, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(n))); err == nil && fi.Mode().IsRegular() && fi.Size() > int64(mb)<<20 {
			big = append(big, n)
		}
	}
	return big
}

// tooLarge refuses the files over the upper size, naming them. CONFIGMAGIC_ALLOW_LARGE lets them in.
func tooLarge(dir string, names []string) error {
	if os.Getenv("CONFIGMAGIC_ALLOW_LARGE") != "" {
		return nil
	}
	_, most := codeLimits(LoadPrefs())
	if big := over(dir, names, most); len(big) > 0 {
		return fmt.Errorf("too large for Code (%d MB at most): %s. Leave it out, or put it in Downloads", most, strings.Join(big, ", "))
	}
	return nil
}

// LargeFiles lists the files the next commit of dir would record that the person is to confirm.
func LargeFiles(dir string) ([]string, error) {
	changed, _, err := pendingChanges(dir)
	if err != nil {
		return nil, err
	}
	warn, _ := codeLimits(LoadPrefs())
	return append([]string{}, over(dir, changed, warn)...), nil
}
