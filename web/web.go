// Package web holds the single-page UI shared by the browser GUI and the desktop app.
package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html admin.html admin-icon.svg request.html
var assets embed.FS

// Index is the UI page.
var Index, _ = assets.ReadFile("index.html")

// Admin is the server-side administration page.
var Admin, _ = assets.ReadFile("admin.html")

// Request is the public "ask for access" page.
var Request, _ = assets.ReadFile("request.html")

// AdminIcon is the icon of the administration site.
var AdminIcon, _ = assets.ReadFile("admin-icon.svg")

// FS serves the UI as a filesystem with index.html at its root (for Wails).
var FS fs.FS = assets
