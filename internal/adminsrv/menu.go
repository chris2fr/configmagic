package adminsrv

// The menu the website, the Hub's front page and /p/ share, and /p/'s own page: how to use
// the apps, and the person's projects to open in the browser.

import (
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// The Hub's pages have no menu on top: their links sit in the footer, and the Hub's chat is a
// button at the bottom right.
const menuStyle = `<style>.cm-foot nav.hub-links{width:100%;flex-wrap:wrap;justify-content:center;gap:2px 8px;margin:0 0 .4rem}.cm-foot nav.hub-links>*{border:0!important;margin:0}.hub-chat{position:fixed;inset-inline-end:14px;bottom:14px;z-index:35;display:inline-flex;align-items:center;gap:.4rem;background:#5b3fd1;color:#fff !important;border-radius:999px;padding:.65rem 1.1rem;font-weight:600;text-decoration:none;box-shadow:0 6px 18px rgba(0,0,0,.3)}dialog.hub-chat-d{position:fixed;inset:auto 14px 14px auto;margin:0;width:min(26rem,calc(100vw - 28px));padding:0;border:1px solid #8884;border-radius:12px;overflow:hidden;background:Canvas;color:CanvasText;box-shadow:0 10px 30px rgba(0,0,0,.35)}[dir=rtl] dialog.hub-chat-d{inset:auto auto 14px 14px}dialog.hub-chat-d header{display:flex;justify-content:space-between;align-items:center;padding:.4rem .8rem;border-bottom:1px solid #8884;font-weight:600}dialog.hub-chat-d header button{border:0;background:none;color:inherit;font-size:1.3rem;cursor:pointer}dialog.hub-chat-d iframe{display:block;border:0;width:100%;height:min(70vh,34rem)}dialog.hub-chat-d p{padding:0 1rem}@media (max-width:40rem){body:has(a.hub-chat) footer.cm-foot{padding-bottom:4.5rem}}@media print{.hub-chat{display:none}}</style>`

// what the chat button's window says, and asks of someone who has not signed in
var chatWords = map[string][3]string{ // close, invitation, sign in
	"en": {"Close", "Sign in to join the Hub chat.", "Sign in"},
	"fr": {"Fermer", "Connectez-vous pour participer à la discussion du Hub.", "Se connecter"},
	"es": {"Cerrar", "Inicie sesión para participar en el chat del Hub.", "Iniciar sesión"},
	"ru": {"Закрыть", "Войдите, чтобы участвовать в чате Hub.", "Войти"},
	"ar": {"إغلاق", "سجّل الدخول للمشاركة في دردشة الـHub.", "تسجيل الدخول"},
}

// hubChat is the button that opens the Hub's chat in a window over the page. Without scripts it
// is a plain link.
func hubChat(signed bool, lang string) string {
	w, ok := chatWords[lang]
	if !ok {
		w = chatWords["en"]
	}
	body := `<iframe title="Hub Chat" data-src="/hub/chat?modal=1"></iframe>`
	at := "/hub/chat"
	if !signed {
		body = `<p>` + w[1] + `</p><p><a href="/?signin=1">` + w[2] + `</a></p>`
		at = "/?signin=1"
	}
	return `<nav aria-label="Hub Chat"><a class="hub-chat" href="` + at + `">&#128172; Hub Chat</a></nav><dialog class="hub-chat-d" aria-label="Hub Chat"><header>Hub Chat<button type="button" aria-label="` + w[0] + `">&#215;</button></header>` + body + `</dialog>` +
		`<script>(function(){var a=document.querySelector("a.hub-chat"),d=document.querySelector("dialog.hub-chat-d");if(!d.showModal)return;a.addEventListener("click",function(e){e.preventDefault();var f=d.querySelector("iframe");if(f&&!f.src)f.src=f.getAttribute("data-src");d.showModal()});d.querySelector("button").addEventListener("click",function(){d.close()})})()</script>`
}

// hubMenu gives the Hub's links, for the foot of a page, and its chat button, as this person
// (email "" for a visitor) may use them on the page at path. pagestyle.ToFooter places the links.
func (s *Server) hubMenu(path, email, lang string) string {
	if !s.hub {
		return ""
	}
	var b strings.Builder
	var links strings.Builder
	add := func(address, label string) {
		current := ""
		if path == address {
			current = ` aria-current="page"`
		}
		links.WriteString(`<a href="` + address + `"` + current + `>` + label + `</a>`)
	}
	global := email != "" && s.isGlobalAdmin(email)
	var may rights
	if p := s.hubProject(); p != "" && (email != "" || s.visibility(p) == Public) {
		if us, err := s.users(p); err == nil {
			who := email
			if who == "" {
				who = "nobody"
			}
			may = rightsOf(us, strings.ToLower(who), global)
		}
	}
	if s.hubProject() != "" {
		if may.Code {
			add(HubUI+"/dir", "Hub Files")
		}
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
		if may.Code {
			add("/hub/uv", "Hub Unversioned files")
		}
		if s.consoleForProject(s.hubProject()) && s.console && may.Code {
			add("/hub/console", "Hub Console")
		}
	}
	// last, Fossil's own interface: its Setup is reached from there
	if email != "" || s.hubProject() != "" && s.visibility(s.hubProject()) == Public {
		add(HubUI+"/", "Hub Fossil UI")
	}
	// The foot of the page has a second row for the part the reader is in. The website writes
	// its own; here is the Hub's.
	b.WriteString(menuStyle)
	if !strings.HasPrefix(path, "/www") {
		w, ok := footWords[lang]
		if !ok {
			w = footWords["en"]
		}
		var foot strings.Builder
		to := func(address, label string) {
			current := ""
			if path == address {
				current = ` aria-current="page"`
			}
			foot.WriteString(`<a href="` + address + `"` + current + `>` + label + `</a>`)
		}
		if email != "" {
			to("/hub/p/", w[0])
			to("/hub/p/"+Protected+"/", w[1])
		}
		to("/hub/p/"+Public+"/", w[2])
		b.WriteString(`<nav class="hub-links" aria-label="Hub">` + foot.String() + `</nav>`)
		// the Hub's own pages: its files, wiki, tickets, forum and so on, Fossil's interface
		// and, for its administrators, Hub Admin
		foot.Reset()
		foot.WriteString(links.String())
		if global {
			to("/hub/admin/", "Hub Admin")
		}
		if foot.Len() > 0 {
			b.WriteString(`<nav class="hub-links" aria-label="Hub pages">` + foot.String() + `</nav>`)
		}
	}
	// the website runs no script: a plain link there
	if strings.HasPrefix(path, "/www") && s.hubProject() != "" {
		b.WriteString(`<nav aria-label="Hub Chat"><a class="hub-chat" href="/hub/chat">💬 Hub Chat</a></nav>`)
	}
	// always in sight, but not on the chat's own page; a visitor is invited to sign in
	if path != "/hub/chat" && !strings.HasPrefix(path, "/www") && s.hubProject() != "" {
		b.WriteString(hubChat(email != "", lang))
	}
	return b.String()
}

// footWords: my projects, the group's, the public ones
var footWords = map[string][3]string{
	"en": {"My Projects", "Protected Projects", "Public Projects"},
	"fr": {"Mes projets", "Projets protégés", "Projets publics"},
	"es": {"Mis proyectos", "Proyectos protegidos", "Proyectos públicos"},
	"ru": {"Мои проекты", "Защищённые проекты", "Публичные проекты"},
	"ar": {"مشاريعي", "المشاريع المحمية", "المشاريع العامة"},
}

var appWords = map[string]map[string]string{
	"ar": {"title": "تطبيق Configmagic", "install": "استخدمه على جهازك", "windows": "Windows وLinux: ثبّت تطبيق سطح المكتب.", "android": "Android: نزّل التطبيق واسمح بتثبيته.", "mac": "macOS: برنامج سطر الأوامر، ثم «configmagic gui».", "web": "لا حاجة إلى تثبيت: افتح مشروعًا هنا في المتصفح.", "download": "التنزيل والتعليمات", "yours": "مشاريعك", "remote": "عن بُعد", "local": "فتح في التطبيق", "none": "لا يوجد مشروع متاح لك بعد.", "signin": "سجّل الدخول لفتح مشاريعك", "connect": "اربط التطبيق المثبَّت بهذا الـHub"},
	"en": {"title": "The Configmagic app", "install": "Use it on your device", "windows": "Windows and Linux: install the desktop app.", "android": "Android: download the app and allow the installation.", "mac": "macOS: the command line program, then “configmagic gui”.", "web": "Nothing to install: open a project here, in the browser.", "download": "Download and instructions", "yours": "Your projects", "remote": "Remote", "local": "Open in the app", "none": "No project is open to you yet.", "signin": "Sign in to open your projects", "connect": "Connect the installed app to this Hub"},
	"fr": {"title": "L’application Configmagic", "install": "L’utiliser sur votre appareil", "windows": "Windows et Linux : installez l’application de bureau.", "android": "Android : téléchargez l’application et autorisez l’installation.", "mac": "macOS : le programme en ligne de commande, puis « configmagic gui ».", "web": "Rien à installer : ouvrez un projet ici, dans le navigateur.", "download": "Téléchargement et instructions", "yours": "Vos projets", "remote": "Distant", "local": "Ouvrir dans l’application", "none": "Aucun projet ne vous est encore ouvert.", "signin": "Se connecter pour ouvrir vos projets", "connect": "Relier l’application installée à ce Hub"},
	"es": {"title": "La aplicación Configmagic", "install": "Úsela en su dispositivo", "windows": "Windows y Linux: instale la aplicación de escritorio.", "android": "Android: descargue la aplicación y permita la instalación.", "mac": "macOS: el programa de línea de órdenes y luego «configmagic gui».", "web": "Nada que instalar: abra un proyecto aquí, en el navegador.", "download": "Descarga e instrucciones", "yours": "Sus proyectos", "remote": "Remoto", "local": "Abrir en la aplicación", "none": "Todavía no tiene ningún proyecto abierto.", "signin": "Inicie sesión para abrir sus proyectos", "connect": "Conectar la aplicación instalada a este Hub"},
	"ru": {"title": "Приложение Configmagic", "install": "Как использовать на вашем устройстве", "windows": "Windows и Linux: установите настольное приложение.", "android": "Android: скачайте приложение и разрешите установку.", "mac": "macOS: программа командной строки, затем «configmagic gui».", "web": "Ничего устанавливать не нужно: откройте проект здесь, в браузере.", "download": "Загрузка и инструкции", "yours": "Ваши проекты", "remote": "Удалённый", "local": "Открыть в приложении", "none": "Пока вам не открыт ни один проект.", "signin": "Войдите, чтобы открыть свои проекты", "connect": "Подключить установленное приложение к этому Hub"},
}

// hubWords: the Hub's title, naming where it is, and what it is for
var hubWords = map[string][2]string{
	"en": {"%s on %s", "A central home for copies of your projects, shared with the people you choose."},
	"fr": {"%s sur %s", "Un lieu central pour des copies de vos projets, partagées avec les personnes que vous choisissez."},
	"es": {"%s en %s", "Un lugar central para copias de sus proyectos, compartidas con las personas que usted elija."},
	"ru": {"%s на %s", "Центральное место для копий ваших проектов, открытых тем, кого вы выберете."},
	"ar": {"%s على %s", "مكان مركزي لنسخ مشاريعك، تشاركها مع من تختار."},
}

// projectsWords: the list of projects, in the trail and as the page's title
var projectsWords = map[string][2]string{
	"en": {"Projects", "Projects on the Hub (%s)"},
	"fr": {"Projets", "Projets du Hub (%s)"},
	"es": {"Proyectos", "Proyectos del Hub (%s)"},
	"ru": {"Проекты", "Проекты на Hub (%s)"},
	"ar": {"المشاريع", "مشاريع الـ Hub (%s)"},
}

// projectsHeading titles /hub/p/ with what it lists and where.
func projectsHeading(page, host, lang string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return pagestyle.Heading(page, fmt.Sprintf(projectsWords[langOr(lang)][1], host), appWords[langOr(lang)]["title"])
}

// hubHeading gives the Hub's front page its trail and its title.
func (s *Server) hubHeading(page, host, lang string) string {
	words, ok := hubWords[lang]
	if !ok {
		words = hubWords["en"]
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	page = pagestyle.Heading(page, fmt.Sprintf(words[0], hubTitle(s.cfg.Discovery.Name), host), words[1])
	return pagestyle.Trail(page, pagestyle.Crumb{Label: "Hub", To: "/hub/"})
}

// appLanding is /p/: how to use the apps, readable by anyone, and, signed in, the projects.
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
	download := s.downloadPage(lang)
	var b strings.Builder
	b.WriteString(s.hubMenu("/hub/p/", email, lang))
	rememberLayout(w, r)
	b.WriteString(s.yourProjects(r, lang, email, signed, asked, hubTabs))
	if !signed {
		b.WriteString(`<p><a href="/hub/p/?signin=1">` + t["signin"] + `</a></p>`)
	}
	b.WriteString(`<h2 id="install">` + t["install"] + `</h2><ul><li>` + t["web"] + `</li><li>` + t["windows"] + `</li><li>` + t["android"] + `</li><li>` + t["mac"] + `</li></ul>`)
	b.WriteString(`<p><a href="` + download + `">` + t["download"] + `</a></p>`)
	if s.appSignIn() != "" {
		b.WriteString(`<p><a href="configmagic://connect?server=` + html.EscapeString(url.QueryEscape(s.cfg.PublicURL)) + `">` + t["connect"] + `</a></p>`)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	// the tab is named for the Hub; the page's own heading says what it is
	page := pagestyle.PageFor(r, lang, t["title"], b.String(), pagestyle.Account{Email: email, SignIn: "/hub/p/?signin=1"})
	page = pagestyle.Trail(page, pagestyle.Crumb{Label: "Hub", To: "/hub/"}, pagestyle.Crumb{Label: projectsWords[langOr(lang)][0], To: "/hub/p/"})
	page = projectsHeading(page, r.Host, lang)
	_, _ = w.Write([]byte(strings.Replace(page, "<title>"+t["title"]+"</title>", "<title>"+html.EscapeString(hubTitle(s.cfg.Discovery.Name))+"</title>", 1)))
}

// yourProjects is the list of projects as /hub/p/ and /hub/ show it: a tab for each kind,
// whose addresses start at at, and, signed in, the ways to ask for more. A visitor sees the
// public projects, to read; someone signed in, their own as well.
func (s *Server) yourProjects(r *http.Request, lang, email string, signed bool, asked, at string) string {
	t := appWords[lang]
	if t == nil {
		t = appWords["en"]
	}
	var b strings.Builder
	// on the Hub's front page, "My Projects" stands above the tabs
	if signed && at == "/hub/" {
		b.WriteString(s.yourProjects(r, lang, email, true, "", myPane))
	}
	{
		who, heading := email, t["yours"]
		words := homeWords[lang]
		if words == nil {
			words = homeWords["en"]
		}
		if !signed {
			who, heading = "", words[Public]
		}
		if at == "/hub/" { // the front page: the Hub's projects and one's own copies
			heading = words["both"]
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
		if at == "/hub/" { // the front page has a tab for the app, too
			tabs = append(tabs, localKind)
			if asked == localKind {
				tab = localKind
			}
		}
		item := func(e DirectoryEntry, team string) {
			name := s.urlName(e.Name)
			path := (&url.URL{Path: name}).EscapedPath()
			// the whole card opens the project, in this tab; the other links stand above it
			b.WriteString(`<li class="pcard"><b><a href="/p/` + path + `">` + html.EscapeString(name) + `</a></b>` +
				// the installed app: the project's copy on this computer, cloned if there is none yet
				` · <a href="configmagic://` + html.EscapeString(host+"/f/"+path) + `">` + t["local"] + `</a>`)
			if (e.Role == "contributor" || e.Role == "administrator") && s.consoleWanted(r, e.Name) {
				b.WriteString(` · <a href="/p/` + path + `/console">Console</a>`)
			}
			if e.Role == "administrator" {
				b.WriteString(` · <a href="` + html.EscapeString(s.adminPath(name)) + `">Project Admin</a>`)
			}
			if e.Description != "" {
				b.WriteString(`<br><small>` + html.EscapeString(e.Description) + `</small>`)
			}
			b.WriteString(team + `</li>`)
		}
		n := 0
		// "My Projects": those whose team the person is on, under five headings
		mine := signed && asked == "" && (at == hubTabs || at == myPane)
		if mine {
			foot, ok := footWords[lang]
			if !ok {
				foot = footWords["en"]
			}
			heads, ok := myWords[lang]
			if !ok {
				heads = myWords["en"]
			}
			layout := layoutOf(r)
			b.WriteString(homeCSS + `<h2>` + foot[0] + `</h2>` + layoutLinks(lang, layout))
			groups, with := s.myGroupsOf(email, reach)
			team := map[string]string{}
			var all []DirectoryEntry
			for g, list := range groups {
				for _, e := range list {
					team[e.Name] = teamLine(heads, myGroup(g), with[e.Name])
					all = append(all, e)
				}
			}
			show := func(list []DirectoryEntry) {
				dates := s.orderProjects(list, email, layout.sort)
				b.WriteString(`<ul class="list">`)
				for _, e := range list {
					n++
					note := team[e.Name]
					if !layout.grouped {
						note += `<br><small class="muted">` + words[e.Visibility] + `</small>`
					}
					if d := dates[e.Name]; d != "" {
						note += ` <small class="muted">` + d + ` UTC</small>`
					}
					item(e, note)
				}
				b.WriteString(`</ul>`)
			}
			if !layout.grouped {
				show(all)
			}
			for g, list := range groups {
				if layout.grouped && len(list) > 0 {
					b.WriteString(`<h3>` + heads[g] + `</h3>`)
					show(list)
				}
			}
			b.WriteString(`<ul class="list">`)
		} else {
			b.WriteString(homeCSS + `<h2>` + heading + `</h2>` + kindTabs(words, tabs, tab, at))
			for _, e := range of[tab] {
				n++
				item(e, "")
			}
			if tab == localKind {
				b.WriteString(`</ul>` + s.localTab(lang, r.UserAgent()) + `<ul class="list">`)
			} else if n == 0 {
				b.WriteString(`<li>` + t["none"] + `</li>`)
			}
		}
		// what was asked for and is still waiting for an answer
		if mine {
			for _, p := range s.requestable(email) {
				if p.Asked {
					n++
					b.WriteString(`<li><b>` + html.EscapeString(s.urlName(p.Name)) + `</b> · <a href="/hub/p/requests/">` + mineWords[langOr(lang)]["title"] + `</a></li>`)
				}
			}
		}
		if n == 0 && mine {
			b.WriteString(`<li>` + t["none"] + `</li>`)
		}
		b.WriteString(`</ul>`)
	}
	if at != myPane {
		b.WriteString(getAppScript(lang, s.downloadPage(lang)))
	}
	if signed && at != myPane {
		mine := mineWords[lang]
		if mine == nil {
			mine = mineWords["en"]
		}
		b.WriteString(`<p><a href="/hub/p/access/">` + mine["ask"] + `</a>`)
		if s.mayCreateProjects() {
			b.WriteString(` · <a href="/hub/p/new/">` + mine["new"] + `</a>`)
		}
		b.WriteString(` · <a href="/hub/p/requests/">` + mine["title"] + `</a></p>`)
	}
	return b.String()
}

// myPane asks yourProjects for "My Projects" alone.
const myPane = "mine"

// localKind is the front page's tab for the app.
const localKind = "local"

// langOr is lang when the pages of one's own requests are written in it, and English otherwise.
func langOr(lang string) string {
	if _, ok := mineWords[lang]; ok {
		return lang
	}
	return "en"
}

// downloadPage is where the website says how to get the app, in lang when it has it.
func (s *Server) downloadPage(lang string) string {
	if lang != "fr" && lang != "es" {
		lang = "en"
	}
	return "https://www.configmagic.com/" + lang + "/download/"
}

var getAppWords = map[string]string{"en": "Nothing opened? Get the app", "fr": "Rien ne s’ouvre ? Obtenir l’application", "es": "¿No se abre nada? Obtener la aplicación", "ru": "Ничего не открылось? Скачать приложение", "ar": "لم يُفتح شيء؟ احصل على التطبيق"}

// getAppScript offers the app under a link that should have opened it, when the page is
// still in front a moment later: a browser does not say whether anything took the link.
func getAppScript(lang, at string) string {
	words := getAppWords[lang]
	if words == "" {
		words = getAppWords["en"]
	}
	return `<script>if(!window.cmGetApp){window.cmGetApp=1;document.addEventListener('click',function(e){var a=e.target.closest&&e.target.closest('a[href^="configmagic:"]');if(!a)return;var gone=false,off=function(){gone=true};window.addEventListener('blur',off,{once:true});document.addEventListener('visibilitychange',off,{once:true});setTimeout(function(){var li=a.closest('li')||a.parentNode;if(gone||!document.hasFocus()||li.querySelector('.getapp'))return;var p=document.createElement('p');p.className='getapp';p.setAttribute('role','status');var l=document.createElement('a');l.href=` + jsText(at) + `;l.textContent=` + jsText(words) + `;p.appendChild(l);li.appendChild(p)},1500)})}</script>`
}

// jsText is s as a string in a script.
func jsText(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
