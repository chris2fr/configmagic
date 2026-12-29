package adminsrv

// The menu the website, the Hub's front page and /app/ share, and /app/'s own page: how to use
// the apps, and the person's projects to open in the browser.

import (
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

const menuStyle = `<style>nav.hub-menu{display:flex;flex-wrap:wrap;align-items:center;gap:.25rem;max-width:none;background:#0e6f68;border-radius:.5rem;padding:.4rem .5rem;margin-bottom:1rem}nav.hub-menu a,nav.hub-menu b,nav.hub-menu summary{color:#fff;text-decoration:none;font-size:.95rem;font-weight:400;padding:.35rem .75rem;border-radius:4px}nav.hub-menu a:hover,nav.hub-menu a[aria-current],nav.hub-menu b,nav.hub-menu summary:hover{background:#083f3b;color:#fff}nav.hub-menu details{position:relative;margin-inline-start:auto}nav.hub-menu summary{cursor:pointer;list-style:none}nav.hub-menu details>div{position:absolute;inset-inline-end:0;z-index:40;display:flex;flex-direction:column;white-space:nowrap;background:#0e6f68;border:1px solid #083f3b;border-radius:.4rem;padding:.3rem;box-shadow:0 6px 18px rgba(0,0,0,.25)}@media (max-width:40rem){nav.hub-menu a,nav.hub-menu b,nav.hub-menu summary{display:flex;align-items:center;min-height:2.6rem;padding:0 .6rem;font-size:.9rem}}nav.hub-menu.hub-sub{background:#e3f1ef;border-bottom:1px solid #b7d8d4;margin-top:-.75rem}nav.hub-sub a,nav.hub-sub b,nav.hub-sub summary{color:#083f3b}nav.hub-sub a:hover,nav.hub-sub a[aria-current],nav.hub-sub b,nav.hub-sub summary:hover{background:#c7e5e1;color:#083f3b}nav.hub-sub details>div{background:#e3f1ef;border-color:#b7d8d4}@media (prefers-color-scheme:dark){nav.hub-menu.hub-sub{background:#10302d;border-bottom-color:#1d4a45}nav.hub-sub a,nav.hub-sub b,nav.hub-sub summary{color:#d5efec}nav.hub-sub a:hover,nav.hub-sub a[aria-current],nav.hub-sub b,nav.hub-sub summary:hover{background:#1d4a45;color:#d5efec}nav.hub-sub details>div{background:#10302d;border-color:#1d4a45}}@media print{nav.hub-menu{display:none}}</style>`

// Home is a house; the others keep one name in every language.
var homeWord = map[string]string{"en": "Home", "fr": "Accueil", "es": "Inicio", "ru": "Главная", "ar": "الرئيسية"}

const homeIcon = `<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-3px"><path d="M4 11l8-7 8 7"/><path d="M6 9.5V20h12V9.5"/><path d="M10 20v-6h4v6"/></svg>`

// hubMenu is the menu as this person (email "" for a visitor) may use it, on the page at path.
func (s *Server) hubMenu(path, email, lang string) string {
	if !s.hub {
		return ""
	}
	home := homeWord[lang]
	if home == "" {
		home = homeWord["en"]
	}
	var b strings.Builder
	b.WriteString(menuStyle + `<nav class="hub-menu" aria-label="ConfigMagic Hub">`)
	add := func(address, label string) {
		named := ""
		if address == "/www/" {
			label, named = homeIcon, ` title="`+home+`" aria-label="`+home+`"`
		}
		if path == address || strings.HasPrefix(path, strings.TrimSuffix(address, "/")+"/") {
			if path == address || address == "/www/" {
				b.WriteString(`<b aria-current="page"` + named + `>` + label + `</b>`)
			} else { // somewhere under it: marked, and the way back up
				b.WriteString(`<a aria-current="true" href="` + address + `"` + named + `>` + label + `</a>`)
			}
			return
		}
		b.WriteString(`<a href="` + address + `"` + named + `>` + label + `</a>`)
	}
	add("/www/", "")
	add("/hub/", "Hub")
	add("/hub/app/", "Projects")
	global := email != "" && s.isGlobalAdmin(email)
	setup := global
	var may rights
	if p := s.hubProject(); p != "" && (email != "" || s.visibility(p) == Public) {
		if us, err := s.users(p); err == nil {
			who := email
			if who == "" {
				who = "nobody"
			}
			may = rightsOf(us, strings.ToLower(who), global)
			for _, u := range us {
				setup = setup || email != "" && strings.EqualFold(u.Login, email) && strings.Contains(u.Caps, "s")
			}
		}
	}
	b.WriteString(`</nav>`)
	// the Hub's pages are a row of their own under "Hub", shown when one is there
	if path != "/hub" && !strings.HasPrefix(path, "/hub/") {
		return b.String()
	}
	b.WriteString(`<nav class="hub-menu hub-sub" aria-label="Hub">`)
	if email != "" || s.hubProject() != "" && s.visibility(s.hubProject()) == Public {
		add(HubUI+"/", "Hub Fossil")
	}
	if may.Chat {
		add("/hub/chat", "Hub Chat")
	}
	if s.hubProject() != "" && may.Code {
		add(HubUI+"/dir", "Hub Files")
	}
	if global {
		add("/hub/admin/", "Hub Admin")
	}
	// what only Fossil's pages have, and its Setup, which is for the few: under a gear
	if s.hubProject() != "" && (may.Code || setup || may.Wiki || may.Tickets || may.Forum) {
		b.WriteString(`<details><summary title="Hub Setup" aria-label="Hub Setup">&#9881;</summary><div>`)
		// the Hub's own wiki, tickets and forum are not a project's: they stay out of the way
		if may.Wiki {
			add("/hub/wiki", "Hub Wiki")
		}
		if may.Tickets {
			add("/hub/tickets", "Hub Tickets")
		}
		if may.Forum {
			add("/hub/forum", "Hub Forum")
		}
		if may.Code {
			add(HubUI+"/timeline", "Hub History")
		}
		if setup {
			add("/hub/setup", "Hub Setup")
		}
		b.WriteString(`</div></details>`)
	}
	b.WriteString(`</nav>`)
	return b.String()
}

var appWords = map[string]map[string]string{
	"ar": {"title": "تطبيق ConfigMagic", "install": "استخدمه على جهازك", "windows": "Windows وLinux: ثبّت تطبيق سطح المكتب.", "android": "Android: نزّل التطبيق واسمح بتثبيته.", "mac": "macOS: برنامج سطر الأوامر، ثم «configmagic gui».", "web": "لا حاجة إلى تثبيت: افتح مشروعًا هنا في المتصفح.", "download": "التنزيل والتعليمات", "yours": "مشاريعك", "remote": "عن بُعد", "local": "محلي", "none": "لا يوجد مشروع متاح لك بعد.", "signin": "سجّل الدخول لفتح مشاريعك", "connect": "اربط التطبيق المثبَّت بهذا الـHub"},
	"en": {"title": "The ConfigMagic app", "install": "Use it on your device", "windows": "Windows and Linux: install the desktop app.", "android": "Android: download the app and allow the installation.", "mac": "macOS: the command line program, then “configmagic gui”.", "web": "Nothing to install: open a project here, in the browser.", "download": "Download and instructions", "yours": "Your projects", "remote": "Remote", "local": "Local", "none": "No project is open to you yet.", "signin": "Sign in to open your projects", "connect": "Connect the installed app to this Hub"},
	"fr": {"title": "L’application ConfigMagic", "install": "L’utiliser sur votre appareil", "windows": "Windows et Linux : installez l’application de bureau.", "android": "Android : téléchargez l’application et autorisez l’installation.", "mac": "macOS : le programme en ligne de commande, puis « configmagic gui ».", "web": "Rien à installer : ouvrez un projet ici, dans le navigateur.", "download": "Téléchargement et instructions", "yours": "Vos projets", "remote": "Distant", "local": "Local", "none": "Aucun projet ne vous est encore ouvert.", "signin": "Se connecter pour ouvrir vos projets", "connect": "Relier l’application installée à ce Hub"},
	"es": {"title": "La aplicación ConfigMagic", "install": "Úsela en su dispositivo", "windows": "Windows y Linux: instale la aplicación de escritorio.", "android": "Android: descargue la aplicación y permita la instalación.", "mac": "macOS: el programa de línea de órdenes y luego «configmagic gui».", "web": "Nada que instalar: abra un proyecto aquí, en el navegador.", "download": "Descarga e instrucciones", "yours": "Sus proyectos", "remote": "Remoto", "local": "Local", "none": "Todavía no tiene ningún proyecto abierto.", "signin": "Inicie sesión para abrir sus proyectos", "connect": "Conectar la aplicación instalada a este Hub"},
	"ru": {"title": "Приложение ConfigMagic", "install": "Как использовать на вашем устройстве", "windows": "Windows и Linux: установите настольное приложение.", "android": "Android: скачайте приложение и разрешите установку.", "mac": "macOS: программа командной строки, затем «configmagic gui».", "web": "Ничего устанавливать не нужно: откройте проект здесь, в браузере.", "download": "Загрузка и инструкции", "yours": "Ваши проекты", "remote": "Удалённый", "local": "Локальный", "none": "Пока вам не открыт ни один проект.", "signin": "Войдите, чтобы открыть свои проекты", "connect": "Подключить установленное приложение к этому Hub"},
}

// appLanding is /app/: how to use the apps, readable by anyone, and, signed in, the projects.
func (s *Server) appLanding(w http.ResponseWriter, r *http.Request, asked string) {
	email, signed := s.identity(r)
	if !signed && r.URL.Query().Get("signin") != "" {
		if ch, ok := s.cfg.Auth.(auth.Challenger); ok && ch.Challenge(w, r) {
			return
		}
		http.Error(w, "sign in through the team's single sign-on", http.StatusUnauthorized)
		return
	}
	lang := pagestyle.LangFor(w, r)
	t := appWords[lang]
	if t == nil {
		t = appWords["en"]
	}
	site := lang
	if site != "fr" && site != "es" {
		site = "en"
	}
	download := "https://www.configmagic.com/" + site + "/download/"
	var b strings.Builder
	b.WriteString(s.hubMenu("/hub/app/", email, lang))
	// a visitor sees the public projects, to read; someone signed in, their own as well
	{
		who, heading := email, t["yours"]
		words := homeWords[lang]
		if words == nil {
			words = homeWords["en"]
		}
		if !signed {
			who, heading = "", words[Public]
		}
		host := r.Host
		if u, err := url.Parse(s.cfg.PublicURL); err == nil && u.Host != "" {
			host = u.Host
		}
		// the same tabs as the Hub's front page
		var reach []DirectoryEntry
		for _, e := range s.Directory(who) {
			if e.Role != "visitor" || e.Visibility == Public {
				reach = append(reach, e)
			}
		}
		of, tabs, tab := byKind(who, reach, asked)
		b.WriteString(homeCSS + `<h2>` + heading + `</h2>` + kindTabs(words, tabs, tab, hubTabs))
		n := 0
		for _, e := range of[tab] {
			n++
			name := s.urlName(e.Name)
			path := (&url.URL{Path: name}).EscapedPath()
			b.WriteString(`<li><b>` + html.EscapeString(name) + `</b> · <a href="/app/` + path + `">` + t["remote"] + `</a>` +
				// the installed app: the project's copy on this computer, cloned if there is none yet
				` · <a href="configmagic://` + html.EscapeString(host+"/f/"+path) + `">` + t["local"] + `</a>`)
			if s.console && (e.Role == "contributor" || e.Role == "administrator") {
				b.WriteString(` · <a href="/app/` + path + `/console">Console</a>`)
			}
			if e.Role == "administrator" {
				b.WriteString(` · <a href="` + html.EscapeString(s.adminPath(name)) + `">Project Admin</a>`)
			}
			if e.Description != "" {
				b.WriteString(`<br><small>` + html.EscapeString(e.Description) + `</small>`)
			}
			b.WriteString(`</li>`)
		}
		if n == 0 {
			b.WriteString(`<li>` + t["none"] + `</li>`)
		}
		b.WriteString(`</ul>`)
	}
	if signed {
		mine := mineWords[lang]
		if mine == nil {
			mine = mineWords["en"]
		}
		b.WriteString(`<p><a href="/hub/app/access/">` + mine["ask"] + `</a>`)
		if s.mayCreateProjects() {
			b.WriteString(` · <a href="/hub/app/new/">` + mine["new"] + `</a>`)
		}
		b.WriteString(` · <a href="/hub/app/requests/">` + mine["title"] + `</a></p>`)
	}
	if !signed {
		b.WriteString(`<p><a href="/hub/app/?signin=1">` + t["signin"] + `</a></p>`)
	}
	b.WriteString(`<h2 id="install">` + t["install"] + `</h2><ul><li>` + t["web"] + `</li><li>` + t["windows"] + `</li><li>` + t["android"] + `</li><li>` + t["mac"] + `</li></ul>`)
	b.WriteString(`<p><a href="` + download + `">` + t["download"] + `</a></p>`)
	if s.appSignIn() != "" {
		b.WriteString(`<p><a href="configmagic://connect?server=` + html.EscapeString(url.QueryEscape(s.cfg.PublicURL)) + `">` + t["connect"] + `</a></p>`)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(pagestyle.PageFor(r, lang, t["title"], b.String(), pagestyle.Account{Email: email, SignIn: "/hub/app/?signin=1"})))
}
