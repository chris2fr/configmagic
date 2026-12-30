package adminsrv

// "My Projects": only those whose team the person is on, sorted by whether they run them and by
// who may read them. Being a Hub Admin puts nobody on a team.

import (
	"html"
	"slices"
	"strconv"
	"strings"
)

// myGroup is one heading of "My Projects".
type myGroup int

const (
	myPrivate   myGroup = iota // private, run by the person
	sharedOwn                  // private, run by others
	myProtected                // protected, run by the person
	sharedTeam                 // protected, run by others
	myPublic                   // public, on the team
	myGroupsEnd
)

// myGroupNames say the group to the apps.
var myGroupNames = [myGroupsEnd]string{"private", "shared", "protected", "team", "public"}

// withMine marks the projects on whose team the person is, for the apps' "Mine" tab.
func (s *Server) withMine(email string, list []DirectoryEntry) []DirectoryEntry {
	groups, _ := s.myGroupsOf(email, list)
	mine := map[string]string{}
	for g, in := range groups {
		for _, e := range in {
			mine[e.Name] = myGroupNames[g]
		}
	}
	for i := range list {
		list[i].Mine = mine[list[i].Name]
	}
	return list
}

// myWords are the five headings, then "Shared with", "Team" and "only you".
var myWords = map[string][8]string{
	"en": {"My private projects", "Private projects shared with me", "My protected projects", "Protected projects whose team I am on", "Public projects whose team I am on", "Shared with", "Team", "only you"},
	"fr": {"Mes projets privés", "Projets privés partagés avec moi", "Mes projets protégés", "Projets protégés dont je fais partie de l’équipe", "Projets publics dont je fais partie de l’équipe", "Partagé avec", "Équipe", "vous seul·e"},
	"es": {"Mis proyectos privados", "Proyectos privados compartidos conmigo", "Mis proyectos protegidos", "Proyectos protegidos en cuyo equipo estoy", "Proyectos públicos en cuyo equipo estoy", "Compartido con", "Equipo", "solo usted"},
	"ru": {"Мои личные проекты", "Личные проекты, открытые мне", "Мои защищённые проекты", "Защищённые проекты, где я в команде", "Публичные проекты, где я в команде", "Доступ есть у", "Команда", "только вы"},
	"ar": {"مشاريعي الخاصة", "مشاريع خاصة مشتركة معي", "مشاريعي المحمية", "مشاريع محمية أنا في فريقها", "مشاريع عامة أنا في فريقها", "مشترك مع", "الفريق", "أنت فقط"},
}

// standing says where this person stands in a project: on its team or not, and running it (an
// administrator of the project itself) or not. others are the rest of the team.
func (s *Server) standing(email, project string) (team, runs bool, others []string) {
	email = strings.ToLower(email)
	seen := map[string]bool{}
	add := func(who string) {
		low := strings.ToLower(who)
		if low == email {
			team = true
		} else if strings.Contains(who, "@") && !seen[low] {
			seen[low] = true
			others = append(others, who)
		}
	}
	for _, e := range s.allowedEmails(project) {
		if entryAllows(e, email) {
			team = true
		}
		add(e)
	}
	if us, err := s.users(project); err == nil {
		for _, u := range us {
			if u.Caps != "" {
				add(u.Login)
			}
		}
		runs = isProjectAdmin(us, email)
	}
	slices.Sort(others)
	return team || runs, runs, others
}

// myGroupsOf sorts the projects whose team the person is on.
func (s *Server) myGroupsOf(email string, list []DirectoryEntry) (groups [myGroupsEnd][]DirectoryEntry, with map[string][]string) {
	with = map[string][]string{}
	for _, e := range list {
		team, runs, others := s.standing(email, e.Name)
		if !team {
			continue
		}
		g := myPublic
		switch {
		case e.Visibility == Private && runs:
			g = myPrivate
		case e.Visibility == Private:
			g = sharedOwn
		case e.Visibility == Protected && runs:
			g = myProtected
		case e.Visibility == Protected:
			g = sharedTeam
		}
		groups[g] = append(groups[g], e)
		with[e.Name] = others
	}
	return groups, with
}

// teamLine is who else is on a project the person runs; "" for the other groups.
func teamLine(words [8]string, g myGroup, others []string) string {
	label := ""
	switch g {
	case myPrivate:
		label = words[5]
	case myProtected:
		label = words[6]
	default:
		return ""
	}
	const shown = 5
	names := words[7]
	if n := len(others); n > shown {
		names = strings.Join(others[:shown], ", ") + " +" + strconv.Itoa(n-shown)
	} else if n > 0 {
		names = strings.Join(others, ", ")
	}
	return `<br><small class="muted">` + label + `: ` + html.EscapeString(names) + `</small>`
}
