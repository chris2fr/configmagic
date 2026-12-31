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
	"path/filepath"
	"strings"
	"time"
)

// VaultName is the vault among the project's unversioned files.
const VaultName = "vault.kdbx"

const vaultMax = 16 << 20

var (
	errVaultConflict = errors.New("the vault was changed both here and on the server: nothing was sent. Choose which copy to keep; the other one is set aside")
	errVaultPublic   = errors.New("the server shows this project's files to anyone: a vault belongs in a private project only, so nothing was sent")
)

// Vault says how a project's vault stands on this computer.
type Vault struct {
	Has      bool   `json:"has"`
	Changed  bool   `json:"changed"`        // changed here since it was last exchanged with the server
	Conflict string `json:"conflict"`       // the server's copy, waiting for a choice ("" for none)
	Server   bool   `json:"server"`         // the project has a server
	Path     string `json:"path,omitempty"` // the working copy
	At       string `json:"at,omitempty"`   // the server's host, for saying where a send goes
}

type vaultMemo struct {
	Base     string `json:"base"`     // the content last agreed with the server
	Conflict string `json:"conflict"` // the server's content waiting for a choice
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
// {DB_DIR}/work.kdbx. The server's copy lies beside it ("~" is in no project name).
func vaultFile(dir string) string { return filepath.Join(vaultFolder(dir), vaultKey(dir)+".kdbx") }
func vaultTheirs(dir string) string {
	return filepath.Join(vaultFolder(dir), vaultKey(dir)+"~server.kdbx")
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
	v := Vault{Has: local != "", Server: isWebRemote(remote)}
	v.Changed = v.Has && v.Server && editedHere(dir, local, m)
	if u, err := url.Parse(strings.TrimSpace(remote)); err == nil && v.Server {
		v.At = u.Host
	}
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

// workingCopy returns the working copy, brought up to date when the change came from the server.
// Changes made here stay in that file: only VaultSend puts them where a sync would take them.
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
	if local == held && sumOf(file) != held {
		if _, err := exportVault(dir, "", file); err != nil {
			return "", err
		}
	}
	return file, nil
}

// VaultAdd makes the KeePass file at from the project's vault. The file at from stays where it
// is; the vault is edited from now on through Open.
func VaultAdd(dir, from string) (err error) {
	defer kept(dir, &err)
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
	// not put among the project's files: that would let any sync send it. VaultSend does.
	return writeMemo(dir, vaultMemo{})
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

// serverCopy makes, in tmp, a copy of the repository whose unversioned files are those of the
// server (Fossil cannot fetch one alone), and returns its path.
func serverCopy(dir, remote, tmp string) (string, error) {
	info, err := RunFossil(dir, "info")
	if err != nil {
		return "", err
	}
	repo := ""
	for _, l := range splitLines(info) {
		if rest, ok := strings.CutPrefix(l, "repository:"); ok {
			repo = strings.TrimSpace(rest)
		}
	}
	if repo == "" {
		return "", errors.New("this project's repository was not found")
	}
	b, err := os.ReadFile(repo)
	if err != nil {
		return "", err
	}
	// with the repository's own suffix, which is how an encrypted one is known
	cp := filepath.Join(tmp, "copy"+filepath.Ext(repo))
	if err := os.WriteFile(cp, b, 0o600); err != nil {
		return "", err
	}
	said, err := uvWith(tmp, remote, "revert", cp)
	if err != nil || strings.Contains(strings.ToLower(said), "not authorized") {
		return "", errors.New("the server's copy of the vault could not be read, so nothing was sent: check the sign-in and try again")
	}
	return cp, nil
}

// uvWith runs "fossil uv <verb>" between the repository file repo and the server.
func uvWith(tmp, remote, verb, repo string) (string, error) {
	if route, ok := routeFor(remote); ok {
		return route.withProxy(func(eff string) (string, error) {
			return RunFossil(tmp, "uv", verb, eff, "-R", repo)
		})
	}
	return RunFossil(tmp, "uv", verb, "-R", repo)
}

// serverVault writes the server's vault to out, and says whether it has one.
func serverVault(dir, remote, out string) (bool, error) {
	tmp, err := os.MkdirTemp("", "configmagic-vault-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	cp, err := serverCopy(dir, remote, tmp)
	if err != nil {
		return false, err
	}
	return exportVault(tmp, cp, out)
}

// vaultConflicts compares what was changed here with what the server holds now. When both
// changed, the server's copy is set beside the working one and errVaultConflict is returned.
// It returns the server's content, "" for none.
func vaultConflicts(dir, remote, local string, m vaultMemo) (string, error) {
	theirs := vaultTheirs(dir)
	has, err := serverVault(dir, remote, theirs)
	if err != nil {
		return "", err
	}
	server := ""
	if has {
		server = sumOf(theirs)
	}
	if server == "" || server == m.Base || server == local {
		_ = os.Remove(theirs)
		return server, nil
	}
	m.Conflict, m.Before = server, sumOf(vaultFile(dir))
	// the working copy must be there to merge into
	if m.Before == "" {
		if _, err := exportVault(dir, "", vaultFile(dir)); err != nil {
			return "", err
		}
		m.Before = sumOf(vaultFile(dir))
	}
	if err := writeMemo(dir, m); err != nil {
		return "", err
	}
	return "", errVaultConflict
}

// vaultPlan is what an exchange of unversioned files may do to the vault.
type vaultPlan struct {
	unsent bool   // changed here: the working copy is left as it is
	file   string // the working copy's content before the exchange
}

// vaultBeforeSync stops an exchange of unversioned files that would lose somebody's passwords.
// An exchange never sends the vault: it receives it, unless it was also changed here.
func vaultBeforeSync(dir string) (vaultPlan, error) {
	plan := vaultPlan{file: sumOf(vaultFile(dir))}
	local, _, m, err := vaultSides(dir)
	if err != nil || local == "" {
		return plan, err
	}
	remote, _ := RunFossil(dir, "remote")
	if !isWebRemote(remote) {
		return plan, nil
	}
	if m.Conflict != "" {
		return plan, errVaultConflict
	}
	if !editedHere(dir, local, m) {
		return plan, nil
	}
	if _, err := vaultConflicts(dir, remote, local, m); err != nil {
		return plan, err
	}
	plan.unsent = true
	return plan, nil
}

// vaultAfterSync records what both sides now hold and brings the working copy up to date.
func vaultAfterSync(dir string, plan vaultPlan) error {
	file := vaultFile(dir)
	// saved in KeePassXC while the exchange ran: not written over
	if plan.unsent || sumOf(file) != plan.file {
		return nil
	}
	has, err := exportVault(dir, "", file)
	if err != nil || !has {
		return err
	}
	return writeMemo(dir, vaultMemo{Base: sumOf(file)})
}

// VaultSend replaces the server's vault with the one changed here. It is the only thing that
// does, and only when the person asks for it. On a Configmagic Hub the Hub's lock is held
// meanwhile; locked says whether it was.
func VaultSend(dir string) (locked bool, err error) {
	defer kept(dir, &err)
	local, _, m, err := vaultSides(dir)
	if err != nil {
		return false, err
	}
	remote, _ := RunFossil(dir, "remote")
	if local == "" || !isWebRemote(remote) || !editedHere(dir, local, m) || sumOf(vaultFile(dir)) != local {
		return false, errors.New("there is no change of the vault to send")
	}
	if m.Conflict != "" {
		return false, errVaultConflict
	}
	if shownToAnyone(remote) {
		return false, errVaultPublic
	}
	release, locked, err := vaultLock(remote)
	if err != nil {
		return false, err
	}
	defer release()
	server, err := vaultConflicts(dir, remote, local, m)
	if err != nil {
		return locked, err
	}
	tmp, err := os.MkdirTemp("", "configmagic-vault-")
	if err != nil {
		return locked, err
	}
	defer os.RemoveAll(tmp)
	// exactly the content that was looked at, whatever is saved meanwhile
	content, err := os.ReadFile(vaultFile(dir))
	if err != nil {
		return locked, err
	}
	sending := filepath.Join(tmp, VaultName)
	if err := os.WriteFile(sending, content, 0o600); err != nil {
		return locked, err
	}
	sum := sumOf(sending)
	if server != sum {
		// from a copy that otherwise matches the server, so nothing else is sent with it
		cp, err := serverCopy(dir, remote, tmp)
		if err != nil {
			return locked, err
		}
		if _, err := RunFossil(tmp, "uv", "add", sending, "--as", VaultName, "-R", cp); err != nil {
			return locked, err
		}
		said, err := uvWith(tmp, remote, "sync", cp)
		if low := strings.ToLower(said); strings.Contains(low, "not authorized") || strings.Contains(low, "unable to push unversioned content") {
			return locked, errors.New("the server did not allow it: exchanging downloads needs Fossil's right y to send")
		}
		if err != nil {
			return locked, errors.New(maskURL(err.Error()))
		}
		check := filepath.Join(tmp, "check.kdbx")
		if has, err := serverVault(dir, remote, check); err != nil || !has || sumOf(check) != sum {
			return locked, errors.New("the server does not hold what was sent: nothing is taken as sent. Check this computer's clock and try again")
		}
	}
	// dated long ago, so that a later exchange can only take the server's copy, never send this one
	if _, err := RunFossil(dir, "uv", "add", sending, "--as", VaultName, "--mtime", "1971-01-01 00:00:00"); err != nil {
		return locked, err
	}
	return locked, writeMemo(dir, vaultMemo{Base: sum})
}

// setAside keeps a copy of a vault that is about to give way, under a name of its own.
func setAside(path, why string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name := strings.TrimSuffix(filepath.Base(path), ".kdbx") + "~" + why + "-" + time.Now().Format("20060102-150405.000") + ".kdbx"
	to := filepath.Join(filepath.Dir(path), name)
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return "", err
	}
	return to, os.WriteFile(to, b, 0o600)
}

// VaultResolve ends a conflict by keeping one copy whole, this computer's or the server's. The
// other is set aside, and its path returned. Nothing is merged.
func VaultResolve(dir string, keepMine bool) (aside string, err error) {
	defer kept(dir, &err)
	m := readMemo(dir)
	if m.Conflict == "" {
		return "", errors.New("there is nothing to choose")
	}
	if keepMine {
		aside, err = setAside(vaultTheirs(dir), "server")
	} else {
		if aside, err = setAside(vaultFile(dir), "mine"); err == nil {
			var theirs []byte
			if theirs, err = os.ReadFile(vaultTheirs(dir)); err == nil {
				err = os.WriteFile(vaultFile(dir), theirs, 0o600)
			}
		}
	}
	if err != nil {
		return "", err
	}
	// the server's content has been dealt with: it is what the next exchange starts from
	if err := writeMemo(dir, vaultMemo{Base: m.Conflict}); err != nil {
		return "", err
	}
	return aside, os.Remove(vaultTheirs(dir))
}

// VaultImport puts the .kdbx file at from in place of the vault, which is set aside first; its
// path is returned. A project's imported vault still waits to be sent.
func VaultImport(r VaultRef, from string) (_ string, err error) {
	defer kept(r.Dir, &err)
	if err := VaultMayChange(r); err != nil {
		return "", err
	}
	info, err := os.Stat(from)
	if err != nil {
		return "", err
	}
	if info.Size() > vaultMax {
		return "", errors.New("that file is too large for a vault")
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return "", err
	}
	if !isKdbx(b) {
		return "", errors.New("that is not a KeePass file (.kdbx)")
	}
	path, err := r.file(true)
	if err != nil {
		return "", err
	}
	aside, err := setAside(path, "before-import")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		return "", err
	}
	// its password may be another: it is asked for again
	sessionMu.Lock()
	defer sessionMu.Unlock()
	delete(sessions, path)
	return aside, nil
}
