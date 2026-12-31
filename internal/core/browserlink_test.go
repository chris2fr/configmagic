package core

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestBrowserLink(t *testing.T) {
	code := strings.Repeat("a", 43)
	answer := func(a string, err error) func(string, string, map[string]string) (json.RawMessage, error) {
		return func(string, string, map[string]string) (json.RawMessage, error) { return json.RawMessage(a), err }
	}
	const base, page = "https://hub.example/admin", "https://hub.example/f/demo"
	good := answer(`{"path":"/auth/handoff?code=`+code+`"}`, nil)
	if got := browserLinkAt(base, page, good); got != "https://hub.example/auth/handoff?code="+code {
		t.Fatal(got)
	}
	for _, c := range []struct {
		page string
		ask  func(string, string, map[string]string) (json.RawMessage, error)
	}{
		{"https://other.example/f/demo", good},                  // not the Hub signed in to
		{"http://hub.example/f/demo", good},                     // not over TLS
		{page, answer(``, errors.New("404"))},                   // an older Hub
		{page, answer(`{"path":"https://evil.example/"}`, nil)}, // never elsewhere
		{page, answer(`{"path":"//evil.example/auth/handoff?code="}`, nil)},
	} {
		if got := browserLinkAt(base, c.page, c.ask); got != c.page {
			t.Error(c.page, got)
		}
	}
}
