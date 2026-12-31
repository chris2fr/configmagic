package main

import (
	"github.com/chris2fr/configmagic/internal/core"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// The person's own vault (see internal/core/myvault.go).

func (a *App) MyVault() core.Mine { return core.MyVault() }

func (a *App) MyVaultInProject() (text, error) { return text{"ok": true}, core.MyVaultInProject() }

func (a *App) MyVaultInFile() (text, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a KeePass file",
		Filters: []runtime.FileFilter{{DisplayName: "KeePass (*.kdbx)", Pattern: "*.kdbx"}},
	})
	if err != nil || path == "" {
		return text{"ok": false}, err
	}
	return text{"ok": true}, core.MyVaultInFile(path)
}

func (a *App) MyVaultOpen() (text, error)   { return text{"ok": true}, core.MyVaultOpen() }
func (a *App) MyVaultForget() (text, error) { return text{"ok": true}, core.MyVaultForget() }
