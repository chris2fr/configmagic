package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

// oidc is a small login service: discovery, a device code, and a token once
// approve is set.
type oidc struct {
	srv     *httptest.Server
	approve int32
}

func newOIDC(t *testing.T) *oidc {
	o := &oidc{}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"device_authorization_endpoint": o.srv.URL + "/device", "token_endpoint": o.srv.URL + "/token"})
	})
	mux.HandleFunc("/device", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"device_code": "DEV", "user_code": "WXYZ-9999", "verification_uri": o.srv.URL + "/verify",
			"verification_uri_complete": o.srv.URL + "/verify?c=WXYZ-9999", "expires_in": 60, "interval": 0})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if atomic.LoadInt32(&o.approve) == 0 {
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"access_token": "at-1", "refresh_token": "rt-1", "expires_in": 300})
	})
	o.srv = httptest.NewServer(mux)
	t.Cleanup(o.srv.Close)
	return o
}

func loginEnv(t *testing.T) (opened *[]string) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	sso.MinInterval = 5 * time.Millisecond
	t.Cleanup(func() { sso.MinInterval = time.Second })
	var got []string
	OpenLoginPage = func(u string) { got = append(got, u) }
	t.Cleanup(func() { OpenLoginPage = openInBrowser })
	return &got
}

func waitFor(t *testing.T, what string, f func() bool) {
	for i := 0; i < 400; i++ {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestSignInFromTheApp(t *testing.T) {
	o := newOIDC(t)
	opened := loginEnv(t)
	v, err := StartLogin("https://admin.example.org/", o.srv.URL, "cli", "alice", "fossil-pw")
	if err != nil {
		t.Fatal(err)
	}
	if !v.Active || v.Code != "WXYZ-9999" || !strings.Contains(v.FullURL, "WXYZ-9999") || v.Host != "admin.example.org" || v.Hint == "" || v.Left <= 0 {
		t.Fatalf("progress after start: %+v", v)
	}
	if len(*opened) != 1 || !strings.Contains((*opened)[0], "WXYZ-9999") {
		t.Fatalf("the approval page was not opened: %v", *opened)
	}
	if _, err := StartLogin("https://other.example.org/", o.srv.URL, "cli", "", ""); err == nil {
		t.Fatal("two sign-ins at once")
	}
	atomic.StoreInt32(&o.approve, 1)
	waitFor(t, "sign-in", func() bool { return LoginProgress().Done })
	if p := LoginProgress(); p.Active || p.Error != "" {
		t.Fatalf("after approval: %+v", p)
	}
	hs := SSOHosts()
	if len(hs) != 1 || hs[0].Host != "admin.example.org" || hs[0].State != "signed-in" || hs[0].FossilUser != "alice" || hs[0].Where != "file" {
		t.Fatalf("hosts: %+v", hs)
	}
	if b, _ := json.Marshal(hs); strings.Contains(string(b), "at-1") || strings.Contains(string(b), "fossil-pw") {
		t.Fatalf("a secret reached the page: %s", b)
	}
	// the stored entry has what the command line would have stored
	if e, _ := SSOStore().Get("admin.example.org"); e.AccessToken != "at-1" || e.FossilPassword != "fossil-pw" || e.Issuer != o.srv.URL {
		t.Fatalf("stored: %+v", e)
	}
	// signing in again needs only the address: the rest is remembered
	atomic.StoreInt32(&o.approve, 0)
	if v, err := StartLogin("https://admin.example.org/", "", "", "", ""); err != nil || v.Code == "" {
		t.Fatalf("second sign-in: %+v %v", v, err)
	}
	if p := CancelLogin(); p.Active || p.Error != "cancelled" {
		t.Fatalf("after cancel: %+v", p)
	}
	if err := SSOLogout("admin.example.org"); err != nil {
		t.Fatal(err)
	}
	if len(SSOHosts()) != 0 {
		t.Fatal("still listed after sign out")
	}
	if SSOLogout("admin.example.org") == nil {
		t.Fatal("signing out of nothing should say so")
	}
}

func TestSignInNeedsTheLoginService(t *testing.T) {
	loginEnv(t)
	if _, err := StartLogin("https://new.example.org/", "", "", "", ""); err == nil || !strings.Contains(err.Error(), "issuer") {
		t.Fatalf("want a clear request for the issuer, got %v", err)
	}
	if _, err := StartLogin("", "https://i/realms/x", "cli", "", ""); err == nil {
		t.Fatal("empty address accepted")
	}
	if _, err := StartLogin("https://new.example.org/", "javascript:alert(1)", "cli", "", ""); err == nil {
		t.Fatal("a non-http issuer was accepted")
	}
}

func TestSignInThatFailsSaysWhy(t *testing.T) {
	loginEnv(t)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	v, err := StartLogin("https://x.example.org/", dead.URL, "cli", "", "")
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, "failure", func() bool { return !LoginProgress().Active })
	if p := LoginProgress(); p.Error == "" || p.Done {
		t.Fatalf("a failed sign-in must say so: %+v (start gave %+v)", p, v)
	}
}
