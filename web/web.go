// Package web holds the single-page UI shared by the browser GUI and the desktop app.
package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"io/fs"
	"testing/fstest"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

//go:embed index.html admin.html admin-icon.svg hubapp.js console.html request.html vendor/markdown-it.min.js i18n/fr.json i18n/ru.json i18n/ar.json i18n/es.json i18n/errors.fr.json i18n/errors.ru.json i18n/errors.ar.json i18n/errors.es.json
var assets embed.FS

// Languages are the interface languages besides English, in the order they are offered.
var Languages = []string{"fr", "ru", "ar", "es"}

// Translations maps a language code to its translation: English text -> that language's
// text. Each lives in i18n/<code>.json, the one place translations are kept (the page
// and the desktop's native menu both use them). English is the fallback, so a missing
// key shows the English text.
var Translations = func() map[string]map[string]string {
	all := map[string]map[string]string{}
	for _, l := range Languages {
		m := map[string]string{}
		b, _ := assets.ReadFile("i18n/" + l + ".json")
		_ = json.Unmarshal(b, &m)
		all[l] = m
	}
	return all
}()

// ErrorFormats maps a language code to its translations of error messages: the key is the Go
// format string of the error (with %s, %q, %d, %v, %w), the value the translated text with %s in
// the same order. The page matches a message against the keys and fills the parts back in.
var ErrorFormats = func() map[string]map[string]string {
	all := map[string]map[string]string{}
	for _, l := range Languages {
		m := map[string]string{}
		b, _ := assets.ReadFile("i18n/errors." + l + ".json")
		_ = json.Unmarshal(b, &m)
		all[l] = m
	}
	return all
}()

// Index is the UI page, with the translations filled in.
var Index = func() []byte {
	page, _ := assets.ReadFile("index.html")
	b, _ := json.Marshal(Translations)
	page = bytes.Replace(page, []byte("/*i18n*/{}"), b, 1)
	e, _ := json.Marshal(ErrorFormats)
	page = bytes.Replace(page, []byte("/*errors*/{}"), e, 1)
	// the Markdown parser travels in the page: it is one file everywhere, and nothing is fetched
	lib, _ := assets.ReadFile("vendor/markdown-it.min.js")
	page = bytes.Replace(page, []byte("/*animals*/"), []byte(animalStyle()), 1)
	page = bytes.Replace(page, []byte("<!--help-->"), []byte(pagestyle.HelpScript()), 1)
	page = bytes.Replace(page, []byte("/*markdown-it*/"), lib, 1)
	i := bytes.LastIndex(page, []byte("</body>"))
	if i < 0 {
		return page
	}
	return append(page[:i:i], append([]byte("<script>"+pagestyle.ChaseJS+"</script>"), page[i:]...)...)
}()

// HubApp is the script that turns Index into the hub's /app/.
var HubApp, _ = assets.ReadFile("hubapp.js")

// Admin is the server-side administration page.
var Admin, _ = assets.ReadFile("admin.html")

// Request is the public "ask for access" page.
var Request, _ = assets.ReadFile("request.html")

// Console is the page of the console (working copies on the server).
var Console, _ = assets.ReadFile("console.html")

// AdminIcon is the icon of the administration site.
var AdminIcon, _ = assets.ReadFile("admin-icon.svg")

// FS serves the UI as a filesystem with index.html at its root (for Wails).
var FS fs.FS = fstest.MapFS{
	"index.html":     {Data: Index},
	"admin.html":     {Data: Admin},
	"admin-icon.svg": {Data: AdminIcon},
	"request.html":   {Data: Request},
}

// animalStyle gives each view of the app its animal, as pagestyle gives each page: the cat
// with the projects, the mouse where one asks, the dog with one's account and the rights.
// The start screen has all four already.
func animalStyle() string {
	at := func(who string) string { return `url("` + pagestyle.AnimalURL(who) + `")` }
	return `.page::after,body:has(#side[hidden]) #view::after{content:"";display:block;height:34px;margin-top:1.5rem;opacity:.75;position:relative;z-index:30;transform:translate(var(--cm-x,0),var(--cm-y,0));background:` +
		at(pagestyle.Cat) + ` right center/contain no-repeat}[dir=rtl] .page::after,[dir=rtl] #view::after{background-position:left center}` +
		`#page-requests::after{background-image:` + at(pagestyle.Mouse) + `}#page-signin::after{background-image:` + at(pagestyle.Dog) + `}` +
		`@media print{.page::after,#view::after{display:none!important}}`
}

// Each of the other pages says where its animal goes.
func init() {
	for _, page := range []*[]byte{&Admin, &Request, &Console} {
		for _, who := range []string{pagestyle.Dog, pagestyle.Mouse, pagestyle.Cat} {
			*page = bytes.Replace(*page, []byte("<!--animal:"+who+"-->"), []byte(pagestyle.Animal(who)), 1)
		}
	}
}
