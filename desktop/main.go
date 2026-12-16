// ConfigMagic desktop app: a native window (Wails) around the shared core and UI.
package main

import (
	"github.com/chris2fr/configmagic/web"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

func main() {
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
