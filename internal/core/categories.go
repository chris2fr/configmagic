package core

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"strings"
)

// Rights the way Fossil means them: a person is given a category, "u" (reader) or "v"
// (developer), and what the category may do is written once in each project, on its "reader"
// and "developer" accounts, where Fossil's own pages edit it. Fossil's starting values count
// on everyone being able to read through "nobody", which a private project takes away; so a
// category still at its starting value (or empty) is filled in. One somebody has set is left.

// The values a category is filled with.
const (
	ReaderCategory    = "ghjorzp"
	DeveloperCategory = "fghijkmnoprwc234"
)

var categories = []struct{ login, fossil, ours string }{
	{"reader", "kptw", ReaderCategory},
	{"developer", "ei", DeveloperCategory},
}

// FillCategories prepares the two category accounts of a repository.
func FillCategories(repo string) error {
	dir := filepath.Dir(repo)
	for _, c := range categories {
		now, err := RunFossil(dir, "sql", "--readonly", "-R", repo, "SELECT '=' || coalesce(cap,'') FROM user WHERE login='"+c.login+"'")
		if err != nil {
			return err
		}
		have := strings.Trim(strings.TrimSpace(now), "'")
		if have == "" { // a repository without this account
			pw := make([]byte, 24) // nobody ever signs in with it
			if _, err := rand.Read(pw); err != nil {
				return err
			}
			if _, err := RunFossil(dir, "user", "new", c.login, "category", hex.EncodeToString(pw), "-R", repo); err != nil {
				return err
			}
		} else if v := strings.TrimPrefix(have, "="); v != "" && v != c.fossil {
			continue
		}
		if _, err := RunFossil(dir, "user", "capabilities", c.login, c.ours, "-R", repo); err != nil {
			return err
		}
	}
	return nil
}
