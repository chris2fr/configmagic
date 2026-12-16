package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var badNameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// SuggestName turns a folder name into a valid group name.
func SuggestName(dir string) string {
	n := strings.Trim(badNameChars.ReplaceAllString(filepath.Base(dir), "-"), "-.")
	if n == "" {
		n = "group"
	}
	return n
}

// AdoptGroup registers an existing Fossil checkout folder as a group, without
// copying or changing anything in it. name defaults to the folder's name.
func AdoptGroup(name, dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", fmt.Errorf("%s is not a folder", dir)
	}
	// Fossil marks a checkout with .fslckout (_FOSSIL_ on older Windows setups).
	_, e1 := os.Stat(filepath.Join(dir, ".fslckout"))
	_, e2 := os.Stat(filepath.Join(dir, "_FOSSIL_"))
	if e1 != nil && e2 != nil {
		return "", errors.New(dir + " is not a Fossil checkout (no .fslckout). Pick the folder that contains it")
	}
	if name == "" {
		name = SuggestName(dir)
	}
	if !groupRe.MatchString(name) {
		return "", errors.New("group name may only contain letters, digits, . _ -")
	}
	if _, err := RunFossil(dir, "info"); err != nil {
		return "", err
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	if old, ok := reg[name]; ok {
		if old == dir {
			return dir, nil
		}
		return "", fmt.Errorf("group %q already exists (%s)", name, old)
	}
	for g, d := range reg {
		if d == dir {
			return "", fmt.Errorf("this folder is already group %q", g)
		}
	}
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return "", err
	}
	reg[name] = dir
	return dir, saveRegistry(reg)
}
