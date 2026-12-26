package core

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/skins"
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
	if !st.Applied || st.Skin != DefaultSkin || st.Version != shippedVersion(t) || !st.UpToDate || st.Edited || !st.HasBackup || st.Lang != "en" {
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

func TestSkinIndexPage(t *testing.T) {
	d := t.TempDir()
	repo := filepath.Join(d, "p.fossil")
	if out, err := exec.Command("fossil", "new", "--admin-user", "admin", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	idx := func() string {
		o, _ := RunFossil(d, "sql", "SELECT value FROM config WHERE name='index-page'", "-R", repo)
		return strings.Trim(strings.TrimSpace(o), "'")
	}
	for _, bad := range []string{"wiki", "http://x/", "//x", "/a b", "/a'b", "/a\"b", "/a<b", "/" + strings.Repeat("a", 300)} {
		if _, err := ApplySkin(d, repo, SkinOptions{IndexPage: bad}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if idx() != "" {
		t.Fatal("a rejected value was written")
	}
	msg, err := ApplySkin(d, repo, SkinOptions{IndexPage: "/wiki?name=en/Index", DryRun: true})
	if err != nil || !strings.Contains(msg, "index-page: new") || idx() != "" {
		t.Fatalf("dry run: %v %s %q", err, msg, idx())
	}
	// without the option the index page is left alone
	RunFossil(d, "sql", "REPLACE INTO config(name,value,mtime) VALUES('index-page','/home',0)", "-R", repo)
	if _, err := ApplySkin(d, repo, SkinOptions{}); err != nil || idx() != "/home" {
		t.Fatalf("untouched: %v %q", err, idx())
	}
	if _, err := ApplySkin(d, repo, SkinOptions{IndexPage: "/wiki?name=en/Index"}); err != nil || idx() != "/wiki?name=en/Index" {
		t.Fatalf("set: %v %q", err, idx())
	}
	if st, _ := SkinStatus(d, repo, SkinOptions{}); st.IndexPage != "/wiki?name=en/Index" {
		t.Errorf("status: %+v", st)
	}
	// applied again without naming one: the home page stays, and stays recorded
	if _, err := ApplySkin(d, repo, SkinOptions{}); err != nil || idx() != "/wiki?name=en/Index" {
		t.Fatalf("again: %v %q", err, idx())
	}
	if st, _ := SkinStatus(d, repo, SkinOptions{}); st.IndexPage != "/wiki?name=en/Index" {
		t.Errorf("status after applying again: %+v", st)
	}
	// restore goes back to what the project had before
	if _, err := SkinRestore(d, repo); err != nil || idx() != "/home" {
		t.Fatalf("restore: %v %q", err, idx())
	}
	// a project with none: restore removes it again
	repo2 := filepath.Join(d, "q.fossil")
	exec.Command("fossil", "new", "--admin-user", "admin", repo2).Run()
	ApplySkin(d, repo2, SkinOptions{IndexPage: "/doc/trunk/README.md"})
	SkinRestore(d, repo2)
	o, _ := RunFossil(d, "sql", "SELECT count(*) FROM config WHERE name='index-page'", "-R", repo2)
	if strings.TrimSpace(o) != "0" {
		t.Errorf("index-page survived the restore: %q", o)
	}
	// and one set by hand afterwards is not touched by a restore
	ApplySkin(d, repo2, SkinOptions{})
	RunFossil(d, "sql", "REPLACE INTO config(name,value,mtime) VALUES('index-page','/mine',0)", "-R", repo2)
	SkinRestore(d, repo2)
	o, _ = RunFossil(d, "sql", "SELECT value FROM config WHERE name='index-page'", "-R", repo2)
	if strings.Trim(strings.TrimSpace(o), "'") != "/mine" {
		t.Errorf("hand-set index-page was removed: %q", o)
	}
}

func TestSkinOutsideProject(t *testing.T) {
	d := t.TempDir() // not a checkout, no repository given
	if _, err := SkinStatus(d, "", SkinOptions{}); err == nil || !strings.Contains(err.Error(), "not an open project") {
		t.Errorf("status: %v", err)
	}
	if _, err := ApplySkin(d, "", SkinOptions{}); err == nil || !strings.Contains(err.Error(), "--repo FILE") {
		t.Errorf("apply: %v", err)
	}
	if _, err := SkinRestore(d, ""); err == nil || !strings.Contains(err.Error(), "not an open project") {
		t.Errorf("restore: %v", err)
	}
}

// shippedVersion is the VERSION of the built-in default skin, so tests do not
// break each time the skin is revised.
func shippedVersion(t *testing.T) string {
	t.Helper()
	sub, err := fs.Sub(skins.FS, DefaultSkin)
	if err != nil {
		t.Fatal(err)
	}
	return skinVersion(sub)
}

// The skin's scripts run on Fossil's side and show their errors in the page. Render it as on
// ConfigMagic's Hub, where the footer has every link.
func TestSkinPagesHaveNoScriptError(t *testing.T) {
	d := t.TempDir()
	repo := filepath.Join(d, "p.fossil")
	if out, err := exec.Command("fossil", "new", "--admin-user", "admin", repo).CombinedOutput(); err != nil {
		t.Skip("fossil unavailable:", err, string(out))
	}
	// or Fossil may stay behind after a request, still writing when the folder is removed
	if out, err := exec.Command("fossil", "set", "backoffice-disable", "1", "-R", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if _, err := ApplySkin(d, repo, SkinOptions{}); err != nil {
		t.Fatal(err)
	}
	front := exec.Command("fossil", "wiki", "create", "index", "-", "-R", repo, "--user", "admin")
	front.Stdin = strings.NewReader("Hello")
	if out, err := front.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	for _, page := range []string{"/wiki?name=index", "/timeline"} {
		cmd := exec.Command("fossil", "http", repo, "--localauth", "--nossl", "--ipaddr", "127.0.0.1", "--baseurl", "https://configmagic.com/f/p")
		cmd.Stdin = strings.NewReader("GET " + page + " HTTP/1.0\r\nHost: configmagic.com\r\n\r\n")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", page, err)
		}
		html := string(out)
		if i := strings.Index(html, "ERROR:"); i >= 0 {
			t.Errorf("%s: %.200s", page, html[i:])
		}
		for _, want := range []string{"Hub Admin</a>", "/console/", "resdigita.com</a>"} {
			if !strings.Contains(html, want) {
				t.Errorf("%s: no %q", page, want)
			}
		}
		if page != "/timeline" && !strings.Contains(html, "cm-latest") {
			t.Errorf("%s: no home summary", page)
		}
	}
}
