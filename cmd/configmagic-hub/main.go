// Command configmagic-hub serves a ConfigMagic server at one address: the projects, their
// administration (/admin) and access requests (/access).
package main

import (
	"os"

	"github.com/chris2fr/configmagic/internal/release"
	"github.com/chris2fr/configmagic/internal/server"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = release.Dev

func main() {
	os.Exit(server.HubMain(version, os.Args[1:], os.Stdout, os.Stderr))
}
