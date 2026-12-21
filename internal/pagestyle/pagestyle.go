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

// icon is the ConfigMagic logo (branding/icon.svg), inlined so every page is self-contained.
const icon = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA2NCA2NCIgcm9sZT0iaW1nIiBhcmlhLWxhYmVsbGVkYnk9InQiPgogIDx0aXRsZSBpZD0idCI+Q29uZmlnTWFnaWM8L3RpdGxlPgogIDxkZWZzPjxyYWRpYWxHcmFkaWVudCBpZD0ic3YiIGN4PSIwLjM1IiBjeT0iMC4zIiByPSIwLjkiPjxzdG9wIG9mZnNldD0iMCIgc3RvcC1jb2xvcj0iI2VlZjBmMCIvPjxzdG9wIG9mZnNldD0iMC42IiBzdG9wLWNvbG9yPSIjYmNjMGMwIi8+PHN0b3Agb2Zmc2V0PSIxIiBzdG9wLWNvbG9yPSIjOGY5MzkzIi8+PC9yYWRpYWxHcmFkaWVudD48L2RlZnM+CiAgPHJlY3Qgd2lkdGg9IjY0IiBoZWlnaHQ9IjY0IiByeD0iMTQiIGZpbGw9InVybCgjc3YpIi8+PHJlY3QgeD0iMiIgeT0iMiIgd2lkdGg9IjYwIiBoZWlnaHQ9IjYwIiByeD0iMTIiIGZpbGw9Im5vbmUiIHN0cm9rZT0iI2I1ZTNiMCIgc3Ryb2tlLXdpZHRoPSIzIi8+PGcgc3Ryb2tlPSIjMmYzMzUwIiBzdHJva2Utd2lkdGg9IjMuNCIgc3Ryb2tlLWxpbmVqb2luPSJyb3VuZCIgc3Ryb2tlLWxpbmVjYXA9InJvdW5kIj48cGF0aCBkPSJNMTEgMzggTDEzIDI0IEwyMyAzMnogTTUzIDM4IEw1MSAyNCBMNDEgMzJ6IiBmaWxsPSIjYWViNWM2Ii8+PGVsbGlwc2UgY3g9IjMyIiBjeT0iNDMiIHJ4PSIyMSIgcnk9IjE1IiBmaWxsPSIjYWViNWM2Ii8+PHBhdGggZD0iTTIyIDMyIEwyNCA2IEg0MCBMNDIgMzJ6IiBmaWxsPSIjZmZmZGY2Ii8+PC9nPjxwYXRoIGQ9Ik0yMy40IDE0IEg0MC42IEw0MS4yIDIxIEgyMi44eiBNMjIuNiAyNiBINDEuNCBMNDEuOCAzMiBIMjIuMnoiIGZpbGw9IiNkNjNiM2IiLz48cGF0aCBkPSJNMjIgMzIgTDI0IDYgSDQwIEw0MiAzMnoiIGZpbGw9Im5vbmUiIHN0cm9rZT0iIzJmMzM1MCIgc3Ryb2tlLXdpZHRoPSIzLjQiIHN0cm9rZS1saW5lam9pbj0icm91bmQiLz48ZWxsaXBzZSBjeD0iMzIiIGN5PSIzMiIgcng9IjI1IiByeT0iNC41IiBmaWxsPSIjZDYzYjNiIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMy40Ii8+PGNpcmNsZSBjeD0iMjQiIGN5PSI0MyIgcj0iNC42IiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi40Ii8+PGNpcmNsZSBjeD0iNDAiIGN5PSI0MyIgcj0iNC42IiBmaWxsPSIjZThmZjdhIiBzdHJva2U9IiMyZjMzNTAiIHN0cm9rZS13aWR0aD0iMi40Ii8+PGVsbGlwc2UgY3g9IjI0IiBjeT0iNDMiIHJ4PSIxLjUiIHJ5PSIzLjYiIGZpbGw9IiMxYjEwMzAiLz48ZWxsaXBzZSBjeD0iNDAiIGN5PSI0MyIgcng9IjEuNSIgcnk9IjMuNiIgZmlsbD0iIzFiMTAzMCIvPjxwYXRoIGQ9Ik0yOS41IDQ5IGg1IGwtMi41IDN6IiBmaWxsPSIjZmY3YWEyIi8+Cjwvc3ZnPgo="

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
	edited := map[string]string{"en": "Edited by", "fr": "Édité par", "ru": "Издатель:"}[lang]
	return `<!doctype html><html lang="` + lang + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` + html.EscapeString(title) + `</title><link rel="icon" href="` + icon + `"><style>` + CSS + `.brand{display:inline-block;margin:0 0 1rem}.brand img{width:40px;height:40px;display:block}.sites .editor{display:block;margin-top:.4rem}</style></head>
<body><main><a class="brand" href="https://www.configmagic.com/"><img src="` + icon + `" alt="ConfigMagic" width="40" height="40"></a>` + body + `<nav class="sites" aria-label="ConfigMagic">` + nav.String() + `<span class="editor">` + edited + ` <a href="https://resdigita.org/">resdigita.org</a></span></nav></main></body></html>`
}
