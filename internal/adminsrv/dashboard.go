package adminsrv

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // the chosen time zone is known whatever the server has installed
)

// The top of the Hub's front page for someone signed in: a few figures, what happened lately in
// their projects, and where one goes from here. Each project shows only what their rights there
// let them read.

const (
	dashProjects = 40 // projects read for the page
	dashShown    = 15 // lines of activity
)

type dashEvent struct {
	entry
	project string
}

var dashWords = map[string]map[string]string{
	"en": {"dash": "Dashboard", "projects": "My projects", "week": "Changes in 7 days", "active": "Projects active this week", "asked": "My requests waiting", "recent": "Recent activity", "none": "Nothing has happened yet.", "all": "All", "ci": "Check-ins", "t": "Tickets", "w": "Wiki", "f": "Forum", "g": "Tags", "e": "Notes", "new": "New project", "access": "Ask for access", "chat": "Hub chat"},
	"fr": {"dash": "Tableau de bord", "projects": "Mes projets", "week": "Changements en 7 jours", "active": "Projets actifs cette semaine", "asked": "Mes demandes en attente", "recent": "Activité récente", "none": "Il ne s’est encore rien passé.", "all": "Tout", "ci": "Validations", "t": "Tickets", "w": "Wiki", "f": "Forum", "g": "Étiquettes", "e": "Notes", "new": "Nouveau projet", "access": "Demander un accès", "chat": "Chat du Hub"},
	"es": {"dash": "Panel", "projects": "Mis proyectos", "week": "Cambios en 7 días", "active": "Proyectos activos esta semana", "asked": "Mis solicitudes pendientes", "recent": "Actividad reciente", "none": "Todavía no ha pasado nada.", "all": "Todo", "ci": "Confirmaciones", "t": "Tickets", "w": "Wiki", "f": "Foro", "g": "Etiquetas", "e": "Notas", "new": "Nuevo proyecto", "access": "Pedir acceso", "chat": "Chat del Hub"},
	"ru": {"dash": "Обзор", "projects": "Мои проекты", "week": "Изменения за 7 дней", "active": "Активные проекты за неделю", "asked": "Мои запросы в ожидании", "recent": "Недавние события", "none": "Пока ничего не произошло.", "all": "Всё", "ci": "Фиксации", "t": "Тикеты", "w": "Вики", "f": "Форум", "g": "Метки", "e": "Заметки", "new": "Новый проект", "access": "Запросить доступ", "chat": "Чат Hub"},
	"ar": {"dash": "لوحة المتابعة", "projects": "مشاريعي", "week": "التغييرات خلال 7 أيام", "active": "المشاريع النشطة هذا الأسبوع", "asked": "طلباتي المنتظرة", "recent": "النشاط الأخير", "none": "لم يحدث شيء بعد.", "all": "الكل", "ci": "الإيداعات", "t": "التذاكر", "w": "الويكي", "f": "المنتدى", "g": "الوسوم", "e": "ملاحظات", "new": "مشروع جديد", "access": "طلب الوصول", "chat": "دردشة Hub"},
}

// the app's screen for each kind of event
var dashView = map[string]string{"ci": "history", "t": "tickets", "w": "wiki", "f": "forum", "g": "tags", "e": "history"}

var (
	dashTags = regexp.MustCompile(`<[^>]*>`)
	// Fossil's own words about a ticket carry its hash as a link
	dashHash = regexp.MustCompile(`\[[0-9a-f]{4,}(\|[0-9a-f]+)?\]\s*`)
)

// dashText is an event in one plain line.
func dashText(e entry) string {
	s := strings.TrimSpace(dashHash.ReplaceAllString(dashTags.ReplaceAllString(e.Comment, ""), ""))
	if e.Type == "w" {
		s = strings.TrimLeft(s, "+:-")
	}
	s, _, _ = strings.Cut(s, "\n")
	if r := []rune(s); len(r) > 110 {
		s = string(r[:110]) + "…"
	}
	return s
}

// activity reads the latest events of each project, a few projects at a time.
func (s *Server) activity(email string, projects []DirectoryEntry) []dashEvent {
	var (
		mu   sync.Mutex
		out  []dashEvent
		wg   sync.WaitGroup
		turn = make(chan struct{}, 4)
	)
	global := s.isGlobalAdmin(email)
	for _, p := range projects {
		wg.Add(1)
		turn <- struct{}{}
		go func(name string) {
			defer func() { <-turn; wg.Done() }()
			us, err := s.users(name)
			if err != nil {
				return
			}
			r, err := s.reader(name)
			if err != nil {
				return
			}
			list, err := r.history(rightsOf(us, email, global))
			if err != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for _, e := range list {
				out = append(out, dashEvent{e, name})
			}
		}(p.Name)
	}
	wg.Wait()
	slices.SortStableFunc(out, func(a, b dashEvent) int { return strings.Compare(b.Date, a.Date) })
	// the same thing said again by the same person the same day is one line, the newest
	said := map[string]bool{}
	return slices.DeleteFunc(out, func(e dashEvent) bool {
		day, _, _ := strings.Cut(e.Date, " ")
		k := strings.Join([]string{e.project, e.Type, e.User, day, dashText(e.entry)}, "\x00")
		again := said[k]
		said[k] = true
		return again
	})
}

func (s *Server) dashboard(r *http.Request, lang, email string, list []DirectoryEntry) string {
	words := dashWords[lang]
	if words == nil {
		words = dashWords["en"]
	}
	email = strings.ToLower(email)
	var mine []DirectoryEntry
	for _, e := range list {
		if e.Role != "visitor" && len(mine) < dashProjects {
			mine = append(mine, e)
		}
	}
	events := s.activity(email, mine)
	since := time.Now().UTC().AddDate(0, 0, -7).Format("2006-01-02 15:04:05")
	week, active := 0, map[string]bool{}
	for _, e := range events {
		if e.Date >= since {
			week++
			active[e.project] = true
		}
	}
	asked := 0
	for _, p := range s.requestable(email) {
		if p.Asked {
			asked++
		}
	}
	zone := "Europe/Paris"
	if own, err := s.readUserSettings(email); err == nil && own["timezone"] != "" {
		zone = own["timezone"]
	}
	at, err := time.LoadLocation(zone)
	if err != nil {
		at = time.UTC
	}

	var b strings.Builder
	b.WriteString(dashCSS + `<section id="cm-dash" aria-labelledby="cm-dash-h"><h2 id="cm-dash-h">` + words["dash"] + `</h2><dl class="tiles">`)
	// each figure leads to what it counts
	for _, t := range []struct {
		word string
		n    int
		at   string
	}{{"projects", len(mine), "#cm-projects"}, {"week", week, "#cm-recent"}, {"active", len(active), "#cm-recent"}, {"asked", asked, "/hub/p/requests/"}} {
		n := strconv.Itoa(t.n)
		b.WriteString(`<div><dt>` + words[t.word] + `</dt><dd><a href="` + t.at + `" aria-label="` + html.EscapeString(words[t.word]+": "+n) + `">` + n + `</a></dd></div>`)
	}
	b.WriteString(`</dl><p class="acts"><a href="/hub/p/access/">` + words["access"] + `</a>`)
	if s.mayCreateProjects() {
		b.WriteString(`<a href="/hub/p/new/">` + words["new"] + `</a>`)
	}
	if s.hubProject() != "" {
		b.WriteString(`<a href="/hub/chat">` + words["chat"] + `</a>`)
	}
	decide, waiting := s.pending(email)
	b.WriteString(`</p>` + pendingHTML(lang, decide, waiting) + `<h3 id="cm-recent">` + words["recent"] + `</h3>`)
	if len(events) > dashShown {
		events = events[:dashShown]
	}
	if len(events) == 0 {
		b.WriteString(`<p>` + words["none"] + `</p></section>`)
		return b.String()
	}
	kinds := []string{}
	for _, k := range []string{"ci", "t", "w", "f", "g", "e"} {
		if slices.ContainsFunc(events, func(e dashEvent) bool { return e.Type == k }) {
			kinds = append(kinds, k)
		}
	}
	// without a script the chips stay hidden and every line shows
	b.WriteString(`<div class="chips" role="group" hidden><button type="button" data-k="" aria-pressed="true">` + words["all"] + `</button>`)
	for _, k := range kinds {
		b.WriteString(`<button type="button" data-k="` + k + `" aria-pressed="false">` + words[k] + `</button>`)
	}
	b.WriteString(`</div><ul class="feed">`)
	for _, e := range events {
		name := s.urlName(e.project)
		when := e.Date
		if t, err := time.Parse("2006-01-02 15:04:05", e.Date); err == nil {
			when = t.In(at).Format("2006-01-02 15:04")
		}
		b.WriteString(`<li data-k="` + e.Type + `"><a href="/p/` + (&url.URL{Path: name}).EscapedPath() + `/` + dashView[e.Type] + `"><span class="kind">` + words[e.Type] + `</span> <bdi>` +
			html.EscapeString(dashText(e.entry)) + `</bdi></a><small><bdi>` + html.EscapeString(name) + `</bdi> · <bdi>` + html.EscapeString(e.User) + `</bdi> · <time datetime="` + strings.Replace(e.Date, " ", "T", 1) + `Z">` + when + `</time></small></li>`)
	}
	b.WriteString(`</ul></section>` + dashJS)
	return b.String()
}

const dashCSS = `<style>.tiles{display:grid;grid-template-columns:repeat(auto-fit,minmax(9rem,1fr));gap:8px;margin:0}
.tiles>div{display:flex;flex-direction:column-reverse;justify-content:flex-end;background:var(--card);border:1px solid var(--line);border-radius:10px;padding:10px 14px}
.tiles>div{position:relative}.tiles>div:hover,.tiles>div:focus-within{border-color:var(--accent)}.tiles dd a{color:inherit;text-decoration:none}.tiles dd a::after{content:'';position:absolute;inset:0;border-radius:10px}.tiles dt{color:var(--muted);font-size:.85rem}.tiles dd{margin:0;font-size:2rem;font-weight:700}
.acts{display:flex;flex-wrap:wrap;gap:8px}.acts a{display:inline-flex;align-items:center;min-height:44px;padding:0 16px;border:1px solid var(--line);border-radius:999px;background:var(--card);text-decoration:none}
.chips{display:flex;flex-wrap:wrap;gap:6px;margin-bottom:8px}.chips[hidden]{display:none}.chips button{border-radius:999px;cursor:pointer}.chips button[aria-pressed=true]{background:var(--accent);border-color:var(--accent);color:#fff}
.feed{list-style:none;margin:0;padding:0}.feed li{border-bottom:1px solid var(--line);padding:6px 0;overflow-wrap:anywhere}.feed li[hidden]{display:none}.feed a{display:block;min-height:28px;text-decoration:none}.feed small{color:var(--muted)}
.kind{display:inline-block;font-size:.75rem;border:1px solid var(--line);border-radius:6px;padding:0 6px;color:var(--muted)}</style>`

// the filter, and the figures and the lines read again every minute while the page is looked at
const dashJS = `<script>(function(){var kind="";
function wire(){var box=document.querySelector("#cm-dash .chips");if(!box)return;box.hidden=false;
box.querySelectorAll("button").forEach(function(b){b.onclick=function(){kind=b.dataset.k;show()}});show()}
function show(){document.querySelectorAll("#cm-dash .chips button").forEach(function(b){b.setAttribute("aria-pressed",b.dataset.k===kind)});
document.querySelectorAll("#cm-dash .feed li").forEach(function(l){l.hidden=!!kind&&l.dataset.k!==kind})}
wire();
setInterval(function(){var old=document.getElementById("cm-dash");if(document.hidden||!old||old.contains(document.activeElement))return;
fetch(location.href,{headers:{Accept:"text/html"}}).then(function(r){return r.ok?r.text():""}).then(function(t){
var next=new DOMParser().parseFromString(t,"text/html").getElementById("cm-dash");if(next){old.replaceWith(next);wire()}}).catch(function(){})},60000)})();</script>`
