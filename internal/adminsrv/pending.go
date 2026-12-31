package adminsrv

import (
	"html"
	"strings"
)

// A request still without an answer.
type pendingItem struct {
	Kind string `json:"kind"`           // "access" to a project, or a new "project"
	Name string `json:"name"`           // the project
	From string `json:"from,omitempty"` // who asks, told only to those who answer
	Date string `json:"date"`
}

// pending is what waits for email's answer, and what of their own still waits for one.
// Access requests are answered by the project's administrators and the Hub Admins, new
// projects by the Hub Admins.
func (s *Server) pending(email string) (decide, mine []pendingItem) {
	email = strings.ToLower(email)
	decide, mine = []pendingItem{}, []pendingItem{}
	global := s.isGlobalAdmin(email)
	admin := map[string]bool{} // per project, asked once
	for _, q := range s.requests() {
		if q.Status != statWaiting || !s.isProject(q.Project) {
			continue
		}
		may, seen := admin[q.Project]
		if !seen {
			may = global
			if !may {
				us, err := s.users(q.Project)
				may = err == nil && isProjectAdmin(us, email)
			}
			admin[q.Project] = may
		}
		if may {
			decide = append(decide, pendingItem{Kind: "access", Name: s.urlName(q.Project), From: q.Email, Date: q.Date})
		}
	}
	if global {
		for _, q := range s.projectRequests() {
			if q.Status == statWaiting {
				decide = append(decide, pendingItem{Kind: "project", Name: q.Name, From: q.Email, Date: q.Date})
			}
		}
	}
	for _, q := range s.myRequests(email) {
		if q.State == mineWaiting {
			mine = append(mine, pendingItem{Kind: q.Kind, Name: q.Name, Date: q.Date})
		}
	}
	return decide, mine
}

var pendingWords = map[string]map[string]string{
	"en": {"decide": "To decide", "mine": "My requests waiting for an answer", "access": "Access to", "project": "New project", "more": "See all"},
	"fr": {"decide": "À décider", "mine": "Mes demandes en attente", "access": "Accès à", "project": "Nouveau projet", "more": "Tout voir"},
	"es": {"decide": "Por decidir", "mine": "Mis solicitudes pendientes", "access": "Acceso a", "project": "Proyecto nuevo", "more": "Ver todo"},
	"ru": {"decide": "Ждут решения", "mine": "Мои запросы без ответа", "access": "Доступ к", "project": "Новый проект", "more": "Показать все"},
	"ar": {"decide": "بانتظار قرارك", "mine": "طلباتي التي تنتظر الرد", "access": "الوصول إلى", "project": "مشروع جديد", "more": "عرض الكل"},
}

const pendingShown = 5

// pendingHTML is the two lists as the dashboard shows them, or nothing when both are empty.
func pendingHTML(lang string, decide, mine []pendingItem) string {
	words := pendingWords[lang]
	if words == nil {
		words = pendingWords["en"]
	}
	var b strings.Builder
	for _, l := range []struct {
		title, at string
		items     []pendingItem
	}{{"decide", "/hub/admin/", decide}, {"mine", "/hub/p/requests/", mine}} {
		if len(l.items) == 0 {
			continue
		}
		b.WriteString(`<h3>` + words[l.title] + `</h3><ul class="feed">`)
		for _, q := range l.items[:min(len(l.items), pendingShown)] {
			date, _, _ := strings.Cut(q.Date, "T")
			b.WriteString(`<li><a href="` + l.at + `"><span class="kind">` + words[q.Kind] + `</span> <bdi>` + html.EscapeString(q.Name) + `</bdi></a><small>`)
			if q.From != "" {
				b.WriteString(`<bdi>` + html.EscapeString(q.From) + `</bdi> · `)
			}
			b.WriteString(html.EscapeString(date) + `</small></li>`)
		}
		b.WriteString(`</ul>`)
		if len(l.items) > pendingShown {
			b.WriteString(`<p><a href="` + l.at + `">` + words["more"] + `</a></p>`)
		}
	}
	return b.String()
}
