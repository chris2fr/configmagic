package core

import "testing"

func TestServerDefaults(t *testing.T) {
	d := Defaults()
	if d.Server != "https://fossil.configmagic.com/" || d.Issuer != "https://key.resdigita.org/realms/master" || d.ClientID != "configmagic-cli" {
		t.Errorf("%+v", d)
	}
}

func TestVersionNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"4", "3", true}, {"3", "4", false}, {"3", "3", false}, {"custom", "3", false}, {"4", "custom", false}, {"10", "9", true}} {
		if got := versionNewer(c.a, c.b); got != c.want {
			t.Errorf("versionNewer(%q,%q)=%v", c.a, c.b, got)
		}
	}
}
