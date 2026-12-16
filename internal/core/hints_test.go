package core

import (
	"strings"
	"testing"
)

func TestInstallHint(t *testing.T) {
	cases := []struct{ goos, rel, want string }{
		{"darwin", "", "brew install fossil"},
		{"windows", "", "scoop install fossil"},
		{"linux", "ID=ubuntu\nID_LIKE=debian\n", "sudo apt install fossil"},
		{"linux", `ID="linuxmint"` + "\nID_LIKE=\"ubuntu debian\"\n", "sudo apt install fossil"},
		{"linux", "ID=fedora\n", "sudo dnf install fossil"},
		{"linux", `ID="rocky"` + "\nID_LIKE=\"rhel centos fedora\"\n", "sudo dnf install fossil"},
		{"linux", "ID=arch\n", "sudo pacman -S fossil"},
		{"linux", "ID=manjaro\nID_LIKE=arch\n", "sudo pacman -S fossil"},
		{"linux", "ID=alpine\n", "sudo apk add fossil"},
		{"linux", `ID="opensuse-tumbleweed"` + "\nID_LIKE=\"opensuse suse\"\n", "sudo zypper install fossil"},
		{"linux", "ID=nixos\n", "nix profile install nixpkgs#fossil"},
	}
	for _, c := range cases {
		if got := InstallHint(c.goos, c.rel); !strings.Contains(got, c.want) {
			t.Errorf("%s %q: want %q in:\n%s", c.goos, c.rel, c.want, got)
		}
	}
	// unknown systems still get the download page, and no made-up command
	got := InstallHint("linux", "ID=weirdos\n")
	if !strings.Contains(got, fossilDownloads) || strings.Contains(got, "Install it with") {
		t.Errorf("unknown linux: %s", got)
	}
	if !strings.Contains(InstallHint("freebsd", ""), fossilDownloads) {
		t.Error("other OS should point to downloads")
	}
}
