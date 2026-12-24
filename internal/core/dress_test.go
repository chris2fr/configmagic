package core

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitProjectNamesAndSkins(t *testing.T) {
	if _, err := exec.LookPath("fossil"); err != nil {
		t.Skip("no fossil")
	}
	home := t.TempDir()
	t.Setenv("CONFIGMAGIC_HOME", home)
	t.Setenv("HOME", home)
	t.Setenv("FOSSIL_HOME", home)
	dir, err := InitProject("acme.prod_1", filepath.Join(t.TempDir(), "w"), "", "ru", "Acme: l'été", "Les serveurs d'Acme.")
	if err != nil {
		t.Fatal(err)
	}
	p, err := GetProject(dir)
	if err != nil || p.Name != "Acme: l'été" || p.Description != "Les serveurs d'Acme." {
		t.Errorf("project = %+v %v", p, err)
	}
	out, err := RunFossil(dir, "sql", "SELECT value FROM config WHERE name='header'")
	if err != nil || !strings.Contains(out, "cm-bar") {
		t.Errorf("no ConfigMagic skin: %v %.120s", err, out)
	}
	page, err := RunFossil(dir, "wiki", "export", StartPage)
	if err != nil || !strings.HasPrefix(page, "# Acme: l'été\n\nLes serveurs d'Acme.\n\n## С чего начать") {
		t.Errorf("first page: %v %.200q", err, page)
	}
	out, err = RunFossil(dir, "sql", "SELECT value FROM config WHERE name IN ('email-url','index-page') ORDER BY name")
	if err != nil || !strings.Contains(out, "https://hub.configmagic.com/f/acme.prod_1") || !strings.Contains(out, "/wiki?name=index") {
		t.Errorf("address and index page: %v %s", err, out)
	}
}
