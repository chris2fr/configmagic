package auth

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSyncTokens(t *testing.T) {
	now := time.Now()
	st := &TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json"), Now: func() time.Time { return now }}
	tok, rec, err := st.Mint("Boss@Example.org", "  my   laptop ", 30)
	if err != nil || !strings.HasPrefix(tok, TokenPrefix) || rec.Email != "boss@example.org" || rec.Label != "my laptop" || rec.Hash != "" {
		t.Fatalf("mint: %q %+v %v", tok, rec, err)
	}
	if _, _, err := st.Mint("boss@example.org", "x", 0); err == nil {
		t.Error("0 days accepted")
	}
	if _, _, err := st.Mint("boss@example.org", "x", 366); err == nil {
		t.Error("366 days accepted")
	}
	if _, _, err := st.Mint("nobody", "x", 5); err == nil {
		t.Error("a token without an e-mail address")
	}
	b, _ := readFile(st.Path)
	if strings.Contains(b, tok) {
		t.Fatal("the token itself is stored")
	}
	if !st.Check("boss@example.org", tok) || st.Check("other@example.org", tok) || st.Check("boss@example.org", tok+"x") {
		t.Error("check")
	}
	be := &Tokens{Store: st}
	req := func(user, pw string) *Identity {
		r := httptest.NewRequest("GET", "/", nil)
		if user != "" {
			r.SetBasicAuth(user, pw)
		}
		id, err := be.Identity(r)
		if err != nil && id != nil {
			t.Fatal("an error with an identity")
		}
		if err != nil {
			return &Identity{Email: "ERR"}
		}
		return id
	}
	if id := req("boss@example.org", tok); id == nil || id.Email != "boss@example.org" || id.Source != "token" {
		t.Errorf("good token: %+v", id)
	}
	if id := req("boss@example.org", TokenPrefix+"wrong"); id == nil || id.Email != "ERR" {
		t.Errorf("bad token must be an error: %+v", id)
	}
	if id := req("other@example.org", tok); id == nil || id.Email != "ERR" {
		t.Errorf("someone else's token: %+v", id)
	}
	if id := req("boss@example.org", "an ordinary password"); id != nil {
		t.Errorf("a password is not ours: %+v", id)
	}
	if id := req("", ""); id != nil {
		t.Errorf("nothing: %+v", id)
	}
	if l, _ := st.List("boss@example.org"); len(l) != 1 || l[0].Hash != "" {
		t.Errorf("list: %+v", l)
	}
	if ok, _ := st.Revoke("other@example.org", rec.ID); ok {
		t.Error("someone revoked another person's token")
	}
	now = now.Add(31 * 24 * time.Hour)
	if st.Check("boss@example.org", tok) {
		t.Error("expired token accepted")
	}
	now = now.Add(-31 * 24 * time.Hour)
	if ok, err := st.Revoke("boss@example.org", rec.ID); !ok || err != nil {
		t.Fatal("revoke")
	}
	if st.Check("boss@example.org", tok) {
		t.Error("revoked token accepted")
	}
	if !HasBasic(Chain{be}) || FindTokens(Chain{&Header{}, be}) != st {
		t.Error("chain helpers")
	}
}

func readFile(p string) (string, error) { b, err := os.ReadFile(p); return string(b), err }
