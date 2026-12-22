package core

import "strings"

// Fossil leaves its search off in a new repository. What is written down is there to be
// found again, so ConfigMagic turns it on: the wiki, tickets, commit messages, forum and
// technical notes, and the text files of the project. Fossil shows each person only the
// results their rights let them read.

var searchKinds = []string{"check-in", "document", "ticket", "wiki", "technote", "forum"}

const searchFiles = "*.md,*.txt,*.wiki,*.yml,*.yaml,*.toml,*.ini,*.conf,*.nix,*.csv"

// EnableSearch turns the search on in a repository. Which files it looks into is left
// alone when somebody has already chosen.
func EnableSearch(dir, repo string) error {
	if _, err := RunFossil(dir, append(append([]string{"fts-config", "enable"}, searchKinds...), "-R", repo)...); err != nil {
		return err
	}
	_, err := RunFossil(dir, "sql", "-R", repo, "INSERT OR IGNORE INTO config(name,value,mtime) VALUES('doc-glob','"+searchFiles+"',now())")
	return err
}

// SearchOn tells whether the wiki, the first place to look, can be searched.
func SearchOn(dir, repo string) (bool, error) {
	out, err := RunFossil(dir, "sql", "--readonly", "-R", repo, "SELECT count(*) FROM config WHERE name='search-wiki' AND value='1'")
	return strings.TrimSpace(out) == "1", err
}
