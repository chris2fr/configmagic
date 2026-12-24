// ConfigMagic desktop app: a native window (Wails) around the shared core and UI.
package main

import (
	_ "embed"
	"os"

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
	app := &App{}
	err := wails.Run(&options.App{
		Title:  "ConfigMagic",
		Width:  1100,
		Height: 760,
		AssetServer: &assetserver.Options{
			Assets: web.FS,
		},
		Menu:       app.menu(startLang()),
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		// a configmagic:// link clicked while the app is open comes to this window
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "com.configmagic.desktop", OnSecondInstanceLaunch: app.secondInstance},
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
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}
