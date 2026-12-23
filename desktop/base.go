package main

import (
	"encoding/json"
	"os"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/repoview"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// The "Base" views: history, files, tickets, wiki, forum and chat of a project, read and
// written in this computer's repository or on the server.

// BaseInfo says which of the two the project offers.
func (a *App) BaseInfo(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return repoview.Info(d), nil
}

// Base answers one request of those views.
func (a *App) Base(group string, call repoview.Call) (json.RawMessage, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	out, err := repoview.Do(d, call)
	return out, accessFail(err)
}

// BaseFile opens a file of the project (only kinds that run nothing), or saves a copy where
// the person says.
func (a *App) BaseFile(group, where, ref, name string, open bool) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	data, base, err := repoview.File(d, where, ref, name)
	if err != nil {
		return nil, err
	}
	if open {
		return text{}, core.OpenDocument(base, data)
	}
	to, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: base})
	if err != nil || to == "" {
		return text{}, err
	}
	return text{"saved": to}, os.WriteFile(to, data, 0o644)
}
