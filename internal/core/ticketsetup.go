package core

import (
	_ "embed"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// Fossil's ticket settings (/tktsetup) as Configmagic sets them: the types of a configuration
// management, importance and urgency
// (Fossil's severity and priority) from 1 (the most) to 5, pages without the version, and a new-ticket
// page that asks for an e-mail address only of someone who is not signed in.
//
//go:embed tickets/newpage.th1
var ticketNewPage string

//go:embed tickets/editpage.th1
var ticketEditPage string

//go:embed tickets/viewpage.th1
var ticketViewPage string

var ticketTypes = []string{"Change", "Problem", "Incident", "Support Request", "Other"}

const (
	ticketCommonKey = "ticket-common"
	ticketPageKey   = "ticket-newpage"
	ticketEditKey   = "ticket-editpage"
	ticketViewKey   = "ticket-viewpage"
)

// Fossil's own lists, as ticket-common holds them when nobody chose others.
var fossilLists = []string{
	"set type_choices {Code_Defect Build_Problem Documentation Feature_Request Incident}",
	"set severity_choices {Critical Severe Important Minor Cosmetic}",
	"set priority_choices {Immediate High Medium Low Zero}",
	"set subsystem_choices {}",
	// Configmagic's own default before "info" and "gov": nobody chose it either
	"set subsystem_choices {app www com admin sysadmin net org misc}",
}

// Fossil's "All Tickets" report as a new repository has it, recognised by what it selects.
const fossilsReport = "title='All Tickets' AND sqlcode LIKE '%substr(tkt_uuid,1,10) AS ''#''%' AND sqlcode LIKE '%subsystem,%title%FROM ticket' AND sqlcode NOT LIKE '%WHERE tkt%'"

// ticketReport is what replaces it: what is still open first, then the most urgent and important.
const ticketReport = `SELECT
  CASE WHEN status IN ('Open','Verified') THEN '#f2dcdc'
       WHEN status='Review' THEN '#e8e8e8'
       WHEN status='Fixed' THEN '#cfe8bd'
       WHEN status='Tested' THEN '#bde5d6'
       WHEN status='Deferred' THEN '#cacae5'
       ELSE '#c8c8c8' END AS 'bgcolor',
  substr(tkt_uuid,1,10) AS '#',
  title AS 'Title',
  type AS 'Type',
  subsystem AS 'Category',
  status AS 'Status',
  severity AS 'Importance',
  priority AS 'Urgency',
  date(tkt_mtime) AS 'Changed'
FROM ticket
ORDER BY status IN ('Closed','Fixed','Tested'), priority, severity, tkt_mtime DESC`

var categoriesLineRe = regexp.MustCompile(`(?m)^set subsystem_choices .*$`)

// DefaultCategories replaces the project's ticket categories with Configmagic's list and
// brings its ticket pages up to date. A project may choose its own again in Fossil's ticket
// settings (ticket-common).
func DefaultCategories(repo string) error {
	run := projectRunner("", repo)
	out, err := run("sql", "SELECT hex(value) FROM config WHERE name='"+ticketCommonKey+"'")
	if err != nil {
		return err
	}
	old, err := hex.DecodeString(strings.Trim(strings.TrimSpace(out), "'"))
	if err != nil {
		return err
	}
	if len(old) > 0 { // none: setUpTickets writes the whole of it
		line := categoriesLineRe.FindString(ticketScript(ticketTypes))
		text := categoriesLineRe.ReplaceAllLiteralString(string(old), line)
		if !categoriesLineRe.Match(old) {
			text = strings.TrimRight(text, "\n") + "\n" + line + "\n"
		}
		if _, err := run("sql", setConfig(ticketCommonKey, text)); err != nil {
			return err
		}
	}
	_, err = setUpTickets(run)
	return err
}

// beforeCategories is a ticket page as up to v0.6.4, where the category was a "Subsystem".
func beforeCategories(page string) string {
	return strings.NewReplacer(
		"  # the category starts as \"misc\", where the project's list has it\n  if {![info exists subsystem]} {if {[lsearch $subsystem_choices misc] >= 0} {set subsystem misc}}\n", "",
		"[T {Category:} {Catégorie :} {الفئة:}]", "[T {Subsystem:} {Sous-système :} {المكوّن:}]",
		"[T {What is it about?} {De quoi s’agit-il ?} {بماذا يتعلق؟}]", "[T {Which subsystem is affected?} {Quel sous-système est concerné ?} {ما المكوّن المعني؟}]",
	).Replace(page)
}

// setUpTickets writes those of the ticket settings that the project has not set itself: what
// somebody chose under /tktsetup, or a template, is never replaced. In a ticket-common that is
// there already, only a list still as Fossil has it is changed.
func setUpTickets(run func(args ...string) (string, error)) ([]string, error) {
	keys := []string{ticketCommonKey, ticketPageKey, ticketEditKey, ticketViewKey}
	out, err := run("sql", "SELECT name||'='||hex(value) FROM config WHERE name IN ('"+strings.Join(keys, "','")+"')")
	if err != nil {
		return nil, err
	}
	have := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if k, h, ok := strings.Cut(strings.Trim(strings.TrimSpace(l), "'"), "="); ok {
			b, err := hex.DecodeString(h)
			if err != nil {
				return nil, err
			}
			have[k] = string(b)
		}
	}
	want := map[string]string{ticketCommonKey: ticketScript(ticketTypes), ticketPageKey: ticketNewPage, ticketEditKey: ticketEditPage, ticketViewKey: ticketViewPage}
	if old, ok := have[ticketCommonKey]; ok {
		new := old
		for _, line := range strings.Split(want[ticketCommonKey], "\n") {
			name, _, ok := strings.Cut(line, "{")
			for _, theirs := range fossilLists {
				if ok && strings.HasPrefix(theirs, name) {
					new = strings.Replace(new, theirs, line, 1)
				}
			}
		}
		want[ticketCommonKey] = old
		if new != old {
			want[ticketCommonKey] = new
			delete(have, ticketCommonKey)
		}
	}
	// a page as Configmagic wrote it before the categories is brought up to date
	for _, k := range keys[1:] {
		if have[k] == beforeCategories(want[k]) {
			delete(have, k)
		}
	}
	var sql strings.Builder
	var done []string
	for _, k := range keys {
		if _, ok := have[k]; !ok {
			sql.WriteString(setConfig(k, want[k]))
			done = append(done, k)
		}
	}
	// the ticket list: only Fossil's own "All Tickets" is replaced, one somebody changed stays
	mine, err := run("sql", "SELECT count(*) FROM reportfmt WHERE "+fossilsReport)
	if err != nil {
		return nil, err
	}
	if n := strings.TrimSpace(mine); n != "" && n != "0" {
		fmt.Fprintf(&sql, "UPDATE reportfmt SET sqlcode=CAST(x'%x' AS TEXT), mtime=strftime('%%s','now') WHERE %s;", ticketReport, fossilsReport)
		done = append(done, "ticket list")
	}
	if len(done) == 0 {
		return nil, nil
	}
	_, err = run("sql", sql.String())
	return done, err
}
