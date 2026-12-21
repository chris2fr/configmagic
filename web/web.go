// Package web holds the single-page UI shared by the browser GUI and the desktop app.
package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"io/fs"
	"testing/fstest"
)

//go:embed index.html admin.html admin-icon.svg request.html i18n/fr.json
var assets embed.FS

// FR is the French translation of the interface: English text -> French text. It is
// the one place translations live (the page and the desktop's native menu both use it);
// English is the fallback, so a missing key simply shows the English text.
var FR = func() map[string]string {
	m := map[string]string{}
	b, _ := assets.ReadFile("i18n/fr.json")
	_ = json.Unmarshal(b, &m)
	return m
}()

// Index is the UI page, with the translations filled in.
var Index = func() []byte {
	page, _ := assets.ReadFile("index.html")
	fr, _ := assets.ReadFile("i18n/fr.json")
	return bytes.Replace(page, []byte("/*i18n:fr*/{}"), fr, 1)
}()

// Admin is the server-side administration page.
var Admin, _ = assets.ReadFile("admin.html")

// Request is the public "ask for access" page.
var Request, _ = assets.ReadFile("request.html")

// AdminIcon is the icon of the administration site.
var AdminIcon, _ = assets.ReadFile("admin-icon.svg")

// FS serves the UI as a filesystem with index.html at its root (for Wails).
var FS fs.FS = fstest.MapFS{
	"index.html":     {Data: Index},
	"admin.html":     {Data: Admin},
	"admin-icon.svg": {Data: AdminIcon},
	"request.html":   {Data: Request},
}
