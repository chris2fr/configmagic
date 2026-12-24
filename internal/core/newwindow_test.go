package core

import (
	"errors"
	"testing"
)

func TestDefaultBrowserProgram(t *testing.T) {
	look := func(p string) (string, error) {
		if p == "firefox" || p == "google-chrome-stable" {
			return "/usr/bin/" + p, nil
		}
		return "", errors.New("no")
	}
	for in, want := range map[string]string{"firefox_firefox.desktop\n": "/usr/bin/firefox", "google-chrome.desktop": "/usr/bin/google-chrome-stable",
		"org.mozilla.firefox.desktop": "", "epiphany.desktop": ""} {
		if got := linuxBrowser(in, look); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{`"C:\Program Files\Google\Chrome\Application\chrome.exe" --single-argument %1`: `C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`"C:\Program Files\Mozilla Firefox\firefox.exe" -osint -url "%1"`: `C:\Program Files\Mozilla Firefox\firefox.exe`,
		`C:\Windows\System32\LaunchWinApp.exe %1`:                         "", "": ""} {
		if got := windowsBrowser(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
