package adminsrv

import (
	"strings"
	"testing"
)

// The Local tab offers first the app of the system asking.
func TestLocalTab(t *testing.T) {
	s := setup(t)
	for agent, file := range map[string]string{
		"Mozilla/5.0 (X11; Linux x86_64)":                "linux-amd64.tar.gz",
		"Mozilla/5.0 (Linux; Android 14)":                "android.apk",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64)":      "windows-amd64-setup.exe",
		"Mozilla/5.0 (iPhone; CPU iPhone OS like a Mac)": "",
	} {
		page := s.localTab("en", agent)
		if first := strings.SplitN(page, "</p>", 2)[0]; strings.Contains(first, `class="big"`) != (file != "") || !strings.Contains(first, file) {
			t.Error(agent, first)
		}
	}
}
