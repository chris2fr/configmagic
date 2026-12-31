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

	p := m.AddSubmenu(tr("Project"))
	if !detached {
		p.AddText(tr("Empty project…"), keys.CmdOrCtrl("n"), send("new"))
		p.AddText(tr("From a .fossil file…"), nil, send("import"))
		p.AddText(tr("From a folder…"), nil, send("fromfolder"))
		p.AddText(tr("Open local project…"), nil, send("local"))
		p.AddText(tr("Open project from Hub…"), nil, send("clone"))
		p.AddText(tr("Open project folder…"), keys.CmdOrCtrl("o"), send("open"))
		p.AddText(tr("Open recent…"), keys.Combo("o", keys.CmdOrCtrlKey, keys.ShiftKey), send("recent"))
		p.AddSeparator()
	}
	p.AddText(tr("Commit…"), nil, send("commit"))
	p.AddText(tr("Open Local Fossil UI"), keys.CmdOrCtrl("u"), send("fossilui"))
	p.AddText(tr("Open Remote Fossil UI"), keys.Combo("u", keys.CmdOrCtrlKey, keys.ShiftKey), send("remoteui"))
	p.AddText(tr("Print…"), keys.CmdOrCtrl("p"), send("print"))
	p.AddText(tr("Project settings…"), nil, send("projsettings"))
	p.AddText(tr("Settings…"), keys.CmdOrCtrl(","), send("settings"))
	p.AddSeparator()
	p.AddText(tr("Close project"), keys.CmdOrCtrl("w"), send("closetab"))

	h := m.AddSubmenu("Hub")
	h.AddText(tr("Sync now"), nil, send("syncnow"))
	if !detached {
		h.AddText(tr("Open project from Hub…"), nil, send("clone"))
		h.AddText(tr("Ask for a new project…"), nil, send("site-new"))
	}
	h.AddText(tr("My account"), nil, send("signin"))
	h.AddText(tr("Log in to Hub"), nil, send("login"))
	h.AddText(tr("Log out"), nil, send("logout"))

	ad := m.AddSubmenu(tr("Admin"))
	ad.AddText(tr("Users and access requests…"), nil, send("projadmin"))
	if !detached {
		ad.AddText(tr("Manage projects…"), nil, send("manage"))
		ad.AddText(tr("Hub settings…"), nil, send("hubsettings"))
		ad.AddText(tr("Administration"), nil, send("site-admin"))
	}

	// the system's Edit: without it the keyboard shortcuts for copying do nothing on macOS
	m.Append(menu.EditMenu())

	v := m.AddSubmenu(tr("View"))
	for _, x := range [][2]string{{"Home", "v-home"}, {"Tickets", "v-tickets"}, {"Wiki", "v-wiki"}, {"Forum", "v-forum"}, {"Files", "v-files"}, {"History", "v-history"}, {"Toolbar", "toolbar"}} {
		v.AddText(tr(x[0]), nil, send(x[1]))
	}

	w := m.AddSubmenu(tr("Window"))
	if detached {
		w.AddText(tr("Move Back to Main Window"), nil, send("tomain"))
	} else {
		w.AddText(tr("Move Tab to New Window"), nil, send("movetab"))
		w.AddText(tr("Reopen Welcome Tab"), nil, send("home"))
	}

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
