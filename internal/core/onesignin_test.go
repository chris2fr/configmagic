package core

import (
	"context"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

func TestOneSignIn(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	put := func(host, issuer, tok string) {
		if err := SSOStore().Put(host, sso.Entry{Issuer: issuer, ClientID: "cli", AccessToken: tok, Expiry: time.Now().Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	put("fossil.configmagic.com", DefaultIssuer, "tok")
	if tok, from, err := TokenFor(context.Background(), "admin.configmagic.com"); err != nil || tok != "tok" || from != "fossil.configmagic.com" {
		t.Errorf("sibling: %q %q %v", tok, from, err)
	}
	if _, _, err := TokenFor(context.Background(), "admin.example.org"); err == nil || SignedInFor("evil.configmagic.com.example.org") {
		t.Error("another site must not get the token")
	}
	if r, ok := sharedRoute("https://admin.configmagic.com/demo"); !ok || r.host != "fossil.configmagic.com" {
		t.Errorf("route: %v", ok)
	}
	if _, ok := sharedRoute("https://u:secret@admin.configmagic.com/demo"); ok {
		t.Error("an address with a password keeps it")
	}
	if err := SSOLogout("admin.configmagic.com"); err != nil || SignedInFor("fossil.configmagic.com") {
		t.Errorf("signing out signs out of all: %v", err)
	}
	put("fossil.configmagic.com", "https://other.example.org", "tok")
	if SignedInFor("admin.configmagic.com") {
		t.Error("another login service's token is not shared")
	}
}

// A project's own password, kept with no sign-in of its host, leaves the sibling's sign-in in use.
func TestSetFossilAccount(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	if err := SSOStore().Put("admin.configmagic.com", sso.Entry{Issuer: DefaultIssuer, ClientID: "cli", AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := SetFossilAccount("fossil.configmagic.com", "alice", "s3cret"); err != nil {
		t.Fatal(err)
	}
	if err := SetFossilAccount("fossil.configmagic.com", "alice", ""); err != nil {
		t.Fatal(err)
	}
	r, ok := sharedRoute("https://fossil.configmagic.com/demo")
	if !ok || r.user != "alice" || r.passwd != "s3cret" {
		t.Fatalf("route: %v %+v", ok, r)
	}
	if tok, _, err := TokenFor(context.Background(), r.host); err != nil || tok != "tok" {
		t.Errorf("token: %q %v", tok, err)
	}
	for _, h := range SSOHosts() {
		if !h.Team {
			t.Errorf("%s is one of ConfigMagic's sites", h.Host)
		}
	}
}

func TestAdminPage(t *testing.T) {
	for remote, want := range map[string]string{
		"https://fossil.configmagic.com/essai":  "https://configmagic.com/app/essai/admin/",
		"https://fossil.configmagic.com/essai/": "https://configmagic.com/app/essai/admin/",
		"https://configmagic.com/f/essai":       "https://configmagic.com/app/essai/admin/",
		"https://fossil.configmagic.com/":       "",
		"https://fossil.example.org/essai":      "",
	} {
		if got := adminPage(remote); got != want {
			t.Errorf("%s: %q, want %q", remote, got, want)
		}
	}
}

// A site keeps preferring its own token, even one the server refuses: a fresh sign-in on
// another of the sites must replace it.
func TestFreshSignInSupersedes(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	put := func(host, tok, password string) {
		if err := SSOStore().Put(host, sso.Entry{Issuer: DefaultIssuer, ClientID: "cli", AccessToken: tok, Expiry: time.Now().Add(time.Hour), FossilPassword: password}); err != nil {
			t.Fatal(err)
		}
	}
	put("admin.configmagic.com", "old", "")
	put("acces.configmagic.com", "old", "kept")
	put("fossil.configmagic.com", "new", "")
	supersede("fossil.configmagic.com")
	for _, h := range []string{"admin.configmagic.com", "acces.configmagic.com"} {
		if tok, _, err := TokenFor(context.Background(), h); err != nil || tok != "new" {
			t.Errorf("%s: %q %v", h, tok, err)
		}
	}
	if e, ok := SSOStore().Get("acces.configmagic.com"); !ok || e.FossilPassword != "kept" || e.AccessToken != "" {
		t.Errorf("the Fossil password stays: %v %q", ok, e.AccessToken)
	}
}

// The hub moved: a sign-in at its address today serves a working copy still on an old one,
// the hub's own token (which names no login service) included, and never the other way round.
func TestOldAddressSignIn(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	if SignedInFor("hub.configmagic.com") {
		t.Fatal("nothing stored yet")
	}
	if err := SSOStore().Put("configmagic.com", sso.Entry{AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"hub.configmagic.com", "fossil.configmagic.com"} {
		if tok, from, err := TokenFor(context.Background(), old); err != nil || tok != "tok" || from != "configmagic.com" || !SignedInFor(old) {
			t.Errorf("%s: %q %q %v", old, tok, from, err)
		}
		if r, ok := sharedRoute("https://" + old + "/f/demo"); !ok || r.host != "configmagic.com" || r.target.Host != old {
			t.Errorf("%s route: %v", old, ok)
		}
	}
	for _, other := range []string{"hub.configmagic.com.example.org", "evil.configmagic.com", "hub.example.org"} {
		if SignedInFor(other) {
			t.Errorf("%s must not get it", other)
		}
	}
	if err := SSOStore().Delete("configmagic.com"); err != nil {
		t.Fatal(err)
	}
	if err := SSOStore().Put("hub.configmagic.com", sso.Entry{AccessToken: "old", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if SignedInFor("configmagic.com") {
		t.Error("an old address's token does not go to the new one")
	}
}
