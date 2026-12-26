package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestLocalhostMode(t *testing.T) {
	dir := t.TempDir()
	h, err := NewHubService("hub", []string{"--localhost", "--localhost-dir", dir}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if h.cfg.PublicURL != "https://localhost:8443" || h.cert == nil || h.listen != "127.0.0.1:8443" {
		t.Fatalf("%q %q", h.cfg.PublicURL, h.listen)
	}
	for _, bad := range [][]string{{"--localhost", "--listen", "0.0.0.0:8443"}, {"--localhost", "--public-url", "https://hub.example.org"}, {"--localhost", "--trusted-proxy", "10.0.0.0/8"}} {
		if _, err := NewHubService("hub", append(bad, "--localhost-dir", dir), nil, nil); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}

	l := h.local
	mux := http.NewServeMux()
	l.Mount(mux)
	ask := func(method, target, origin string, form url.Values, cookies []*http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://localhost:8443"+target, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", origin)
		for _, c := range cookies {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	admin := url.Values{"email": {localAdmin}, "next": {"//evil.example"}}
	if w := ask("POST", "/auth/login", l.origin, admin, nil); w.Code != 403 || len(w.Result().Cookies()) != 0 {
		t.Fatalf("without the link: %d", w.Code)
	}
	keyed := ask("GET", "/auth/login?key="+string(l.key), "", nil, nil).Result().Cookies()
	if len(keyed) != 1 {
		t.Fatal("the link gave nothing")
	}
	if w := ask("POST", "/auth/login", "https://evil.example", admin, keyed); len(w.Result().Cookies()) != 0 {
		t.Error("signed in from another site")
	}
	w := ask("POST", "/auth/login", l.origin, admin, keyed)
	if w.Code != 303 || w.Header().Get("Location") != "/hub/" {
		t.Fatalf("sign-in: %d %q", w.Code, w.Header().Get("Location"))
	}
	signed := w.Result().Cookies()[0]
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(signed)
	if id, _ := l.Identity(r); id == nil || id.Email != localAdmin {
		t.Fatalf("identity: %v", id)
	}
	forged := *signed
	forged.Value = "eEB5Lm9yZw." + strings.SplitN(signed.Value, ".", 2)[1]
	r = httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&forged)
	if id, _ := l.Identity(r); id != nil {
		t.Errorf("forged cookie: %v", id)
	}

	guard := localOnly("8443", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for _, c := range []struct {
		from, host string
		code       int
	}{{"127.0.0.1:5", "localhost:8443", 200}, {"192.0.2.1:5", "localhost:8443", 403}, {"127.0.0.1:5", "rebound.example:8443", 421}, {"127.0.0.1:5", "127.0.0.1:8443", 302}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr, r.Host = c.from, c.host
		w := httptest.NewRecorder()
		guard.ServeHTTP(w, r)
		if w.Code != c.code {
			t.Errorf("%s %s: %d", c.from, c.host, w.Code)
		}
	}
}
