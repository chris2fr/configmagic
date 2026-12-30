package core

import (
	"encoding/hex"
	"path/filepath"
	"strings"
	"testing"
)

// What a project set under /tktsetup stays; the rest is given Configmagic's.
func TestSetUpTickets(t *testing.T) {
	row := func(k, v string) string { return "'" + k + "=" + hex.EncodeToString([]byte(v)) + "'\n" }
	have, written := "", ""
	run := func(args ...string) (string, error) {
		if strings.HasPrefix(args[1], "SELECT count(*) FROM reportfmt") {
			return "0\n", nil
		}
		if strings.HasPrefix(args[1], "SELECT") {
			return have, nil
		}
		written = args[1]
		return "", nil
	}
	if set, err := setUpTickets(run); err != nil || len(set) != 4 {
		t.Fatal(set, err)
	}
	// own types stay, Fossil's severities become numbers
	have = row(ticketCommonKey, "set type_choices {Request Billing}\nset severity_choices {Critical Severe Important Minor Cosmetic}\n") +
		row(ticketPageKey, "mine") + row(ticketEditKey, "mine") + row(ticketViewKey, "mine")
	set, err := setUpTickets(run)
	if err != nil || len(set) != 1 || written != setConfig(ticketCommonKey, "set type_choices {Request Billing}\nset severity_choices {1 2 3 4 5}\n") {
		t.Fatal(set, err, written)
	}
	have = row(ticketCommonKey, "set type_choices {a}\nset severity_choices {low high}\n") + row(ticketPageKey, "mine") + row(ticketEditKey, "mine") + row(ticketViewKey, "mine")
	if set, err := setUpTickets(run); err != nil || set != nil {
		t.Fatal(set, err)
	}
	if !strings.Contains(ticketScript(ticketTypes), "{Change Problem Incident {Support Request} Other}") {
		t.Fatal(ticketScript(ticketTypes))
	}
	if strings.Contains(ticketNewPage+ticketEditPage+ticketViewPage, "foundin") {
		t.Fatal("the version is asked for")
	}
}

// A project set up before the categories gets them, unless it chose its own.
func TestTicketCategoriesUpgrade(t *testing.T) {
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("USER", "tester")
	repo := filepath.Join(d, "r.fossil")
	if out, err := RunFossil(d, "new", repo); err != nil {
		t.Fatal(out, err)
	}
	run := projectRunner("", repo)
	old := strings.Replace(ticketScript(ticketTypes), "{app www com admin sysadmin net org info gov misc}", "{}", 1)
	if _, err := run("sql", setConfig(ticketCommonKey, old)+setConfig(ticketPageKey, beforeCategories(ticketNewPage))); err != nil {
		t.Fatal(err)
	}
	if _, err := setUpTickets(run); err != nil {
		t.Fatal(err)
	}
	out, err := run("sql", "SELECT value FROM config WHERE name IN ('ticket-common','ticket-newpage')")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "set subsystem_choices {app www com admin sysadmin net org info gov misc}") || strings.Contains(out, "Subsystem:") {
		t.Error("not brought up to date:", out)
	}
	// the default as it was before is brought up to date without being asked
	if _, err := run("sql", setConfig(ticketCommonKey, "set subsystem_choices {app www com admin sysadmin net org misc}\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := setUpTickets(run); err != nil {
		t.Fatal(err)
	}
	if out, err = run("sql", "SELECT value FROM config WHERE name='ticket-common'"); err != nil || !strings.Contains(out, "org info gov misc}") {
		t.Error("the old default was not brought up to date:", out, err)
	}
	// asked for, the default list replaces whatever the project had
	if _, err := run("sql", setConfig(ticketCommonKey, "set type_choices {A}\nset subsystem_choices {mine}\n")); err != nil {
		t.Fatal(err)
	}
	if err := DefaultCategories(repo); err != nil {
		t.Fatal(err)
	}
	out, err = run("sql", "SELECT value FROM config WHERE name='ticket-common'")
	if err != nil || !strings.Contains(out, "{app www com admin sysadmin net org info gov misc}") || strings.Contains(out, "mine") || !strings.Contains(out, "set type_choices {A}") {
		t.Error("the categories were not replaced, or more was:", out, err)
	}
}
