package core

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestInventory(t *testing.T) {
	// the lines the inventory knows are lines of the templates
	have := []string{}
	for _, lang := range []string{"en", "fr", "ru"} {
		for _, kind := range AddKinds {
			have = append(have, AddFields(kind, lang)...)
		}
	}
	for _, l := range append(append([]string{}, dueLabels...), respLabels...) {
		if !slices.Contains(have, l) {
			t.Errorf("no template has a line %q", l)
		}
	}
	d := t.TempDir()
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(d, "home"))
	t.Setenv("HOME", d)
	t.Setenv("USER", "tester")
	dir, err := InitFrom("home", filepath.Join(d, "home-it"), "estate", "fr")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, time.UTC)
	if items, err := Inventory(dir, now); err != nil || len(items) != 0 {
		t.Fatal("the examples are not things", items, err)
	}
	add := func(kind, name string, byField map[string]string) {
		t.Helper()
		values := []string{}
		for _, f := range AddFields(kind, "fr") {
			values = append(values, byField[f])
		}
		if _, err := AddEntry(dir, kind, "fr", name, values); err != nil {
			t.Fatal(kind, err)
		}
	}
	add("computer", "Portable Léa", map[string]string{"Responsable": "Léa", "Garantie jusqu’au": "31/03/2027"})
	add("subscription", "=Domaine", map[string]string{"À renouveler avant": "2026-12-01", "Où sont gardés les identifiants": "Bitwarden, dossier Maison"})
	add("vault", "Bitwarden", map[string]string{"Outil": "Bitwarden", "Si l’accès est perdu": "la fiche de secours est dans le tiroir"})
	items, err := Inventory(dir, now)
	if err != nil || len(items) != 3 {
		t.Fatal(items, err)
	}
	if a, b := items[0], items[1]; a.Name != "=Domaine" || a.Days != -21 || !a.NoOne || b.Due != "2027-03-31" || b.Days != 99 || b.NoOne {
		t.Error(items)
	}
	if s := InventoryCSV(items); !strings.Contains(s, "'=Domaine") || strings.Count(s, "\n") != 4 {
		t.Error(s)
	}
	if it := readItem("server", "servers/x.md", "- Renew before: 03/04/2027\n", now); it.Due != "" || it.BadDate == "" {
		t.Error("an ambiguous date was read", it)
	}
}
