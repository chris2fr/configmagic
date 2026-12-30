package adminsrv

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMyGroups(t *testing.T) {
	s := setup(t)
	sorted := func(email string) string {
		var names []string
		groups, _ := s.myGroupsOf(email, s.Directory(email))
		for g, list := range groups {
			for _, e := range list {
				names = append(names, string(rune('0'+g))+":"+e.Name)
			}
		}
		return strings.Join(names, " ")
	}
	for who, want := range map[string]string{
		"boss@example.org":   "0:sviatlana", // runs a private project
		"reader@example.org": "",            // not on its list: the Hub does not open it to them
		"new@example.org":    "1:sviatlana", // on its list, without an account yet
		"root@example.org":   "",            // a Hub Admin is on no team for being one
		"else@example.org":   "",
	} {
		if got := sorted(who); got != want {
			t.Errorf("%s: %q, want %q", who, got, want)
		}
	}
	_, runs, others := s.standing("boss@example.org", "sviatlana")
	line := teamLine(myWords["en"], myPrivate, others)
	if !runs || !strings.Contains(line, "Shared with: ") || !strings.Contains(line, "reader@example.org") || strings.Contains(strings.ToLower(line), "boss@") {
		t.Errorf("team: %v %s", runs, line)
	}
	if teamLine(myWords["en"], sharedOwn, others) != "" {
		t.Error("the team is named only to who runs the project")
	}
}

func TestMyOrder(t *testing.T) {
	s := setup(t)
	list := []DirectoryEntry{{Name: "other"}, {Name: "sviatlana"}}
	if dates := s.orderProjects(list, "boss@example.org", "name"); len(dates) != 0 || list[0].Name != "other" {
		t.Errorf("by name: %v %v", list, dates)
	}
	if d := s.projectDates("sviatlana", "boss@example.org"); d[0] == "" || d[2] == "" || d[1] != "" {
		t.Errorf("dates: %q", d)
	}
	r := httptest.NewRequest("GET", "/hub/app/?sort=changed&group=0", nil)
	w := httptest.NewRecorder()
	rememberLayout(w, r)
	next := httptest.NewRequest("GET", "/hub/app/", nil)
	next.AddCookie(w.Result().Cookies()[0])
	if l := layoutOf(next); l.sort != "changed" || l.grouped {
		t.Errorf("remembered: %+v", l)
	}
}
