package core

import "testing"

func TestCloneName(t *testing.T) {
	for address, want := range map[string]string{
		"https://configmagic.com/f/hub":        "configmagic.com_hub",
		"https://hub.configmagic.com/f/hub/":   "configmagic.com_hub",
		"https://ex.example.org:8443/f/hub":    "ex.example.org_hub",
		"https://configmagic.com/f/demo":       "demo",
		"https://fossil.example.org/hub":       "hub",
		"https://example.org/team/plan.fossil": "plan",
	} {
		if got := CloneName(address); got != want {
			t.Errorf("%s: %q, want %q", address, got, want)
		}
	}
	l, err := shortAppLink("configmagic.com/f/hub")
	if err != nil || l.Name != "configmagic.com_hub" {
		t.Errorf("link: %+v %v", l, err)
	}
}
