package core

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/kdbx"
)

// A vault opened in Configmagic's own screens (design/vault.md). Its master password is held in
// memory only, forgotten after five minutes without use, on "lock" and when the program ends.

const vaultIdle = 5 * time.Minute

type vaultSession struct {
	password string
	until    time.Time
}

var (
	sessionMu sync.Mutex
	sessions  = map[string]vaultSession{}

	// ErrVaultLocked means the master password is to be asked for.
	ErrVaultLocked = errors.New("the vault is locked: give its master password again")
)

// VaultRef says which vault: a project's (by its folder) or, with no folder, one's own.
type VaultRef struct{ Dir string }

// file is where the vault is read and written. A project's is its working copy, so that a change
// made here waits for VaultSend until it is sent.
func (r VaultRef) file(write bool) (string, error) {
	dir := r.Dir
	if dir == "" {
		m := readMine()
		switch m.Kind {
		case "file":
			return m.Path, nil
		case "project":
			d, err := GroupDir(m.Project)
			if err != nil {
				return "", err
			}
			dir = d
		default:
			return "", errors.New("no vault of your own is chosen yet")
		}
	}
	if readMemo(dir).Conflict != "" {
		if write {
			return "", errors.New("choose first which copy of the vault to keep: it cannot be changed until then")
		}
		return vaultFile(dir), nil
	}
	return workingCopy(dir)
}

func sessionPassword(path string) (string, error) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	s, ok := sessions[path]
	if !ok || time.Now().After(s.until) {
		delete(sessions, path)
		return "", ErrVaultLocked
	}
	s.until = time.Now().Add(vaultIdle)
	sessions[path] = s
	return s.password, nil
}

func keepPassword(path, password string) {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	sessions[path] = vaultSession{password, time.Now().Add(vaultIdle)}
	// forgotten on time even if nothing is asked again
	time.AfterFunc(vaultIdle+time.Second, func() {
		sessionMu.Lock()
		defer sessionMu.Unlock()
		for p, s := range sessions {
			if time.Now().After(s.until) {
				delete(sessions, p)
			}
		}
	})
}

// VaultLockNow forgets the vault's password.
func VaultLockNow(r VaultRef) error {
	path, err := r.file(false)
	if err != nil {
		return err
	}
	sessionMu.Lock()
	defer sessionMu.Unlock()
	delete(sessions, path)
	delete(writers, r.Dir)
	return nil
}

// VaultEntries lists the entries, opening the vault first when a password is given.
func VaultEntries(r VaultRef, password string) ([]kdbx.Item, error) {
	path, err := r.file(false)
	if err != nil {
		return nil, err
	}
	given := password != ""
	if !given {
		if password, err = sessionPassword(path); err != nil {
			return nil, err
		}
	}
	list, err := kdbx.List(path, password)
	if err == nil && given {
		keepPassword(path, password)
	}
	return list, err
}

// VaultEntry gives one entry in full.
func VaultEntry(r VaultRef, id string) (kdbx.Entry, error) {
	path, err := r.file(false)
	if err != nil {
		return kdbx.Entry{}, err
	}
	password, err := sessionPassword(path)
	if err != nil {
		return kdbx.Entry{}, err
	}
	return kdbx.Read(path, password, id)
}

func (r VaultRef) write(do func(path, password string) error) (err error) {
	defer kept(r.Dir, &err)
	if err := VaultMayChange(r); err != nil {
		return err
	}
	path, err := r.file(true)
	if err != nil {
		return err
	}
	password, err := sessionPassword(path)
	if err != nil {
		return err
	}
	return do(path, password)
}

// VaultSave adds or changes an entry.
func VaultSave(r VaultRef, e kdbx.Entry) error {
	return r.write(func(path, password string) error {
		_, err := kdbx.Save(path, password, e)
		return err
	})
}

// VaultRemove moves an entry to the recycle bin.
func VaultRemove(r VaultRef, id string) error {
	return r.write(func(path, password string) error { return kdbx.Remove(path, password, id) })
}

// VaultCreate makes a new, empty vault for the project in dir. Like any change it reaches a
// server only through VaultSend.
func VaultCreate(dir, password string) (err error) {
	defer kept(dir, &err)
	v, err := VaultState(dir)
	if err != nil {
		return err
	}
	if v.Has {
		return errors.New("this project has a vault already")
	}
	if remote, _ := RunFossil(dir, "remote"); isWebRemote(remote) && shownToAnyone(remote) {
		return errVaultPublic
	}
	if err := os.MkdirAll(filepath.Dir(vaultFile(dir)), 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(vaultFile(dir)); err == nil {
		return errors.New("a file of that name is beside the repository already: add it instead")
	}
	if err := kdbx.Create(vaultFile(dir), password); err != nil {
		return err
	}
	return writeMemo(dir, vaultMemo{})
}
