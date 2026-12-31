package adminsrv

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTrash(t *testing.T) {
	s := setup(t)
	put := `{"project":"sviatlana","confirm":"sviatlana"}`
	if c := post(s, "/api/trash/put", "boss@example.org", put, true).Code; c != 403 {
		t.Fatal("a project's own administrator must not trash it:", c)
	}
	if c := post(s, "/api/trash/put", "root@example.org", `{"project":"sviatlana","confirm":"other"}`, true).Code; c != 400 {
		t.Fatal("trashed without the name typed:", c)
	}
	if c := post(s, "/api/trash/put", "root@example.org", put, false).Code; c != 400 {
		t.Fatal("trashed by a plain form:", c)
	}
	if w := post(s, "/api/trash/put", "root@example.org", put, true); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if s.isProject("sviatlana") || strings.Contains(strings.Join(s.projects(), " "), "sviatlana") {
		t.Fatal("still there after being trashed")
	}
	if !s.nameTaken("sviatlana") {
		t.Fatal("its name must stay its own")
	}
	var list struct{ Trash []trashed }
	if err := json.Unmarshal(get(s, "/api/trash", "root@example.org").Body.Bytes(), &list); err != nil || len(list.Trash) != 1 {
		t.Fatal(list, err)
	}
	if w := post(s, "/api/trash/restore", "root@example.org", `{"id":"`+list.Trash[0].ID+`"}`, true); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if !s.isProject("sviatlana") || len(s.inTrash()) != 0 {
		t.Fatal("not put back")
	}
	if us, err := s.users("sviatlana"); err != nil || len(us) == 0 {
		t.Fatal("its accounts were lost", err)
	}
}

// The Hub's own project is listed like the others and can never be trashed.
func TestTrashHubStays(t *testing.T) {
	s := setup(t)
	s.hub = true
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	if c := post(s, "/api/trash/put", "root@example.org", `{"project":"hub","confirm":"hub"}`, true).Code; c != 400 {
		t.Fatal("the Hub’s project was not refused:", c)
	}
	if !s.isProject("hub") || len(s.inTrash()) != 0 {
		t.Fatal("the Hub’s project is gone")
	}
}

// Made public, the Hub's own project is listed with the public ones; otherwise it is not.
func TestHubInLists(t *testing.T) {
	s := setup(t)
	s.hub = true
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	listed := func() bool {
		for _, e := range s.Directory("") {
			if e.Name == HubProject {
				return true
			}
		}
		return false
	}
	// public from the start, and made so again at the next one if it was changed by hand
	if !listed() || !s.published(HubProject) {
		t.Fatal("the Hub’s project is not public")
	}
	if err := s.setVisibility(HubProject, Private); err != nil {
		t.Fatal(err)
	}
	if err := s.hubPublic(); err != nil {
		t.Fatal(err)
	}
	if !listed() || !s.published(HubProject) {
		t.Fatal("not made public again")
	}
}
