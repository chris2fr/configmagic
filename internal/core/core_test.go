package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("fossil"); err != nil {
		t.Skip("fossil not installed")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if os.Getenv("USER") == "" {
		t.Setenv("USER", "tester")
	}
	dir, err := InitGroup("demo", filepath.Join(t.TempDir(), "demo"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCommitSecretsRollback(t *testing.T) {
	dir := setup(t)
	write(t, dir, "nginx.conf", "listen 80;\n")
	if _, err := Snapshot(dir, "add nginx"); err != nil {
		t.Fatal(err)
	}
	info, _ := RunFossil(dir, "info")
	var first string
	for _, l := range strings.Split(info, "\n") {
		if strings.HasPrefix(l, "checkout:") {
			first = strings.Fields(l)[1]
		}
	}
	write(t, dir, "nginx.conf", "listen 443;\n")
	if _, err := Snapshot(dir, "tls"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "app.env", "db_password = hunter2hunter2\n")
	if _, err := Snapshot(dir, "oops"); err == nil || strings.Contains(err.Error(), "hunter2") {
		t.Fatalf("secret should be refused without being echoed, got %v", err)
	}
	write(t, dir, "app.env", "db_password = vault:kv/demo/db\n")
	if _, err := Snapshot(dir, "pointer"); err != nil {
		t.Fatal(err)
	}
	if _, err := Rollback(dir, "--evil"); err == nil {
		t.Fatal("option-like version must be rejected")
	}
	if _, err := Rollback(dir, first); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "nginx.conf"))
	if !strings.Contains(string(b), "listen 80") {
		t.Fatalf("rollback failed: %q", b)
	}
}

func TestCloneSyncSettings(t *testing.T) {
	a := setup(t)
	write(t, a, "hosts.conf", "10.0.0.1 db\n")
	if _, err := Snapshot(a, "add hosts"); err != nil {
		t.Fatal(err)
	}
	repoA := filepath.Join(HomeDir(), "repos", "demo.fossil")
	b, err := CloneGroup("copy", "file://"+repoA, filepath.Join(t.TempDir(), "copy"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(b, "hosts.conf")); err != nil {
		t.Fatalf("clone missing file: %v", err)
	}
	// new commit in A reaches B after sync + update
	write(t, a, "hosts.conf", "10.0.0.2 db\n")
	if _, err := Snapshot(a, "move db"); err != nil {
		t.Fatal(err)
	}
	if r, err := GetRemote(b); err != nil || !strings.Contains(r, "demo.fossil") {
		t.Fatalf("remote: %q %v", r, err)
	}
	if _, err := SyncGroup(b); err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(b, "update"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(b, "hosts.conf"))
	if !strings.Contains(string(got), "10.0.0.2") {
		t.Fatalf("sync did not propagate: %q", got)
	}
	// settings allowlist
	if _, err := SetSetting(b, "autosync", "off"); err != nil {
		t.Fatal(err)
	}
	if _, err := SetSetting(b, "web-browser", "evil"); err == nil {
		t.Fatal("non-allowlisted setting must be refused")
	}
}

func TestURLValidationAndMasking(t *testing.T) {
	for _, bad := range []string{"--evil", "ftp://x", "/etc/passwd", "https://a b"} {
		if checkURL(bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if got := maskURL("https://bob:s3cret@host/r"); strings.Contains(got, "s3cret") {
		t.Errorf("password leaked: %s", got)
	}
}

func TestGetSettingExactName(t *testing.T) {
	d := setup(t)
	if _, err := SetSetting(d, "autosync", "on"); err != nil {
		t.Fatal(err)
	}
	v, err := GetSetting(d, "autosync")
	if err != nil || !strings.HasSuffix(v, "on") || strings.Contains(v, "tries") {
		t.Fatalf("got %q, %v", v, err)
	}
}

func TestSplitLinesNonNil(t *testing.T) {
	if splitLines("") == nil {
		t.Fatal("must be non-nil so JSON emits []")
	}
}

func current(t *testing.T, dir string) string {
	t.Helper()
	bs, err := ListBranches(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bs {
		if b.Current {
			return b.Name
		}
	}
	t.Fatal("no current branch")
	return ""
}

func TestBranchAndMerge(t *testing.T) {
	dir := setup(t)
	write(t, dir, "app.conf", "mode=prod\nworkers=2\n")
	if _, err := Snapshot(dir, "base"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewBranch(dir, "--evil"); err == nil {
		t.Fatal("option-like branch name must be refused")
	}
	if _, err := NewBranch(dir, "tuning"); err != nil {
		t.Fatal(err)
	}
	if current(t, dir) != "tuning" {
		t.Fatalf("expected to be on tuning, on %s", current(t, dir))
	}
	write(t, dir, "app.conf", "mode=prod\nworkers=8\n")
	if _, err := Snapshot(dir, "more workers"); err != nil {
		t.Fatal(err)
	}
	if _, err := SwitchBranch(dir, "trunk"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.conf")); !strings.Contains(string(b), "workers=2") {
		t.Fatalf("switch did not restore trunk content: %q", b)
	}
	// dirty tree blocks switching and merging
	write(t, dir, "scratch.txt", "x\n")
	if _, err := RunFossil(dir, "add", "scratch.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := SwitchBranch(dir, "tuning"); err == nil {
		t.Fatal("switch with uncommitted changes must be refused")
	}
	if _, err := Snapshot(dir, "scratch"); err != nil {
		t.Fatal(err)
	}
	out, err := Merge(dir, "tuning", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Merge staged") {
		t.Fatalf("unexpected merge output: %q", out)
	}
	files, _ := ChangedFiles(dir)
	for _, f := range files {
		if hashLineRe.MatchString(f) {
			t.Fatalf("merge hash leaked into the file list: %v", files)
		}
	}
	if _, err := Snapshot(dir, "merge tuning"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.conf")); !strings.Contains(string(b), "workers=8") {
		t.Fatalf("merge result missing: %q", b)
	}
	if left, _ := ChangedFiles(dir); len(left) != 0 {
		t.Fatalf("tree should be clean after merge commit: %v", left)
	}
}

func TestMergeConflictUndo(t *testing.T) {
	dir := setup(t)
	write(t, dir, "f.txt", "one\ntwo\nthree\n")
	if _, err := Snapshot(dir, "base"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewBranch(dir, "feat"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "f.txt", "one\nTWO-feat\nthree\n")
	if _, err := Snapshot(dir, "feat edit"); err != nil {
		t.Fatal(err)
	}
	if _, err := SwitchBranch(dir, "trunk"); err != nil {
		t.Fatal(err)
	}
	write(t, dir, "f.txt", "one\nTWO-trunk\nthree\n")
	if _, err := Snapshot(dir, "trunk edit"); err != nil {
		t.Fatal(err)
	}
	out, err := Merge(dir, "feat", false)
	if err != nil || !strings.Contains(out, "Conflicts found") {
		t.Fatalf("expected conflict warning, got %q, %v", out, err)
	}
	if _, err := Snapshot(dir, "should be refused"); err == nil {
		t.Fatal("committing unresolved conflicts must be refused")
	}
	if _, err := Undo(dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "f.txt")); string(b) != "one\nTWO-trunk\nthree\n" {
		t.Fatalf("undo did not restore the file: %q", b)
	}
	if files, _ := ChangedFiles(dir); len(files) != 0 {
		t.Fatalf("tree not clean after undo: %v", files)
	}
}
