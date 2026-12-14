package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGUIAuth(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	s := &server{token: "tok", host: "127.0.0.1:1"}
	h := s.routes()
	do := func(method, path, host, cookie, hdr string) int {
		r := httptest.NewRequest(method, path, nil)
		r.Host = host
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "cm", Value: cookie})
		}
		if hdr != "" {
			r.Header.Set("X-Requested-With", hdr)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := do("GET", "/api/groups", s.host, "", ""); c != 401 {
		t.Errorf("no cookie: %d", c)
	}
	if c := do("GET", "/api/groups", "evil.com", "tok", ""); c != 403 {
		t.Errorf("bad host: %d", c)
	}
	if c := do("POST", "/api/init?group=x", s.host, "tok", ""); c != 403 {
		t.Errorf("missing header: %d", c)
	}
	if c := do("GET", "/api/commit?group=demo", s.host, "tok", ""); c != 405 {
		t.Errorf("GET commit: %d", c)
	}
	for _, path := range []string{"/api/merge", "/api/branch", "/api/switch", "/api/undo"} {
		if c := do("GET", path+"?group=demo", s.host, "tok", ""); c != 405 {
			t.Errorf("GET %s: %d", path, c)
		}
	}
	if c := do("GET", "/api/groups", s.host, "tok", ""); c != 200 {
		t.Errorf("ok: %d", c)
	}
	if c := do("GET", "/?t=tok", s.host, "", ""); c != 200 {
		t.Errorf("index: %d", c)
	}
}
