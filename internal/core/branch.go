package core

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var branchRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

func checkBranch(name string) error {
	if !branchRe.MatchString(name) {
		return errors.New("branch name may only contain letters, digits, . _ / - and must not start with a symbol")
	}
	return nil
}

// Branch is a branch of a repository; Current marks the one checked out.
type Branch struct {
	Name    string `json:"name"`
	Current bool   `json:"current"`
}

// ListBranches returns the open branches, with the checked-out one marked.
func ListBranches(dir string) ([]Branch, error) {
	out, err := RunFossil(dir, "branch", "list")
	if err != nil {
		return nil, err
	}
	res := []Branch{}
	for _, l := range strings.Split(out, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		cur := strings.HasPrefix(strings.TrimLeft(l, " "), "*")
		name := strings.TrimSpace(strings.TrimPrefix(strings.TrimLeft(l, " "), "*"))
		res = append(res, Branch{Name: name, Current: cur})
	}
	return res, nil
}

func requireClean(dir, what string) error {
	files, merge, err := pendingChanges(dir)
	if err != nil {
		return err
	}
	if len(files) > 0 || merge {
		return fmt.Errorf("uncommitted changes present; commit or revert before %s", what)
	}
	return nil
}

// NewBranch creates a branch from the current check-in and switches to it.
func NewBranch(dir, name string) (string, error) {
	if err := checkBranch(name); err != nil {
		return "", err
	}
	if err := requireClean(dir, "creating a branch"); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "branch", "new", name, "current"); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "update", name); err != nil {
		return "", err
	}
	return "Created and switched to branch " + name, nil
}

// SwitchBranch checks out the tip of an existing branch.
func SwitchBranch(dir, name string) (string, error) {
	if err := checkBranch(name); err != nil {
		return "", err
	}
	if err := requireClean(dir, "switching branch"); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "update", name); err != nil {
		return "", err
	}
	return "Switched to branch " + name, nil
}

// Merge merges another branch into the checked-out one. The result is left
// uncommitted so it can be reviewed; with integrate, the merged branch is
// closed when the merge is committed.
func Merge(dir, name string, integrate bool) (string, error) {
	if err := checkBranch(name); err != nil {
		return "", err
	}
	if err := requireClean(dir, "merging"); err != nil {
		return "", err
	}
	args := []string{"merge"}
	if integrate {
		args = append(args, "--integrate")
	}
	out, err := RunFossil(dir, append(args, name)...)
	if err != nil {
		return out, err
	}
	switch {
	case strings.Contains(out, "merge conflict"):
		out += "\n\nConflicts found. Edit the marked files, then commit, or run undo to abandon the merge."
	case out == "" || strings.Contains(out, "Already up-to-date"):
		out += "\nNothing to merge."
	default:
		out += "\n\nMerge staged. Review it, then commit."
	}
	return out, nil
}

// Undo reverts the last merge, update or revert of the checkout.
func Undo(dir string) (string, error) {
	return RunFossil(dir, "undo")
}
