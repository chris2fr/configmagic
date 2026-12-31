package main

import (
	"errors"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/kdbx"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// The project's KeePass vault (see internal/core/vault.go). The file to add is chosen in the
// system's own chooser: the page names no path.

func (a *App) VaultState(group string) (core.Vault, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.Vault{}, err
	}
	return core.VaultState(d)
}

func (a *App) VaultAdd(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	if err := sharedAdmin(core.VaultRef{Dir: d}); err != nil {
		return nil, err
	}
	from, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a KeePass file",
		Filters: []runtime.FileFilter{{DisplayName: "KeePass (*.kdbx)", Pattern: "*.kdbx"}},
	})
	if err != nil || from == "" {
		return text{"added": false}, err
	}
	return text{"added": true}, core.VaultAdd(d, from)
}

// VaultResolve keeps this computer's copy or the server's; the other is set aside.
func (a *App) VaultResolve(group string, keepMine bool) (map[string]string, error) {
	r, err := mayChange(group)
	if err != nil {
		return nil, err
	}
	aside, err := core.VaultResolve(r.Dir, keepMine)
	return map[string]string{"aside": aside}, err
}

// VaultImport replaces the vault with a chosen file; the earlier one is set aside.
func (a *App) VaultImport(group string) (map[string]string, error) {
	r, err := mayChange(group)
	if err != nil {
		return nil, err
	}
	from, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a KeePass file",
		Filters: []runtime.FileFilter{{DisplayName: "KeePass (*.kdbx)", Pattern: "*.kdbx"}},
	})
	if err != nil || from == "" {
		return map[string]string{}, err
	}
	aside, err := core.VaultImport(r, from)
	return map[string]string{"aside": aside}, err
}

// VaultSend replaces the server's vault with the one changed here: asked for by the person.
func (a *App) VaultSend(group string) (map[string]bool, error) {
	r, err := mayChange(group)
	if err != nil {
		return nil, err
	}
	locked, err := core.VaultSend(r.Dir)
	if err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true, "locked": locked}, nil
}

// ref is the project's vault, or with no project one's own.
func ref(group string) (core.VaultRef, error) {
	if group == "" {
		return core.VaultRef{}, nil
	}
	d, err := core.GroupDir(group)
	return core.VaultRef{Dir: d}, err
}

// VaultEntries lists a vault's entries; the password is given to unlock it.
func (a *App) VaultEntries(group, password string) (any, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	list, err := core.VaultEntries(r, password)
	if errors.Is(err, core.ErrVaultLocked) {
		return map[string]any{"locked": true}, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"entries": list}, nil
}

// VaultEntry gives one entry, password included: asked for when the person opens it.
func (a *App) VaultEntry(group, id string) (kdbx.Entry, error) {
	r, err := ref(group)
	if err != nil {
		return kdbx.Entry{}, err
	}
	return core.VaultEntry(r, id)
}

// VaultSave adds or changes an entry.
func (a *App) VaultSave(group string, entry kdbx.Entry) (map[string]bool, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, core.VaultSave(r, entry)
}

// VaultRemove moves an entry to the recycle bin.
func (a *App) VaultRemove(group, id string) (map[string]bool, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, core.VaultRemove(r, id)
}

// VaultLockNow forgets the master password.
func (a *App) VaultLockNow(group string) (map[string]bool, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, core.VaultLockNow(r)
}

// VaultCreate makes a new vault for the project.
func (a *App) VaultCreate(group, password string) (map[string]bool, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	if err := sharedAdmin(core.VaultRef{Dir: d}); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, core.VaultCreate(d, password)
}
