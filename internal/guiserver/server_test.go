package guiserver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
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
	for _, path := range []string{"/api/merge", "/api/branch", "/api/switch", "/api/undo", "/api/adopt"} {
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

func TestGUIOpenFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("CONFIGMAGIC_HOME", home)
	t.Setenv("USER", "tester")
	dir := filepath.Join(t.TempDir(), "g")
	if _, err := core.InitGroup("demo", dir); err != nil {
		t.Skip("fossil unavailable: ", err)
	}
	log := filepath.Join(t.TempDir(), "log")
	fake := filepath.Join(t.TempDir(), "fm.sh")
	os.WriteFile(fake, []byte("#!/bin/sh\necho \"$@\" > "+log+"\n"), 0o755)
	s := &server{token: "tok", host: "127.0.0.1:1"}
	h := s.routes()
	post := func(path string) int {
		r := httptest.NewRequest("POST", path, nil)
		r.Host = s.host
		r.AddCookie(&http.Cookie{Name: "cm", Value: "tok"})
		r.Header.Set("X-Requested-With", "configmagic")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := post("/api/opener?value=" + fake + "%20--new"); c != 200 {
		t.Fatalf("set opener: %d", c)
	}
	if c := post("/api/openfolder?group=demo"); c != 200 {
		t.Fatalf("open: %d", c)
	}
	for i := 0; i < 50; i++ {
		if b, _ := os.ReadFile(log); len(b) > 0 {
			if got := strings.TrimSpace(string(b)); got != "--new "+dir {
				t.Fatalf("got %q", got)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("opener never ran")
}

func TestStartServesAndStops(t *testing.T) {
	r, err := Start(0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.URL, "http://127.0.0.1:") || !strings.Contains(r.URL, "/?t=") {
		t.Fatalf("url: %s", r.URL)
	}
	resp, err := http.Get(r.URL)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("get: %v %v", resp, err)
	}
	resp.Body.Close()
	bad, _ := http.Get(strings.Split(r.URL, "?")[0]) // no token
	if bad.StatusCode != 401 {
		t.Errorf("no token: %d", bad.StatusCode)
	}
	bad.Body.Close()
	r.Stop()
	if _, err := http.Get(r.URL); err == nil {
		t.Error("still serving after Stop")
	}
}
