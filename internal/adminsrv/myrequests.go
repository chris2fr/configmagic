package adminsrv

import (
	"html"
	"net/http"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// Where something a person asked for stands.
const (
	mineWaiting = "waiting"  // nobody has answered
	mineAccept  = "accepted" // the access is theirs, or the project is made or about to be
	mineRefused = "refused"
	mineFailed  = "failed" // accepted, but the project could not be made
)

type myRequest struct {
	Kind  string `json:"kind"` // "access" or "project"
	Name  string `json:"name"`
	State string `json:"state"`
	Date  string `json:"date"`
}

// myRequests is what this person has asked for, the newest first: the last request for each
// project, never anybody else's.
func (s *Server) myRequests(email string) []myRequest {
	last := map[string]myRequest{}
	keep := func(q myRequest) {
		if k := q.Kind + " " + q.Name; q.Date >= last[k].Date {
			last[k] = q
		}
	}
	for _, q := range s.requests() {
		if q.Email != email {
			continue
		}
		state := map[string]string{statWaiting: mineWaiting, statAccepted: mineAccept, statRefused: mineRefused}[q.Status]
		if state != "" {
			keep(myRequest{Kind: "access", Name: s.urlName(q.Project), State: state, Date: q.Date})
		}
	}
	for _, q := range s.projectRequests() {
		if q.Email != strings.ToLower(email) {
			continue
		}
		state := map[string]string{statWaiting: mineWaiting, "accepte": mineAccept, "cree": mineAccept, "refuse": mineRefused, "erreur": mineFailed, "efface": mineFailed}[q.Status]
		if state != "" {
			keep(myRequest{Kind: "project", Name: q.Name, State: state, Date: q.Date})
		}
	}
	out := []myRequest{}
	for _, q := range last {
		out = append(out, q)
	}
	slices.SortFunc(out, func(a, b myRequest) int { return strings.Compare(b.Date+b.Name, a.Date+a.Name) })
	return out
}

// mineWords: the title, the two kinds, the four states, nothing yet, and the ways to ask.
var mineWords = map[string]map[string]string{
	"en": {"title": "Your requests", "access": "Access to", "project": "New project", mineWaiting: "waiting", mineAccept: "accepted", mineRefused: "refused", mineFailed: "could not be made", "none": "You have asked for nothing yet.", "ask": "Ask for access", "new": "Create a project", "all": "All projects"},
	"fr": {"title": "Vos demandes", "access": "Accès à", "project": "Nouveau projet", mineWaiting: "en attente", mineAccept: "acceptée", mineRefused: "refusée", mineFailed: "n’a pas pu être créé", "none": "Vous n’avez encore rien demandé.", "ask": "Demander l’accès", "new": "Créer un projet", "all": "Tous les projets"},
	"es": {"title": "Sus peticiones", "access": "Acceso a", "project": "Proyecto nuevo", mineWaiting: "en espera", mineAccept: "aceptada", mineRefused: "rechazada", mineFailed: "no se pudo crear", "none": "Todavía no ha pedido nada.", "ask": "Pedir acceso", "new": "Crear un proyecto", "all": "Todos los proyectos"},
	"ru": {"title": "Ваши запросы", "access": "Доступ к", "project": "Новый проект", mineWaiting: "ожидает", mineAccept: "принят", mineRefused: "отклонён", mineFailed: "не удалось создать", "none": "Вы ещё ничего не запрашивали.", "ask": "Запросить доступ", "new": "Создать проект", "all": "Все проекты"},
	"ar": {"title": "طلباتك", "access": "الوصول إلى", "project": "مشروع جديد", mineWaiting: "قيد الانتظار", mineAccept: "مقبول", mineRefused: "مرفوض", mineFailed: "تعذّر إنشاؤه", "none": "لم تطلب شيئًا بعد.", "ask": "طلب الوصول", "new": "إنشاء مشروع", "all": "كل المشاريع"},
}

// myRequestsPage is /hub/app/requests/.
func (s *Server) myRequestsPage(w http.ResponseWriter, r *http.Request, email string) {
	lang := pagestyle.LangFor(w, r)
	t := mineWords[lang]
	if t == nil {
		t = mineWords["en"]
	}
	var b strings.Builder
	b.WriteString(s.hubMenu("/hub/app/requests/", email, lang))
	list := s.myRequests(email)
	if len(list) == 0 {
		b.WriteString(`<p>` + t["none"] + `</p>`)
	} else {
		b.WriteString(`<ul class="list">`)
		for _, q := range list {
			name := html.EscapeString(q.Name)
			if q.State == mineAccept && s.isProject(s.fullName(q.Name)) {
				name = `<a href="/app/` + name + `">` + name + `</a>`
			}
			date, _, _ := strings.Cut(q.Date, "T")
			b.WriteString(`<li>` + t[q.Kind] + ` <b>` + name + `</b> · ` + t[q.State] + ` <small>` + html.EscapeString(date) + `</small></li>`)
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`<p><a href="/hub/app/access/">` + t["ask"] + `</a>`)
	if s.mayCreateProjects() {
		b.WriteString(` · <a href="/hub/app/new/">` + t["new"] + `</a>`)
	}
	b.WriteString(` · <a href="/hub/app/">` + t["all"] + `</a></p>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(pagestyle.PageFor(r, lang, t["title"], b.String(), pagestyle.Account{Email: email, SignIn: "/hub/app/requests/"})))
}
