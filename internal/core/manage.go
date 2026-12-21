package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// isCheckout says whether dir holds a Fossil checkout (.fslckout, or _FOSSIL_ on older Windows setups).
func isCheckout(dir string) bool {
	for _, f := range []string{".fslckout", "_FOSSIL_"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			return true
		}
	}
	return false
}

// GroupMissing reports whether a project's folder is gone or is no longer a checkout.
func GroupMissing(dir string) bool {
	st, err := os.Stat(dir)
	return err != nil || !st.IsDir() || !isCheckout(dir)
}

// RenameGroup changes a project's name in the list (groups.json). Its folder and
// repository file are not touched.
func RenameGroup(old, name string) error {
	if !groupRe.MatchString(name) {
		return errors.New("project name may only contain letters, digits, . _ -")
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	d, ok := reg[old]
	if !ok {
		return fmt.Errorf("unknown project %q", old)
	}
	if old == name {
		return nil
	}
	if _, taken := reg[name]; taken {
		return fmt.Errorf("project %q already exists", name)
	}
	delete(reg, old)
	reg[name] = d
	return saveRegistry(reg)
}

// MoveGroup points a project at another checkout folder, for instance after the
// folder was moved or renamed by hand. Nothing is copied or moved on disk.
func MoveGroup(name, dir string) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fmt.Errorf("%s is not a folder", dir)
	}
	if !isCheckout(dir) {
		return errors.New(dir + " is not a Fossil checkout (no .fslckout). Pick the folder that contains it")
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	if _, ok := reg[name]; !ok {
		return fmt.Errorf("unknown project %q", name)
	}
	for g, d := range reg {
		if g != name && d == dir {
			return fmt.Errorf("this folder is already project %q", g)
		}
	}
	reg[name] = dir
	return saveRegistry(reg)
}

// ForgetGroup removes a project from the list. Its folder and repository stay on disk.
func ForgetGroup(name string) error {
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	if _, ok := reg[name]; !ok {
		return fmt.Errorf("unknown project %q", name)
	}
	delete(reg, name)
	return saveRegistry(reg)
}
