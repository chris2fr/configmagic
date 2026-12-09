package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var groupRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// homeDir returns the ConfigMagic data directory.
func homeDir() string {
	if h := os.Getenv("CONFIGMAGIC_HOME"); h != "" {
		return h
	}
	u, err := os.UserHomeDir()
	if err != nil {
		u = "."
	}
	return filepath.Join(u, ".configmagic")
}

// runFossil runs the fossil binary in dir and returns combined output.
func runFossil(dir string, args ...string) (string, error) {
	if _, err := exec.LookPath("fossil"); err != nil {
		return "", errors.New("fossil not found on PATH; install it from https://fossil-scm.org")
	}
	cmd := exec.Command("fossil", args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	s := strings.TrimRight(out.String(), "\r\n")
	if err != nil {
		return s, fmt.Errorf("fossil %s: %s", strings.Join(args, " "), firstNonEmpty(s, err.Error()))
	}
	return s, nil
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ---- registry: group name -> checkout directory ----

var regMu sync.Mutex

func regPath() string { return filepath.Join(homeDir(), "groups.json") }

func loadRegistry() map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(regPath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func saveRegistry(m map[string]string) error {
	b, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(regPath(), b, 0o644)
}

func groupDir(name string) (string, error) {
	regMu.Lock()
	defer regMu.Unlock()
	d, ok := loadRegistry()[name]
	if !ok {
		return "", fmt.Errorf("unknown group %q", name)
	}
	return d, nil
}

// ---- operations ----

func initGroup(name, dir string) (string, error) {
	if !groupRe.MatchString(name) {
		return "", errors.New("group name may only contain letters, digits, . _ -")
	}
	if dir == "" {
		dir = "./" + name
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := loadRegistry()
	if _, ok := reg[name]; ok {
		return "", fmt.Errorf("group %q already exists", name)
	}
	repo := filepath.Join(homeDir(), "repos", name+".fossil")
	if _, err := os.Stat(repo); err == nil {
		return "", fmt.Errorf("repository %s already exists", repo)
	}
	if err := os.MkdirAll(filepath.Dir(repo), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if _, err := runFossil(dir, "init", repo); err != nil {
		return "", err
	}
	_, _ = runFossil(dir, "settings", "-R", repo, "autosync", "off")
	if _, err := runFossil(dir, "open", repo); err != nil {
		return "", err
	}
	readme := fmt.Sprintf("# %s\n\nConfiguration grouping managed with [ConfigMagic](https://www.configmagic.com).\n\nDocument architecture and *where* credentials live (vault path, owner), never the credentials themselves.\n", name)
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644); err != nil {
		return "", err
	}
	if _, err := runFossil(dir, "add", "README.md"); err != nil {
		return "", err
	}
	if _, err := runFossil(dir, "commit", "-m", "Initialize "+name); err != nil {
		return "", err
	}
	reg[name] = dir
	if err := saveRegistry(reg); err != nil {
		return "", err
	}
	return dir, nil
}

// snapshot adds new files, removes deleted ones, scans for secrets and commits.
func snapshot(dir, msg string) (string, error) {
	if _, err := runFossil(dir, "addremove"); err != nil {
		return "", err
	}
	changed, err := changedFiles(dir)
	if err != nil {
		return "", err
	}
	if len(changed) == 0 {
		return "Nothing to commit.", nil
	}
	if os.Getenv("CONFIGMAGIC_ALLOW_SECRETS") == "" {
		if hits := scanSecrets(dir, changed); len(hits) > 0 {
			return "", fmt.Errorf("possible secrets detected (store a pointer to the secret, not the secret; CONFIGMAGIC_ALLOW_SECRETS=1 overrides):\n%s", strings.Join(hits, "\n"))
		}
	}
	if msg == "" {
		msg = "snapshot " + time.Now().UTC().Format("2006-01-02T15:04:05Z")
	}
	return runFossil(dir, "commit", "-m", msg, "--no-warnings")
}

func changedFiles(dir string) ([]string, error) {
	out, err := runFossil(dir, "changes", "--no-classify")
	if err != nil {
		return nil, err
	}
	return splitLines(out), nil
}

func extraFiles(dir string) []string {
	out, _ := runFossil(dir, "extras")
	return splitLines(out)
}

func splitLines(s string) []string {
	r := []string{} // non-nil so JSON encodes [] rather than null
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			r = append(r, l)
		}
	}
	return r
}

// safeVersion rejects values that fossil would parse as options.
func safeVersion(v string) error {
	if v == "" || strings.HasPrefix(v, "-") {
		return errors.New("invalid version")
	}
	return nil
}

func rollback(dir, ver string) (string, error) {
	if err := safeVersion(ver); err != nil {
		return "", err
	}
	if ch, err := changedFiles(dir); err != nil {
		return "", err
	} else if len(ch) > 0 {
		return "", errors.New("uncommitted changes present; commit or revert first")
	}
	return runFossil(dir, "update", ver)
}
