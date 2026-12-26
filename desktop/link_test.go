package main

import "testing"

func TestWrittenLink(t *testing.T) {
	for u, want := range map[string]bool{"https://example.org/a?b=1": true, "http://example.org": true, "mailto:a@example.org": true,
		"mailto:a@example.org?attach=/etc/passwd": false, "file:///etc/passwd": false, "javascript:alert(1)": false,
		"https://user@example.org": false, "https://": false, "https://a.org/ b": false, "configmagic://x": false} {
		if writtenLink(u) != want {
			t.Errorf("writtenLink(%q) = %v", u, !want)
		}
	}
}
