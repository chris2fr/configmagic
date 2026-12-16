package core

import (
	"os"
	"runtime"
	"strings"
)

const fossilDownloads = "https://fossil-scm.org/home/uv/download.html"

// InstallHint tells the user how to install Fossil on their system. goos is
// runtime.GOOS; osRelease is the text of /etc/os-release (Linux only, may be empty).
func InstallHint(goos, osRelease string) string {
	var cmd string
	switch goos {
	case "darwin":
		cmd = "brew install fossil"
	case "windows":
		cmd = "scoop install fossil   (or: choco install fossil)"
	case "linux":
		ids := map[string]bool{}
		for _, line := range strings.Split(osRelease, "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok || (k != "ID" && k != "ID_LIKE") {
				continue
			}
			for _, w := range strings.Fields(strings.Trim(v, `"'`)) {
				ids[strings.ToLower(w)] = true
			}
		}
		switch {
		case ids["nixos"]:
			cmd = "nix profile install nixpkgs#fossil   (or: nix-shell -p fossil)"
		case ids["debian"] || ids["ubuntu"]:
			cmd = "sudo apt install fossil"
		case ids["fedora"] || ids["rhel"] || ids["centos"]:
			cmd = "sudo dnf install fossil"
		case ids["arch"]:
			cmd = "sudo pacman -S fossil"
		case ids["alpine"]:
			cmd = "sudo apk add fossil"
		case ids["suse"] || ids["opensuse"] || ids["opensuse-leap"] || ids["opensuse-tumbleweed"]:
			cmd = "sudo zypper install fossil"
		}
	}
	msg := "fossil not found on PATH. ConfigMagic needs the Fossil program installed separately."
	if cmd != "" {
		msg += "\nInstall it with:\n  " + cmd + "\nthen run this again."
	}
	return msg + "\nOther systems and ready-made downloads: " + fossilDownloads
}

func fossilMissing() string {
	rel := ""
	if runtime.GOOS == "linux" {
		if b, err := os.ReadFile("/etc/os-release"); err == nil {
			rel = string(b)
		}
	}
	return InstallHint(runtime.GOOS, rel)
}
