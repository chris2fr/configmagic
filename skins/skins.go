// Package skins holds the Fossil skins shipped with Configmagic.
package skins

import "embed"

// FS holds one folder per skin: header.txt, footer.txt, css.txt, details.txt
// and optionally wiki/<lang>/<Page>.
//
//go:embed all:configmagic-multilingual
var FS embed.FS
