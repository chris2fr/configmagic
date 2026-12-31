package pagestyle

// The language menu and the sign-in at the top right of a page: no scripts, since some of these
// pages allow none.

import (
	"html"
	"net/http"
	"slices"
	"strings"
)

// Account is who reads a page: signed in as Email, or not, and then SignIn is where to do so.
type Account struct {
	Email  string
	SignIn string
	// Offer are the languages this page can be read in; none named: all of the Hub's own
	Offer []string
}

const toolsCSS = `.cm-tools{margin-inline-start:auto;display:flex;align-items:center;gap:.5rem}.cm-tools details{position:relative}.cm-tools summary,.cm-tools a.cm-signin{display:flex;align-items:center;gap:.45rem;min-height:2.2rem;padding:0 .7rem;border:1px solid #6a5bb5;border-radius:.6rem;color:#fff;cursor:pointer;list-style:none;text-decoration:none;font-size:.95rem}.cm-tools summary::-webkit-details-marker{display:none}.cm-tools details>div{position:absolute;right:0;top:110%;z-index:20;min-width:11rem;display:flex;flex-direction:column;background:var(--card);color:var(--fg);border:1px solid var(--line);border-radius:10px;padding:.35rem;white-space:nowrap}.cm-tools details>div>*{padding:.45rem .6rem}.cm-tools details>div a{color:var(--fg);text-decoration:none}.cm-tools details>div b{color:var(--accent)}@media print{.cm-tools{display:none}}`

const globeIcon = `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 5.5h11M8 3v2.5M11.5 5.5C10.5 10 7 13.5 3 15M5.5 9c1.5 2.8 3.8 4.8 6.5 6"/><path d="M12 21l4.5-10L21 21M13.6 17.5h5.8"/></svg>`

const personIcon = `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="8" r="4"/><path d="M4 21c0-4.4 3.6-7 8-7s8 2.6 8 7"/></svg>`

var toolWords = map[string][3]string{ // language, sign in, sign out
	"ar": {"اللغة", "تسجيل الدخول", "تسجيل الخروج"},
	"en": {"Language", "Sign in", "Sign out"},
	"fr": {"Langue", "Se connecter", "Se déconnecter"},
	"es": {"Idioma", "Iniciar sesión", "Cerrar sesión"},
	"ru": {"Язык", "Войти", "Выйти"},
}

// languageLink is this page in another language: the same address, asked for in it. A website
// page that keeps its language in the address (/www/fr/…) goes to that folder.
func languageLink(r *http.Request, lang string, offered []string) string {
	path := r.URL.EscapedPath()
	// (Russian and Arabic only where the website is known to have them)
	if rest, ok := strings.CutPrefix(path, "/www/"); ok && (lang != "ru" && lang != "ar" || slices.Contains(offered, lang)) {
		if first, after, _ := strings.Cut(rest, "/"); first == "en" || first == "fr" || first == "es" || first == "ru" || first == "ar" {
			path = "/www/" + lang + "/" + after
		}
	}
	q := r.URL.Query()
	q.Set("lang", lang)
	return path + "?" + q.Encode()
}

func tools(r *http.Request, lang string, who Account) string {
	t, ok := toolWords[lang]
	if !ok {
		t = toolWords["en"]
	}
	var b strings.Builder
	b.WriteString(`<span class="cm-tools"><details><summary title="` + t[0] + `" aria-label="` + t[0] + `">` + globeIcon + `</summary><div>`)
	for _, l := range [][2]string{{"en", "English"}, {"fr", "Français"}, {"es", "Español"}, {"ru", "Русский"}, {"ar", "العربية"}} {
		if len(who.Offer) > 0 && !slices.Contains(who.Offer, l[0]) {
			continue // no language the page does not have
		}
		if l[0] == lang {
			b.WriteString(`<b>` + l[1] + `</b>`)
			continue
		}
		b.WriteString(`<a lang="` + l[0] + `" hreflang="` + l[0] + `" href="` + html.EscapeString(languageLink(r, l[0], who.Offer)) + `">` + l[1] + `</a>`)
	}
	b.WriteString(`</div></details>`)
	switch {
	case who.Email != "":
		name, _, _ := strings.Cut(who.Email, "@")
		b.WriteString(`<details><summary>` + personIcon + html.EscapeString(name) + `</summary><div><span>` + html.EscapeString(who.Email) + `</span><a href="/logout">` + t[2] + `</a></div></details>`)
	case who.SignIn != "":
		b.WriteString(`<a class="cm-signin" href="` + html.EscapeString(who.SignIn) + `">` + personIcon + t[1] + `</a>`)
	}
	b.WriteString(`</span>`)
	return b.String()
}

// Frame is the top of PageFor's pages alone (the bar with language and sign-in, and the title
// band), with its style, for a screen that is not made by Page but should sit among them.
func Frame(r *http.Request, lang, title string, who Account) (style, top string) {
	if _, ok := toolWords[lang]; !ok {
		lang = "en"
	}
	page := PageFor(r, lang, title, "", who)
	from, to := strings.Index(page, `<div class="cm-bar" role="region" aria-label="Configmagic">`), strings.Index(page, `<main>`)
	return `<style>` + Bar + toolsCSS + `</style>`, page[from:to]
}

// ToFooter moves a page's Hub links (each nav of class "hub-links", a row apiece) into its
// footer, or to its end when it has none.
func ToFooter(page string) string {
	rows := ""
	for {
		from := strings.Index(page, `<nav class="hub-links"`)
		if from < 0 {
			break
		}
		n := strings.Index(page[from:], `</nav>`)
		if n < 0 {
			break
		}
		rows += page[from : from+n+len(`</nav>`)]
		page = page[:from] + page[from+n+len(`</nav>`):]
	}
	if rows == "" {
		return page
	}
	at := strings.LastIndex(page, `</footer>`)
	if at < 0 {
		rows = `<footer class="cm-bar cm-foot">` + rows + `</footer>`
		at = strings.LastIndex(page, `</body>`)
	}
	if at < 0 {
		return page + rows
	}
	return page[:at] + rows + page[at:]
}

// PageFor is Page with the language menu and the reader's sign-in at the top right.
func PageFor(r *http.Request, lang, title, body string, who Account) string {
	if _, ok := toolWords[lang]; !ok {
		lang = "en"
	}
	page := Page(r.Host, r.URL.Path, lang, title, body)
	page = strings.Replace(page, "</style>", toolsCSS+"</style>", 1)
	return ToFooter(strings.Replace(page, "Configmagic</a></div>", "Configmagic</a>"+tools(r, lang, who)+"</div>", 1))
}
