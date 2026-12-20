package core

import "testing"

func TestServerDefaults(t *testing.T) {
	d := Defaults()
	if d.Server != "https://fossil.configmagic.com/" || d.Issuer != "https://key.resdigita.org/realms/master" || d.ClientID != "configmagic-cli" {
		t.Errorf("%+v", d)
	}
}
