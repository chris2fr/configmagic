package core

// Removing a project's copy from this computer: its working files and its repository file,
// after saying what would be lost. Only the files Fossil knows are deleted from the folder:
// anything else in it stays where it is.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// LocalCheck is what deleting the local copy would lose.
type LocalCheck struct {
	Dir      string   `json:"dir"`
	Repo     string   `json:"repo"`
	Changes  []string `json:"changes"`   // not committed: added, edited, removed, merged
	Stashes  int      `json:"stashes"`   // set aside in this folder
	Unsent   int      `json:"unsent"`    // committed here and never sent to the server
	NoServer bool     `json:"no_server"` // there is no server: this may be the only copy
	Uploads  bool     `json:"uploads"`   // it holds downloads (unversioned files), whose sending is not recorded
	Shared   string   `json:"shared"`    // another folder that uses the repository file: the file is kept
}

var stashLine = regexp.MustCompile(`(?m)^\s*\d+:`)

func count(dir, query string) (int, error) {
	out, err := RunFossil(dir, "sql", "--readonly", query)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.Trim(strings.TrimSpace(out), `'`))
}

// CheckLocalDelete looks at a project before its local copy is deleted. It refuses when it
// cannot tell what would be lost.
func CheckLocalDelete(group string) (LocalCheck, error) {
	var c LocalCheck
	dir, err := GroupDir(group)
	if err != nil {
		return c, err
	}
	if GroupMissing(dir) {
		return c, errors.New("there is no working copy here: remove the project from the list instead")
	}
	c.Dir = dir
	if c.Repo, err = RepositoryFile(dir); err != nil {
		return c, err
	}
	out, err := RunFossil(dir, "changes", "--hash")
	if err != nil {
		return c, err
	}
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			c.Changes = append(c.Changes, l)
		}
	}
	if out, err = RunFossil(dir, "stash", "ls"); err != nil {
		return c, err
	}
	c.Stashes = len(stashLine.FindAllString(out, -1))
	if c.Unsent, err = count(dir, "SELECT (SELECT count(*) FROM unsent) + (SELECT count(*) FROM private)"); err != nil {
		return c, err
	}
	if out, err = RunFossil(dir, "remote"); err != nil {
		return c, err
	}
	c.NoServer = !strings.Contains(out, "://") || strings.Contains(out, "file://")
	n, err := count(dir, "SELECT count(*) FROM repository.sqlite_master WHERE name='unversioned'")
	if err != nil {
		return c, err
	}
	if n > 0 {
		if n, err = count(dir, "SELECT count(*) FROM unversioned WHERE hash IS NOT NULL"); err != nil {
			return c, err
		}
		c.Uploads = n > 0
	}
	c.Shared, err = otherCheckout(group, dir, c.Repo)
	return c, err
}

func sameFile(a, b string) bool {
	x, err1 := os.Stat(a)
	y, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(x, y)
}

// otherCheckout is another folder, known to the repository or to the project list, that is
// opened from the same repository file; "" when there is none.
func otherCheckout(group, dir, repo string) (string, error) {
	out, err := RunFossil(dir, "sql", "--readonly", "SELECT substr(name,7) FROM config WHERE name GLOB 'ckout:*'")
	if err != nil {
		return "", err
	}
	var others []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.Trim(strings.TrimSpace(l), `'`); l != "" {
			others = append(others, filepath.Clean(l))
		}
	}
	for g, d := range LoadRegistry() {
		if g != group {
			others = append(others, d)
		}
	}
	for _, d := range others {
		if sameFile(d, dir) || GroupMissing(d) {
			continue
		}
		if r, err := RepositoryFile(d); err == nil && sameFile(r, repo) {
			return d, nil
		}
	}
	return "", nil
}

// Deleted says what was done.
type Deleted struct {
	Dir      string `json:"dir"`
	Left     int    `json:"left"`      // files still in the folder, which were not part of the project
	RepoKept bool   `json:"repo_kept"` // another folder uses it
}

// ErrWouldLose: the copy holds work that the caller has not agreed to lose.
var ErrWouldLose = errors.New("this copy holds work that would be lost: check it again")

// plain says whether dir/name is reached without going through a symbolic link, so that
// deleting it cannot reach outside the folder.
func plain(dir, name string) bool {
	if !filepath.IsLocal(name) {
		return false
	}
	p := dir
	parts := strings.Split(filepath.Clean(name), string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		p = filepath.Join(p, part)
		if st, err := os.Lstat(p); err != nil || !st.IsDir() {
			return false
		}
	}
	return true
}

// DeleteLocal deletes a project's working files and repository file and takes it off the
// list. discard and unsent say that the person has agreed to lose uncommitted work, and work
// the server does not have. Nothing on the server is touched.
func DeleteLocal(group string, discard, unsent bool) (Deleted, error) {
	var done Deleted
	c, err := CheckLocalDelete(group)
	if err != nil {
		return done, err
	}
	if !discard && (len(c.Changes) > 0 || c.Stashes > 0) || !unsent && (c.Unsent > 0 || c.NoServer || c.Uploads) {
		return done, ErrWouldLose
	}
	out, err := RunFossil(c.Dir, "ls")
	if err != nil {
		return done, err
	}
	done.Dir, done.RepoKept = c.Dir, c.Shared != ""
	if _, err := RunFossil(c.Dir, "close", "--force"); err != nil {
		return done, err
	}
	folders := map[string]bool{}
	for _, name := range strings.Split(out, "\n") {
		name = filepath.FromSlash(strings.TrimRight(name, "\r"))
		if name == "" || !plain(c.Dir, name) {
			continue
		}
		p := filepath.Join(c.Dir, name)
		if st, err := os.Lstat(p); err != nil || st.IsDir() {
			continue
		}
		if err := os.Remove(p); err != nil {
			return done, err
		}
		for d := filepath.Dir(name); d != "."; d = filepath.Dir(d) {
			folders[d] = true
		}
	}
	for _, f := range []string{".fslckout", "_FOSSIL_"} {
		if err := os.Remove(filepath.Join(c.Dir, f)); err != nil && !os.IsNotExist(err) {
			return done, err
		}
	}
	// emptied folders, deepest first; os.Remove leaves any that still holds something
	for again := true; again; {
		again = false
		for d := range folders {
			if os.Remove(filepath.Join(c.Dir, d)) == nil {
				delete(folders, d)
				again = true
			}
		}
	}
	_ = filepath.WalkDir(c.Dir, func(_ string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			done.Left++
		}
		return nil
	})
	if done.Left == 0 {
		_ = os.Remove(c.Dir)
	}
	if !done.RepoKept {
		if err := os.Remove(c.Repo); err != nil {
			return done, err
		}
		for _, end := range []string{"-wal", "-shm", "-journal"} {
			_ = os.Remove(c.Repo + end)
		}
	}
	return done, ForgetGroup(group)
}
