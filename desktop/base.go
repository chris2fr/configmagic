package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/repoview"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// The "Base" views: history, files, tickets, wiki, forum and chat of a project, read and
// written in this computer's repository or on the server.

// BaseInfo says which of the two the project offers. Server names a project of the server's
// listing that has no copy here; it is empty for a project of the list.
func (a *App) BaseInfo(group, server string) (text, error) {
	t, err := repoview.Resolve(group, server)
	if err != nil {
		return nil, err
	}
	return repoview.Info(t), nil
}

// Base answers one request of those views.
func (a *App) Base(group, server string, call repoview.Call) (json.RawMessage, error) {
	t, err := repoview.Resolve(group, server)
	if err != nil {
		return nil, err
	}
	out, err := repoview.Do(t, call)
	return out, accessFail(err)
}

// Work answers the "Local" tab: files, tags, the repository file.
func (a *App) Work(group, op string, args map[string]string) (any, error) {
	out, err := core.Work(group, op, args)
	return out, accessFail(err)
}

// PickSave asks where to save a repository file.
func (a *App) PickSave(name string) (string, error) {
	return runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: name,
		Filters: []runtime.FileFilter{{DisplayName: "Fossil repository (*.fossil)", Pattern: "*.fossil"}}})
}

// SaveText saves words the page made, a Markdown export, where the person says.
func (a *App) SaveText(name, content string) (text, error) {
	to, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: filepath.Base(name)})
	if err != nil || to == "" {
		return text{}, err
	}
	return text{"saved": to}, os.WriteFile(to, []byte(content), 0o644)
}

// BaseImage is a picture among the project's files, as an address the page can show.
func (a *App) BaseImage(group, server, where, ref, name string) (text, error) {
	kind := pictureKinds[strings.ToLower(filepath.Ext(name))]
	if kind == "" {
		return nil, errors.New("unknown request")
	}
	t, err := repoview.Resolve(group, server)
	if err != nil {
		return nil, err
	}
	data, _, err := repoview.File(t, where, ref, name)
	if err != nil {
		return nil, err
	}
	return text{"data": "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)}, nil
}

var pictureKinds = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".gif": "image/gif",
	".webp": "image/webp", ".svg": "image/svg+xml", ".avif": "image/avif", ".bmp": "image/bmp"}

// BaseFile opens a file of the project (only kinds that run nothing), or saves a copy where
// the person says.
func (a *App) BaseFile(group, server, where, ref, name string, open bool) (text, error) {
	t, err := repoview.Resolve(group, server)
	if err != nil {
		return nil, err
	}
	data, base, err := repoview.File(t, where, ref, name)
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
