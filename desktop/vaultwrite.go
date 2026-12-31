package main

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/repoview"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// A project's secrets: read-only but in write mode (internal/core/vaultwrite.go).

// projectAdmin refuses a person the project's server does not call an administrator. A project
// with no web server is this computer's alone.
func projectAdmin(dir string) error {
	remote, err := core.RunFossil(dir, "remote")
	if err != nil || !strings.HasPrefix(strings.TrimSpace(remote), "http") {
		return nil
	}
	out, err := repoview.Do(repoview.Target{Dir: dir}, repoview.Call{Where: "remote", What: "home"})
	if err != nil {
		return err
	}
	var home struct {
		Can struct {
			Admin bool `json:"admin"`
		} `json:"can"`
	}
	if json.Unmarshal(out, &home) != nil || !home.Can.Admin {
		return errors.New("only a project administrator can change this project's secrets")
	}
	return nil
}

// sharedAdmin is projectAdmin where the vault is a project's.
func sharedAdmin(r core.VaultRef) error {
	if !r.Shared() {
		return nil
	}
	return projectAdmin(r.Dir)
}

// mayChange is for what writes or publishes a vault: write mode, where it is a project's.
func mayChange(group string) (core.VaultRef, error) {
	r, err := ref(group)
	if err != nil {
		return r, err
	}
	return r, core.VaultMayChange(r)
}

// VaultWriteState says whether the vault is shared and how long write mode still lasts.
func (a *App) VaultWriteState(group string) (map[string]any, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	return map[string]any{"shared": r.Shared(), "seconds": int(core.VaultWriteLeft(r).Seconds())}, nil
}

func (a *App) VaultWriteStart(group, password string) (map[string]bool, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	if err := sharedAdmin(r); err != nil {
		return nil, err
	}
	return map[string]bool{"ok": true}, core.VaultWriteStart(r, password)
}

func (a *App) VaultWriteStop(group string) (map[string]bool, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	core.VaultWriteStop(r)
	return map[string]bool{"ok": true}, nil
}

// VaultSaveCopy keeps a copy of the vault in a place the person chooses.
func (a *App) VaultSaveCopy(group string) (map[string]bool, error) {
	r, err := ref(group)
	if err != nil {
		return nil, err
	}
	name := "vault-copy.kdbx"
	if group != "" {
		name = group + "-secrets.kdbx"
	}
	to, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "Save a copy of the vault", DefaultFilename: name})
	if err != nil || to == "" {
		return map[string]bool{"saved": false}, err
	}
	return map[string]bool{"saved": true}, core.VaultCopy(r, to)
}
