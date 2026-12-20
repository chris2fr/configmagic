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
)

// appIcon is the window icon on Linux (the launcher entry has its own, see packaging/linux).
//
//go:embed build/appicon.png
var appIcon []byte

func main() {
	// A configmagic:// link on the command line only prefills the Clone form.
	if l, found, err := core.LinkFromArgs(os.Args[1:]); found {
		if err != nil {
			println("configmagic:", err.Error())
		} else {
			core.SetStartLink(l)
		}
	}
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
		Bind:       []interface{}{app},
		// ProgramName is the GTK application id: it matches ConfigMagic.desktop (and the program's file name, which GTK announces otherwise), so the
		// dock and the task switcher show the cat, not a generic icon. Setting Linux at all
		// drops Wails' default GPU policy, so it is repeated (issue 2977).
		Linux: &linux.Options{Icon: appIcon, ProgramName: "ConfigMagic", WebviewGpuPolicy: linux.WebviewGpuPolicyNever},
	})
	if err != nil {
		println("error:", err.Error())
	}
}
