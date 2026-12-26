package adminsrv

import "testing"

// The Hub's own project is looked into by anyone signed in; another project only by its members.
func TestMayViewHubProject(t *testing.T) {
	s := setup(t)
	if s.mayView("someone@example.org", HubProject) {
		t.Error("a server without its own project has none to show")
	}
	s.cfg.EmailsDir = t.TempDir()
	if s.mayView("someone@example.org", "sviatlana") {
		t.Error("another project stays with its members")
	}
}
