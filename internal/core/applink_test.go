package core

import (
	"path/filepath"
	"testing"
)

func TestParseAppLink(t *testing.T) {
	ok := map[string]AppLink{
		"configmagic://clone?url=https%3A%2F%2Ffossil.example.org%2Fessai&name=essai": {Action: "clone", URL: "https://fossil.example.org/essai", Name: "essai", Group: ""},
		"configmagic:clone?url=https://fossil.example.org/essai":                      {Action: "clone", URL: "https://fossil.example.org/essai", Name: "", Group: ""},
		"configmagic://clone/?url=https%3A%2F%2Fa.example.org%2F&name=a.b-c_d":        {Action: "clone", URL: "https://a.example.org/", Name: "a.b-c_d", Group: ""},
	}
	ok["configmagic://fossil.example.org/essai"] = AppLink{Action: "clone", URL: "https://fossil.example.org/essai", Name: "essai", Group: ""}
	ok["configmagic://fossil.example.org/essai/"] = AppLink{Action: "clone", URL: "https://fossil.example.org/essai", Name: "essai", Group: ""}
	ok["configmagic://essai.example.org"] = AppLink{Action: "clone", URL: "https://essai.example.org", Name: "essai", Group: ""}
	for in, want := range ok {
		got, err := ParseAppLink(in)
		if err != nil || got != want {
			t.Errorf("%q: %+v %v, want %+v", in, got, err, want)
		}
	}
	for _, bad := range []string{
		"", "https://fossil.example.org/", "configmagic://open?url=https://a.example.org/",
		"configmagic://clone", "configmagic://clone?url=http://a.example.org/",
		"configmagic://clone?url=file:///etc/passwd", "configmagic://clone?url=javascript:alert(1)",
		"configmagic://clone?url=https://user:pw@a.example.org/", "configmagic://clone?url=https://a.example.org/&name=../x",
		"configmagic://clone?url=https://a.example.org/&name=a%20b", "configmagic://clone?url=%zz",
	} {
		if _, err := ParseAppLink(bad); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
	if _, found, _ := LinkFromArgs([]string{"--x", "foo"}); found {
		t.Error("no link expected")
	}
	if l, found, err := LinkFromArgs([]string{"configmagic://clone?url=https://a.example.org/r"}); !found || err != nil || l.URL != "https://a.example.org/r" {
		t.Errorf("%+v %v %v", l, found, err)
	}
}

// A link to a project already here names it, so the app opens it instead of cloning.
func TestStartLinkOfProjectHere(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	co, repo := t.TempDir(), filepath.Join(t.TempDir(), "r.fossil")
	if _, err := RunFossil(co, "init", repo, "--admin-user", "tester"); err != nil {
		t.Skip("fossil unavailable:", err)
	}
	for _, args := range [][]string{{"open", repo, "--user", "tester"}, {"remote", "https://fossil.example.org/essai"}} {
		if _, err := RunFossil(co, args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveRegistry(map[string]string{"mine": co}); err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{"configmagic://fossil.example.org/essai": "mine", "configmagic://clone?url=https%3A%2F%2Ffossil.example.org%2Fessai&name=essai": "mine", "configmagic://fossil.example.org/other": ""} {
		l, err := ParseAppLink(in)
		if err != nil {
			t.Fatal(err)
		}
		SetStartLink(l)
		if got := TakeStartLink(); got.Group != want {
			t.Errorf("%s: %q, want %q", in, got.Group, want)
		}
	}
}

// The hub's own address, or a connect link, asks to sign in there; nothing is cloned.
func TestConnectLink(t *testing.T) {
	want := AppLink{Action: "connect", URL: "https://hub.configmagic.com"}
	for _, raw := range []string{"configmagic://hub.configmagic.com", "configmagic://hub.configmagic.com/", "configmagic://connect?server=https%3A%2F%2Fhub.configmagic.com"} {
		if l, err := ParseAppLink(raw); err != nil || l != want {
			t.Errorf("%s: %+v %v", raw, l, err)
		}
	}
	for _, raw := range []string{"configmagic://connect?server=http://hub.example.org", "configmagic://connect?server=https://a@hub.example.org", "configmagic://connect"} {
		if l, err := ParseAppLink(raw); err == nil {
			t.Errorf("%s accepted: %+v", raw, l)
		}
	}
}
