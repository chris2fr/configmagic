package sso

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func fast() {
	MinInterval = 10 * time.Millisecond
	SlowDownStep = 10 * time.Millisecond
}

// mockOIDC is a tiny stand-in for Keycloak's discovery, device and token endpoints.
type mockOIDC struct {
	srv        *httptest.Server
	polls      int32
	refreshes  int32
	denied     bool
	slowOnce   int32
	lastRT     string
	deviceForm url.Values // what the device request carried
	pending    int32      // answer authorization_pending for this many polls first
}

func newMock(t *testing.T) *mockOIDC {
	m := &mockOIDC{}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"device_authorization_endpoint": m.srv.URL + "/device",
			"token_endpoint":                m.srv.URL + "/token",
		})
	})
	mux.HandleFunc("/device", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		m.deviceForm = r.Form
		if r.Form.Get("client_id") != "cli" {
			w.WriteHeader(400)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"device_code": "DEV", "user_code": "ABCD-1234",
			"verification_uri": m.srv.URL + "/verify", "verification_uri_complete": m.srv.URL + "/verify?c=ABCD-1234",
			"expires_in": 60, "interval": 0})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		switch r.Form.Get("grant_type") {
		case "urn:ietf:params:oauth:grant-type:device_code":
			n := atomic.AddInt32(&m.polls, 1)
			switch {
			case m.denied:
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": "access_denied"})
			case n == 1:
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"})
			case n == 2 && atomic.CompareAndSwapInt32(&m.slowOnce, 0, 1):
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": "slow_down"})
			case n <= m.pending:
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": "authorization_pending"})
			default:
				json.NewEncoder(w).Encode(map[string]any{"access_token": "access-1", "id_token": "id-1", "refresh_token": "refresh-1", "expires_in": 300})
			}
		case "refresh_token":
			atomic.AddInt32(&m.refreshes, 1)
			m.lastRT = r.Form.Get("refresh_token")
			if m.lastRT != "refresh-1" {
				w.WriteHeader(400)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"access_token": "access-2", "refresh_token": "refresh-1", "expires_in": 300})
		}
	})
	m.srv = httptest.NewServer(mux)
	t.Cleanup(m.srv.Close)
	return m
}

func TestDeviceLoginAndRefresh(t *testing.T) {
	fast()
	m := newMock(t)
	st := &Store{Dir: t.TempDir()}
	var announced string
	e := Entry{Issuer: m.srv.URL, ClientID: "cli", FossilUser: "alice", FossilPassword: "pw"}
	if err := DeviceLogin(context.Background(), st, "h.example", e, func(code, uri, full string) { announced = code + " " + full }); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(announced, "ABCD-1234 ") {
		t.Fatalf("user was not shown the code: %q", announced)
	}
	if atomic.LoadInt32(&m.polls) < 3 {
		t.Fatalf("expected pending and slow_down before success, polled %d times", m.polls)
	}
	got, _ := st.Get("h.example")
	if got.AccessToken != "access-1" || got.RefreshToken != "refresh-1" || got.FossilUser != "alice" {
		t.Fatalf("stored entry wrong: %+v", got)
	}
	if fi, err := os.Stat(st.path()); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("token file must be owner-only, got %v %v", fi.Mode(), err)
	}
	// a valid token is returned without refreshing
	if tok, err := Token(context.Background(), st, "h.example"); err != nil || tok != "access-1" || m.refreshes != 0 {
		t.Fatalf("tok=%q err=%v refreshes=%d", tok, err, m.refreshes)
	}
	// an expired token is refreshed and the new one is saved
	got.Expiry = time.Now().Add(-time.Minute)
	st.Put("h.example", got)
	if tok, err := Token(context.Background(), st, "h.example"); err != nil || tok != "access-2" || m.refreshes != 1 {
		t.Fatalf("after expiry tok=%q err=%v refreshes=%d", tok, err, m.refreshes)
	}
	if g2, _ := st.Get("h.example"); g2.AccessToken != "access-2" || g2.FossilPassword != "pw" {
		t.Fatalf("refresh lost data: %+v", g2)
	}
	// id_token mode
	g2, _ := st.Get("h.example")
	g2.Bearer, g2.IDToken = "id_token", "id-1"
	st.Put("h.example", g2)
	if tok, _ := Token(context.Background(), st, "h.example"); tok != "id-1" {
		t.Fatalf("id_token mode returned %q", tok)
	}
}

func TestLoginDeniedAndExpiredSession(t *testing.T) {
	fast()
	m := newMock(t)
	m.denied = true
	st := &Store{Dir: t.TempDir()}
	err := DeviceLogin(context.Background(), st, "h", Entry{Issuer: m.srv.URL, ClientID: "cli"}, func(string, string, string) {})
	if err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("want denied, got %v", err)
	}
	if _, ok := st.Get("h"); ok {
		t.Fatal("nothing should be stored after a denied login")
	}
	st.Put("h", Entry{Issuer: m.srv.URL, ClientID: "cli", AccessToken: "old", RefreshToken: "revoked", Expiry: time.Now().Add(-time.Hour)})
	if _, err := Token(context.Background(), st, "h"); err == nil || !strings.Contains(err.Error(), "run: configmagic login") {
		t.Fatalf("expired session should tell the user to log in again, got %v", err)
	}
	if _, err := Token(context.Background(), st, "unknown"); err == nil {
		t.Fatal("unknown host must error")
	}
}

func TestProxyAddsTokenAndRewrites(t *testing.T) {
	var gotAuth, gotHost, gotPath, gotBody string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotHost, gotPath = r.Header.Get("Authorization"), r.Host, r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.URL.Path == "/redir" {
			w.Header().Set("Location", "http://"+r.Host+"/landed")
			w.WriteHeader(302)
			return
		}
		w.Write([]byte("ok"))
	}))
	defer up.Close()
	target, _ := url.Parse(up.URL)
	p, err := StartProxy(target, func() (string, error) { return "tok-123", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	req, _ := http.NewRequest("POST", p.BaseURL+"/xfer", strings.NewReader("payload"))
	req.Header.Set("Authorization", "Bearer attacker-supplied")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if gotAuth != "Bearer tok-123" || gotHost != target.Host || gotPath != "/xfer" || gotBody != "payload" {
		t.Fatalf("upstream saw auth=%q host=%q path=%q body=%q", gotAuth, gotHost, gotPath, gotBody)
	}
	// redirects back to the real host are pulled back through the proxy
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r2, _ := noFollow.Get(p.BaseURL + "/redir")
	if loc := r2.Header.Get("Location"); !strings.HasPrefix(loc, p.BaseURL+"/landed") {
		t.Fatalf("Location not rewritten: %q", loc)
	}
	// requests without the random prefix are refused
	base := strings.SplitN(p.BaseURL, "/p-", 2)[0]
	if r3, _ := http.Get(base + "/xfer"); r3.StatusCode != 404 {
		t.Fatalf("no prefix should be 404, got %d", r3.StatusCode)
	}
}

func TestProxyRefusesWhenTokenUnavailable(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("upstream must not be reached") }))
	defer up.Close()
	target, _ := url.Parse(up.URL)
	p, _ := StartProxy(target, func() (string, error) { return "", http.ErrNoCookie })
	defer p.Close()
	resp, _ := http.Get(p.BaseURL + "/x")
	if resp.StatusCode != 401 {
		t.Fatalf("want 401, got %d", resp.StatusCode)
	}
}

func TestLoginRepeatsTheAddressWhileWaiting(t *testing.T) {
	fast()
	old := RemindEvery
	RemindEvery = 25 * time.Millisecond
	defer func() { RemindEvery = old }()
	m := newMock(t)
	m.pending = 15
	st := &Store{Dir: t.TempDir()}
	var n int
	var gotURL string
	var left time.Duration
	err := DeviceLogin(context.Background(), st, "h", Entry{Issuer: m.srv.URL, ClientID: "cli"},
		func(string, string, string) {},
		func(code, uri, full string, l time.Duration) { n++; gotURL, left = full, l })
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 || !strings.Contains(gotURL, "ABCD-1234") || left <= 0 {
		t.Fatalf("reminders=%d url=%q left=%v", n, gotURL, left)
	}
}

func TestProxySaysWhyItCannotReachTheServer(t *testing.T) {
	// a port nobody listens on
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	target, _ := url.Parse("http://" + addr)
	var log strings.Builder
	old := ErrorLog
	ErrorLog = &log
	lastMsg = ""
	defer func() { ErrorLog = old }()
	p, err := StartProxy(target, func() (string, error) { return "tok", nil })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for i := 0; i < 2; i++ {
		resp, err := http.Get(p.BaseURL + "/x")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 502 || !strings.Contains(string(body), "could not reach "+addr) {
			t.Fatalf("%d %s", resp.StatusCode, body)
		}
	}
	out := log.String()
	if !strings.Contains(out, "could not reach "+addr) || !strings.Contains(out, "nothing is listening") || strings.Contains(out, "tok") {
		t.Fatalf("terminal message: %q", out)
	}
	if strings.Count(out, "could not reach") != 1 {
		t.Fatalf("the same problem should be said once: %q", out)
	}
	if m := unreachable("h", errors.New("remote error: tls: internal error")); !strings.Contains(m, "no site or certificate") {
		t.Fatalf("tls hint missing: %s", m)
	}
}

// The login service shows "already authenticated as different user" when the
// browser's session and the person signing in disagree. Make sure we are not
// the ones steering it: the device request names only the client and the scope,
// with nothing like login_hint, prompt or a user name.
func TestDeviceRequestSteersNoUser(t *testing.T) {
	fast()
	m := newMock(t)
	st := &Store{Dir: t.TempDir()}
	e := Entry{Issuer: m.srv.URL, ClientID: "cli", FossilUser: "alice", FossilPassword: "pw"}
	if err := DeviceLogin(context.Background(), st, "h.example", e, func(string, string, string) {}); err != nil {
		t.Fatal(err)
	}
	for k := range m.deviceForm {
		if k != "client_id" && k != "scope" {
			t.Errorf("device request carries %q", k)
		}
	}
}

func TestAnnouncementCarriesTheSignOutHint(t *testing.T) {
	a := Announcement("ABCD-1234", "https://l/verify", "https://l/verify?c=ABCD-1234")
	for _, want := range []string{"ABCD-1234", "https://l/verify?c=ABCD-1234", "Waiting for you", SignOutHint} {
		if !strings.Contains(a, want) {
			t.Errorf("announcement lacks %q:\n%s", want, a)
		}
	}
}
