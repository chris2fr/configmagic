package core

// The sign-in page opens in a window of its own, not as one more tab somewhere: the person
// sees it, and closes it without losing their other pages. Systems have no way to ask for that,
// so the default browser is found and asked itself; when it cannot be, the page opens as usual.

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// browsers that take --new-window, by what their entry is called
var newWindowBrowsers = []struct {
	id       string // part of the desktop file name or Windows ProgId, lower case
	programs []string
}{
	{"firefox", []string{"firefox", "firefox-esr"}},
	{"librewolf", []string{"librewolf"}},
	{"brave", []string{"brave-browser", "brave"}},
	{"vivaldi", []string{"vivaldi", "vivaldi-stable"}},
	{"microsoft-edge", []string{"microsoft-edge", "microsoft-edge-stable"}},
	{"google-chrome", []string{"google-chrome", "google-chrome-stable"}},
	{"chromium", []string{"chromium", "chromium-browser"}},
}

// linuxBrowser is the program of the default browser's desktop file, or "".
func linuxBrowser(desktopFile string, look func(string) (string, error)) string {
	id := strings.ToLower(strings.TrimSpace(desktopFile))
	if strings.HasPrefix(id, "org.") || strings.HasPrefix(id, "com.") || strings.HasPrefix(id, "io.") {
		return "" // a sandboxed (Flatpak) browser: not a program on the PATH
	}
	for _, b := range newWindowBrowsers {
		if !strings.Contains(id, b.id) {
			continue
		}
		for _, p := range b.programs {
			if path, err := look(p); err == nil {
				return path
			}
		}
	}
	return ""
}

// windowsBrowser is the program in a registry "open" command such as
// "C:\...\chrome.exe" --single-argument %1, when it is a browser known to take --new-window.
func windowsBrowser(command string) string {
	command = strings.TrimSpace(command)
	var exe string
	if strings.HasPrefix(command, `"`) {
		exe, _, _ = strings.Cut(command[1:], `"`)
	} else if i := strings.Index(strings.ToLower(command), ".exe"); i > 0 {
		exe = command[:i+4]
	}
	name := strings.ToLower(exe[strings.LastIndexAny(exe, `\/`)+1:])
	for _, n := range []string{"chrome.exe", "msedge.exe", "firefox.exe", "brave.exe", "vivaldi.exe", "librewolf.exe", "chromium.exe"} {
		if name == n {
			return exe
		}
	}
	return ""
}

// regValue reads one text value of the Windows registry.
func regValue(ctx context.Context, key, name string) string {
	args := []string{"query", key, "/ve"}
	if name != "" {
		args = []string{"query", key, "/v", name}
	}
	c := exec.CommandContext(ctx, "reg", args...)
	hideWindow(c)
	out, err := c.Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		for _, kind := range []string{"REG_SZ", "REG_EXPAND_SZ"} {
			if _, v, ok := strings.Cut(line, kind); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

func defaultBrowser() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	switch runtime.GOOS {
	case "linux":
		out, err := exec.CommandContext(ctx, "xdg-settings", "get", "default-web-browser").Output()
		if err != nil {
			return ""
		}
		return linuxBrowser(string(out), exec.LookPath)
	case "windows":
		id := regValue(ctx, `HKCU\Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`, "ProgId")
		if id == "" {
			return ""
		}
		return windowsBrowser(regValue(ctx, `HKCR\`+id+`\shell\open\command`, ""))
	}
	return "" // macOS: the usual way
}

// openInNewWindow opens u in a new browser window where it can, else as usual.
func openInNewWindow(u string) {
	if p := defaultBrowser(); p != "" {
		if c := exec.Command(p, "--new-window", u); c.Start() == nil {
			go func() { _ = c.Wait() }()
			return
		}
	}
	openInBrowser(u)
}
