package core

import "testing"

func TestParseAppLink(t *testing.T) {
	ok := map[string]AppLink{
		"configmagic://clone?url=https%3A%2F%2Ffossil.example.org%2Fessai&name=essai": {"clone", "https://fossil.example.org/essai", "essai"},
		"configmagic:clone?url=https://fossil.example.org/essai":                      {"clone", "https://fossil.example.org/essai", ""},
		"configmagic://clone/?url=https%3A%2F%2Fa.example.org%2F&name=a.b-c_d":        {"clone", "https://a.example.org/", "a.b-c_d"},
	}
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
