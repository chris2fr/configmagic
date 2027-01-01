package main

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// linkedFolder is the folder of this computer a written file: link leads to. Only a folder:
// opening it shows what is in it and starts nothing, where a file could be a program. The page
// has shown the whole address and asked first.
func linkedFolder(u, system string) (string, error) {
	refused := errors.New("only a folder of this computer can be opened from a link")
	p, err := url.Parse(u)
	if err != nil || !strings.EqualFold(p.Scheme, "file") || p.Opaque != "" || p.User != nil || (p.Host != "" && p.Host != "localhost") {
		return "", refused
	}
	path := p.Path
	if system == "windows" {
		path = strings.TrimPrefix(path, "/") // /C:/folder
	}
	// two slashes would be another machine's share, which Windows signs in to by itself
	if strings.HasPrefix(path, "//") || strings.HasPrefix(path, `\\`) || !filepath.IsAbs(filepath.FromSlash(path)) {
		return "", refused
	}
	real, err := filepath.EvalSymlinks(filepath.FromSlash(path))
	if err != nil {
		return "", refused
	}
	if info, err := os.Stat(real); err != nil || !info.IsDir() {
		return "", refused
	}
	// on a Mac a folder named like this is a package, and opening an application starts it
	if system == "darwin" && filepath.Ext(real) != "" {
		return "", refused
	}
	return real, nil
}

func openLinkedFolder(u string) error {
	dir, err := linkedFolder(u, runtime.GOOS)
	if err != nil {
		return err
	}
	return core.OpenFolder(dir)
}
