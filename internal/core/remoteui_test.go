package core

import "testing"

func TestRemoteWebURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://fossil.example.org/team/beta\n":             "https://fossil.example.org/team/beta",
		"https://me%40x.org:s3cret@fossil.example.org/p?x=1": "https://fossil.example.org/p",
		"http://127.0.0.1:8080/p#frag":                       "http://127.0.0.1:8080/p",
	} {
		if got, err := remoteWebURL(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "off\n", "ssh://host/p", "file:///x.fossil", "/just/a/path"} {
		if got, err := remoteWebURL(in); err == nil {
			t.Errorf("%q should not open: %q", in, got)
		}
	}
}
