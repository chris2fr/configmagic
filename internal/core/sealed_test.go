package core

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/kdbx"
	"github.com/chris2fr/configmagic/internal/sso"
)

type memKeys map[string]string

func (m memKeys) Get(a string) (string, error) {
	if v, ok := m[a]; ok {
		return v, nil
	}
	return "", sso.ErrNotFound
}
func (m memKeys) Set(a, s string) error { m[a] = s; return nil }
func (m memKeys) Delete(a string) error { delete(m, a); return nil }

// Needs a fossipher: sh scripts/fossipher/build.sh, then CONFIGMAGIC_FOSSIPHER=that file.
func TestSealedMe(t *testing.T) {
	if os.Getenv("CONFIGMAGIC_FOSSIPHER") == "" {
		t.Skip("CONFIGMAGIC_FOSSIPHER is not set")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("FOSSIL_HOME", t.TempDir())
	memory := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", memory)
	oldFiles := keyFiles
	keyFiles = func() []string { return nil }
	t.Cleanup(func() { keyFiles = oldFiles })
	keys := memKeys{}
	old := sealedKeys
	sealedKeys = func() sso.SecretStore { return keys }
	t.Cleanup(func() { sealedKeys = old })
	work := filepath.Join(t.TempDir(), "me")
	dir, err := InitGroup(MyProject, work)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(sealedMe())
	if err != nil || bytes.HasPrefix(b, []byte("SQLite format 3")) {
		t.Fatalf("me is not encrypted: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("keys: %d", len(keys))
	}
	if err := os.WriteFile(filepath.Join(dir, "note.txt"), []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "note.txt"}, {"commit", "-m", "a note", "--no-warnings"}, {"timeline", "-n", "1"}, {"sql", "select count(*) from blob"}} {
		if out, err := RunFossil(dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	// a vault is exchanged through a copy of the repository, which must open too
	port, err := localFreePort()
	if err != nil {
		t.Fatal(err)
	}
	_, env, err := sealedCommand()
	if err != nil {
		t.Fatal(err)
	}
	// anyone may read, on this test server: what is tried is the copy, not signing in
	if out, err := RunFossil(dir, "user", "capabilities", "nobody", "go", "-R", sealedMe()); err != nil {
		t.Fatalf("capabilities: %v\n%s", err, out)
	}
	server := exec.Command(fossipherPath(), "server", sealedMe(), "--localhost", "--port", fmt.Sprint(port))
	server.Env = append(os.Environ(), env...)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Process.Kill() })
	ended := make(chan struct{})
	go func() { _ = server.Wait(); close(ended) }()
	if err := waitListening(port, ended); err != nil {
		t.Fatal(err)
	}
	sent := filepath.Join(t.TempDir(), "v")
	if err := os.WriteFile(sent, []byte("a vault"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := RunFossil(dir, "uv", "add", sent, "--as", VaultName, "-R", sealedMe()); err != nil {
		t.Fatalf("uv add: %v\n%s", err, out)
	}
	tmp := t.TempDir()
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	if out, err := RunFossil(dir, "remote", url, "-R", sealedMe()); err != nil {
		t.Fatalf("remote: %v\n%s", err, out)
	}
	cp, err := serverCopy(dir, url, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := RunFossil(tmp, "uv", "cat", VaultName, "-R", cp); err != nil || out != "a vault" {
		t.Fatalf("copy: %v %q", err, out)
	}

	if _, err := SaveRepositoryAs(dir, filepath.Join(t.TempDir(), "copy.fossil")); err == nil {
		t.Fatal("an encrypted repository was copied to a plain name")
	}

	// the vault lies inside the repository, and comes back after the memory is emptied
	if out, err := RunFossil(dir, "uv", "rm", VaultName, "-R", sealedMe()); err != nil {
		t.Fatalf("uv rm: %v\n%s", err, out)
	}
	const master = "a long master password"
	if err := VaultCreate(dir, master); err != nil {
		t.Fatal(err)
	}
	if beside, _ := filepath.Glob(filepath.Join(HomeDir(), "repos", "*.kdbx")); len(beside) != 0 {
		t.Fatalf("a vault beside the repository: %v", beside)
	}
	if _, err := VaultEntries(VaultRef{Dir: dir}, master); err != nil {
		t.Fatal(err)
	}
	if err := VaultSave(VaultRef{Dir: dir}, kdbx.Entry{Item: kdbx.Item{Title: "one"}, Password: "p"}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(sealedVaultDir(dir)); err != nil {
		t.Fatal(err)
	}
	list, err := VaultEntries(VaultRef{Dir: dir}, master)
	if err != nil || len(list) != 1 || list[0].Title != "one" {
		t.Fatalf("after emptying the memory: %v %v", list, err)
	}

	if k, err := MyKey(); err != nil || len(k) != 67 {
		t.Fatalf("key: %v", err)
	}
	// without its key it stays shut
	for a := range keys {
		delete(keys, a)
	}
	if _, err := RunFossil(dir, "timeline"); err == nil {
		t.Fatal("opened without a key")
	}
}

func TestKeyFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "sqlcipher.aes256")
	t.Setenv("CONFIGMAGIC_KEY_FILE", f)
	if _, ok, _ := keyFromFile(); ok {
		t.Fatal("a key from no file")
	}
	hex64 := strings.Repeat("0a", 32)
	if err := os.WriteFile(f, []byte(hex64+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if k, ok, err := keyFromFile(); !ok || err != nil || k != "x'"+hex64+"'" {
		t.Fatalf("%v %v", ok, err)
	}
	if err := os.WriteFile(f, []byte("too short"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := keyFromFile(); err == nil {
		t.Fatal("a bad key was taken")
	}
}
