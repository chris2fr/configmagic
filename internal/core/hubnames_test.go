package core

import "testing"

// A copy made from fossil.configmagic.com is the same project the hub lists as fossil/<name>.
func TestHubNamesAndAddresses(t *testing.T) {
	if got := keyFromServer("fossil/chris", "https://hub.configmagic.com/f/"); got != "chris" {
		t.Errorf("name: %q", got)
	}
	for _, listed := range []string{"https://hub.configmagic.com/f/chris", "https://hub.configmagic.com/f/fossil/chris"} {
		got := projectAddress(listed, "https://hub.configmagic.com/f/", "fossil/chris")
		if got != "https://hub.configmagic.com/f/chris" {
			t.Errorf("address of %s: %s", listed, got)
		}
		if remoteKey(got) != remoteKey("https://someone@fossil.configmagic.com/chris") {
			t.Errorf("not the same project: %s / %s", remoteKey(got), remoteKey("https://fossil.configmagic.com/chris"))
		}
	}
	if remoteKey("https://other.example.org/f/chris") == remoteKey("https://other.example.org/chris") {
		t.Error("another server's paths must stay apart")
	}
}
