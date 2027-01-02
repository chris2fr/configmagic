package adminsrv

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
)

// A real Fossil behind a gate that does what the nginx door does: ask /auth/check, and hand
// Fossil the account it answers.
func TestAccessKeys(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a CGI script")
	}
	s := setup(t)
	store := &auth.TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json")}
	s.cfg.Auth = auth.Chain{auth.TrustEveryone("X-Forwarded-Email"), &auth.Tokens{Store: store}}
	repo, _ := s.repoFile("sviatlana")
	bin, err := core.FossilPath()
	if err != nil {
		t.Skip(err)
	}
	fossil(t, "sql", "-R", repo, "REPLACE INTO config(name,value,mtime) VALUES('remote_user_ok','1',0)")
	script := filepath.Join(t.TempDir(), "repo.cgi")
	if err := os.WriteFile(script, []byte("#!"+bin+"\nrepository: "+repo+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	admin := s.Handler()
	gate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ask := httptest.NewRequest("GET", "/auth/check", nil)
		ask.Header.Set("Authorization", r.Header.Get("Authorization"))
		ask.Header.Set("X-Original-URI", "/sviatlana"+r.URL.Path)
		res := httptest.NewRecorder()
		admin.ServeHTTP(res, ask)
		if res.Code != http.StatusNoContent {
			w.WriteHeader(res.Code)
			return
		}
		r.Header.Del("Authorization")
		(&cgi.Handler{Path: script, Env: []string{"REMOTE_USER=" + res.Header().Get("X-Auth-Request-Email"), "HOME=" + t.TempDir()}}).ServeHTTP(w, r)
	}))
	defer gate.Close()

	call := func(path, body string) (int, map[string]any) {
		r := httptest.NewRequest("GET", path, nil)
		if body != "" {
			r = httptest.NewRequest("POST", path, strings.NewReader(body))
			r.Header.Set("X-Requested-With", "configmagic")
		}
		r.Header.Set("X-Forwarded-Email", "boss@example.org")
		w := httptest.NewRecorder()
		admin.ServeHTTP(w, r)
		out := map[string]any{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	mint := func(write string) string {
		code, out := call("/api/keys/new", `{"project":"sviatlana","write":`+write+`,"hours":1,"label":"essai"}`)
		if code != 200 {
			t.Fatal(code, out)
		}
		return out["key"].(string)
	}
	if code, _ := call("/api/keys/new", `{"project":"sviatlana","hours":1000}`); code != 400 {
		t.Error("a key for more than a week", code)
	}
	read, write := mint("false"), mint("true")

	// the chat is for a key that may write, not for one that only reads
	chat := func(key, method, path, contentType, body string) string {
		r, _ := http.NewRequest(method, gate.URL+path, strings.NewReader(body))
		r.SetBasicAuth("key", key)
		r.Header.Set("Referer", gate.URL+"/chat")
		r.Header.Set("Origin", gate.URL)
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	const form = "--x\r\nContent-Disposition: form-data; name=\"msg\"\r\n\r\nbonjour de la cle\r\n--x--\r\n"
	chat(write, "POST", "/chat-send", "multipart/form-data; boundary=x", form)
	if got := chat(write, "GET", "/chat-poll?name=-5", "", ""); !strings.Contains(got, "bonjour de la cle") {
		t.Error("a writing key has no chat", got)
	}
	if got := chat(read, "GET", "/chat-poll?name=-5", "", ""); strings.Contains(got, "bonjour") {
		t.Error("a read key reads the chat", got)
	}

	// run Fossil as a person holding the key would; report whether the commit reached the server
	try := func(key, name string) (cloned, pushed bool) {
		d := t.TempDir()
		run := func(args ...string) (string, error) {
			c := exec.Command(bin, args...)
			c.Dir = d
			c.Env = append(os.Environ(), "HOME="+d, "USER=essai")
			b, err := c.CombinedOutput()
			return string(b), err
		}
		if out, err := run("clone", "--httpauth", "key:"+key, gate.URL+"/", "c.fossil"); err != nil {
			t.Log(out)
			return false, false
		}
		must := func(args ...string) {
			if out, err := run(args...); err != nil {
				t.Fatal(args, out)
			}
		}
		must("open", "c.fossil")
		if err := os.WriteFile(filepath.Join(d, name), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		must("add", name)
		must("settings", "autosync", "off")
		must("commit", "-m", name, "--user", "essai", "--no-warnings")
		_, _ = run("push", "--httpauth", "key:"+key, gate.URL+"/", "--once")
		got, _ := exec.Command(bin, "timeline", "-n", "20", "-R", repo).CombinedOutput()
		return true, strings.Contains(string(got), name)
	}
	if c, p := try(read, "lu.txt"); !c || p {
		t.Error("read key: cloned", c, "pushed", p)
	}
	if c, p := try(write, "ecrit.txt"); !c || !p {
		t.Error("write key: cloned", c, "pushed", p)
	}

	check := func(key, path string) int {
		r := httptest.NewRequest("GET", "/auth/check", nil)
		r.SetBasicAuth("key", key)
		r.Header.Set("X-Original-URI", path)
		w := httptest.NewRecorder()
		admin.ServeHTTP(w, r)
		// the same key as a bearer token gets the same answer
		r.Header.Set("Authorization", "Bearer "+key)
		bearer := httptest.NewRecorder()
		admin.ServeHTTP(bearer, r)
		if bearer.Code != w.Code {
			t.Error("as a bearer token:", path, bearer.Code, "with Basic:", w.Code)
		}
		return w.Code
	}
	for _, path := range []string{"", "/other/xfer", "/sviatlana/../other/xfer", "/sviatlana/%2e%2e/other"} {
		if code := check(read, path); code != 403 {
			t.Error(path, code)
		}
	}
	// a key is no sign-in: not for the administration site
	asBearer := httptest.NewRequest("GET", "/api/whoami", nil)
	asBearer.Header.Set("Authorization", "Bearer "+read)
	taken := httptest.NewRecorder()
	admin.ServeHTTP(taken, asBearer)
	if taken.Code == 200 {
		t.Error("the administration site took a bearer key", taken.Body.String())
	}
	r := httptest.NewRequest("GET", "/api/whoami", nil)
	r.SetBasicAuth("boss@example.org", read)
	w := httptest.NewRecorder()
	admin.ServeHTTP(w, r)
	if w.Code == 200 {
		t.Error("the administration site took a key", w.Body.String())
	}
	_, out := call("/api/keys?project=sviatlana", "")
	list := out["keys"].([]any)
	if len(list) != 2 || strings.Contains(w.Body.String(), "cmk_") {
		t.Fatal(out)
	}
	for _, k := range list {
		id := k.(map[string]any)["id"].(string)
		if code, o := call("/api/keys/revoke", `{"project":"sviatlana","id":"`+id+`"}`); code != 200 {
			t.Fatal(code, o)
		}
	}
	if code := check(write, "/sviatlana/xfer"); code != 401 {
		t.Error("a revoked key still opens", code)
	}
}

// One key for several projects is a Hub Admin's to make; a refused key says what it opens.
func TestAccessKeyForSeveralProjects(t *testing.T) {
	s := setup(t)
	store := &auth.TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json")}
	s.cfg.Auth = auth.Chain{auth.TrustEveryone("X-Forwarded-Email"), &auth.Tokens{Store: store}}
	s.hub = true
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	body := `{"project":"sviatlana","write":true,"hours":1,"more":["hub","hub"]}`
	if c := post(s, "/api/keys/new", "boss@example.org", body, true).Code; c != 403 {
		t.Fatal("a project's administrator made a key for several:", c)
	}
	if c := post(s, "/api/keys/new", "root@example.org", `{"project":"sviatlana","hours":1,"more":["nope"]}`, true).Code; c != 404 {
		t.Fatal("an unknown project:", c)
	}
	w := post(s, "/api/keys/new", "root@example.org", body, true)
	var made struct{ Key string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &made) != nil || made.Key == "" {
		t.Fatal(w.Code, w.Body)
	}
	for path, project := range map[string]string{"/f/sviatlana/timeline": "sviatlana", "/f/hub/timeline": "hub"} {
		if login, p, code := s.keyLogin(made.Key, path); code != 0 || p != project || login != keyWriter {
			t.Error(path, login, p, code)
		}
	}
	if _, _, code := s.keyLogin(made.Key, "/f/other/timeline"); code != 403 {
		t.Error("a project not named:", code)
	}
	if said := s.keyRefusal(made.Key); !strings.Contains(said, "sviatlana") || !strings.Contains(said, "hub") || !strings.Contains(said, "read and write") {
		t.Error(said)
	}
	if said := s.keyRefusal(auth.KeyPrefix + "nothing"); strings.Contains(said, "sviatlana") || !strings.Contains(said, "unknown") {
		t.Error("an unknown key learns:", said)
	}
	// the front door itself, which serves Fossil, takes the key as a bearer token
	// no work left behind by Fossil after it answers: the test's folders are removed at once
	repo, _ := s.repoFile("sviatlana")
	fossil(t, "sql", "-R", repo, "REPLACE INTO config(name,value,mtime) VALUES('backoffice-disable','1',0)")
	s.cfg.StateDir = t.TempDir()
	front, err := s.FrontHandler()
	if err != nil {
		t.Skip(err)
	}
	open := func(key, path string) int {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		front.ServeHTTP(w, r)
		return w.Code
	}
	if code := open(made.Key, "/f/sviatlana/timeline"); code == 401 || code == 403 {
		t.Error("a bearer key at the front door:", code)
	}
	if code := open(made.Key, "/f/other/timeline"); code != 403 {
		t.Error("a bearer key on a project it does not open:", code)
	}
	if code := open(auth.KeyPrefix+"nothing", "/f/sviatlana/timeline"); code != 401 {
		t.Error("an unknown bearer key:", code)
	}
	// it shows on each project it opens
	if l, err := s.keyStore().List("hub"); err != nil || len(l) != 1 {
		t.Error(l, err)
	}
}
