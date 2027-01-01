package core

// Choosing what a commit holds: in the app a new file is left out until it is added
// ("tracked"). The command line's commit still takes every new file (Snapshot).

import (
	"errors"
	"slices"
	"strings"
)

// AddedAndMissing lists the files added since the last commit, and the tracked files that are no
// longer in the folder.
func AddedAndMissing(dir string) (added, missing []string) {
	added, missing = []string{}, []string{}
	out, _ := RunFossil(dir, "changes", "--classify", "--hash")
	for _, l := range splitLines(out) {
		state, name, _ := strings.Cut(l, " ")
		switch name = strings.TrimSpace(name); state {
		case "ADDED":
			added = append(added, name)
		case "MISSING":
			missing = append(missing, name)
		}
	}
	return added, missing
}

// TrackFiles adds untracked files to the next commit. Only files Fossil itself reports as
// untracked are taken.
func TrackFiles(dir string, names []string) error {
	if len(names) == 0 {
		return errors.New("choose the files to add")
	}
	extras := ExtraFiles(dir)
	args := []string{"add"}
	for _, n := range names {
		if !slices.Contains(extras, n) {
			return errors.New("this file is not there any more, or is already tracked: look again")
		}
		args = append(args, "./"+n)
	}
	if err := tooLarge(dir, names); err != nil {
		return err
	}
	_, err := RunFossil(dir, args...)
	return err
}

// UntrackFile takes a file that was just added out of the next commit. The file stays.
func UntrackFile(dir, name string) error {
	if added, _ := AddedAndMissing(dir); !slices.Contains(added, name) {
		return errors.New("this file is not there any more, or is already tracked: look again")
	}
	_, err := RunFossil(dir, "rm", "--soft", "./"+name)
	return err
}

// CommitTracked records the changes to tracked files and the files that were added; a file
// that was deleted from the folder is recorded as deleted. Untracked files stay out.
func CommitTracked(dir, msg string) (string, error) {
	_, missing := AddedAndMissing(dir)
	for _, n := range missing {
		if _, err := RunFossil(dir, "rm", "--soft", "./"+n); err != nil {
			return "", err
		}
	}
	return commitPending(dir, msg)
}
