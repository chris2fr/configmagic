// Package templates holds what a new project can start from: pages, files and ticket types,
// one text file per language (the format is described at the top of en.txt).
package templates

import "embed"

//go:embed en.txt fr.txt ru.txt
var FS embed.FS
