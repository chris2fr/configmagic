package core

// My vault: the person's own, reachable from any project. Either a project of theirs ("me"),
// whose vault is kept and synchronised like any project's, or a KeePass file of their own that
// Configmagic only remembers the path of: it is never copied or sent.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// MyProject is the name of the project made for a person's own vault.
const MyProject = "me"

// Mine says what the person chose as their vault.
type Mine struct {
	Kind    string `json:"kind"` // "", "project" or "file"
	Project string `json:"project,omitempty"`
	Path    string `json:"path,omitempty"`
	Missing bool   `json:"missing"` // the project or file chosen is not there any more
	// CanEncrypt: "me" is still to be made and this computer can encrypt it.
	CanEncrypt bool `json:"canEncrypt,omitempty"`
	Encrypted  bool `json:"encrypted,omitempty"` // the project chosen is an encrypted one
}

func myVaultFile() string { return filepath.Join(HomeDir(), "myvault.json") }

func readMine() (m Mine) {
	if b, err := os.ReadFile(myVaultFile()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func writeMine(m Mine) error {
	b, err := json.Marshal(Mine{Kind: m.Kind, Project: m.Project, Path: m.Path})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(HomeDir(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(myVaultFile(), b, 0o600)
}

// MyVault says what the person's vault is.
func MyVault() Mine {
	m := readMine()
	switch m.Kind {
	case "project":
		_, err := GroupDir(m.Project)
		m.Missing = err != nil
		m.Encrypted = m.Project == MyProject && fileExists(sealedMe())
	case "file":
		_, err := os.Stat(m.Path)
		m.Missing = err != nil
	default:
		_, err := GroupDir(MyProject)
		m.CanEncrypt = err != nil && canSeal()
	}
	return m
}

// MyVaultInProject makes the project "me" the place of the person's vault, creating it first
// when there is none: encrypted where this computer can do it, unless plain is asked for.
func MyVaultInProject(plain bool) error {
	if _, err := GroupDir(MyProject); err != nil {
		plainMe.Store(plain)
		defer plainMe.Store(false)
		if _, err := InitGroup(MyProject, DefaultDir(MyProject)); err != nil {
			return err
		}
	}
	return writeMine(Mine{Kind: "project", Project: MyProject})
}

// MyVaultInFile makes a KeePass file of the person's own their vault, where it is.
func MyVaultInFile(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	f, err := os.Open(abs)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 8)
	if n, _ := f.Read(head); n < len(head) || !isKdbx(head) {
		return errors.New("that is not a KeePass file (.kdbx)")
	}
	return writeMine(Mine{Kind: "file", Path: abs})
}

// MyVaultForget stops using what was chosen; no file and no project is removed.
func MyVaultForget() error { return writeMine(Mine{}) }
