package core

import (
	"os"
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
	for _, l := range append(append(append([]string{}, dueLabels...), respLabels...), statusLabels...) {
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
	for _, lang := range []string{"en", "fr", "ru"} {
		ops, err := InitFrom("ops-"+lang, filepath.Join(d, "ops-"+lang), "operations", lang)
		if err != nil {
			t.Fatal(err)
		}
		if items, err := Inventory(ops, now); err != nil || len(items) != 0 {
			t.Error(lang, "the examples are not things", items, err)
		}
	}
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
	// a change of state rewrites that line only
	path := items[1].Path
	values := []string{}
	for _, f := range items[1].Fields {
		values = append(values, f[1])
	}
	before, _ := os.ReadFile(filepath.Join(dir, path))
	values[0] = "Autre type"
	if err := EditEntry(dir, path, values); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, path))
	if want := strings.Replace(string(before), "- Type : …", "- Type : Autre type", 1); string(after) != want {
		t.Errorf("%q", after)
	}
	values[0] = "password: hunter22secret"
	if EditEntry(dir, path, values) == nil || EditEntry(dir, "../x.md", values) == nil || EditEntry(dir, path, values[1:]) == nil {
		t.Error("a bad edit was accepted")
	}
	if s := InventoryCSV(items); !strings.Contains(s, "'=Domaine") || strings.Count(s, "\n") != 4 {
		t.Error(s)
	}
	for _, over := range []string{"Done", "Terminé le 3", "Закрыто"} {
		if it := readItem("change", "changes/x.md", "- Status: "+over+"\n- Planned for: 2026-01-01\n", now); it.Due != "" || it.Status != over {
			t.Error("a finished change is still to come", it)
		}
	}
	if it := readItem("server", "servers/x.md", "- Renew before: 03/04/2027\n", now); it.Due != "" || it.BadDate == "" {
		t.Error("an ambiguous date was read", it)
	}
}
