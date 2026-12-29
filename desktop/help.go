package main

import (
	"os"
	"path/filepath"

	"github.com/chris2fr/configmagic/internal/help"
	"github.com/chris2fr/configmagic/internal/pagestyle"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Help opens an animal's page in a window of its own, the browser's: written to the
// computer first, so that it needs no network.
func (a *App) Help(animal, lang string) error {
	dir := filepath.Join(os.TempDir(), "configmagic-help")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	page, err := help.Write(dir, lang, animal, pagestyle.AnimalURL)
	if err != nil {
		return err
	}
	runtime.BrowserOpenURL(a.ctx, "file://"+filepath.ToSlash(page))
	return nil
}
