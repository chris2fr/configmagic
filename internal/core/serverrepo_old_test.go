package core

import (
	"net/url"
	"strings"
	"testing"
)

// A working copy made under the server's old name is administered at the same place.
func TestOldServerNameHasTheSameAdminSite(t *testing.T) {
	for _, host := range []string{"hub.configmagic.com", "fossil.configmagic.com", "Fossil.ConfigMagic.com"} {
		if got := adminSiteFor(&url.URL{Scheme: "https", Host: host}); got != strings.TrimRight(DefaultAdminSite, "/") {
			t.Errorf("%s: %q", host, got)
		}
	}
	if isDefaultServer("fossil.example.org") {
		t.Error("another server taken for ours")
	}
}
