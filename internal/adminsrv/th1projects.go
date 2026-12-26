package adminsrv

// The Hub project's own Fossil pages list the projects. TH1 cannot look outside its repository,
// so the Hub hands it the list of the person asking, in an environment variable of that one
// request. Fossil takes no query, form or cookie value for a name that begins with a capital,
// so a page's address cannot say what the list holds.

import (
	"strings"
)

const th1ProjectsMax = 500

// th1Word makes a text one element of a TH1 list whatever it holds.
func th1Word(s string) string {
	return "{" + strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`{}\`, r) {
			return ' '
		}
		return r
	}, s) + "}"
}

// th1Projects is a TH1 list of four words a project: name, visibility, whether this person
// may open it (1 or 0), description. email is "" for a visitor, who sees no private one.
func (s *Server) th1Projects(email string) string {
	var out []string
	for _, e := range s.Directory(email) {
		may := e.Role != "visitor" || e.Visibility == Public && s.published(e.Name)
		if email == "" {
			if e.Visibility == Private {
				continue
			}
			may = e.Visibility == Public && s.published(e.Name)
		}
		open := "0"
		if may {
			open = "1"
		}
		d := []rune(e.Description)
		if len(d) > 120 {
			d = d[:120]
		}
		out = append(out, th1Word(s.urlName(e.Name)), th1Word(e.Visibility), open, th1Word(string(d)))
		if len(out) >= 4*th1ProjectsMax {
			break
		}
	}
	return strings.Join(out, " ")
}
