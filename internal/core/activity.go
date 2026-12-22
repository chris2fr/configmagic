package core

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// Entry is one thing that happened in a project: a check-in, or a change to a ticket, a wiki
// page, the forum or a technote.
type Entry struct {
	Time   string `json:"time"` // RFC 3339, UTC
	Kind   string `json:"kind"` // Fossil's: "ci", "t", "w", "f" or "e"
	ID     string `json:"id"`   // the start of the artifact's hash, as /info/ takes it
	User   string `json:"user"`
	Text   string `json:"text"`
	Change string `json:"change,omitempty"` // wiki only: "added", "changed" or "removed"
	Unsent bool   `json:"unsent"`           // not sent to the server yet
}

const activityQuery = `SELECT json_group_array(json_array(strftime('%Y-%m-%dT%H:%M:%SZ', mtime), type, id, who, text, unsent)) FROM (
 SELECT e.mtime AS mtime, e.type AS type, substr(b.uuid,1,16) AS id, coalesce(e.euser, e.user, '') AS who,
  substr(coalesce(e.ecomment, e.comment, ''), 1, 300) AS text, EXISTS(SELECT 1 FROM unsent u WHERE u.rid=e.objid) AS unsent
 FROM event e JOIN blob b ON b.rid=e.objid WHERE e.type IN ('ci','t','w','f','e') ORDER BY e.mtime DESC LIMIT 100)`

var (
	wikiLinkRe = regexp.MustCompile(`\[[^\]|]*\|([^\]]*)\]`)
	htmlTagRe  = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
)

// Activity lists the latest things that happened in the checkout in dir, newest first.
func Activity(dir string) ([]Entry, error) {
	out, err := RunFossil(dir, "sql", "--readonly", activityQuery)
	if err != nil {
		return nil, errors.New(maskURL(err.Error()))
	}
	out = strings.TrimSpace(out)
	// some versions of Fossil print text quoted, as SQL writes it
	if len(out) >= 2 && out[0] == '\'' && out[len(out)-1] == '\'' {
		out = strings.ReplaceAll(out[1:len(out)-1], "''", "'")
	}
	var rows [][]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		return nil, errors.New("cannot read the project's history")
	}
	list := []Entry{}
	for _, r := range rows {
		if len(r) != 6 {
			continue
		}
		s := func(i int) string { v, _ := r[i].(string); return v }
		unsent, _ := r[5].(float64)
		e := Entry{Time: s(0), Kind: s(1), ID: s(2), User: s(3), Unsent: unsent != 0}
		text := htmlTagRe.ReplaceAllString(wikiLinkRe.ReplaceAllString(s(4), "$1"), "")
		if e.Kind == "w" && text != "" {
			if change, ok := map[byte]string{'+': "added", ':': "changed", '-': "removed"}[text[0]]; ok {
				e.Change, text = change, text[1:]
			}
		}
		e.Text = strings.Join(strings.Fields(text), " ")
		list = append(list, e)
	}
	return list, nil
}

// ServerActivity is what of Activity the server is known to have, as of the last sync.
func ServerActivity(dir string) ([]Entry, error) {
	all, err := Activity(dir)
	if err != nil {
		return nil, err
	}
	synced := !SyncStatus(dir).OK.IsZero()
	list := []Entry{}
	for _, e := range all {
		// Fossil does not count a new repository's first check-in as waiting to be sent
		if !e.Unsent && (synced || e.Text != "initial empty check-in") {
			list = append(list, e)
		}
	}
	return list, nil
}

var entryIDRe = regexp.MustCompile(`^[0-9a-f]{10,64}$`)

// EntryURL is the page of one entry, on this computer's Fossil (started if need be) or on
// the server's. The address is built here, never taken from the page.
func EntryURL(dir, id string, onServer bool) (string, error) {
	if !entryIDRe.MatchString(id) {
		return "", errors.New("unknown entry")
	}
	var base string
	var err error
	if onServer {
		base, err = RemoteUIURL(dir)
	} else {
		base, err = StartFossilUI(dir)
	}
	if err != nil {
		return "", err
	}
	return strings.TrimRight(base, "/") + "/info/" + id, nil
}

// ServerAccount says who is signed in to the project's server.
type ServerAccount struct {
	Address    string `json:"address"` // where to sign in; "" when the project has no web server
	SignedIn   bool   `json:"signed_in"`
	Who        string `json:"who,omitempty"`
	Host       string `json:"host,omitempty"`
	FossilUser string `json:"fossil_user,omitempty"`
	Admin      string `json:"admin,omitempty"` // the project's page on the administration site
}
