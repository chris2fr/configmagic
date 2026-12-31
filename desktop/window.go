package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// The desktop gives each open project a window of its own. A window is a process of its own,
// told what to show on its command line; the single-instance lock is per project, so asking
// again for a project that has its window only brings that window forward.

// ProjectWindow is what such a window shows. Key names the project: the same one, the same window.
type ProjectWindow struct {
	Key   string `json:"key"`
	Group string `json:"group,omitempty"` // the copy on this computer
	Path  string `json:"path,omitempty"`  // the project on the server
	View  string `json:"view,omitempty"`  // the view to open, else its Home
	Page  string `json:"page,omitempty"`
}

const windowFlag = "--project-window="

func (w ProjectWindow) arg() string {
	b, _ := json.Marshal(w)
	return windowFlag + base64.RawURLEncoding.EncodeToString(b)
}

// lockID is the single-instance name of the project's window: letters and digits only, as
// the session bus wants them.
func (w ProjectWindow) lockID() string {
	return fmt.Sprintf("com.configmagic.desktop.p%x", sha256.Sum256([]byte(w.Key)))[:41]
}

// tabFlag gives the main window a project to open in a tab: one moved back from its window.
const tabFlag = "--tab="

// windowArg reads the project a launch was asked to show, nil for the main window.
func windowArg(args []string) *ProjectWindow { return projectArg(args, windowFlag) }

// tabArg reads the project the main window is asked to open in a tab.
func tabArg(args []string) *ProjectWindow { return projectArg(args, tabFlag) }

func projectArg(args []string, flag string) *ProjectWindow {
	for _, a := range args {
		v, ok := strings.CutPrefix(a, flag)
		if !ok {
			continue
		}
		var w ProjectWindow
		b, err := base64.RawURLEncoding.DecodeString(v)
		if err != nil || json.Unmarshal(b, &w) != nil || w.Key == "" || (w.Group == "" && w.Path == "") {
			return nil
		}
		return &w
	}
	return nil
}

var (
	windowMu sync.Mutex
	asked    *ProjectWindow // what the page has not yet taken up
)

// Window tells the page whether it is a project's window, and which project.
func (a *App) Window() *ProjectWindow { return a.window }

// WindowAsked gives the view last asked of a window that was already open, once.
func (a *App) WindowAsked() *ProjectWindow {
	windowMu.Lock()
	defer windowMu.Unlock()
	w := asked
	asked = nil
	return w
}

// OpenWindow shows a project in its window, opening it if it has none.
func (a *App) OpenWindow(w ProjectWindow) error {
	if w.Key == "" || (w.Group == "" && w.Path == "") || len(w.arg()) > 4000 {
		return errors.New("no such project")
	}
	return launch(w.arg())
}

// MoveToMain opens a project of this window as a tab of the main one.
func (a *App) MoveToMain(w ProjectWindow) error {
	if w.Key == "" || (w.Group == "" && w.Path == "") || len(w.arg()) > 4000 {
		return errors.New("no such project")
	}
	return launch(tabFlag + strings.TrimPrefix(w.arg(), windowFlag))
}

// launch starts the program again; a window that is already there takes over.
func launch(args ...string) error {
	exe := os.Getenv("APPIMAGE")
	if exe == "" {
		var err error
		if exe, err = os.Executable(); err != nil {
			return err
		}
	}
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// OpenMain brings the main window forward, or opens it: it is one of its kind.
func (a *App) OpenMain() error { return launch() }

// CloseWindow is the close button of a project's window.
func (a *App) CloseWindow() {
	if a.window != nil {
		a.closing = true
		runtime.Quit(a.ctx)
	}
}

// beforeClose has a project's window ask before it goes, so that its changes can be
// synchronised first. Closing again right away closes it, should the page not answer.
func (a *App) beforeClose(ctx context.Context) bool {
	if a.window == nil || a.closing || time.Since(a.asked) < 2*time.Second {
		return false
	}
	a.asked = time.Now()
	runtime.EventsEmit(ctx, "askclose")
	return true
}
