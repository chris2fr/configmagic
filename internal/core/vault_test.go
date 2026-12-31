package core

import (
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/kdbx"
)

// Two computers and a server: neither one's passwords replace the other's unseen.
func TestVaultSync(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("FOSSIL_HOME", root)
	t.Setenv("USER", "boss")
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(root, "cm"))
	run := func(dir string, args ...string) string {
		c := exec.Command(bin, args...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("fossil %v: %v %s", args, err, out)
		}
		return string(out)
	}
	server := filepath.Join(root, "server.fossil")
	run(root, "new", "--admin-user", "boss", server)
	for _, u := range []string{"nobody", "anonymous"} {
		run(root, "user", "capabilities", u, "", "-R", server)
	}
	run(root, "user", "new", "anne", "x", "pw", "-R", server)
	run(root, "user", "capabilities", "anne", "goy", "-R", server)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	srv := exec.Command(bin, "server", server, "--localhost", "--port", strconv.Itoa(port))
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Process.Kill(); _, _ = srv.Process.Wait() })
	address := "127.0.0.1:" + strconv.Itoa(port)
	for i := 0; i < 50; i++ {
		if c, err := net.Dial("tcp", address); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	checkout := func(name string) string {
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		repo := filepath.Join(root, name+".fossil")
		run(root, "clone", "--save-http-password", "http://anne:pw@"+address+"/", repo)
		run(dir, "open", repo)
		return dir
	}
	one, two := checkout("one"), checkout("two")
	kdbx := func(text string) []byte {
		return append([]byte{0x03, 0xd9, 0xa2, 0x9a, 0x67, 0xfb, 0x4b, 0xb5}, text...)
	}
	mine := filepath.Join(root, "mine.kdbx")
	if err := os.WriteFile(filepath.Join(root, "not.kdbx"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VaultAdd(one, filepath.Join(root, "not.kdbx")); err == nil {
		t.Error("a text file taken as a vault")
	}
	if err := os.WriteFile(mine, kdbx("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	sync := func(dir string) error { _, err := SyncDownloads(dir); return err }
	send := func(dir string) error { _, err := VaultSend(dir); return err }
	onServer := func() string {
		c := exec.Command(bin, "uv", "cat", VaultName, "-R", server)
		b, _ := c.Output()
		return strings.TrimPrefix(string(b), string(kdbx("")))
	}
	content := func(dir string) string {
		b, _ := os.ReadFile(vaultFile(dir))
		return strings.TrimPrefix(string(b), string(kdbx("")))
	}
	if err := VaultAdd(one, mine); err != nil {
		t.Fatal(err)
	}
	// no exchange sends it: only asking does
	if err := sync(one); err != nil || onServer() != "" {
		t.Fatalf("sent without being asked: %v %q", err, onServer())
	}
	if err := send(one); err != nil || onServer() != "first" {
		t.Fatalf("sent: %v %q", err, onServer())
	}
	if err := sync(two); err != nil { // nothing here yet: it only arrives
		t.Fatal(err)
	}
	if _, err := workingCopy(two); err != nil || content(two) != "first" {
		t.Fatalf("second computer: %v %q", err, content(two))
	}
	// one side changes: the other receives it
	write := func(dir, text string) {
		time.Sleep(1100 * time.Millisecond) // Fossil dates files to the second
		if err := os.WriteFile(vaultFile(dir), kdbx(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(one, "by one")
	if v, err := VaultState(one); err != nil || !v.Changed || !v.Has {
		t.Fatalf("state after a change: %+v %v", v, err)
	}
	if out, err := SyncDownloads(one); err != nil || onServer() != "first" || !strings.Contains(out, "were not sent") || content(one) != "by one" {
		t.Fatalf("a change sent or lost by an exchange: %v %q %q", err, onServer(), out)
	}
	if _, err := workingCopy(one); err != nil {
		t.Fatal(err)
	}
	if err := sync(one); err != nil || onServer() != "first" {
		t.Fatalf("sent after opening: %v %q", err, onServer())
	}
	if err := send(one); err != nil || onServer() != "by one" {
		t.Fatalf("sent: %v %q", err, onServer())
	}
	if err := sync(two); err != nil || content(two) != "by one" {
		t.Fatalf("received: %v %q", err, content(two))
	}
	// both change: nothing is sent, and the server's copy is set beside
	write(one, "one again")
	write(two, "two's own")
	if err := send(one); err != nil {
		t.Fatal(err)
	}
	if err := send(two); err != errVaultConflict || onServer() != "one again" {
		t.Fatalf("both changed: %v", err)
	}
	v, err := VaultState(two)
	if err != nil || v.Conflict == "" || content(two) != "two's own" {
		t.Fatalf("conflict state: %+v %v %q", v, err, content(two))
	}
	if b, _ := os.ReadFile(v.Conflict); !strings.HasSuffix(string(b), "one again") {
		t.Errorf("the server's copy: %q", b)
	}
	// keeping one's own: the server's copy is set aside, not lost
	aside, err := VaultResolve(two, true)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(aside); !strings.HasSuffix(string(b), "one again") {
		t.Errorf("set aside: %q", b)
	}
	if _, err := VaultResolve(two, true); err == nil {
		t.Error("a choice where there is none")
	}
	write(two, "both of them")
	if err := send(two); err != nil {
		t.Fatal(err)
	}
	if err := sync(one); err != nil || content(one) != "both of them" {
		t.Fatalf("after the merge: %v %q", err, content(one))
	}
	// without the right y nothing leaves, and it is said, again at each try
	run(root, "user", "capabilities", "anne", "go", "-R", server)
	write(one, "not allowed to send")
	for range 2 {
		if err := send(one); err == nil || !strings.Contains(err.Error(), "right y") || onServer() != "both of them" {
			t.Errorf("sent without y, or not said: %v", err)
		}
	}
	if v, err := VaultState(one); err != nil || !v.Changed {
		t.Errorf("still waiting to be sent: %+v %v", v, err)
	}
	run(root, "user", "capabilities", "anne", "goy", "-R", server)
	if err := sync(one); err != nil || onServer() != "both of them" {
		t.Fatalf("an exchange after a refused send: %v %q", err, onServer())
	}
	// a lock held by someone else: nothing leaves
	lock := vaultLock
	vaultLock = func(string) (func(), bool, error) { return func() {}, false, errors.New("held") }
	if err := send(one); err == nil || onServer() != "both of them" {
		t.Errorf("sent without the lock: %v %q", err, onServer())
	}
	vaultLock = lock
	if err := send(one); err != nil {
		t.Fatal(err)
	}
	// made public: nothing more is sent
	run(root, "user", "capabilities", "nobody", "o", "-R", server)
	write(one, "not to be sent")
	if err := send(one); err != errVaultPublic {
		t.Errorf("public project: %v", err)
	}
	// never in the history
	if err := os.WriteFile(filepath.Join(one, "x.KDBX"), kdbx("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if hits := scanSecrets(one, []string{"x.KDBX"}); len(hits) != 1 {
		t.Errorf("commit check: %v", hits)
	}
}

// A change made in Configmagic's own screens waits to be sent, like one made in KeePassXC.
func TestVaultEdit(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("FOSSIL_HOME", root)
	t.Setenv("USER", "boss")
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(root, "cm"))
	dir := filepath.Join(root, "p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"new", filepath.Join(root, "p.fossil")}, {"open", filepath.Join(root, "p.fossil")}} {
		c := exec.Command(bin, args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	r := VaultRef{Dir: dir}
	if err := VaultCreate(dir, "correct horse"); err != nil {
		t.Fatal(err)
	}
	if _, err := VaultEntries(r, ""); err != ErrVaultLocked {
		t.Fatalf("open without a password: %v", err)
	}
	if _, err := VaultEntries(r, "wrong password"); err == nil {
		t.Fatal("wrong password taken")
	}
	if _, err := VaultEntries(r, "correct horse"); err != nil {
		t.Fatal(err)
	}
	// a project's secrets are read-only until write mode is started, with the password
	one := kdbx.Entry{Item: kdbx.Item{Title: "one"}, Password: "x"}
	if err := VaultSave(r, one); err != errVaultReadOnly {
		t.Fatalf("saved while read-only: %v", err)
	}
	if err := VaultWriteStart(r, "wrong password"); err == nil {
		t.Fatal("write mode with a wrong password")
	}
	if err := VaultWriteStart(r, "correct horse"); err != nil || VaultWriteLeft(r) <= 9*time.Minute {
		t.Fatalf("write mode: %v %v", err, VaultWriteLeft(r))
	}
	if err := VaultSave(r, one); err != nil {
		t.Fatal(err)
	}
	if list, err := VaultEntries(r, ""); err != nil || len(list) != 1 {
		t.Fatalf("%+v %v", list, err)
	}
	if names, err := RunFossil(dir, "uv", "ls"); err != nil || strings.Contains(names, VaultName) {
		t.Errorf("put where a sync would send it: %q %v", names, err)
	}
	if err := VaultLockNow(r); err != nil {
		t.Fatal(err)
	}
	if VaultMayChange(r) == nil {
		t.Error("locking left write mode on")
	}
	if _, err := VaultEntries(r, ""); err != ErrVaultLocked {
		t.Errorf("still open after lock: %v", err)
	}
}
