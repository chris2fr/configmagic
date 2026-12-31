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
// Developer includes reader (its "u"), and a moderator is a developer ("v") who moderates.

// The values a category is filled with.
const (
	ReaderCategory    = "ghjorzpC23"           // also the chat and the forum, their posts checked first
	DeveloperCategory = "fghijkmnoprwc234ubCy" // also attach files, the chat, and change unversioned files
	// as filled up to v0.6.4
	readerBefore    = "ghjorzp"
	developerBefore = "fghijkmnoprwc234"
	// as filled up to v0.6.14: without y, a developer's vault or file was not sent
	developerWas = "fghijkmnoprwc234ubC"
)

var categories = []struct{ login, fossil, before, was, ours string }{
	{"reader", "kptw", readerBefore, readerBefore, ReaderCategory},
	{"developer", "ei", developerBefore, developerWas, DeveloperCategory},
}

// Category is what one of the two category accounts of a repository holds.
type Category struct {
	Login string // "reader" or "developer"
	Caps  string // before anything was changed
	Ours  string // what Configmagic fills in
	State string // "ok", "to fill" (missing or still as made) or "set by hand"
}

// FillCategories prepares the two category accounts of a repository.
func FillCategories(repo string) error {
	_, err := Categories(repo, true)
	return err
}

// Categories says how the two category accounts of a repository stand and, with fill, gives
// those still as made their values. What somebody has set is never changed.
func Categories(repo string, fill bool) ([]Category, error) {
	dir := filepath.Dir(repo)
	var out []Category
	for _, c := range categories {
		now, err := RunFossil(dir, "sql", "--readonly", "-R", repo, "SELECT '=' || coalesce(cap,'') FROM user WHERE login='"+c.login+"'")
		if err != nil {
			return nil, err
		}
		have := strings.Trim(strings.TrimSpace(now), "'")
		state := Category{Login: c.login, Caps: strings.TrimPrefix(have, "="), Ours: c.ours, State: "to fill"}
		switch v := state.Caps; {
		case have == "", v == "", v == c.fossil, v == c.before, v == c.was:
		case v == c.ours:
			state.State = "ok"
		default:
			state.State = "set by hand"
		}
		out = append(out, state)
		if !fill || state.State != "to fill" {
			continue
		}
		if have == "" { // a repository without this account
			pw := make([]byte, 24) // nobody ever signs in with it
			if _, err := rand.Read(pw); err != nil {
				return nil, err
			}
			if _, err := RunFossil(dir, "user", "new", c.login, "category", hex.EncodeToString(pw), "-R", repo); err != nil {
				return nil, err
			}
		}
		if _, err := RunFossil(dir, "user", "capabilities", c.login, c.ours, "-R", repo); err != nil {
			return nil, err
		}
	}
	return out, nil
}
