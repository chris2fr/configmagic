package auth

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestSubjectInTokens(t *testing.T) {
	h := &Header{Header: "X-Forwarded-Email", SubjectHeader: "X-Auth-Request-User", Trusted: Loopback}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("X-Forwarded-Email", "a@example.org")
	r.Header.Set("X-Auth-Request-User", "0f1e-sub")
	id, err := h.Identity(r)
	if err != nil || id.Sub != "0f1e-sub" {
		t.Fatalf("%+v %v", id, err)
	}
	r.Header.Set("X-Auth-Request-User", "two, values")
	if _, err := h.Identity(r); err == nil {
		t.Error("a list was taken for one identifier")
	}

	store := &TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json")}
	tok, _, err := store.MintFor("a@example.org", id.Sub, "laptop", 30)
	if err != nil {
		t.Fatal(err)
	}
	for _, basic := range []bool{false, true} {
		r := httptest.NewRequest("GET", "/", nil)
		if basic {
			r.SetBasicAuth("a@example.org", tok)
		} else {
			r.Header.Set("Authorization", "Bearer "+tok)
		}
		got, err := (&Tokens{Store: store}).Identity(r)
		if err != nil || got.Sub != "0f1e-sub" || got.Email != "a@example.org" {
			t.Errorf("basic %v: %+v %v", basic, got, err)
		}
	}
}
