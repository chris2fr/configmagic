package core

import (
	"errors"
	"fmt"
	"io"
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
		return "", errors.New("project name may only contain letters, digits, . _ -")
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
		return "", fmt.Errorf("project %q already exists (%s)", name, old)
	}
	for g, d := range reg {
		if d == dir {
			return "", fmt.Errorf("this folder is already project %q", g)
		}
	}
	if err := os.MkdirAll(HomeDir(), 0o755); err != nil {
		return "", err
	}
	reg[name] = dir
	return dir, saveRegistry(reg)
}

// ImportGroup imports an existing Fossil repository file as a new group: the
// file is copied into ~/.configmagic/repos (the original is left alone), a
// working folder is opened from it, and autosync is turned on so commits flow
// to the repository's remote, if it has one.
func ImportGroup(name, file, dir string) (string, error) {
	file, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(file); err != nil || st.IsDir() {
		return "", fmt.Errorf("%s is not a file", file)
	}
	if name == "" {
		name = SuggestName(strings.TrimSuffix(file, filepath.Ext(file)))
	}
	if !groupRe.MatchString(name) {
		return "", errors.New("project name may only contain letters, digits, . _ -")
	}
	if dir == "" {
		dir = DefaultDir(name)
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if ents, err := os.ReadDir(dir); err == nil && len(ents) > 0 {
		return "", fmt.Errorf("%s is not empty: choose an empty folder for the working files", dir)
	}
	// Make sure it really is a Fossil repository before touching anything.
	if _, err := RunFossil(filepath.Dir(file), "dbstat", "-R", file); err != nil {
		return "", fmt.Errorf("%s is not a Fossil repository: %v", file, err)
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	if _, ok := reg[name]; ok {
		return "", fmt.Errorf("project %q already exists", name)
	}
	repo := filepath.Join(HomeDir(), "repos", name+".fossil")
	if _, err := os.Stat(repo); err == nil {
		return "", fmt.Errorf("repository %s already exists", repo)
	}
	if err := os.MkdirAll(filepath.Dir(repo), 0o755); err != nil {
		return "", err
	}
	if err := copyFile(file, repo); err != nil {
		return "", err
	}
	fail := func(err error) (string, error) { os.Remove(repo); return "", err }
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail(err)
	}
	if _, err := RunFossil(dir, "open", repo); err != nil {
		return fail(err)
	}
	_, _ = RunFossil(dir, "settings", "-R", repo, "autosync", "on")
	reg[name] = dir
	if err := saveRegistry(reg); err != nil {
		return fail(err)
	}
	return dir, nil
}

// OpenExisting adds an existing Fossil checkout folder (adopted in place) or
// a Fossil repository file (imported). It returns the group's folder and which
// of the two happened.
func OpenExisting(name, path string) (dir, kind string, err error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", "", err
	}
	if st.IsDir() {
		dir, err = AdoptGroup(name, path)
		return dir, "folder", err
	}
	dir, err = ImportGroup(name, path, "")
	return dir, "file", err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return err
	}
	return out.Close()
}

// GroupNameFor is the group name OpenExisting uses when none is given.
func GroupNameFor(name, path string) string {
	if name != "" {
		return name
	}
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		return SuggestName(strings.TrimSuffix(path, filepath.Ext(path)))
	}
	return SuggestName(path)
}
