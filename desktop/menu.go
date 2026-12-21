package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Labels in French; English is the fallback (the key itself).
var frMenu = map[string]string{
	"File": "Fichier", "New project…": "Nouveau projet…", "Clone…": "Cloner…", "Open existing…": "Ouvrir un existant…",
	"Open in browser": "Ouvrir dans le navigateur", "Open Fossil UI": "Ouvrir l'interface Fossil", "Open on the server": "Ouvrir sur le serveur", "Manage projects…": "Gérer les projets…", "Settings…": "Paramètres…", "Quit": "Quitter",
	"View": "Affichage", "Language": "Langue", "English": "English", "Français": "Français",
	"Theme": "Thème", "System": "Système", "Light": "Clair", "Dark": "Sombre",
	"Help": "Aide", "Documentation": "Documentation", "The ConfigMagic sites": "Les sites de ConfigMagic", "Sites": "Sites", "Administration site": "Site d'administration", "Fossil server": "Serveur Fossil", "Request access page": "Page de demande d'accès", "ConfigMagic's own project": "Projet de ConfigMagic", "Source code": "Code source", "About ConfigMagic": "À propos de ConfigMagic",
}

// langFile remembers the language the page last chose, so the menu starts in it.
func langFile() string { return filepath.Join(core.HomeDir(), "lang") }

// startLang is the menu language before the page has told us its own.
func startLang() string {
	if b, err := os.ReadFile(langFile()); err == nil {
		if l := strings.TrimSpace(string(b)); l == "fr" || l == "en" {
			return l
		}
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if l := os.Getenv(v); l != "" {
			return map[bool]string{true: "fr", false: "en"}[strings.HasPrefix(strings.ToLower(l), "fr")]
		}
	}
	return "en"
}

// menu builds the application menu. Every item only tells the page what was
// chosen (event "menu"); the page does the work, the same code as its own menu bar in a browser.
func (a *App) menu(lang string) *menu.Menu {
	tr := func(s string) string {
		if lang == "fr" {
			if v, ok := frMenu[s]; ok {
				return v
			}
		}
		return s
	}
	send := func(action string) menu.Callback {
		return func(*menu.CallbackData) { runtime.EventsEmit(a.ctx, "menu", action) }
	}
	m := menu.NewMenu()
	f := m.AddSubmenu(tr("File"))
	f.AddText(tr("New project…"), keys.CmdOrCtrl("n"), send("new"))
	f.AddText(tr("Clone…"), nil, send("clone"))
	f.AddText(tr("Open existing…"), keys.CmdOrCtrl("o"), send("open"))
	f.AddSeparator()
	f.AddText(tr("Open Fossil UI"), keys.CmdOrCtrl("u"), send("fossilui"))
	f.AddText(tr("Open on the server"), keys.Combo("u", keys.CmdOrCtrlKey, keys.ShiftKey), send("remoteui"))
	f.AddText(tr("Open in browser"), nil, send("browser"))
	f.AddText(tr("Manage projects…"), nil, send("manage"))
	f.AddText(tr("Settings…"), keys.CmdOrCtrl(","), send("settings"))
	f.AddSeparator()
	f.AddText(tr("Quit"), keys.CmdOrCtrl("q"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })

	v := m.AddSubmenu(tr("View"))
	l := v.AddSubmenu(tr("Language"))
	l.AddText("English", nil, send("lang-en"))
	l.AddText("Français", nil, send("lang-fr"))
	th := v.AddSubmenu(tr("Theme"))
	th.AddText(tr("System"), nil, send("theme-system"))
	th.AddText(tr("Light"), nil, send("theme-light"))
	th.AddText(tr("Dark"), nil, send("theme-dark"))

	si := m.AddSubmenu(tr("Sites"))
	si.AddText(tr("Administration site"), nil, send("site-admin"))
	si.AddText(tr("Fossil server"), nil, send("site-fossil"))
	si.AddText(tr("Request access page"), nil, send("site-access"))
	si.AddText(tr("ConfigMagic's own project"), nil, send("site-project"))

	h := m.AddSubmenu(tr("Help"))
	h.AddText(tr("Documentation"), nil, send("docs"))
	h.AddText(tr("The ConfigMagic sites"), nil, send("sites"))
	h.AddText(tr("Source code"), nil, send("source"))
	h.AddSeparator()
	h.AddText(tr("About ConfigMagic"), nil, send("about"))
	return m
}
