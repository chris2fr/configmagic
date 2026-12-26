package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// langFile remembers the language the page last chose, so the menu starts in it.
func langFile() string { return filepath.Join(core.HomeDir(), "lang") }

// startLang is the menu language before the page has told us its own.
func startLang() string {
	if b, err := os.ReadFile(langFile()); err == nil {
		if l := strings.TrimSpace(string(b)); supportedLang(l) {
			return l
		}
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if l := os.Getenv(v); l != "" {
			if p := strings.ToLower(l); len(p) >= 2 && supportedLang(p[:2]) {
				return p[:2]
			}
			return "en"
		}
	}
	return "en"
}

// menu builds the application menu. Every item only tells the page what was
// chosen (event "menu"); the page does the work, the same code as its own menu bar in a browser.
func (a *App) menu(lang string) *menu.Menu {
	tr := func(s string) string {
		if v, ok := web.Translations[lang][s]; ok {
			return v
		}
		return s
	}
	send := func(action string) menu.Callback {
		return func(*menu.CallbackData) { runtime.EventsEmit(a.ctx, "menu", action) }
	}
	m := menu.NewMenu()
	f := m.AddSubmenu(tr("File"))
	f.AddText(tr("New Local Project…"), keys.CmdOrCtrl("n"), send("new"))
	f.AddText(tr("Remote Projects…"), nil, send("clone"))
	f.AddText(tr("Open Folder…"), keys.CmdOrCtrl("o"), send("open"))
	f.AddText(tr("Import file…"), nil, send("import"))
	f.AddText(tr("Print…"), keys.CmdOrCtrl("p"), send("print"))
	f.AddSeparator()
	f.AddText(tr("Open Local Fossil UI"), keys.CmdOrCtrl("u"), send("fossilui"))
	f.AddText(tr("Open Remote Fossil UI"), keys.Combo("u", keys.CmdOrCtrlKey, keys.ShiftKey), send("remoteui"))
	f.AddText(tr("Open in browser"), nil, send("browser"))
	f.AddSeparator()
	f.AddText(tr("My account…"), nil, send("signin"))
	f.AddText(tr("Manage projects…"), nil, send("manage"))
	f.AddText(tr("Settings…"), keys.CmdOrCtrl(","), send("settings"))
	f.AddSeparator()
	// one window, so closing it ends the program
	f.AddText(tr("Close window"), keys.CmdOrCtrl("w"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })
	f.AddText(tr("Quit"), keys.CmdOrCtrl("q"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })

	v := m.AddSubmenu(tr("View"))
	v.AddText(tr("Start screen"), nil, send("home"))
	v.AddSeparator()
	l := v.AddSubmenu(tr("Language"))
	l.AddText("English", nil, send("lang-en"))
	l.AddText("Français", nil, send("lang-fr"))
	l.AddText("Русский", nil, send("lang-ru"))
	l.AddText("العربية", nil, send("lang-ar"))
	l.AddText("Español", nil, send("lang-es"))
	th := v.AddSubmenu(tr("Theme"))
	th.AddText(tr("System"), nil, send("theme-system"))
	th.AddText(tr("Light"), nil, send("theme-light"))
	th.AddText(tr("Dark"), nil, send("theme-dark"))

	si := m.AddSubmenu(tr("Sites"))
	si.AddText("www", nil, send("site-www"))
	si.AddText("Hub", nil, send("site-fossil"))
	si.AddText(tr("Request access page"), nil, send("site-access"))
	si.AddText(tr("Administration site"), nil, send("site-admin"))
	si.AddText(tr("Console (edit files)"), nil, send("site-console"))
	si.AddText(tr("Create a project on the server"), nil, send("site-new"))
	si.AddText(tr("ConfigMagic's own project"), nil, send("site-project"))
	si.AddText("resdigita.com", nil, send("site-editor"))

	h := m.AddSubmenu(tr("Help"))
	h.AddText(tr("Documentation"), nil, send("docs"))
	h.AddText(tr("The ConfigMagic sites"), nil, send("sites"))
	h.AddText(tr("Source code"), nil, send("source"))
	h.AddSeparator()
	h.AddText(tr("Check for updates now"), nil, send("update"))
	h.AddText(tr("About ConfigMagic"), nil, send("about"))
	return m
}

// supportedLang says whether the interface exists in that language ("en" and the translations).
func supportedLang(l string) bool {
	if l == "en" {
		return true
	}
	_, ok := web.Translations[l]
	return ok
}
