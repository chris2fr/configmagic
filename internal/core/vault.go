package core

// A project's vault: one KeePass file, kept as the unversioned file vault.kdbx (only its latest
// copy is kept), edited by KeePassXC on a working copy of its own, outside the project folder.
// Configmagic never reads inside it and never asks for its password. See design/vault.md.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// VaultName is the vault among the project's unversioned files.
const VaultName = "vault.kdbx"

const vaultMax = 16 << 20

var (
	errVaultConflict = errors.New("the vault was changed both here and on the server: nothing was sent. Open the vault, merge the server's copy into it (Database, Merge From Database), save, then say it is merged")
	errVaultPublic   = errors.New("the server shows this project's files to anyone: a vault belongs in a private project only, so nothing was sent")
)

// Vault says how a project's vault stands on this computer.
type Vault struct {
	Has      bool   `json:"has"`
	Changed  bool   `json:"changed"`        // changed here since it was last exchanged with the server
	Conflict string `json:"conflict"`       // the server's copy, to merge in KeePassXC ("" for none)
	KeePass  bool   `json:"keepass"`        // KeePassXC is installed
	Server   bool   `json:"server"`         // the project has a server
	Path     string `json:"path,omitempty"` // the working copy
}

type vaultMemo struct {
	Base     string `json:"base"`     // the content last agreed with the server
	Conflict string `json:"conflict"` // the server's content waiting to be merged
	Before   string `json:"before"`   // what the working copy held when the conflict was found
}

// vaultKey names a project's working copy: the project's name, else one made from its folder
// (no project name begins with "_").
func vaultKey(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	name := ""
	for n, d := range LoadRegistry() {
		if other, err := filepath.Abs(d); err == nil && other == abs && projectKeyRe.MatchString(n) && (name == "" || n < name) {
			name = n
		}
	}
	if name == "" {
		sum := sha256.Sum256([]byte(abs))
		name = "_" + hex.EncodeToString(sum[:8])
	}
	return name
}

// The working copy lies beside the repository files, under the project's name: me.kdbx beside
// me.fossil, the same on each computer, so that another vault's AutoOpen entry can say
// {DB_DIR}/work.kdbx. The server's copy to merge lies beside it ("~" is in no project name).
func vaultFile(dir string) string { return filepath.Join(HomeDir(), "repos", vaultKey(dir)+".kdbx") }
func vaultTheirs(dir string) string {
	return filepath.Join(HomeDir(), "repos", vaultKey(dir)+"~server.kdbx")
}
func memoFile(dir string) string { return filepath.Join(HomeDir(), "vaults", vaultKey(dir)+".json") }

func readMemo(dir string) (m vaultMemo) {
	if b, err := os.ReadFile(memoFile(dir)); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func writeMemo(dir string, m vaultMemo) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(memoFile(dir)), 0o700); err != nil {
		return err
	}
	return os.WriteFile(memoFile(dir), b, 0o600)
}

// sumOf is the content's hash, "" when there is no file.
func sumOf(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// isKdbx is whether b begins as a KeePass file does (KeePass 2 and later).
func isKdbx(b []byte) bool {
	return bytes.HasPrefix(b, []byte{0x03, 0xd9, 0xa2, 0x9a, 0x67, 0xfb, 0x4b, 0xb5})
}

// exportVault writes the vault held by the checkout in dir (or by the repository file repo) to
// out, and says whether there is one.
func exportVault(dir, repo, out string) (bool, error) {
	var at []string
	if repo != "" {
		at = []string{"-R", repo}
	}
	names, err := RunFossil(dir, append([]string{"uv", "ls"}, at...)...)
	if err != nil {
		return false, err
	}
	found := false
	for _, n := range splitLines(names) {
		found = found || strings.TrimSpace(n) == VaultName
	}
	if !found {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o700); err != nil {
		return false, err
	}
	if _, err := RunFossil(dir, append([]string{"uv", "export", VaultName, out}, at...)...); err != nil {
		return false, err
	}
	return true, os.Chmod(out, 0o600)
}

// repoSum is the hash of the vault the checkout holds, "" for none.
func repoSum(dir string) (string, error) {
	tmp, err := os.MkdirTemp("", "configmagic-vault-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, VaultName)
	if _, err := exportVault(dir, "", out); err != nil {
		return "", err
	}
	return sumOf(out), nil
}

// vaultSides says which content this computer has: the working copy when it has changed since
// it was last agreed, else what the project holds.
func vaultSides(dir string) (local, held string, m vaultMemo, err error) {
	m = readMemo(dir)
	if held, err = repoSum(dir); err != nil {
		return "", "", m, err
	}
	if _, err := os.Stat(memoFile(dir)); err == nil {
		local = sumOf(vaultFile(dir))
	}
	if local == "" || (local == m.Base && held != "") {
		local = held
	}
	return local, held, m, nil
}

// editedHere is whether local is this computer's own doing, not yet agreed with the server. A
// vault that only arrived here (never opened, never agreed) is not.
func editedHere(dir, local string, m vaultMemo) bool {
	_, err := os.Stat(memoFile(dir))
	return local != m.Base && (m.Base != "" || err == nil && sumOf(vaultFile(dir)) != "")
}

// VaultState says how the vault of the project in dir stands.
func VaultState(dir string) (Vault, error) {
	local, _, m, err := vaultSides(dir)
	if err != nil {
		return Vault{}, err
	}
	remote, _ := RunFossil(dir, "remote")
	v := Vault{Has: local != "", KeePass: keePassXC() != "", Server: isWebRemote(remote)}
	v.Changed = v.Has && v.Server && editedHere(dir, local, m)
	if m.Conflict != "" {
		v.Conflict = vaultTheirs(dir)
	}
	if v.Has {
		v.Path = vaultFile(dir)
	}
	return v, nil
}

func isWebRemote(remote string) bool {
	remote = strings.TrimSpace(remote)
	return strings.HasPrefix(remote, "http://") || strings.HasPrefix(remote, "https://")
}

// workingCopy brings the working copy and what the project holds together, on this computer:
// whichever changed is taken by the other.
func workingCopy(dir string) (string, error) {
	local, held, m, err := vaultSides(dir)
	if err != nil {
		return "", err
	}
	if local == "" {
		return "", errors.New("this project has no vault yet")
	}
	file := vaultFile(dir)
	if _, err := os.Stat(memoFile(dir)); err != nil && sumOf(file) != "" && sumOf(file) != held {
		return "", fmt.Errorf("a file is there already: %s", file)
	}
	if m.Base == "" && (sumOf(file) == "" || sumOf(file) == held) {
		// it came from elsewhere: opening it changes nothing
		m.Base = held
		if err := writeMemo(dir, m); err != nil {
			return "", err
		}
	}
	if local != held {
		if _, err := RunFossil(dir, "uv", "add", file, "--as", VaultName); err != nil {
			return "", err
		}
	} else if sumOf(file) != held {
		if _, err := exportVault(dir, "", file); err != nil {
			return "", err
		}
	}
	return file, nil
}

// VaultAdd makes the KeePass file at from the project's vault. The file at from stays where it
// is; the vault is edited from now on through Open.
func VaultAdd(dir, from string) error {
	v, err := VaultState(dir)
	if err != nil {
		return err
	}
	if v.Has {
		return errors.New("this project has a vault already")
	}
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > vaultMax {
		return errors.New("that is not a KeePass file Configmagic can take")
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if !isKdbx(b) {
		return errors.New("that is not a KeePass file (.kdbx)")
	}
	remote, _ := RunFossil(dir, "remote")
	if isWebRemote(remote) && shownToAnyone(remote) {
		return errVaultPublic
	}
	if err := os.MkdirAll(filepath.Dir(vaultFile(dir)), 0o700); err != nil {
		return err
	}
	// a file of that name already beside the repositories is somebody's: never written over
	if have := sumOf(vaultFile(dir)); have != "" && have != sumOf(from) {
		return fmt.Errorf("a file is there already: %s", vaultFile(dir))
	}
	if err := os.WriteFile(vaultFile(dir), b, 0o600); err != nil {
		return err
	}
	if err := writeMemo(dir, vaultMemo{}); err != nil {
		return err
	}
	_, err = RunFossil(dir, "uv", "add", vaultFile(dir), "--as", VaultName)
	return err
}

// shownToAnyone is whether the server lists the project's unversioned files to somebody who has
// not signed in: at its own address, or at a Hub's address for public projects.
func shownToAnyone(remote string) bool {
	u, err := url.Parse(strings.TrimSpace(remote))
	if err != nil {
		return false
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	places := []string{u.Path}
	if strings.HasPrefix(u.Path, "/f/") {
		places = append(places, "/public/"+strings.TrimPrefix(u.Path, "/f/"))
	}
	c := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, p := range places {
		u.Path, u.RawPath = strings.TrimRight(p, "/")+"/juvlist", ""
		r, err := c.Get(u.String())
		if err != nil {
			continue // unreachable: nothing can be sent there either
		}
		var list []any
		shown := r.StatusCode == http.StatusOK && json.NewDecoder(r.Body).Decode(&list) == nil
		r.Body.Close()
		if shown {
			return true
		}
	}
	return false
}

// serverVault writes the server's vault to out, and says whether it has one. Fossil cannot
// fetch one unversioned file: a throwaway copy of the repository is made to match the server.
func serverVault(dir, remote, out string) (bool, error) {
	info, err := RunFossil(dir, "info")
	if err != nil {
		return false, err
	}
	repo := ""
	for _, l := range splitLines(info) {
		if rest, ok := strings.CutPrefix(l, "repository:"); ok {
			repo = strings.TrimSpace(rest)
		}
	}
	if repo == "" {
		return false, errors.New("this project's repository was not found")
	}
	tmp, err := os.MkdirTemp("", "configmagic-vault-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	cp := filepath.Join(tmp, "copy.fossil")
	b, err := os.ReadFile(repo)
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(cp, b, 0o600); err != nil {
		return false, err
	}
	var said string
	if route, ok := routeFor(remote); ok {
		said, err = route.withProxy(func(eff string) (string, error) {
			return RunFossil(tmp, "uv", "revert", eff, "-R", cp)
		})
	} else {
		said, err = RunFossil(tmp, "uv", "revert", "-R", cp)
	}
	if err != nil || strings.Contains(strings.ToLower(said), "not authorized") {
		return false, errors.New("the server's copy of the vault could not be read, so nothing was sent: check the sign-in and try again")
	}
	return exportVault(tmp, cp, out)
}

// vaultBeforeSync stops an exchange of unversioned files that would lose somebody's passwords:
// Fossil keeps the newer of two copies and forgets the other. A project with no vault here has
// nothing to guard.
func vaultBeforeSync(dir string) error {
	local, held, m, err := vaultSides(dir)
	if err != nil || local == "" {
		return err
	}
	remote, _ := RunFossil(dir, "remote")
	if !isWebRemote(remote) {
		return nil
	}
	if m.Conflict != "" {
		return errVaultConflict
	}
	if shownToAnyone(remote) {
		return errVaultPublic
	}
	theirs := vaultTheirs(dir)
	has, err := serverVault(dir, remote, theirs)
	if err != nil {
		return err
	}
	server := ""
	if has {
		server = sumOf(theirs)
	}
	edited := editedHere(dir, local, m)
	if edited && server != "" && server != m.Base && server != local {
		m.Conflict, m.Before = server, sumOf(vaultFile(dir))
		if err := writeMemo(dir, m); err != nil {
			return err
		}
		// the working copy must be there to merge into
		if m.Before == "" {
			if _, err := exportVault(dir, "", vaultFile(dir)); err != nil {
				return err
			}
			m.Before = sumOf(vaultFile(dir))
			if err := writeMemo(dir, m); err != nil {
				return err
			}
		}
		return errVaultConflict
	}
	_ = os.Remove(theirs)
	// changed here only: put it in the project anew, so that it is the newer one
	if edited && local != server {
		if sumOf(vaultFile(dir)) != local {
			if _, err := exportVault(dir, "", vaultFile(dir)); err != nil {
				return err
			}
		}
		if _, err := RunFossil(dir, "uv", "add", vaultFile(dir), "--as", VaultName); err != nil {
			return err
		}
	} else if local != held {
		return errors.New("the vault changed while it was being read: try again")
	}
	return nil
}

// vaultAfterSync records what both sides now hold and brings the working copy up to date.
func vaultAfterSync(dir string) error {
	file := vaultFile(dir)
	has, err := exportVault(dir, "", file)
	if err != nil || !has {
		return err
	}
	return writeMemo(dir, vaultMemo{Base: sumOf(file)})
}

// VaultMerged is the person saying the server's copy is now in the working one.
func VaultMerged(dir string) error {
	m := readMemo(dir)
	if m.Conflict == "" {
		return errors.New("there is nothing to merge")
	}
	if now := sumOf(vaultFile(dir)); now == "" || now == m.Before {
		return errors.New("the vault has not changed since: merge the server's copy in KeePassXC and save first")
	}
	// the server's content is now part of this one, so sending this one loses nothing
	if err := writeMemo(dir, vaultMemo{Base: m.Conflict}); err != nil {
		return err
	}
	return os.Remove(vaultTheirs(dir))
}

// keePassXC is the KeePassXC on this computer, "" when there is none.
func keePassXC() string {
	if p := os.Getenv("CONFIGMAGIC_KEEPASSXC"); p != "" {
		return p
	}
	if p, err := exec.LookPath("keepassxc"); err == nil {
		return p
	}
	var places []string
	switch runtime.GOOS {
	case "darwin":
		places = []string{"/Applications/KeePassXC.app/Contents/MacOS/KeePassXC"}
		if home, err := os.UserHomeDir(); err == nil {
			places = append(places, filepath.Join(home, places[0]))
		}
	case "windows":
		for _, v := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			if d := os.Getenv(v); d != "" {
				places = append(places, filepath.Join(d, "KeePassXC", "KeePassXC.exe"))
			}
		}
	}
	for _, p := range places {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// VaultOpen starts KeePassXC on the working copy.
func VaultOpen(dir string) error {
	program := keePassXC()
	if program == "" {
		return errors.New("KeePassXC is not installed: get it from https://keepassxc.org/download/")
	}
	// with a merge waiting, the working copy is left as it is
	file := vaultFile(dir)
	if readMemo(dir).Conflict == "" {
		var err error
		if file, err = workingCopy(dir); err != nil {
			return err
		}
	}
	cmd := exec.Command(program, file)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
