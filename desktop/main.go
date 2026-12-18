// ConfigMagic desktop app: a native window (Wails) around the shared core and UI.
package main

import (
	"os"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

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
	})
	if err != nil {
		println("error:", err.Error())
	}
}
