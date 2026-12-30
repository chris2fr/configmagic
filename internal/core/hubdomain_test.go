package core

import "testing"

func TestHubDomain(t *testing.T) {
	for typed, want := range map[string]string{
		"":                                    "",
		" Hub.Example.org ":                   "hub.example.org",
		"https://hub.example.org/admin/":      "hub.example.org",
		"configmagic://hub.example.org/essai": "hub.example.org",
		"http://127.0.0.1:8080/f/":            "127.0.0.1:8080",
	} {
		if got, err := HubDomain(typed); err != nil || got != want {
			t.Errorf("%q: %q %v", typed, got, err)
		}
	}
	for _, bad := range []string{"http://hub.example.org", "ftp://hub.example.org", "https://me:pw@hub.example.org", "hub example", "a\nb"} {
		if got, err := HubDomain(bad); err == nil {
			t.Errorf("%q accepted as %q", bad, got)
		}
	}
}

func TestAddressesFromHubDomain(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	check := func(clone, admin string) {
		t.Helper()
		if a, err := AdminSite(); err != nil || a != admin || CloneBase() != clone {
			t.Errorf("%q %q %v", CloneBase(), a, err)
		}
	}
	check("https://configmagic.com/f/", "https://configmagic.com/admin")
	if err := SetPrefs(Prefs{HubDomain: "hub.example.org"}); err != nil {
		t.Fatal(err)
	}
	check("https://hub.example.org/f/", "https://hub.example.org/admin")
}

func TestCurrentRemote(t *testing.T) {
	const now = "https://configmagic.com/f/chris"
	for _, old := range []string{"https://configmagic.com/chris", "https://configmagic.com/fossil/chris", "https://fossil.configmagic.com/chris/", "https://configmagic.com/f/fossil/chris"} {
		if got, ok := currentRemote(old); !ok || got != now {
			t.Errorf("%s: %q %v", old, got, ok)
		}
	}
	if got, ok := currentRemote("https://bob%40example.org@fossil.configmagic.com/chris"); !ok || got != "https://bob%40example.org@configmagic.com/f/chris" {
		t.Errorf("with a user name: %q %v", got, ok)
	}
	for _, leave := range []string{now, "", "off", "https://fossil.example.org/chris", "https://configmagic.com/", "/home/me/x.fossil", "https://a:b@configmagic.com/chris"} {
		if got, ok := currentRemote(leave); ok {
			t.Errorf("%q would become %q", leave, got)
		}
	}
}

// A Hub chosen under one of its former names is the Hub under its name of today.
func TestFormerHubName(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if err := SetPrefs(Prefs{HubDomain: "hub.configmagic.com"}); err != nil {
		t.Fatal(err)
	}
	if got := CloneBase(); got != DefaultServer {
		t.Error(got)
	}
}
