package core

import (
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
