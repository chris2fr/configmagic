package pagestyle

import (
	"strings"
	"testing"
)

// The same seven links in the same order everywhere; where we are is bold, and a link only away
// from the home page.
func TestSites(t *testing.T) {
	home := Sites("fr", "fossil.configmagic.com:443", "/")
	if !strings.Contains(home, `<b aria-current="page">Fossil</b>`) || strings.Contains(home, `href="https://fossil.configmagic.com/"`) {
		t.Error(home)
	}
	if in := Sites("en", "fossil.configmagic.com", "/essai/home"); !strings.Contains(in, `<b><a href="https://fossil.configmagic.com/">Fossil</a></b>`) {
		t.Error(in)
	}
	last := -1
	for _, name := range []string{">www<", ">Public<", ">Fossil<", ">App<", ">Access<", ">Admin<", ">resdigita.org<"} {
		s := Sites("en", "example.org", "/")
		i := strings.Index(s, name)
		if i <= last || strings.Contains(s, "<b") {
			t.Errorf("%s: %s", name, s)
		}
		last = i
	}
}
