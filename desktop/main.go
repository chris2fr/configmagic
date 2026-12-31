// Configmagic desktop app: a native window (Wails) around the shared core and UI.
package main

import (
	_ "embed"
	"os"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// appIcon is the window icon on Linux (the launcher entry has its own, see packaging/linux).
//
//go:embed build/appicon.png
var appIcon []byte

func main() {
	// A configmagic:// link on the command line only prefills the Clone form.
	takeLink(os.Args[1:])
	app := &App{window: windowArg(os.Args[1:])}
	if w := tabArg(os.Args[1:]); w != nil {
		asked = w // moved back while the main window was closed
	}
	title, lock := "Configmagic", "com.configmagic.desktop"
	if w := app.window; w != nil {
		name := w.Group
		if name == "" {
			name = w.Path
		}
		title, lock = "Cm: "+name[strings.LastIndex(name, "/")+1:], w.lockID()
	}
	err := wails.Run(&options.App{
		Title:  title,
		Width:  1100,
		Height: 760,
		AssetServer: &assetserver.Options{
			Assets: web.FS,
		},
		Menu:          app.systemMenu(startLang()),
		OnStartup:     app.startup,
		OnShutdown:    app.shutdown,
		OnBeforeClose: app.beforeClose,
		// a configmagic:// link clicked while the app is open comes to this window
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: lock, OnSecondInstanceLaunch: app.secondInstance},
		Bind:               []interface{}{app},
		// ProgramName is the GTK application id: it matches ConfigMagic.desktop (and the program's file name, which GTK announces otherwise), so the
		// dock and the task switcher show the cat, not a generic icon. Setting Linux at all
		// drops Wails' default GPU policy, so it is repeated (issue 2977).
		Linux: &linux.Options{Icon: appIcon, ProgramName: "ConfigMagic", WebviewGpuPolicy: linux.WebviewGpuPolicyNever},
	})
	if err != nil {
		println("error:", err.Error())
	}
}

// takeLink remembers the configmagic:// link among a launch's arguments, for the interface.
func takeLink(args []string) bool {
	l, found, err := core.LinkFromArgs(args)
	if !found {
		return false
	}
	if err != nil {
		println("configmagic:", err.Error())
		return false
	}
	core.SetStartLink(l)
	return true
}

// secondInstance is the app being started while it is already open: it comes forward.
func (a *App) secondInstance(d options.SecondInstanceData) {
	if a.ctx == nil {
		return
	}
	if takeLink(d.Args) {
		runtime.EventsEmit(a.ctx, "link")
	}
	if w := windowArg(d.Args); w != nil && w.View != "" {
		windowMu.Lock()
		asked = w
		windowMu.Unlock()
		runtime.EventsEmit(a.ctx, "window")
	}
	if w := tabArg(d.Args); w != nil {
		windowMu.Lock()
		asked = w
		windowMu.Unlock()
		runtime.EventsEmit(a.ctx, "window")
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}
