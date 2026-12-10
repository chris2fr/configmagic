// Package web holds the single-page UI shared by the browser GUI and the desktop app.
package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html
var assets embed.FS

// Index is the UI page.
var Index, _ = assets.ReadFile("index.html")

// FS serves the UI as a filesystem with index.html at its root (for Wails).
var FS fs.FS = assets
