package main

import (
	"os"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/web"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// startLang is the menu language before the page has told us its own.
func startLang() string {
	if l := core.SavedLanguage(); l != "" {
		return l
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
	// each window offers what applies to it: the main one starts and opens projects, a
	// project's one acts on its project
	inProject := a.window != nil
	f := m.AddSubmenu(tr("File"))
	if !inProject {
		f.AddText(tr("New Local Project…"), keys.CmdOrCtrl("n"), send("new"))
		f.AddText(tr("Remote Projects…"), nil, send("clone"))
		f.AddText(tr("Open Folder…"), keys.CmdOrCtrl("o"), send("open"))
		f.AddText(tr("Import file…"), nil, send("import"))
		f.AddText(tr("Local Projects…"), nil, send("local"))
	}
	f.AddText(tr("Print…"), keys.CmdOrCtrl("p"), send("print"))
	f.AddSeparator()
	// the main window shows projects in tabs: these act on the one shown
	f.AddText(tr("Open Local Fossil UI"), keys.CmdOrCtrl("u"), send("fossilui"))
	f.AddText(tr("Open Remote Fossil UI"), keys.Combo("u", keys.CmdOrCtrlKey, keys.ShiftKey), send("remoteui"))
	f.AddSeparator()
	f.AddText(tr("My account…"), nil, send("signin"))
	if !inProject {
		f.AddText(tr("Manage projects…"), nil, send("manage"))
	}
	f.AddText(tr("Settings…"), keys.CmdOrCtrl(","), send("settings"))
	f.AddSeparator()
	quit := func(*menu.CallbackData) { runtime.Quit(a.ctx) }
	if inProject {
		f.AddText(tr("Close window"), keys.CmdOrCtrl("w"), quit)
	} else {
		f.AddText(tr("Close Tab"), keys.CmdOrCtrl("w"), send("closetab"))
		f.AddText(tr("Quit"), keys.CmdOrCtrl("q"), quit)
	}

	v := m.AddSubmenu(tr("View"))
	if inProject {
		v.AddText(tr("Move Back to Main Window"), nil, send("tomain"))
	} else {
		v.AddText(tr("Reopen Welcome Tab"), nil, send("home"))
		v.AddText(tr("Move Tab to New Window"), nil, send("movetab"))
	}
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

	// a project's window leads nowhere else: the websites are on the main one
	if !inProject {
		si := m.AddSubmenu(tr("Sites"))
		si.AddText("Configmagic", nil, send("site-www"))
		si.AddText("Hub", nil, send("site-fossil"))
		si.AddText(tr("Request access page"), nil, send("site-access"))
		si.AddText(tr("Administration site"), nil, send("site-admin"))
		si.AddText(tr("Console (edit files)"), nil, send("site-console"))
		si.AddText(tr("Create a project on the server"), nil, send("site-new"))
		si.AddText(tr("Configmagic's own project"), nil, send("site-project"))
		si.AddText("Resdigita", nil, send("site-editor"))
	}

	h := m.AddSubmenu(tr("Help"))
	if !inProject {
		h.AddText(tr("Documentation"), nil, send("docs"))
		h.AddText(tr("The Configmagic sites"), nil, send("sites"))
		h.AddText(tr("Source code"), nil, send("source"))
		h.AddSeparator()
	}
	h.AddText(tr("Check for updates now"), nil, send("update"))
	h.AddText(tr("About Configmagic"), nil, send("about"))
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
