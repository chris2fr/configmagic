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

// menu builds the system's menu bar (macOS). Every item only tells the page what was chosen
// (event "menu"); the page does the work, and toasts when there is nothing to act on. The names
// are those of the page's own menu bar.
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
	m.Append(menu.AppMenu())
	// a project's own window neither starts nor opens projects
	detached := a.window != nil

	f := m.AddSubmenu(tr("File"))
	if !detached {
		n := f.AddSubmenu(tr("New…"))
		n.AddText(tr("Empty project…"), keys.CmdOrCtrl("n"), send("new"))
		n.AddText(tr("From a .fossil file…"), nil, send("import"))
		n.AddText(tr("From a folder…"), nil, send("fromfolder"))
		o := f.AddSubmenu(tr("Open…"))
		o.AddText(tr("Local project…"), nil, send("local"))
		o.AddText(tr("Hub project…"), nil, send("clone"))
		o.AddText(tr("Project folder…"), keys.CmdOrCtrl("o"), send("open"))
		f.AddText(tr("Open recent…"), keys.Combo("o", keys.CmdOrCtrlKey, keys.ShiftKey), send("recent"))
		f.AddSeparator()
	}
	p := f.AddSubmenu(tr("Project"))
	p.AddText(tr("Commit…"), nil, send("commit"))
	p.AddText(tr("Show changes"), nil, send("changes"))
	p.AddText(tr("Open folder"), nil, send("folder"))
	f.AddText(tr("Sync now"), nil, send("syncnow"))
	f.AddText(tr("Open Local Fossil UI"), keys.CmdOrCtrl("u"), send("fossilui"))
	f.AddText(tr("Open Remote Fossil UI"), keys.Combo("u", keys.CmdOrCtrlKey, keys.ShiftKey), send("remoteui"))
	f.AddSeparator()
	x := f.AddSubmenu(tr("Export…"))
	x.AddText(tr("As a .fossil file…"), nil, send("savecopy"))
	x.AddText(tr("To the server…"), nil, send("publish"))
	f.AddText(tr("Print…"), keys.CmdOrCtrl("p"), send("print"))
	f.AddText(tr("Close project"), keys.CmdOrCtrl("w"), send("closetab"))

	// the system's Edit: without it the keyboard shortcuts for copying do nothing on macOS
	m.Append(menu.EditMenu())

	v := m.AddSubmenu(tr("View"))
	g := v.AddSubmenu(tr("Go to"))
	for _, x := range [][2]string{{tr("Home"), "v-home"}, {tr("Tickets"), "v-tickets"}, {tr("Wiki"), "v-wiki"}, {tr("Forum"), "v-forum"}, {tr("Files"), "v-files"}, {tr("History"), "v-history"}} {
		g.AddText(x[0], nil, send(x[1]))
	}
	w := v.AddSubmenu(tr("Window"))
	if detached {
		w.AddText(tr("Move Back to Main Window"), nil, send("tomain"))
	} else {
		w.AddText(tr("Move Tab to New Window"), nil, send("movetab"))
		w.AddText(tr("Reopen Welcome Tab"), nil, send("home"))
	}
	v.AddText(tr("Toolbar"), nil, send("toolbar"))

	ad := m.AddSubmenu(tr("Admin"))
	ad.AddText(tr("Project settings…"), nil, send("projsettings"))
	ad.AddText(tr("Users and access requests…"), nil, send("projadmin"))
	ad.AddText(tr("Settings…"), keys.CmdOrCtrl(","), send("settings"))
	if !detached {
		ad.AddText(tr("Manage projects…"), nil, send("manage"))
		ad.AddText(tr("Hub settings…"), nil, send("hubsettings"))
		ad.AddText(tr("Administration"), nil, send("site-admin"))
	}
	ad.AddText(tr("My account"), nil, send("signin"))
	ad.AddText(tr("Log in to Hub"), nil, send("login"))
	ad.AddText(tr("Log out"), nil, send("logout"))

	help := m.AddSubmenu(tr("Help"))
	help.AddText(tr("Documentation"), nil, send("docs"))
	help.AddText(tr("The Configmagic sites"), nil, send("sites"))
	help.AddText(tr("Source code"), nil, send("source"))
	help.AddSeparator()
	help.AddText(tr("Check for updates now"), nil, send("update"))
	help.AddText(tr("About Configmagic"), nil, send("about"))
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
