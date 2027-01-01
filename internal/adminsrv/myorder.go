package adminsrv

// How "My Projects" is laid out: under its headings or as one list, and in which order. The
// choice is in the address (?sort=, ?group=) and remembered in a cookie.

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

const myCookie = "cm_mine"

// mySorts are the orders: by name, then by date, newest first.
var mySorts = []string{"name", "changed", "mine", "created"}

type myLayout struct {
	sort    string
	grouped bool
}

// orderWords are "Order", the four orders, "Grouped" and "One list".
var orderWords = map[string][7]string{
	"en": {"Order", "Name", "Latest change", "My latest activity", "Creation date", "Grouped", "One list"},
	"fr": {"Ordre", "Nom", "Dernier changement", "Ma dernière activité", "Date de création", "Groupés", "Une seule liste"},
	"es": {"Orden", "Nombre", "Último cambio", "Mi última actividad", "Fecha de creación", "Agrupados", "Una sola lista"},
	"ru": {"Порядок", "Название", "Последнее изменение", "Моя последняя активность", "Дата создания", "По группам", "Одним списком"},
	"ar": {"الترتيب", "الاسم", "آخر تغيير", "آخر نشاط لي", "تاريخ الإنشاء", "مجمّعة", "قائمة واحدة"},
}

// layoutOf reads the choice: what the address says, else what was chosen before.
func layoutOf(r *http.Request) myLayout {
	l := myLayout{sort: "name"} // one list, unless the person asks for the groups
	set := func(sort, group string) {
		if slices.Contains(mySorts, sort) {
			l.sort = sort
		}
		if group == "0" || group == "1" {
			l.grouped = group == "1"
		}
	}
	if c, err := r.Cookie(myCookie); err == nil {
		sort, group, _ := strings.Cut(c.Value, ".")
		set(sort, group)
	}
	set(r.URL.Query().Get("sort"), r.URL.Query().Get("group"))
	return l
}

func (l myLayout) group() string {
	if l.grouped {
		return "1"
	}
	return "0"
}

// rememberLayout keeps a choice made on this page for the next visit.
func rememberLayout(w http.ResponseWriter, r *http.Request) {
	if q := r.URL.Query(); q.Has("sort") || q.Has("group") {
		l := layoutOf(r)
		http.SetCookie(w, &http.Cookie{Name: myCookie, Value: l.sort + "." + l.group(), Path: "/hub/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode, HttpOnly: true})
	}
}

// layoutLinks is the row of choices above the list, the chosen ones in bold.
func layoutLinks(lang string, l myLayout) string {
	w, ok := orderWords[lang]
	if !ok {
		w = orderWords["en"]
	}
	link := func(to myLayout, label string, chosen bool) string {
		a := `<a href="` + hubTabs + `?sort=` + to.sort + `&amp;group=` + to.group() + `">` + label + `</a>`
		if chosen {
			return `<b aria-current="true">` + label + `</b>`
		}
		return a
	}
	var orders []string
	for i, sort := range mySorts {
		orders = append(orders, link(myLayout{sort, l.grouped}, w[i+1], sort == l.sort))
	}
	return `<p class="muted">` + w[0] + `: ` + strings.Join(orders, " · ") + `<br>` +
		link(myLayout{l.sort, true}, w[5], l.grouped) + ` · ` + link(myLayout{l.sort, false}, w[6], !l.grouped) + `</p>`
}

// projectDates are when the project last changed, when this person last did something in it, and
// when it was begun, as "2006-01-02 15:04"; "" when there is nothing to say.
func (s *Server) projectDates(project, email string) (dates [3]string) {
	f, err := s.repoFile(project)
	if err != nil {
		return
	}
	who := "'" + strings.ReplaceAll(strings.ToLower(email), "'", "''") + "'"
	out, err := core.RunFossil(s.cfg.ReposDir, "sql", "--readonly", "-R", f,
		"SELECT json_array(coalesce(strftime('%Y-%m-%d %H:%M',max(mtime)),''),"+
			"coalesce(strftime('%Y-%m-%d %H:%M',max(CASE WHEN lower(coalesce(euser,user))="+who+" THEN mtime END)),''),"+
			"coalesce(strftime('%Y-%m-%d %H:%M',min(mtime)),'')) FROM event")
	if err != nil {
		return
	}
	out = strings.TrimSpace(out)
	if len(out) >= 2 && out[0] == '\'' && out[len(out)-1] == '\'' {
		out = strings.ReplaceAll(out[1:len(out)-1], "''", "'")
	}
	var v []string
	if json.Unmarshal([]byte(out), &v) == nil && len(v) == 3 {
		copy(dates[:], v)
	}
	return
}

// orderProjects sorts list as chosen and gives the date each was placed by ("" by name).
func (s *Server) orderProjects(list []DirectoryEntry, email, by string) map[string]string {
	dates := map[string]string{}
	at := slices.Index(mySorts, by) - 1
	if at >= 0 {
		for _, e := range list {
			dates[e.Name] = s.projectDates(e.Name, email)[at]
		}
	}
	slices.SortStableFunc(list, func(a, b DirectoryEntry) int {
		if d := strings.Compare(dates[b.Name], dates[a.Name]); d != 0 {
			return d // newest first; those without a date last
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return dates
}
