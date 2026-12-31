package core

// The vault of an encrypted "me" lies inside its repository, so that it is protected twice on
// disk: by the KeePass master password and by the repository's key. It is kept in a table of
// Configmagic's own (Fossil leaves fx_ tables alone, and neither a clone nor a sync carries
// them). While in use it is taken out into XDG_RUNTIME_DIR, which is memory and is emptied at
// sign-out. A system without that folder keeps the vault beside the repository, as before.

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const vaultTable = "CREATE TABLE IF NOT EXISTS fx_configmagic_vault(name TEXT PRIMARY KEY, data BLOB);"

// restored marks a folder whose files are those of the table: without it nothing is stored,
// so that a folder that could not be filled never empties the table.
const restored = ".restored"

// sealedVaultDir is the folder in memory for the vault of dir, "" when dir's vault is not
// kept inside its repository.
func sealedVaultDir(dir string) string {
	run := os.Getenv("XDG_RUNTIME_DIR")
	if run == "" || !filepath.IsAbs(run) || dir == "" || !sealedFor(dir, nil) {
		return ""
	}
	sum := sha256.Sum256([]byte(HomeDir()))
	return filepath.Join(run, "configmagic-vault-"+hex.EncodeToString(sum[:6]))
}

func sqlText(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// vaultFolder is where the vault of the project in dir is worked on: beside the repositories,
// or for an encrypted "me" the folder in memory, filled from the repository first.
func vaultFolder(dir string) string {
	at := sealedVaultDir(dir)
	if at == "" {
		return filepath.Join(HomeDir(), "repos")
	}
	mark := filepath.Join(at, restored)
	if fileExists(mark) {
		return at
	}
	if err := os.MkdirAll(at, 0o700); err != nil {
		return at
	}
	query := vaultTable + "SELECT writefile(" + sqlText(at+string(filepath.Separator)) +
		" || name, data) FROM fx_configmagic_vault WHERE instr(name, '/') = 0;"
	if _, err := RunFossil(dir, "sql", "-R", sealedMe(), query); err == nil {
		_ = os.WriteFile(mark, nil, 0o600)
	}
	return at
}

// keepVault stores the vault's files of an encrypted "me" back inside its repository. It does
// nothing for any other project. r.Dir "" is the person's own vault.
func keepVault(dir string) error {
	if dir == "" {
		if m := readMine(); m.Kind == "project" {
			dir, _ = GroupDir(m.Project)
		}
	}
	at := sealedVaultDir(dir)
	if at == "" {
		return nil
	}
	if !fileExists(filepath.Join(at, restored)) {
		if !fileExists(at) {
			return nil // nothing was taken out
		}
		return errors.New("the vault could not be stored in the encrypted repository")
	}
	files, err := filepath.Glob(filepath.Join(at, "*.kdbx"))
	if err != nil {
		return err
	}
	query := vaultTable + "BEGIN; DELETE FROM fx_configmagic_vault;"
	for _, f := range files {
		query += "INSERT INTO fx_configmagic_vault VALUES(" + sqlText(filepath.Base(f)) + ", readfile(" + sqlText(f) + "));"
	}
	if _, err := RunFossil(dir, "sql", "-R", sealedMe(), query+"COMMIT;"); err != nil {
		return errors.New("the vault could not be stored in the encrypted repository")
	}
	return nil
}

// kept runs a change of a vault and then stores it, the change's own error first.
func kept(dir string, err *error) {
	if e := keepVault(dir); *err == nil {
		*err = e
	}
}
