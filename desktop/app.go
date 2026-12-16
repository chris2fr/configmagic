package main

import (
	"context"
	"sync"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/guiserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is bound to the JavaScript side; each exported method is callable as
// window.go.main.App.<Method>. Paths are never taken from the page: groups are
// resolved through the registry, exactly like the browser GUI.
type App struct {
	ctx context.Context
	mu  sync.Mutex
	web *guiserver.Running
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

type text = map[string]any

func (a *App) Groups() []core.Group { return core.Groups() }

func (a *App) Init(group, dir string) (text, error) {
	if dir == "" {
		dir = core.DefaultDir(group)
	}
	d, err := core.InitGroup(group, dir)
	return text{"dir": d}, err
}

func (a *App) Clone(group, url, dir string) (text, error) {
	if dir == "" {
		dir = core.DefaultDir(group)
	}
	d, err := core.CloneGroup(group, url, dir)
	return text{"dir": d}, err
}

func (a *App) Status(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	ch, err := core.ChangedFiles(d)
	return text{"changes": ch, "extras": core.ExtraFiles(d)}, err
}

func (a *App) run(group string, f func(dir string) (string, error)) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	out, err := f(d)
	return text{"text": out}, err
}

func (a *App) Diff(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.RunFossil(d, "diff") })
}

func (a *App) Log(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.RunFossil(d, "timeline", "-n", "50") })
}

func (a *App) Commit(group, message string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.Snapshot(d, message) })
}

func (a *App) Rollback(group, version string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.Rollback(d, version) })
}

func (a *App) Update(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.RunFossil(d, "update") })
}

func (a *App) Sync(group string) (text, error) {
	return a.run(group, core.SyncGroup)
}

func (a *App) Remote(group string) (text, error) {
	return a.run(group, core.GetRemote)
}

func (a *App) SetRemote(group, url string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SetRemote(d, url) })
}

func (a *App) Setting(group, name string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.GetSetting(d, name) })
}

func (a *App) SetSetting(group, name, value string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SetSetting(d, name, value) })
}

func (a *App) Branches(group string) ([]core.Branch, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return core.ListBranches(d)
}

func (a *App) NewBranch(group, name string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.NewBranch(d, name) })
}

func (a *App) SwitchBranch(group, name string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SwitchBranch(d, name) })
}

func (a *App) Merge(group, name string, integrate bool) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.Merge(d, name, integrate) })
}

func (a *App) Undo(group string) (text, error) {
	return a.run(group, core.Undo)
}

// PickFolder opens the operating system's folder chooser.
func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a folder for the checkout"})
}

// OpenFolder opens the group's working folder in the file manager.
func (a *App) OpenFolder(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return "Opened " + d, core.OpenFolder(d) })
}

// Opener returns the chosen file-manager command ("" = system default).
func (a *App) Opener() (text, error) { return text{"text": core.GetOpener()}, nil }

// SetOpener stores the file-manager command.
func (a *App) SetOpener(v string) (text, error) {
	err := core.SetOpener(v)
	return text{"text": core.GetOpener()}, err
}

// Adopt adds an existing checkout folder, or imports a Fossil repository file, as a group.
func (a *App) Adopt(group, path string) (text, error) {
	d, kind, err := core.OpenExisting(group, path)
	return text{"dir": d, "kind": kind, "group": core.GroupNameFor(group, path)}, err
}

// PickFile opens the operating system's file chooser for a Fossil repository file.
func (a *App) PickFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a Fossil repository file",
		Filters: []runtime.FileFilter{{DisplayName: "Fossil repository (*.fossil, *.fsl)", Pattern: "*.fossil;*.fsl"}, {DisplayName: "All files", Pattern: "*"}},
	})
}

// OpenInBrowser starts the local web interface (127.0.0.1 only, one-time
// token) and opens it in a browser tab. It prefers a fixed port and falls back
// to any free one. When the tab is closed the server stops by itself; the next
// click starts a fresh one.
func (a *App) OpenInBrowser() (text, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.web != nil {
		select {
		case <-a.web.Done():
			a.web = nil
		default:
		}
	}
	if a.web == nil {
		r, err := guiserver.StartWith(guiserver.Options{Port: webPort, FallbackToFree: true, AutoStop: true})
		if err != nil {
			return nil, err
		}
		a.web = r
	}
	runtime.BrowserOpenURL(a.ctx, a.web.URL)
	return text{"text": "Opened in browser", "port": a.web.Port}, nil
}

// webPort is tried first so the address is predictable; any free port is used if it is taken.
const webPort = 47831

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.web != nil {
		a.web.Stop()
	}
}
