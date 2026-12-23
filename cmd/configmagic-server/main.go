// Command configmagic-server is the server side of ConfigMagic in one program.
// See design/configmagic-server.md.
package main

import (
	"os"

	"github.com/chris2fr/configmagic/internal/release"
	"github.com/chris2fr/configmagic/internal/server"
)

// version is set at build time (-ldflags "-X main.version=...").
var version = release.Dev

func main() {
	os.Exit(server.Main(version, os.Args[1:], os.Stdout, os.Stderr))
}
