package core

import (
	"errors"
	"os"
	"time"
)

// A project's secrets are read-only (design/vault.md). An administrator changes them in write
// mode, started with the master password and over after a while. One's own vault is not shared
// and is always writable.

const vaultWriteFor = 10 * time.Minute

var (
	writers = map[string]time.Time{} // project folder → end of write mode; under sessionMu

	errVaultReadOnly = errors.New("this project's secrets are read-only: start write mode first")
)

// Shared says whether this vault is a project's, as opposed to one's own.
func (r VaultRef) Shared() bool {
	if r.Dir == "" {
		return false
	}
	if d, err := GroupDir("me"); err == nil && d == r.Dir {
		return false
	}
	if m := readMine(); m.Kind == "project" {
		if d, err := GroupDir(m.Project); err == nil && d == r.Dir {
			return false
		}
	}
	return true
}

// VaultWriteStart starts write mode. Whether the person administers the project is the
// caller's to check: the server says it, and refuses the others whatever this program does.
func VaultWriteStart(r VaultRef, password string) error {
	if password == "" {
		return ErrVaultLocked
	}
	if _, err := VaultEntries(r, password); err != nil {
		return err
	}
	sessionMu.Lock()
	defer sessionMu.Unlock()
	writers[r.Dir] = time.Now().Add(vaultWriteFor) // it does not grow with use
	return nil
}

// VaultWriteLeft is how long write mode still lasts, zero when the vault is read-only.
func VaultWriteLeft(r VaultRef) time.Duration {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	return max(time.Until(writers[r.Dir]), 0)
}

// VaultWriteStop goes back to read-only.
func VaultWriteStop(r VaultRef) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	delete(writers, r.Dir)
}

// VaultMayChange refuses a change to a project's secrets outside write mode.
func VaultMayChange(r VaultRef) error {
	if r.Shared() && VaultWriteLeft(r) == 0 {
		return errVaultReadOnly
	}
	return nil
}

// VaultCopy saves the vault as it is, still encrypted, where the person says.
func VaultCopy(r VaultRef, to string) error {
	path, err := r.file(false)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o600)
}
