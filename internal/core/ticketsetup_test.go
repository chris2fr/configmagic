package core

import (
	"encoding/hex"
	"strings"
	"testing"
)

// What a project set under /tktsetup stays; the rest is given ConfigMagic's.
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
