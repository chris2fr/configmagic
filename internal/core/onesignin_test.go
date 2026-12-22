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
