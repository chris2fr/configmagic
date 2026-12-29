package repoview

import (
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/core"
)

func TestHubProjectWithoutListing(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if hubProject != adminsrv.HubProject {
		t.Fatal("not the Hub's project name")
	}
	got, err := Resolve("", "hub")
	if err != nil || got.Web != strings.TrimRight(core.CloneBase(), "/")+"/hub" {
		t.Fatal(got, err)
	}
	if _, err := Resolve("", "another"); err == nil {
		t.Fatal("an unlisted project was accepted")
	}
}
