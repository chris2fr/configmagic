package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkinTune(t *testing.T) {
	h := "set sso_logout \"\"\n  set lang \"fr\"\n"
	o, err := tune(h, SkinOptions{Lang: "ar", SSOLogout: "/oauth2/sign_out"})
	if err != nil || !strings.Contains(o, `set lang "ar"`) || !strings.Contains(o, `set sso_logout "/oauth2/sign_out"`) {
		t.Fatalf("%v %s", err, o)
	}
	for _, bad := range []string{"javascript:x", "http://x", `/a"b`, "/a b", "/a$b", "/a[b]"} {
		if _, err := tune(h, SkinOptions{SSOLogout: bad}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := tune(h, SkinOptions{Lang: "de"}); err == nil {
		t.Error("accepted language de")
	}
}

func TestApplySkinRepo(t *testing.T) {
	d := t.TempDir()
	repo := filepath.Join(d, "p.fossil")
	if out, err := exec.Command("fossil", "new", "--admin-user", "admin", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := ApplySkin(d, repo, SkinOptions{Name: "nope"}); err == nil {
		t.Error("unknown skin accepted")
	}
	if _, err := ApplySkin(d, repo, SkinOptions{Name: "../x"}); err == nil {
		t.Error("path in skin name accepted")
	}
	msg, err := ApplySkin(d, repo, SkinOptions{Lang: "en", Wiki: true})
	if err != nil || !strings.Contains(msg, "wiki pages created") {
		t.Fatalf("%v %s", err, msg)
	}
	// second run keeps existing pages
	msg, _ = ApplySkin(d, repo, SkinOptions{Wiki: true})
	if strings.Contains(msg, "wiki pages created") {
		t.Errorf("recreated pages: %s", msg)
	}
}

func TestSkinStampBackupDryRun(t *testing.T) {
	d := t.TempDir()
	repo := filepath.Join(d, "p.fossil")
	if out, err := exec.Command("fossil", "new", "--admin-user", "admin", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := SkinRestore(d, repo); err == nil {
		t.Error("restore with no backup accepted")
	}
	st, err := SkinStatus(d, repo, SkinOptions{})
	if err != nil || st.Applied || st.HasBackup {
		t.Fatalf("fresh project: %+v %v", st, err)
	}
	// a dry run writes nothing
	msg, err := ApplySkin(d, repo, SkinOptions{Lang: "en", DryRun: true, Wiki: true})
	if err != nil || !strings.Contains(msg, "dry run") || !strings.Contains(msg, "header: new") || !strings.Contains(msg, "en/Index") {
		t.Fatalf("dry run: %v %s", err, msg)
	}
	if st, _ = SkinStatus(d, repo, SkinOptions{}); st.Applied || st.HasBackup {
		t.Fatalf("dry run wrote: %+v", st)
	}
	// someone's own skin first
	if _, err := RunFossil(d, "sql", "REPLACE INTO config(name,value,mtime) VALUES('js','/* my js */',0)", "-R", repo); err != nil {
		t.Fatal(err)
	}
	if _, err := RunFossil(d, "sql", "REPLACE INTO config(name,value,mtime) VALUES('css','/* mine */',0)", "-R", repo); err != nil {
		t.Fatal(err)
	}
	if _, err := ApplySkin(d, repo, SkinOptions{Lang: "en"}); err != nil {
		t.Fatal(err)
	}
	st, _ = SkinStatus(d, repo, SkinOptions{})
	if !st.Applied || st.Skin != DefaultSkin || st.Version != "1" || !st.UpToDate || st.Edited || !st.HasBackup || st.Lang != "en" {
		t.Fatalf("after apply: %+v", st)
	}
	// applying the same skin again changes nothing and keeps the real backup
	msg, _ = ApplySkin(d, repo, SkinOptions{Lang: "en"})
	if strings.Contains(msg, "backup") {
		t.Errorf("identical apply made a backup: %s", msg)
	}
	// a hand edit is noticed
	if _, err := RunFossil(d, "sql", "REPLACE INTO config(name,value,mtime) VALUES('footer','x',0)", "-R", repo); err != nil {
		t.Fatal(err)
	}
	if st, _ = SkinStatus(d, repo, SkinOptions{}); !st.Edited {
		t.Errorf("edit not noticed: %+v", st)
	}
	// the dry run says what would change, the apply keeps the edit as the backup
	msg, _ = ApplySkin(d, repo, SkinOptions{Lang: "en", DryRun: true})
	if !strings.Contains(msg, "footer: changed") || !strings.Contains(msg, "header: unchanged") || !strings.Contains(msg, "kept as a backup") {
		t.Errorf("dry run after edit: %s", msg)
	}
	ApplySkin(d, repo, SkinOptions{Lang: "en"})
	RunFossil(d, "sql", "DELETE FROM config WHERE name='js'", "-R", repo) // restore must bring it back from the export
	if _, err := SkinRestore(d, repo); err != nil {
		t.Fatal(err)
	}
	out, _ := RunFossil(d, "sql", "SELECT value FROM config WHERE name='footer'", "-R", repo)
	if strings.Trim(strings.TrimSpace(out), "'") != "x" {
		t.Errorf("footer not restored: %q", out)
	}
	// the backup is Fossil's own skin export, so parts beyond the four texts come back too
	out, _ = RunFossil(d, "sql", "SELECT count(*) FROM config WHERE name='js'", "-R", repo)
	if strings.TrimSpace(out) != "1" {
		t.Errorf("js lost by restore: %q", out)
	}
	if left, _ := filepath.Glob(filepath.Join(d, "config-backup-*")); len(left) > 0 {
		t.Errorf("stray files: %v", left)
	}
	// restoring twice goes back to the ConfigMagic skin
	SkinRestore(d, repo)
	out, _ = RunFossil(d, "sql", "SELECT count(*) FROM config WHERE name='footer' AND value='x'", "-R", repo)
	if strings.TrimSpace(out) != "0" {
		t.Errorf("second restore did not swap back: %q", out)
	}
	// an own skin folder is versioned "custom"
	own := t.TempDir()
	for _, f := range []string{"header.txt", "footer.txt", "css.txt"} {
		os.WriteFile(filepath.Join(own, f), []byte("a"), 0o644)
	}
	if _, err := ApplySkin(d, repo, SkinOptions{Dir: own}); err != nil {
		t.Fatal(err)
	}
	if st, _ = SkinStatus(d, repo, SkinOptions{Dir: own}); st.Version != "custom" || !strings.HasPrefix(st.Skin, "dir:") || !st.UpToDate {
		t.Errorf("custom: %+v", st)
	}
}
