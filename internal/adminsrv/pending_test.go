package adminsrv

import (
	"strings"
	"testing"
)

func TestPendingShownOnTheDashboard(t *testing.T) {
	got := pendingHTML("fr", []pendingItem{{Kind: "access", Name: "a<b", From: "x@example.org", Date: "2026-01-02T00:00:00Z"}}, []pendingItem{{Kind: "project", Name: "neuf", Date: "2026-01-03T00:00:00Z"}})
	for _, want := range []string{"À décider", "a&lt;b", "x@example.org", "/hub/admin/", "Mes demandes en attente", "neuf", "/hub/p/requests/"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	if pendingHTML("en", nil, nil) != "" {
		t.Error("shown with nothing to show")
	}
}
