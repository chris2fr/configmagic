package guiserver

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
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
	for _, path := range []string{"/api/merge", "/api/branch", "/api/switch", "/api/undo", "/api/adopt", "/api/fossilui"} {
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
	if c := post("/api/prefs?opener=" + fake + "%20--new"); c != 200 {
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

func session(t *testing.T, r *Running) *http.Client {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	resp, err := c.Get(r.URL)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("open page: %v %v", resp, err)
	}
	resp.Body.Close()
	return c
}

func call(t *testing.T, c *http.Client, r *Running, method, path string) {
	t.Helper()
	req, _ := http.NewRequest(method, "http://127.0.0.1:"+strconv.Itoa(r.Port)+path, nil)
	req.Header.Set("X-Requested-With", "configmagic")
	resp, err := c.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%s %s: %v %v", method, path, resp, err)
	}
	resp.Body.Close()
}

func stopped(r *Running, within time.Duration) bool {
	select {
	case <-r.Done():
		return true
	case <-time.After(within):
		return false
	}
}

func TestAutoStopWhenPageNeverOpens(t *testing.T) {
	r, err := StartWith(Options{AutoStop: true, IdleTimeout: 300 * time.Millisecond, Grace: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	if !stopped(r, 3*time.Second) {
		t.Fatal("server kept running with no page")
	}
}

func TestAutoStopAfterPageClosed(t *testing.T) {
	r, _ := StartWith(Options{AutoStop: true, IdleTimeout: time.Minute, Grace: 200 * time.Millisecond})
	defer r.Stop()
	c := session(t, r)
	call(t, c, r, "GET", "/api/ping")
	if stopped(r, 400*time.Millisecond) {
		t.Fatal("stopped while the page was open")
	}
	call(t, c, r, "POST", "/api/bye")
	if !stopped(r, 3*time.Second) {
		t.Fatal("still running after the page closed")
	}
}

func TestReloadDoesNotStop(t *testing.T) {
	r, _ := StartWith(Options{AutoStop: true, IdleTimeout: time.Minute, Grace: 400 * time.Millisecond})
	defer r.Stop()
	c := session(t, r)
	call(t, c, r, "GET", "/api/ping")
	call(t, c, r, "POST", "/api/bye") // old page unloads...
	time.Sleep(100 * time.Millisecond)
	call(t, c, r, "GET", "/api/ping") // ...the reloaded page is back in time
	if stopped(r, 1200*time.Millisecond) {
		t.Fatal("a reload stopped the server")
	}
}

func TestPortFallback(t *testing.T) {
	a, err := StartWith(Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Stop()
	if _, err := StartWith(Options{Port: a.Port}); err == nil {
		t.Error("taken port accepted without fallback")
	}
	b, err := StartWith(Options{Port: a.Port, FallbackToFree: true})
	if err != nil {
		t.Fatalf("fallback: %v", err)
	}
	defer b.Stop()
	if b.Port == a.Port || b.Port == 0 {
		t.Errorf("fallback port %d (taken: %d)", b.Port, a.Port)
	}
}

func TestStandaloneIgnoresBye(t *testing.T) {
	r, _ := Start(0)
	defer r.Stop()
	c := session(t, r)
	call(t, c, r, "POST", "/api/bye")
	if stopped(r, 600*time.Millisecond) {
		t.Fatal("configmagic gui must keep running")
	}
}

func TestGUISkin(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("USER", "tester")
	dir := filepath.Join(t.TempDir(), "g")
	if _, err := core.InitGroup("demo", dir); err != nil {
		t.Skip("fossil unavailable: ", err)
	}
	s := &server{token: "tok", host: "127.0.0.1:1"}
	h := s.routes()
	do := func(method, path string, hdr bool) (int, string) {
		r := httptest.NewRequest(method, path, nil)
		r.Host = s.host
		r.AddCookie(&http.Cookie{Name: "cm", Value: "tok"})
		if hdr {
			r.Header.Set("X-Requested-With", "configmagic")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	// a new project comes with the skin, and no index page chosen
	if c, b := do("GET", "/api/skin?group=demo", false); c != 200 || !strings.Contains(b, `"applied":true`) {
		t.Fatalf("status %d %s", c, b)
	}
	if c, _ := do("GET", "/api/skinapply?group=demo", false); c != 405 {
		t.Errorf("GET apply %d", c)
	}
	if c, b := do("POST", "/api/skinapply?group=demo&lang=en&wiki=1&dry=1", true); c != 200 || !strings.Contains(b, "dry run") {
		t.Fatalf("preview %d %s", c, b)
	}
	if _, b := do("GET", "/api/skin?group=demo", false); !strings.Contains(b, `"index_page":""`) {
		t.Errorf("preview wrote: %s", b)
	}
	if c, b := do("POST", "/api/skinapply?group=demo&lang=en&index_page=/wiki%3Fname%3Den/Index", true); c != 200 || !strings.Contains(b, "skin applied") {
		t.Fatalf("apply %d %s", c, b)
	}
	if _, b := do("GET", "/api/skin?group=demo", false); !strings.Contains(b, `"up_to_date":true`) || !strings.Contains(b, `"index_page":"/wiki?name=en/Index"`) {
		t.Errorf("after apply: %s", b)
	}
	if c, b := do("POST", "/api/skinrestore?group=demo", true); c != 200 || !strings.Contains(b, "restored") {
		t.Fatalf("restore %d %s", c, b)
	}
	if c, _ := do("POST", "/api/skinapply?group=demo&index_page=//evil.example", true); c == 200 {
		t.Error("bad index page accepted")
	}
}

// In an editor's frame there is no cookie, and a proxy may keep its own name in Host: the
// token sent by the page is enough there, and only there.
func TestEmbed(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	for _, embed := range []bool{true, false} {
		r, err := StartWith(Options{Embed: embed})
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(r.URL)
		if err != nil {
			t.Fatal(err)
		}
		token := u.Query().Get("t")
		get := func(path, host, header string) int {
			req, _ := http.NewRequest("GET", "http://"+u.Host+path, nil)
			if host != "" {
				req.Host = host
			}
			if header != "" {
				req.Header.Set("X-CM-Token", header)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			return res.StatusCode
		}
		want := map[bool]int{true: 200, false: 401}[embed]
		if got := get("/api/groups", "", token); got != want {
			t.Errorf("embed=%v header: %d", embed, got)
		}
		if got := get("/api/groups", "", "wrong"); got != 401 && got != 403 {
			t.Errorf("embed=%v wrong token: %d", embed, got)
		}
		if got := get("/api/groups", "editor.example", token); (got == 200) != embed {
			t.Errorf("embed=%v proxied: %d", embed, got)
		}
		if got := get("/?t="+token, "editor.example", ""); (got == 200) != embed {
			t.Errorf("embed=%v proxied page: %d", embed, got)
		}
		if got := get("/", "editor.example", ""); got == 200 {
			t.Errorf("embed=%v page without token: %d", embed, got)
		}
		r.Stop()
	}
}
