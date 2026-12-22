package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAddEntry(t *testing.T) {
	for _, lang := range []string{"en", "fr", "ru"} {
		for _, kind := range AddKinds {
			if n := len(AddFields(kind, lang)); n != len(AddFields(kind, "en")) || n < 3 {
				t.Errorf("%s %s: %d questions", lang, kind, n)
			}
		}
	}
	d := t.TempDir()
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(d, "home"))
	t.Setenv("HOME", d)
	t.Setenv("USER", "tester")
	dir, err := InitFrom("acme", filepath.Join(d, "acme"), "servers", "fr")
	if err != nil {
		t.Fatal(err)
	}
	// asked in English, filed in the folder the project has
	p, err := AddEntry(dir, "server", "en", "Web 1 / Paris", []string{"web pages"})
	if err != nil || p != "serveurs/web-1-paris.md" {
		t.Fatal(p, err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, p))
	if s := string(b); !strings.HasPrefix(s, "# Web 1 / Paris\n\n- Kind: web pages\n") || strings.Contains(s, "Copy this") {
		t.Error(s)
	}
	if _, err := AddEntry(dir, "server", "en", "web 1 paris", nil); err == nil {
		t.Error("written over an existing file")
	}
	if _, err := AddEntry(dir, "server", "en", "../..", nil); err == nil {
		t.Error("a name of dots was accepted")
	}
	if _, err := AddEntry(dir, "service", "fr", "mail", []string{"password: hunter22secret"}); err == nil {
		t.Error("a secret was accepted")
	}
	for _, n := range []string{"Web", "Courrier|2"} {
		if page, err := AddEntry(dir, "access", "fr", n, []string{"SSH", "coffre"}); err != nil || page != "Accès" {
			t.Fatal(page, err)
		}
	}
	out := filepath.Join(d, "page")
	if _, err := RunFossil(dir, "wiki", "export", "Accès", out); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(out)
	s := string(b)
	if !strings.Contains(s, "|\n|---|---|---|---|\n| Web | SSH | coffre | … |\n| Courrier\\|2 | SSH | coffre | … |\n\n## ") {
		t.Error(s)
	}
	// a project with no Access page gets one
	other, err := InitFrom("bare", filepath.Join(d, "bare"), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if page, err := AddEntry(other, "access", "en", "Box", nil); err != nil || page != "Access" {
		t.Fatal(page, err)
	}
}
