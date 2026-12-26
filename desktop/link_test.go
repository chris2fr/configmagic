package main

import "testing"

func TestWrittenLink(t *testing.T) {
	for u, want := range map[string]string{"https://example.org/a?b=1&c=2": "https://example.org/a?b=1&c=2", "http://example.org": "http://example.org",
		"https://en.wikipedia.org/wiki/Fossil_(software)": "https://en.wikipedia.org/wiki/Fossil_%28software%29",
		"https://example.org/~someone":                    "https://example.org/%7Esomeone", "https://user@example.org": "https://user@example.org",
		"mailto:a@example.org": "mailto:a@example.org", "mailto:a@example.org?subject=Hi": "mailto:a@example.org?subject=Hi",
		"configmagic://hub.example.org/x": "configmagic://hub.example.org/x", "tel:+33100000000": "tel:+33100000000",
		"mailto:a@example.org?attach=/etc/passwd": "", "file:///etc/passwd": "", "ftp://example.org/x": "", "javascript:alert(1)": "",
		"data:text/html,x": "", "https://": "", "https://a.org/ b": "", "nothing": ""} {
		if got := writtenLink(u); got != want {
			t.Errorf("writtenLink(%q) = %q, want %q", u, got, want)
		}
	}
}
