package adminsrv

import (
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// /admin/ in a browser is the way in to the three administrations: of ConfigMagic itself
// (Hub Admin), of a project's accounts (Project Admin) and of its repository (Fossil Setup).

var portalWords = map[string]map[string]string{
	"ar": {"new": "مشروع جديد", "title": "الإدارة", "hub": "ConfigMagic ككل: المديرون والمشاريع الجديدة.", "projects": "مشاريعك", "hubprojects": "المشاريع", "ask": "طلبات الوصول", "hubpage": "العودة إلى المشاريع"},
	"en": {"new": "New project", "title": "Administration", "hub": "ConfigMagic as a whole: administrators, new projects.", "projects": "Your projects", "hubprojects": "Projects", "ask": "Access requests", "hubpage": "Back to the projects"},
	"fr": {"new": "Nouveau projet", "title": "Administration", "hub": "ConfigMagic dans son ensemble : administrateurs, nouveaux projets.", "projects": "Vos projets", "hubprojects": "Projets", "ask": "Demandes d’accès", "hubpage": "Retour aux projets"},
	"es": {"new": "Proyecto nuevo", "title": "Administración", "hub": "ConfigMagic en su conjunto: administradores, proyectos nuevos.", "projects": "Sus proyectos", "hubprojects": "Proyectos", "ask": "Solicitudes de acceso", "hubpage": "Volver a los proyectos"},
	"ru": {"new": "Новый проект", "title": "Администрирование", "hub": "ConfigMagic в целом: администраторы, новые проекты.", "projects": "Ваши проекты", "hubprojects": "Проекты", "ask": "Запросы доступа", "hubpage": "К проектам"},
}

// adminPortal answers for a signed-in person who administers something (the others have been
// sent to ask for access).
func (s *Server) adminPortal(w http.ResponseWriter, r *http.Request, email string) {
	lang := pagestyle.LangFor(w, r)
	words := portalWords[lang]
	list, global := s.visible(email)
	var b strings.Builder
	// an earlier bookmark of the server pane
	b.WriteString(`<script>if(location.hash==="#server")location.replace("/hub/admin/#server")</script>`)
	if global {
		b.WriteString(`<p><a class="big" href="/hub/admin/">Hub Admin</a> · <a href="/hub/setup">Hub Setup</a> · <a href="/admin/permissions/new">` + words["new"] + `</a></p><p class="muted">` + words["hub"] + `</p>`)
	}
	if len(list) > 0 {
		title := words["projects"]
		if global {
			title = words["hubprojects"]
		}
		b.WriteString(`<h2>` + title + `</h2><ul>`)
		for _, p := range list {
			name := s.urlName(p)
			fossil := FossilPrefix + "/" + (&url.URL{Path: name}).EscapedPath() + "/setup/"
			b.WriteString(`<li><strong><a href="/app/` + html.EscapeString((&url.URL{Path: name}).EscapedPath()) + `">` + html.EscapeString(name) + `</a></strong> · <a href="` + html.EscapeString(s.adminPath(name)) + `">Project Admin</a> · <a href="` + html.EscapeString(fossil) + `">Fossil Setup</a></li>`)
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`<p><a href="/admin/permissions">` + words["ask"] + `</a> · <a href="/hub/">` + words["hubpage"] + `</a></p>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(pagestyle.PageFor(r, lang, words["title"], b.String(), pagestyle.Account{Email: email})))
}
