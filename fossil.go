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
	return runFossil(dir, "commit", "--hash", "-m", msg, "--no-warnings")
}

func changedFiles(dir string) ([]string, error) {
	out, err := runFossil(dir, "changes", "--no-classify", "--hash")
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

// ---- clone, remote, sync, settings ----

var urlRe = regexp.MustCompile(`^(https?|ssh|file)://[^\s]+$`)

func checkURL(u string) error {
	if !urlRe.MatchString(u) {
		return errors.New("url must start with http://, https://, ssh:// or file://")
	}
	return nil
}

// maskURL hides a password embedded in a URL before it is shown anywhere.
func maskURL(s string) string {
	return regexp.MustCompile(`(://[^/:@\s]+):[^@\s]+@`).ReplaceAllString(s, "$1:****@")
}

// cloneGroup clones a remote Fossil repository into a new group and opens a checkout.
func cloneGroup(name, url, dir string) (string, error) {
	if !groupRe.MatchString(name) {
		return "", errors.New("group name may only contain letters, digits, . _ -")
	}
	if err := checkURL(url); err != nil {
		return "", err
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
	if out, err := runFossil(dir, "clone", url, repo); err != nil {
		return "", errors.New(maskURL(firstNonEmpty(out, err.Error())))
	}
	if _, err := runFossil(dir, "open", repo); err != nil {
		return "", err
	}
	reg[name] = dir
	if err := saveRegistry(reg); err != nil {
		return "", err
	}
	return dir, nil
}

func getRemote(dir string) (string, error) {
	out, err := runFossil(dir, "remote")
	return maskURL(out), err
}

func setRemote(dir, url string) (string, error) {
	if err := checkURL(url); err != nil {
		return "", err
	}
	if _, err := runFossil(dir, "remote", url); err != nil {
		return "", errors.New(maskURL(err.Error()))
	}
	return getRemote(dir)
}

func syncGroup(dir string) (string, error) {
	out, err := runFossil(dir, "sync")
	if err != nil {
		return "", errors.New(maskURL(err.Error()))
	}
	return maskURL(out), nil
}

// Settings editable from the GUI; the CLI's `settings` passes anything through.
var guiSettings = map[string]bool{"autosync": true, "ignore-glob": true, "binary-glob": true, "clean-glob": true}

func getSetting(dir, name string) (string, error) {
	if !guiSettings[name] {
		return "", fmt.Errorf("setting %q is not editable here", name)
	}
	out, err := runFossil(dir, "settings", name)
	if err != nil {
		return "", err
	}
	// fossil matches by prefix (autosync also prints autosync-tries); keep the exact name.
	for _, l := range splitLines(out) {
		if f := strings.Fields(l); len(f) > 0 && f[0] == name {
			return strings.Join(f[1:], " "), nil // e.g. "(local) on"
		}
	}
	return "", nil
}

func setSetting(dir, name, value string) (string, error) {
	if !guiSettings[name] {
		return "", fmt.Errorf("setting %q is not editable here", name)
	}
	if _, err := runFossil(dir, "settings", name, "--", value); err != nil {
		return "", err
	}
	return getSetting(dir, name)
}
