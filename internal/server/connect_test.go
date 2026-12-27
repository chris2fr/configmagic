package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/core"
)

// The app connects in one click: the browser (signed in) presses Allow, the app gets a token of
// its own, clones and syncs with it, and signing out ends it.
func TestAppConnect(t *testing.T) {
	bin, err := exec.LookPath("fossil")
	if err != nil {
		t.Skip("no fossil")
	}
	dir, err := os.MkdirTemp("", "connect")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	repos, state := filepath.Join(dir, "repos"), filepath.Join(dir, "state")
	for _, d := range []string{repos, state} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", dir)
	t.Setenv("FOSSIL_HOME", dir)
	t.Setenv("CONFIGMAGIC_HOME", filepath.Join(dir, "app"))
	repo := filepath.Join(repos, "essai.fossil")
	if out, err := exec.Command(bin, "new", "--admin-user", "boss@example.org", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	for _, u := range []string{"nobody", "anonymous"} {
		if out, err := exec.Command(bin, "user", "capabilities", u, "", "-R", repo).CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	admins, conf := filepath.Join(dir, "admins.txt"), filepath.Join(dir, "hub.json")
	_ = os.WriteFile(admins, []byte("boss@example.org\n"), 0o600)
	_ = os.WriteFile(conf, []byte(`{"auth":[{"type":"header","header":"X-Forwarded-Email","trusted_proxies":["127.0.0.1"]},{"type":"token","tokens_file":"`+filepath.ToSlash(filepath.Join(state, "tokens.json"))+`"}]}`), 0o600)

	var handler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	defer ts.Close()
	h, err := NewHubService("hub", []string{"--config", conf, "--repos", repos, "--admins", admins, "--state-dir", state, "--public-url", ts.URL}, io.Discard, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if handler, err = adminsrv.New(h.cfg).HubHandler(nil); err != nil {
		t.Fatal(err)
	}

	// the browser, signed in through the single sign-on
	browse := func(method, address, body string) (int, string, http.Header) {
		r, _ := http.NewRequest(method, address, strings.NewReader(body))
		r.Header.Set("X-Forwarded-Email", "boss@example.org")
		r.Header.Set("X-Requested-With", "configmagic")
		r.Header.Set("Accept", "text/html")
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			return 0, err.Error(), nil
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b), resp.Header
	}
	var code string
	done := make(chan struct{})
	old := core.OpenSignInWindow
	defer func() { core.OpenSignInWindow = old }()
	core.OpenSignInWindow = func(page string) {
		go func() {
			defer close(done)
			status, body, head := browse("GET", page, "")
			m := regexp.MustCompile(`var d=(\{[^}]*\})`).FindStringSubmatch(body)
			if status != 200 || m == nil || head.Get("X-Frame-Options") != "DENY" {
				t.Errorf("connect page: %d %.400s", status, body)
				return
			}
			var d struct {
				Port  int
				State string
			}
			_ = json.Unmarshal([]byte(m[1]), &d)
			status, body, _ = browse("POST", ts.URL+"/admin/api/connect/allow", m[1])
			var a struct{ Code string }
			_ = json.Unmarshal([]byte(body), &a)
			if status != 200 || a.Code == "" {
				t.Errorf("allow: %d %s", status, body)
				return
			}
			code = a.Code
			back, _ := url.Parse(page)
			status, body, _ = browse("GET", "http://127.0.0.1:"+back.Query().Get("port")+"/callback?code="+a.Code+"&state="+d.State, "")
			if status != 200 || !strings.Contains(body, "is connected") || !strings.Contains(body, "close this window") || !strings.Contains(body, `href="configmagic://connect?server=`) {
				t.Errorf("callback: %d %s", status, body)
			}
		}()
	}
	// this machine has a browser, whatever the test runs on
	for _, v := range []string{"SSH_CONNECTION", "CODESPACES", "REMOTE_CONTAINERS"} {
		t.Setenv(v, "")
	}
	t.Setenv("DISPLAY", ":0")
	v, err := core.StartLogin(ts.URL, "https://unused.example.org", "unused", "", "")
	if err != nil || !v.OneClick {
		t.Fatalf("start: %+v %v", v, err)
	}
	<-done
	for i := 0; i < 100 && core.LoginProgress().Active; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if p := core.LoginProgress(); !p.Done {
		t.Fatalf("sign-in: %+v", p)
	}

	// the code worked once; without the app's secret it is worth nothing
	if status, body, _ := browse("POST", ts.URL+"/admin/api/connect/token", `{"code":"`+code+`","verifier":"`+strings.Repeat("a", 43)+`"}`); status != 403 {
		t.Errorf("second use: %d %s", status, body)
	}
	// an app told to sign in at /auth/connect asks for its token beside it
	if status, _, _ := browse("POST", ts.URL+"/auth/api/connect/token", `{"code":"spent","verifier":"`+strings.Repeat("a", 43)+`"}`); status != 403 {
		t.Errorf("token beside /auth/connect: %d", status)
	}

	host, _ := url.Parse(ts.URL)
	raw, err := core.AdminOpAt(ts.URL+"/admin", "whoami", nil)
	if err != nil || !strings.Contains(string(raw), "boss@example.org") {
		t.Errorf("admin api with the app's token: %v %s", err, raw)
	}
	// its administrator changes the project's name and description on the server
	if _, err := core.AdminOpAt(ts.URL+"/admin", "details-set", map[string]string{"project": "essai", "name": "Essai d'été", "description": "Deux\nlignes"}); err != nil {
		t.Errorf("details: %v", err)
	}
	if raw, err := core.AdminOpAt(ts.URL+"/admin", "details", map[string]string{"project": "essai"}); err != nil || !strings.Contains(string(raw), "d'été") || !strings.Contains(string(raw), `Deux\nlignes`) {
		t.Errorf("details read back: %v %s", err, raw)
	}
	work := filepath.Join(dir, "work")
	if _, err := core.CloneGroup("essai", ts.URL+"/f/essai", work); err != nil {
		t.Fatalf("clone: %v", err)
	}
	if out, err := core.SetAutosync(work, true); err != nil {
		t.Errorf("auto-sync: %v %s", err, out)
	}
	tok, _, err := core.TokenFor(t.Context(), host.Host)
	if err != nil {
		t.Fatal(err)
	}
	// a token cannot connect another app
	r, _ := http.NewRequest("POST", ts.URL+"/admin/api/connect/allow", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer "+tok)
	r.Header.Set("X-Requested-With", "configmagic")
	if resp, err := http.DefaultClient.Do(r); err != nil || resp.StatusCode != 401 {
		t.Errorf("token allowing an app: %v %v", resp.Status, err)
	}
	if err := core.SSOLogout(host.Host); err != nil {
		t.Fatal(err)
	}
	r, _ = http.NewRequest("GET", ts.URL+"/admin/api/whoami", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	if resp, err := http.DefaultClient.Do(r); err != nil || resp.StatusCode != 401 {
		t.Errorf("token after signing out: %v %v", resp.Status, err)
	}
}
