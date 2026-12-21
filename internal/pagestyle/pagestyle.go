// Package pagestyle is the look of the small pages the server writes itself (the project list,
// "no access", the sign-in form): the same violet and greys as the administration site and the
// website, light and dark, so the sites feel like one. Keep it in step with web/admin.html.
package pagestyle

import (
	"html"
	"strings"
)

// CSS is the style sheet (no scripts, nothing fetched).
const CSS = `:root{--bg:#f6f7f9;--fg:#1b1f24;--muted:#667085;--card:#fff;--line:#dde1e7;--accent:#5b3fd1;--bad:#b42318;color-scheme:light dark;font:16px/1.45 system-ui,sans-serif}
@media (prefers-color-scheme:dark){:root{--bg:#14161a;--fg:#e8eaed;--muted:#9aa3b2;--card:#1e2127;--line:#2f343c;--accent:#7357e4;--bad:#f97066}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--fg);padding:max(12px,env(safe-area-inset-top)) max(12px,env(safe-area-inset-right)) max(12px,env(safe-area-inset-bottom)) max(12px,env(safe-area-inset-left))}
main{max-width:40rem;margin:0 auto}
h1{font-size:1.25rem;margin:.5rem 0}
a{color:var(--accent)}@media (prefers-color-scheme:dark){a{color:#b9aef7}}
:focus-visible{outline:3px solid #f5b400;outline-offset:2px}
.muted{color:var(--muted)}.err{color:var(--bad)}
ul.list{list-style:none;padding:0;margin:1rem 0;display:flex;flex-direction:column;gap:8px}
ul.list li{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 12px}
ul.list small{color:var(--muted)}
label{display:block;margin:1rem 0 .25rem;color:var(--muted);font-size:.9rem}
input,button{font:inherit;min-height:44px;padding:8px 12px;border:1px solid var(--line);border-radius:8px;background:var(--card);color:var(--fg)}
input{width:100%}
button{cursor:pointer;margin-top:1.5rem}button.primary,button[type=submit]{background:var(--accent);border-color:var(--accent);color:#fff}
.sites{margin:2rem 0 1rem;font-size:.85rem;color:var(--muted)}.sites a{color:inherit;margin:0 .35rem}
@media (prefers-reduced-motion:reduce){*{transition:none!important;animation:none!important}}`

// sites are the ConfigMagic sites, linked at the bottom of every page.
var sites = [][2]string{{"www", "https://www.configmagic.com/"}, {"Fossil", "https://fossil.configmagic.com/"}, {"Admin", "https://admin.configmagic.com/"}}

// Page wraps body (already safe HTML) in a complete page. lang is "en", "fr" or "ru"; the title is escaped.
func Page(lang, title, body string) string {
	if lang != "fr" && lang != "ru" {
		lang = "en"
	}
	var nav strings.Builder
	for _, s := range sites {
		nav.WriteString(`<a href="` + s[1] + `">` + s[0] + `</a>`)
	}
	acces := "Access"
	switch lang {
	case "fr":
		acces = "Accès"
	case "ru":
		acces = "Доступ"
	}
	nav.WriteString(`<a href="https://acces.configmagic.com/">` + acces + `</a>`)
	return `<!doctype html><html lang="` + lang + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` + html.EscapeString(title) + `</title><style>` + CSS + `</style></head>
<body><main>` + body + `<nav class="sites" aria-label="ConfigMagic">` + nav.String() + `</nav></main></body></html>`
}
