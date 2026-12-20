package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newPW(t *testing.T) (*Password, *time.Time) {
	t.Helper()
	u := &Users{Path: filepath.Join(t.TempDir(), "users")}
	if err := u.Set("Ann@Example.org", "correct horse battery"); err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	p, err := NewPassword(&Password{Users: u, SessionKey: []byte(strings.Repeat("k", 32)), Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	return p, &now
}

func TestHashRoundTrip(t *testing.T) {
	h, _ := HashPassword("a long enough password")
	if !CheckPassword("a long enough password", h) || CheckPassword("another long password", h) {
		t.Fatal("hash does not round-trip")
	}
	for _, bad := range []string{"", "plain", "argon2id$v=19$m=1,t=1,p=1$x$y", "argon2id$v=19$m=99999999,t=1,p=1$AAAA$AAAAAAAAAAAAAAAAAAAAAA"} {
		if CheckPassword("x", bad) {
			t.Fatalf("%q matched", bad)
		}
	}
}

func TestUsersFile(t *testing.T) {
	u := &Users{Path: filepath.Join(t.TempDir(), "users")}
	if err := u.Set("a@b.c", "short"); err == nil {
		t.Fatal("short password accepted")
	}
	if err := u.Set("not-an-email", "long enough password"); err == nil {
		t.Fatal("bad e-mail accepted")
	}
	if err := u.Set("B@x.org", "long enough password"); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(u.Path)
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode().Perm())
	}
	b, _ := os.ReadFile(u.Path)
	if strings.Contains(string(b), "long enough password") {
		t.Fatal("the password is in the file")
	}
	l, _ := u.List()
	if len(l) != 1 || l[0] != "b@x.org" {
		t.Fatalf("list %v", l)
	}
	if err := u.Remove("nobody@x.org"); err == nil {
		t.Fatal("removing a stranger succeeded")
	}
	if err := u.Remove("b@x.org"); err != nil {
		t.Fatal(err)
	}
	if l, _ := u.List(); len(l) != 0 {
		t.Fatalf("list %v", l)
	}
	os.WriteFile(u.Path, []byte("a@b.c:plaintext\n"), 0o600)
	if _, err := u.List(); err == nil {
		t.Fatal("a plain-text line was accepted")
	}
}

func TestBasic(t *testing.T) {
	p, _ := newPW(t)
	r := httptest.NewRequest("GET", "/", nil)
	if id, err := p.Identity(r); id != nil || err != nil {
		t.Fatal("no credential must be nothing")
	}
	r.SetBasicAuth("ann@example.org", "correct horse battery")
	id, err := p.Identity(r)
	if err != nil || id == nil || id.Email != "ann@example.org" || id.Source != "password" {
		t.Fatalf("%v %v", id, err)
	}
	r.SetBasicAuth("ann@example.org", "wrong wrong wrong")
	if id, err := p.Identity(r); id != nil || err == nil {
		t.Fatal("wrong password accepted")
	}
	r.SetBasicAuth("nobody@example.org", "correct horse battery")
	if _, err := p.Identity(r); err == nil {
		t.Fatal("unknown user accepted")
	}
}

func TestLockout(t *testing.T) {
	p, now := newPW(t)
	for i := 0; i < 5; i++ {
		if err := p.verify("ann@example.org", "nope nope nope", "1.2.3.4"); err != errBadLogin {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	// the right password is refused while locked, from the same address or another one
	if err := p.verify("ann@example.org", "correct horse battery", "9.9.9.9"); err != ErrLocked {
		t.Fatalf("e-mail not locked: %v", err)
	}
	if err := p.verify("other@example.org", "x", "1.2.3.4"); err != ErrLocked {
		t.Fatalf("address not locked: %v", err)
	}
	*now = now.Add(16 * time.Minute)
	if err := p.verify("ann@example.org", "correct horse battery", "1.2.3.4"); err != nil {
		t.Fatalf("still locked: %v", err)
	}
}

func TestLoginForm(t *testing.T) {
	p, _ := newPW(t)
	mux := http.NewServeMux()
	p.Mount(mux)
	get := httptest.NewRecorder()
	mux.ServeHTTP(get, httptest.NewRequest("GET", "/auth/login?next=/x%22%3E%3Cb", nil))
	if get.Code != 200 || strings.Contains(get.Body.String(), `"><b`) || !strings.Contains(get.Body.String(), `value="/x&#34;&gt;&lt;b"`) {
		t.Fatalf("form: %d %s", get.Code, get.Body)
	}
	post := func(email, pw, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/auth/login", strings.NewReader(url.Values{"email": {email}, "password": {pw}, "next": {"/p/x"}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if w := post("ann@example.org", "bad bad bad bad", ""); w.Code != 401 || !strings.Contains(w.Body.String(), "Wrong") {
		t.Fatalf("bad login: %d", w.Code)
	}
	if w := post("ann@example.org", "correct horse battery", "https://evil.example"); w.Code != 403 {
		t.Fatalf("cross-site post: %d", w.Code)
	}
	w := post("ANN@example.org", "correct horse battery", "http://example.com")
	if w.Code != 303 || w.Header().Get("Location") != "/p/x" {
		t.Fatalf("login: %d %v", w.Code, w.Header())
	}
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || c.Name != "cm_session" {
		t.Fatalf("cookie %+v", c)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(c)
	if id, _ := p.Identity(r); id == nil || id.Email != "ann@example.org" {
		t.Fatal("the session cookie does not sign in")
	}
	// a forged or expired cookie is nothing
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.AddCookie(&http.Cookie{Name: "cm_session", Value: c.Value + "x"})
	if id, _ := p.Identity(r2); id != nil {
		t.Fatal("forged cookie accepted")
	}
	p.Now = func() time.Time { return time.Unix(1_700_000_000, 0).Add(13 * time.Hour) }
	if id, _ := p.Identity(r); id != nil {
		t.Fatal("expired session accepted")
	}
	out := httptest.NewRecorder()
	mux.ServeHTTP(out, httptest.NewRequest("GET", "/auth/logout", nil))
	if out.Code != 302 || out.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("logout does not clear the cookie")
	}
}

func TestSecureCookiePrefix(t *testing.T) {
	p, _ := newPW(t)
	p.Secure = true
	if p.cookieName() != "__Host-cm_session" {
		t.Fatal(p.cookieName())
	}
}
