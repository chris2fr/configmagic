package auth

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// app is a tiny site behind the OIDC backend: /who tells who is signed in.
func newApp(t *testing.T, p *fakeProvider, tweak func(*OIDC)) (*httptest.Server, *OIDC) {
	var o *OIDC
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	o, err := NewOIDC(&OIDC{Issuer: p.srv.URL, ClientID: "app", ClientSecret: "shh", RedirectURL: srv.URL + "/auth/callback",
		SessionKey: []byte("0123456789abcdef0123456789abcdef0123"), RequireVerified: true})
	if err != nil {
		t.Fatal(err)
	}
	if tweak != nil {
		tweak(o)
	}
	o.Mount(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		id, _ := o.Identity(r)
		if id == nil {
			if o.Challenge(w, r) {
				return
			}
			http.Error(w, "no", 401)
			return
		}
		io.WriteString(w, "hello "+id.Email+" at "+r.URL.RequestURI())
	})
	return srv, o
}

func browser() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func fetch(t *testing.T, c *http.Client, u string, html bool) (int, string) {
	req, _ := http.NewRequest("GET", u, nil)
	if html {
		req.Header.Set("Accept", "text/html")
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestOIDCSignInEndToEnd(t *testing.T) {
	p := newProvider(t)
	app, _ := newApp(t, p, nil)
	c := browser()
	// an API call gets a plain 401, a page is sent to sign in and lands where it was going
	if code, _ := fetch(t, c, app.URL+"/api", false); code != 401 {
		t.Errorf("api without session: %d", code)
	}
	code, body := fetch(t, c, app.URL+"/page?x=1", true)
	if code != 200 || body != "hello boss@example.org at /page?x=1" {
		t.Fatalf("%d %q", code, body)
	}
	// the session cookie now serves API calls too, with no further provider traffic
	hits := p.tokenHits.Load()
	if code, body := fetch(t, c, app.URL+"/api", false); code != 200 || !strings.Contains(body, "boss@example.org") {
		t.Errorf("api with session: %d %q", code, body)
	}
	if p.tokenHits.Load() != hits {
		t.Error("the provider was asked again")
	}
	// logout ends it
	fetch(t, c, app.URL+"/auth/logout", false)
	if code, _ := fetch(t, c, app.URL+"/api", false); code != 401 {
		t.Errorf("after logout: %d", code)
	}
}

func TestOIDCRefusals(t *testing.T) {
	p := newProvider(t)
	app, o := newApp(t, p, nil)

	// a made-up callback with no flow cookie
	if code, _ := fetch(t, browser(), app.URL+"/auth/callback?code=x&state=y", false); code != 400 {
		t.Errorf("callback without a started sign-in: %d", code)
	}
	// callback with the wrong state
	c := browser()
	noFollow := &http.Client{Jar: c.Jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, _ := noFollow.Get(app.URL + "/auth/login")
	loc := resp.Header.Get("Location")
	resp, _ = noFollow.Get(loc) // provider approves, redirects to our callback
	cb := resp.Header.Get("Location")
	if code, _ := fetch(t, c, strings.Replace(cb, "state=", "state=x", 1), false); code != 400 {
		t.Errorf("wrong state: %d", code)
	}
	// the flow was spent by that failure: even the right answer is refused now
	if code, _ := fetch(t, c, cb, false); code != 400 {
		t.Errorf("replay after failure: %d", code)
	}
	// a wrong nonce in the ID token
	p.badNonce = true
	if code, body := fetch(t, browser(), app.URL+"/", true); code != 403 || !strings.Contains(body, "nonce") {
		t.Errorf("bad nonce: %d %q", code, body)
	}
	p.badNonce = false
	// open redirects are folded to "/"
	for _, n := range []string{"//evil.example", "https://evil.example", "/\\evil.example", "/auth/login", ""} {
		if got := safeNext(n); got != "/" {
			t.Errorf("safeNext(%q) = %q", n, got)
		}
	}
	if safeNext("/a/b?c=d") != "/a/b?c=d" {
		t.Error("a plain path must stay")
	}
	// altered, foreign and expired sessions are "not signed in", never an error
	good := o.sign("session", session{Email: "a@b.c", Exp: time.Now().Add(time.Hour).Unix(), Issuer: p.srv.URL})
	cases := map[string]string{
		"altered":       strings.Replace(good, ".", "x.", 1),
		"flow as login": o.sign("flow", session{Email: "a@b.c", Exp: time.Now().Add(time.Hour).Unix(), Issuer: p.srv.URL}),
		"expired":       o.sign("session", session{Email: "a@b.c", Exp: time.Now().Add(-time.Hour).Unix(), Issuer: p.srv.URL}),
		"other issuer":  o.sign("session", session{Email: "a@b.c", Exp: time.Now().Add(time.Hour).Unix(), Issuer: "https://other.example"}),
		"garbage":       "nonsense",
	}
	for name, v := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.AddCookie(&http.Cookie{Name: o.cookieName(), Value: v})
		if id, err := o.Identity(r); id != nil || err != nil {
			t.Errorf("%s: %+v %v", name, id, err)
		}
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: o.cookieName(), Value: good})
	if id, _ := o.Identity(r); id == nil || id.Email != "a@b.c" {
		t.Error("a good session must be accepted")
	}
	// a session signed with another key is not ours
	o2, _ := NewOIDC(&OIDC{Issuer: p.srv.URL, ClientID: "app", RedirectURL: app.URL + "/auth/callback", SessionKey: []byte("ffffffffffffffffffffffffffffffffffff")})
	r = httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: o.cookieName(), Value: o2.sign("session", session{Email: "evil@b.c", Exp: time.Now().Add(time.Hour).Unix(), Issuer: p.srv.URL})})
	if id, _ := o.Identity(r); id != nil {
		t.Error("session from another key accepted")
	}
}

func TestOIDCSettings(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef0123")
	mk := func() *OIDC {
		return &OIDC{Issuer: "https://sso.example.org", ClientID: "app", RedirectURL: "https://admin.example.org/auth/callback", SessionKey: key}
	}
	if o, err := NewOIDC(mk()); err != nil || o.cookieName() != "__Host-cm_session" || !o.secure() {
		t.Fatalf("%v", err)
	}
	for name, mod := range map[string]func(*OIDC){
		"http issuer":    func(o *OIDC) { o.Issuer = "http://sso.example.org" },
		"no client":      func(o *OIDC) { o.ClientID = "" },
		"short key":      func(o *OIDC) { o.SessionKey = []byte("short") },
		"redirect path":  func(o *OIDC) { o.RedirectURL = "https://admin.example.org/other" },
		"redirect http":  func(o *OIDC) { o.RedirectURL = "http://admin.example.org/auth/callback" },
		"redirect query": func(o *OIDC) { o.RedirectURL = "https://admin.example.org/auth/callback?x=1" },
	} {
		o := mk()
		mod(o)
		if _, err := NewOIDC(o); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
