package adminsrv

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// The dashboard says what happened in one's own projects, and nothing of the others.
func TestDashboard(t *testing.T) {
	s := setup(t)
	repo, _ := s.repoFile("sviatlana")
	fossil(t, "user", "capabilities", "boss@example.org", "ijor", "-R", repo)
	s.invalidate("sviatlana")
	fossil(t, "ticket", "add", "title", "a <b>door</b> & a key", "-R", repo, "--user", "boss@example.org")
	r := httptest.NewRequest("GET", "/", nil)
	mine := []DirectoryEntry{{Name: "sviatlana", Role: "contributor"}}
	got := s.dashboard(r, "en", "boss@example.org", mine)
	if !strings.Contains(got, `data-k="t"`) || !strings.Contains(got, "/p/sviatlana/tickets") || strings.Contains(got, "<b>door") {
		t.Fatal(got)
	}
	if got := s.dashboard(r, "fr", "passer@example.net", mine); strings.Contains(got, `data-k="t"`) {
		t.Error("someone without rights sees the tickets", got)
	}
}

func TestDashText(t *testing.T) {
	if got := dashText(entry{Type: "w", Comment: "+index"}); got != "index" {
		t.Error(got)
	}
	if got := dashText(entry{Type: "t", Comment: "New ticket [25c027fcddfd7c4e|25c027fcdd] <i>Fold test</i>."}); got != "New ticket Fold test." {
		t.Error(got)
	}
}
