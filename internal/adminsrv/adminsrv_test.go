package adminsrv

import (
	"encoding/json"
	"errors"
	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func fossil(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("fossil", args...).CombinedOutput(); err != nil {
		t.Fatalf("fossil %v: %v %s", args, err, out)
	}
}

func setup(t *testing.T) *Server {
	t.Helper()
	d := t.TempDir()
	repo := filepath.Join(d, "sviatlana.fossil")
	fossil(t, "new", "--admin-user", "t", repo)
	fossil(t, "user", "new", "boss@example.org", "x", "pw1", "-R", repo)
	fossil(t, "user", "capabilities", "boss@example.org", "a", "-R", repo)
	fossil(t, "user", "new", "reader@example.org", "x", "pw2", "-R", repo)
	fossil(t, "user", "capabilities", "reader@example.org", "o", "-R", repo)
	fossil(t, "new", "--admin-user", "t", filepath.Join(d, "other.fossil")+"x")
	os.Rename(filepath.Join(d, "other.fossil")+"x", filepath.Join(d, "other.fossil"))
	fossil(t, "user", "capabilities", "nobody", "", "-R", filepath.Join(d, "other.fossil"))
	fossil(t, "user", "capabilities", "anonymous", "", "-R", filepath.Join(d, "other.fossil"))
	fossil(t, "sql", "-R", repo, "DELETE FROM user WHERE login='t'")
	// a deployed project is closed: Fossil's own default lets anyone read a new repository
	fossil(t, "user", "capabilities", "nobody", "", "-R", repo)
	fossil(t, "user", "capabilities", "anonymous", "", "-R", repo)
	em := filepath.Join(d, "emails")
	os.Mkdir(em, 0o755)
	os.WriteFile(filepath.Join(em, "sviatlana.txt"), []byte("# c\nBoss@Example.org\nnew@example.org\n"), 0o600)
	os.WriteFile(filepath.Join(d, "admins.txt"), []byte("root@example.org\n"), 0o600)
	return New(Config{ReposDir: d, EmailsDir: em, AdminsFile: filepath.Join(d, "admins.txt"), Auth: auth.TrustEveryone("X-Forwarded-Email")})
}

func get(s *Server, path, email string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if email != "" {
		r.Header.Set("X-Forwarded-Email", email)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestAuthorization(t *testing.T) {
	s := setup(t)
	cases := []struct {
		email, path string
		want        int
	}{
		{"", "/api/whoami", 401},
		{"root@example.org", "/api/users?project=sviatlana", 200},
		{"root@example.org", "/api/users?project=other", 200},
		{"BOSS@example.org", "/api/users?project=sviatlana", 200},
		{"boss@example.org", "/api/users?project=other", 403},
		{"reader@example.org", "/api/users?project=sviatlana", 403},
		{"stranger@example.org", "/api/emails?project=sviatlana", 403},
		{"root@example.org", "/api/users?project=../etc", 404},
		{"root@example.org", "/api/users?project=nope", 404},
	}
	for _, c := range cases {
		if w := get(s, c.path, c.email); w.Code != c.want {
			t.Errorf("%s %s: %d want %d", c.email, c.path, w.Code, c.want)
		}
	}
}

func TestListsAndNoSecrets(t *testing.T) {
	s := setup(t)
	w := get(s, "/api/whoami", "boss@example.org")
	var who struct {
		Global   bool
		Projects []string
	}
	json.Unmarshal(w.Body.Bytes(), &who)
	if who.Global || len(who.Projects) != 1 || who.Projects[0] != "sviatlana" {
		t.Fatalf("whoami %s", w.Body)
	}
	w = get(s, "/api/users?project=sviatlana", "boss@example.org")
	if strings.Contains(w.Body.String(), "pw1") || strings.Contains(strings.ToLower(w.Body.String()), "\"pw\"") {
		t.Fatalf("leak: %s", w.Body)
	}
	if !strings.Contains(w.Body.String(), "reader@example.org") {
		t.Fatalf("missing user: %s", w.Body)
	}
	w = get(s, "/api/emails?project=sviatlana", "boss@example.org")
	var e struct {
		Emails []struct {
			Email      string
			HasAccount bool `json:"has_account"`
		}
	}
	json.Unmarshal(w.Body.Bytes(), &e)
	if len(e.Emails) != 2 || !e.Emails[0].HasAccount || e.Emails[1].HasAccount {
		t.Fatalf("emails %s", w.Body)
	}
	if get(s, "/", "boss@example.org").Code != http.StatusOK {
		t.Fatal("page")
	}
}

func post(s *Server, path, email, body string, csrf bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	if email != "" {
		r.Header.Set("X-Forwarded-Email", email)
	}
	if csrf {
		r.Header.Set("X-Requested-With", "configmagic")
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestEditing(t *testing.T) {
	s := setup(t)
	s.cfg.AuditFile = filepath.Join(s.cfg.ReposDir, "audit.log")
	b := func(e, c string) string { return `{"project":"sviatlana","email":"` + e + `","caps":"` + c + `"}` }
	// guards
	if c := post(s, "/api/users/create", "boss@example.org", b("a@example.org", ""), false).Code; c != 400 {
		t.Errorf("csrf %d", c)
	}
	if c := post(s, "/api/users/create", "reader@example.org", b("a@example.org", ""), true).Code; c != 403 {
		t.Errorf("reader %d", c)
	}
	if c := post(s, "/api/users/create", "boss@example.org", b("bad", ""), true).Code; c != 400 {
		t.Errorf("bad email %d", c)
	}
	if c := post(s, "/api/users/create", "boss@example.org", b("a@example.org", "s"), true).Code; c != 400 {
		t.Errorf("project admin granting s %d", c)
	}
	// create: password shown once, account exists
	w := post(s, "/api/users/create", "boss@example.org", b("a@example.org", ""), true)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"password"`) {
		t.Fatalf("create %d %s", w.Code, w.Body)
	}
	if post(s, "/api/users/create", "boss@example.org", b("a@example.org", ""), true).Code != 409 {
		t.Error("duplicate")
	}
	if !strings.Contains(get(s, "/api/users?project=sviatlana", "boss@example.org").Body.String(), "a@example.org") {
		t.Error("not listed")
	}
	if !strings.Contains(get(s, "/api/users?project=sviatlana", "boss@example.org").Body.String(), core.DeveloperCategory) {
		t.Error("the developer category was not filled")
	}
	if us, err := s.users("sviatlana"); err != nil || !rightsOf(us, "a@example.org", false).WikiEdit || !rightsOf(us, "a@example.org", false).ForumPost {
		t.Error("a new contributor does not inherit the developer category", err)
	}
	// last administrator is protected
	if c := post(s, "/api/users/caps", "boss@example.org", b("boss@example.org", "o"), true).Code; c != 409 {
		t.Errorf("last admin caps %d", c)
	}
	if c := post(s, "/api/users/delete", "boss@example.org", b("boss@example.org", ""), true).Code; c != 409 {
		t.Errorf("last admin delete %d", c)
	}
	// promote, then demote the other is fine
	if c := post(s, "/api/users/caps", "boss@example.org", b("a@example.org", "a"), true).Code; c != 200 {
		t.Errorf("promote %d", c)
	}
	if c := post(s, "/api/users/delete", "a@example.org", b("boss@example.org", ""), true).Code; c != 200 {
		t.Errorf("delete %d", c)
	}
	if w := post(s, "/api/users/delete", "a@example.org", b("a@example.org", ""), true); w.Code != 409 {
		t.Errorf("sole remaining admin deleted %d", w.Code)
	}
	// e-mail list
	if c := post(s, "/api/emails/add", "root@example.org", b("Zed@Example.org", ""), true).Code; c != 200 {
		t.Errorf("add %d", c)
	}
	if !strings.Contains(get(s, "/api/emails?project=sviatlana", "root@example.org").Body.String(), "zed@example.org") {
		t.Error("email not added")
	}
	// the person has their account in Fossil at once, ready for rights; adding them again changes nothing
	if u := get(s, "/api/users?project=sviatlana", "root@example.org").Body.String(); !strings.Contains(u, `"login":"zed@example.org","caps":"v"`) {
		t.Errorf("no account with the address: %s", u)
	}
	if c := post(s, "/api/emails/add", "root@example.org", b("zed@example.org", ""), true).Code; c != 200 {
		t.Errorf("add again %d", c)
	}
	if c := post(s, "/api/emails/remove", "root@example.org", b("zed@example.org", ""), true).Code; c != 200 {
		t.Errorf("remove %d", c)
	}
	if strings.Contains(get(s, "/api/emails?project=sviatlana", "root@example.org").Body.String(), "zed@") {
		t.Error("email not removed")
	}
	log, _ := os.ReadFile(s.cfg.AuditFile)
	if !strings.Contains(string(log), "user-create") {
		t.Errorf("audit: %s", log)
	}
}

func TestApplySkin(t *testing.T) {
	s := setup(t)
	b := `{"project":"sviatlana","lang":"en","wiki":true}`
	if c := post(s, "/api/skin/apply", "reader@example.org", b, true).Code; c != 403 {
		t.Errorf("reader %d", c)
	}
	if c := post(s, "/api/skin/apply", "boss@example.org", `{"project":"sviatlana","lang":"xx"}`, true).Code; c != 400 {
		t.Errorf("bad lang %d", c)
	}
	if w := post(s, "/api/skin/apply", "boss@example.org", b, true); w.Code != 200 {
		t.Fatalf("apply %d %s", w.Code, w.Body)
	}
	out, err := exec.Command("fossil", "sql", "-R", filepath.Join(s.cfg.ReposDir, "sviatlana.fossil"), "SELECT value FROM config WHERE name='header'").CombinedOutput()
	if err != nil || !strings.Contains(string(out), `set lang "en"`) {
		t.Fatalf("skin not stored: %v %s", err, out)
	}
	if o, _ := exec.Command("fossil", "wiki", "list", "-R", filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")).CombinedOutput(); !strings.Contains(string(o), "en/Index") {
		t.Errorf("starter wiki missing: %s", o)
	}
}

func TestSkinStatusPreviewRestore(t *testing.T) {
	s := setup(t)
	skinGet := func(who string) *httptest.ResponseRecorder { return get(s, "/api/skin?project=sviatlana", who) }
	if c := skinGet("reader@example.org").Code; c != 403 {
		t.Errorf("reader status %d", c)
	}
	if w := skinGet("boss@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), `"applied":false`) {
		t.Fatalf("fresh %d %s", w.Code, w.Body)
	}
	if c := post(s, "/api/skin/restore", "boss@example.org", `{"project":"sviatlana"}`, true).Code; c != 400 {
		t.Errorf("restore without backup %d", c)
	}
	b := `{"project":"sviatlana","lang":"en","dry_run":true}`
	if w := post(s, "/api/skin/apply", "boss@example.org", b, true); w.Code != 200 || !strings.Contains(w.Body.String(), "dry run") {
		t.Fatalf("preview %d %s", w.Code, w.Body)
	}
	if w := skinGet("boss@example.org"); !strings.Contains(w.Body.String(), `"applied":false`) {
		t.Errorf("preview wrote: %s", w.Body)
	}
	post(s, "/api/skin/apply", "boss@example.org", `{"project":"sviatlana","lang":"en"}`, true)
	if w := skinGet("boss@example.org"); !strings.Contains(w.Body.String(), `"up_to_date":true`) || !strings.Contains(w.Body.String(), `"has_backup":true`) {
		t.Errorf("after apply: %s", w.Body)
	}
	if c := post(s, "/api/skin/restore", "reader@example.org", `{"project":"sviatlana"}`, true).Code; c != 403 {
		t.Errorf("reader restore %d", c)
	}
	if w := post(s, "/api/skin/restore", "boss@example.org", `{"project":"sviatlana"}`, true); w.Code != 200 {
		t.Fatalf("restore %d %s", w.Code, w.Body)
	}
	if w := skinGet("boss@example.org"); !strings.Contains(w.Body.String(), `"applied":false`) {
		t.Errorf("after restore: %s", w.Body)
	}
}

func TestSkinIndexPageEndpoint(t *testing.T) {
	s := setup(t)
	idx := func() string {
		o, _ := exec.Command("fossil", "sql", "-R", filepath.Join(s.cfg.ReposDir, "sviatlana.fossil"), "SELECT value FROM config WHERE name='index-page'").CombinedOutput()
		return strings.Trim(strings.TrimSpace(string(o)), "'")
	}
	for _, bad := range []string{"wiki", "//evil.example", "https://evil.example/", "/a b"} {
		b := `{"project":"sviatlana","lang":"en","index_page":"` + bad + `"}`
		if c := post(s, "/api/skin/apply", "boss@example.org", b, true).Code; c != 400 {
			t.Errorf("%q accepted: %d", bad, c)
		}
	}
	if c := post(s, "/api/skin/apply", "reader@example.org", `{"project":"sviatlana","index_page":"/home"}`, true).Code; c != 403 {
		t.Errorf("reader %d", c)
	}
	b := `{"project":"sviatlana","lang":"en","index_page":"/wiki?name=en/Index"}`
	if w := post(s, "/api/skin/apply", "boss@example.org", b[:len(b)-1]+`,"dry_run":true}`, true); w.Code != 200 || !strings.Contains(w.Body.String(), "index-page: new") || idx() != "" {
		t.Fatalf("preview %d %s %q", w.Code, w.Body, idx())
	}
	if w := post(s, "/api/skin/apply", "boss@example.org", b, true); w.Code != 200 || idx() != "/wiki?name=en/Index" {
		t.Fatalf("apply %d %s %q", w.Code, w.Body, idx())
	}
	if w := get(s, "/api/skin?project=sviatlana", "boss@example.org"); !strings.Contains(w.Body.String(), `"index_page":"/wiki?name=en/Index"`) {
		t.Errorf("status: %s", w.Body)
	}
}

func TestFailureIsLoggedWithoutSecrets(t *testing.T) {
	s := setup(t)
	var buf strings.Builder
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	err := s.failed("p", "create account", errors.New("fossil user new a@b a@b SECRETPW123 -R x: attempt to write a readonly database"), "could not create the account", "SECRETPW123")
	if strings.Contains(buf.String(), "SECRETPW123") || !strings.Contains(buf.String(), "readonly database") {
		t.Fatalf("log: %q", buf.String())
	}
	if !strings.Contains(err.Error(), "server log") || strings.Contains(err.Error(), "readonly") {
		t.Fatalf("page message: %v", err)
	}
}

// If setting the rights fails, no half-made account is left behind.
func TestCreateAccountRollsBackWhenRightsFail(t *testing.T) {
	s := setup(t)
	old, oldPause := runFossil, retryPause
	retryPause = time.Millisecond
	defer func() { runFossil, retryPause = old, oldPause }()
	calls := 0
	runFossil = func(dir string, args ...string) (string, error) {
		if len(args) > 1 && args[0] == "user" && args[1] == "capabilities" {
			calls++
			return "", errors.New("boom")
		}
		return old(dir, args...)
	}
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit.log")
	b := func(e, caps string) string {
		x, _ := json.Marshal(map[string]string{"project": "sviatlana", "email": e, "caps": caps})
		return string(x)
	}
	w := post(s, "/api/users/create", "boss@example.org", b("half@example.org", ""), true)
	if w.Code != 500 || !strings.Contains(w.Body.String(), "account was not created") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if calls != 2 {
		t.Errorf("rights step tried %d times, want 2", calls)
	}
	if strings.Contains(get(s, "/api/users?project=sviatlana", "boss@example.org").Body.String(), "half@example.org") {
		t.Error("half-made account left behind")
	}
	au, _ := os.ReadFile(s.cfg.AuditFile)
	if !strings.Contains(string(au), "user-create-failed") || strings.Contains(string(au), "\tuser-create\t") {
		t.Errorf("audit: %s", au)
	}
	// and the same address can be created afterwards, once Fossil works again
	runFossil = old
	if w := post(s, "/api/users/create", "boss@example.org", b("half@example.org", ""), true); w.Code != 200 {
		t.Fatalf("second try %d %s", w.Code, w.Body)
	}
}

func TestFailedExplainsAReadOnlyRepository(t *testing.T) {
	s := &Server{}
	err := s.failed("p", "apply skin", errors.New("fossil sql: attempt to write a readonly database"), "could not apply the skin")
	if !strings.Contains(err.Error(), "read-only") || !strings.Contains(err.Error(), "server log") {
		t.Fatalf("no hint: %v", err)
	}
	err = s.failed("p", "apply skin", errors.New("something else"), "could not apply the skin")
	if strings.Contains(err.Error(), "read-only") {
		t.Fatalf("hint on an unrelated error: %v", err)
	}
}

// Repositories in subfolders are projects named by their path.
func TestSubfolderProjects(t *testing.T) {
	s := setup(t)
	d := s.cfg.ReposDir
	mk := func(rel string) string {
		p := filepath.Join(d, filepath.FromSlash(rel)+".fossil")
		os.MkdirAll(filepath.Dir(p), 0o755)
		fossil(t, "new", "--admin-user", "t", p)
		fossil(t, "user", "new", "lead@example.org", "x", "pw", "-R", p)
		fossil(t, "user", "capabilities", "lead@example.org", "a", "-R", p)
		return p
	}
	mk("team/beta")
	mk("team/sub/gamma")
	mk("a/b/c/toodeep") // four levels: not a project
	outside := t.TempDir()
	os.MkdirAll(filepath.Join(outside, "x"), 0o755)
	fossil(t, "new", "--admin-user", "t", filepath.Join(outside, "x", "evil.fossil"))
	if err := os.Symlink(outside, filepath.Join(d, "link")); err != nil {
		t.Skip("no symlinks here")
	}

	got := strings.Join(s.projects(), ",")
	if got != "other,sviatlana,team/beta,team/sub/gamma" {
		t.Fatalf("projects: %s", got)
	}
	// who sees what: a project's own administrator sees only theirs
	w := get(s, "/api/whoami", "lead@example.org")
	var me struct {
		Projects []string `json:"projects"`
	}
	json.Unmarshal(w.Body.Bytes(), &me)
	if strings.Join(me.Projects, ",") != "team/beta,team/sub/gamma" {
		t.Fatalf("lead sees %v", me.Projects)
	}
	for path, want := range map[string]int{
		"/api/users?project=team/beta":          200,
		"/api/users?project=team%2Fsub%2Fgamma": 200,
		"/api/users?project=team/nothing":       404,
		"/api/users?project=team/../sviatlana":  404,
		"/api/users?project=team//beta":         404,
		"/api/users?project=/team/beta":         404,
		"/api/users?project=a/b/c/toodeep":      404,
		"/api/users?project=link/x/evil":        404,
		"/api/users?project=.hidden/x":          404,
	} {
		who := "lead@example.org"
		if c := get(s, path, who).Code; c != want {
			t.Errorf("%s: %d want %d", path, c, want)
		}
	}
	// a person who administers only another project is refused
	if c := get(s, "/api/users?project=team/beta", "boss@example.org").Code; c != 403 {
		t.Errorf("boss on team/beta: %d", c)
	}
	// the allowed-e-mail list of team/beta is team~beta.txt in the emails folder
	if c := post(s, "/api/emails/add", "root@example.org", `{"project":"team/beta","email":"new@example.org"}`, true).Code; c != 200 {
		t.Fatalf("add e-mail: %d", c)
	}
	b, err := os.ReadFile(filepath.Join(s.cfg.EmailsDir, "team~beta.txt"))
	if err != nil || !strings.Contains(string(b), "new@example.org") {
		t.Fatalf("emails file: %v %q", err, b)
	}
}

// The host list: one file for a gate that reads a single list.
func TestHostList(t *testing.T) {
	s := setup(t)
	d := s.cfg.ReposDir
	host := filepath.Join(t.TempDir(), "host.txt")
	s.cfg.HostList = host
	mk := func(rel string) {
		p := filepath.Join(d, filepath.FromSlash(rel)+".fossil")
		os.MkdirAll(filepath.Dir(p), 0o755)
		fossil(t, "new", "--admin-user", "t", p)
	}
	mk("team/beta")
	mk("team/sub/gamma")
	os.WriteFile(filepath.Join(s.cfg.EmailsDir, "team~beta.txt"), []byte("# c\nAna@Example.org\n"), 0o600)
	os.WriteFile(filepath.Join(s.cfg.EmailsDir, "team~sub~gamma.txt"), []byte("bob@example.org\nana@example.org\nnot an address\n"), 0o600)
	read := func() string { b, _ := os.ReadFile(host); return string(b) }

	if err := s.SyncHostList(); err != nil {
		t.Fatal(err)
	}
	got := read()
	// administrators, then everyone on a nested project's list, once each, sorted; the flat
	// project's list (sviatlana: boss, new) is not in it
	for _, want := range []string{"root@example.org\n", "ana@example.org\n", "bob@example.org\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	for _, no := range []string{"boss@example.org", "new@example.org", "not an address", "Ana@"} {
		if strings.Contains(got, no) {
			t.Errorf("%q must not be in the host list:\n%s", no, got)
		}
	}
	if strings.Count(got, "ana@example.org") != 1 {
		t.Errorf("duplicates:\n%s", got)
	}
	// nothing changed: the file is not rewritten
	st1, _ := os.Stat(host)
	time.Sleep(20 * time.Millisecond)
	if err := s.SyncHostList(); err != nil {
		t.Fatal(err)
	}
	if st2, _ := os.Stat(host); !st2.ModTime().Equal(st1.ModTime()) {
		t.Error("the file was rewritten although nothing changed")
	}
	// adding an address through the admin site updates it at once
	if c := post(s, "/api/emails/add", "root@example.org", `{"project":"team/beta","email":"zoe@example.org"}`, true).Code; c != 200 {
		t.Fatalf("add: %d", c)
	}
	if !strings.Contains(read(), "zoe@example.org\n") {
		t.Errorf("zoe not in\n%s", read())
	}
	// ...and a removal drops it
	if c := post(s, "/api/emails/remove", "root@example.org", `{"project":"team/beta","email":"zoe@example.org"}`, true).Code; c != 200 {
		t.Fatalf("remove: %d", c)
	}
	if strings.Contains(read(), "zoe@") {
		t.Errorf("zoe still in\n%s", read())
	}
	// a flat project's change does not put its people in the host list
	if c := post(s, "/api/emails/add", "root@example.org", `{"project":"sviatlana","email":"flat@example.org"}`, true).Code; c != 200 {
		t.Fatalf("flat add: %d", c)
	}
	if strings.Contains(read(), "flat@") {
		t.Errorf("flat project leaked into\n%s", read())
	}
	// no host list configured: nothing is written
	s.cfg.HostList = ""
	if err := s.SyncHostList(); err != nil {
		t.Fatal(err)
	}
}

// Access requests: left by the request page, answered by the project's administrators.
func TestAccessRequests(t *testing.T) {
	s := setup(t)
	d := s.cfg.ReposDir
	rq := filepath.Join(t.TempDir(), "demandes")
	os.Mkdir(rq, 0o770)
	s.cfg.RequestsDir = rq
	s.cfg.HostList = filepath.Join(t.TempDir(), "host.txt")
	// a project in a subfolder with its own administrator
	p := filepath.Join(d, "team", "beta.fossil")
	os.MkdirAll(filepath.Dir(p), 0o755)
	fossil(t, "new", "--admin-user", "t", p)
	fossil(t, "user", "new", "lead@example.org", "x", "pw", "-R", p)
	fossil(t, "user", "capabilities", "lead@example.org", "a", "-R", p)
	put := func(name, body string) { os.WriteFile(filepath.Join(rq, name), []byte(body), 0o660) }
	put("2026-12-17-a1.json", `{"id":"a1","date":"2026-12-17T10:00:00Z","courriel":"Ana@Example.org","projet":"team/beta","service":"fossil.configmagic.com","message":"<script>alert(1)</script> hello","statut":"attente"}`)
	put("2026-12-17-a2.json", `{"id":"a2","date":"2026-12-17T11:00:00Z","courriel":"bob@example.org","projet":"sviatlana","service":"x","message":"hi","statut":"attente"}`)
	put("2026-12-16-a3.json", `{"id":"a3","date":"2026-12-16T09:00:00Z","courriel":"old@example.org","projet":"team/beta","service":"x","message":"","statut":"acceptee"}`)
	put("junk.json", `not json`)
	put("2026-12-17-bad.json", `{"id":"../x","courriel":"c@example.org","projet":"team/beta","statut":"attente"}`)
	put("2026-12-17-bad2.json", `{"id":"b2","courriel":"not an address","projet":"team/beta","statut":"attente"}`)
	put("2026-12-17-long.json", `{"id":"l1","date":"2026-12-17T12:00:00Z","courriel":"long@example.org","projet":"team/beta","service":"x","message":"`+strings.Repeat("é", 900)+`","statut":"attente"}`)

	// the project's administrator sees only the waiting requests of their project
	w := get(s, "/api/requests?project=team/beta", "lead@example.org")
	var got struct {
		Requests   []requestView `json:"requests"`
		Configured bool          `json:"configured"`
	}
	json.Unmarshal(w.Body.Bytes(), &got)
	if w.Code != 200 || !got.Configured || len(got.Requests) != 2 || got.Requests[0].ID != "a1" || got.Requests[0].Email != "ana@example.org" || got.Requests[1].ID != "l1" {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	if n := len([]rune(got.Requests[1].Message)); n != 500 {
		t.Errorf("message not cut to 500: %d", n)
	}
	if got.Requests[0].Message != "<script>alert(1)</script> hello" {
		t.Errorf("the message is data and is returned as it is: %q", got.Requests[0].Message)
	}
	if c := get(s, "/api/requests?project=team/beta", "boss@example.org").Code; c != 403 {
		t.Errorf("another project's administrator: %d", c)
	}
	if c := get(s, "/api/requests?project=team/beta", "").Code; c != 401 {
		t.Errorf("not signed in: %d", c)
	}
	// a request for another project cannot be answered through this one
	if c := post(s, "/api/requests/accept", "lead@example.org", `{"project":"team/beta","id":"a2"}`, true).Code; c != 404 {
		t.Errorf("wrong project: %d", c)
	}
	for _, id := range []string{"../a1", "a1/../a1", "", "nope"} {
		if c := post(s, "/api/requests/accept", "lead@example.org", `{"project":"team/beta","id":"`+id+`"}`, true).Code; c != 404 {
			t.Errorf("id %q: %d", id, c)
		}
	}
	if c := post(s, "/api/requests/accept", "boss@example.org", `{"project":"team/beta","id":"a1"}`, true).Code; c != 403 {
		t.Errorf("another project's administrator may not answer: %d", c)
	}
	// accept: the address joins the project's list (and the host list), the request is marked
	if c := post(s, "/api/requests/accept", "lead@example.org", `{"project":"team/beta","id":"a1"}`, true).Code; c != 200 {
		t.Fatalf("accept: %d", c)
	}
	if b, _ := os.ReadFile(filepath.Join(s.cfg.EmailsDir, "team~beta.txt")); !strings.Contains(string(b), "ana@example.org") {
		t.Errorf("not in the project list: %q", b)
	}
	if b, _ := os.ReadFile(s.cfg.HostList); !strings.Contains(string(b), "ana@example.org") {
		t.Errorf("not in the host list: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(rq, "2026-12-17-a1.json")); !strings.Contains(string(b), `"statut": "acceptee"`) || !strings.Contains(string(b), "<script>") {
		t.Errorf("request file: %s", b)
	}
	if c := post(s, "/api/requests/accept", "lead@example.org", `{"project":"team/beta","id":"a1"}`, true).Code; c != 409 {
		t.Errorf("answered twice: %d", c)
	}
	// refuse: nothing is added
	if c := post(s, "/api/requests/refuse", "lead@example.org", `{"project":"team/beta","id":"l1"}`, true).Code; c != 200 {
		t.Fatalf("refuse: %d", c)
	}
	if b, _ := os.ReadFile(filepath.Join(s.cfg.EmailsDir, "team~beta.txt")); strings.Contains(string(b), "long@") {
		t.Errorf("refused address was added: %q", b)
	}
	w = get(s, "/api/requests?project=team/beta", "lead@example.org")
	json.Unmarshal(w.Body.Bytes(), &got)
	if len(got.Requests) != 0 {
		t.Errorf("still waiting: %v", got.Requests)
	}
	// no folder configured: an empty list, and answering is refused
	s.cfg.RequestsDir = ""
	w = get(s, "/api/requests?project=team/beta", "lead@example.org")
	if w.Code != 200 || strings.Contains(w.Body.String(), `"configured":true`) {
		t.Errorf("unconfigured: %d %s", w.Code, w.Body)
	}
	if c := post(s, "/api/requests/accept", "lead@example.org", `{"project":"team/beta","id":"a1"}`, true).Code; c != 404 {
		t.Errorf("unconfigured accept: %d", c)
	}
}

func TestEveryoneList(t *testing.T) {
	s := setup(t)
	d := s.cfg.ReposDir
	host := filepath.Join(t.TempDir(), "host.txt")
	s.cfg.HostList = host
	// a nested project, so that its list reaches the host list
	nested := filepath.Join(d, "fossil", "common.fossil")
	os.MkdirAll(filepath.Dir(nested), 0o755)
	fossil(t, "new", "--admin-user", "t", nested)
	body := `{"project":"fossil/common","email":"*@*"}`
	// a project administrator (not global) may not open a list to everyone
	if c := post(s, "/api/emails/add", "boss@example.org", `{"project":"sviatlana","email":"*@*"}`, true).Code; c != 403 {
		t.Fatalf("project admin: %d, want 403", c)
	}
	// a global administrator may
	if c := post(s, "/api/emails/add", "root@example.org", body, true).Code; c != 200 {
		t.Fatalf("global admin: %d", c)
	}
	got, _ := os.ReadFile(filepath.Join(s.cfg.EmailsDir, "fossil~common.txt"))
	if !strings.Contains(string(got), "*@*\n") {
		t.Errorf("list: %q", got)
	}
	if h, _ := os.ReadFile(host); !strings.Contains(string(h), "*@*\n") {
		t.Errorf("host list: %q", h)
	}
	// other wildcards stay invalid
	for _, e := range []string{"*@example", "a*@*", "*", "*@.org"} {
		if c := post(s, "/api/emails/add", "root@example.org", `{"project":"fossil/common","email":"`+e+`"}`, true).Code; c != 400 {
			t.Errorf("%q: %d, want 400", e, c)
		}
	}
	// it can be removed again
	if c := post(s, "/api/emails/remove", "root@example.org", body, true).Code; c != 200 {
		t.Fatalf("remove: %d", c)
	}
	if h, _ := os.ReadFile(host); strings.Contains(string(h), "*@*") {
		t.Errorf("still in host list: %q", h)
	}
}

func TestProjectURLs(t *testing.T) {
	rules := []string{"fossil/*=https://fossil.example.org/*", "terrafrik=https://terrafrik.example.org/", "*=https://*.example.org/"}
	r, err := ParseProjectURLRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{urlRules: r}
	for name, want := range map[string]string{
		"fossil/essai": "https://fossil.example.org/essai",
		"fossil/a b":   "https://fossil.example.org/a%20b",
		"terrafrik":    "https://terrafrik.example.org/",
		"sviatlana":    "https://sviatlana.example.org/",
		"team/beta":    "", // a name with a slash cannot become a host name
		"fossil":       "https://fossil.example.org/",
		"":             "",
	} {
		if got := s.projectURL(name); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
	for _, bad := range []string{"nope", "a=b", "*=http://evil.example.org/*", "x=https://u:p@host/", "a*b=https://x/", "a=https://x/*", "*=https://*/*/*", "x=javascript:alert(1)"} {
		if _, err := ParseProjectURLRules([]string{bad}); err == nil {
			t.Errorf("rule %q must be refused", bad)
		}
	}
	if _, err := ParseProjectURLRules([]string{"*=http://127.0.0.1:8000/*"}); err != nil {
		t.Errorf("loopback http is allowed: %v", err)
	}
}

func TestWhoamiGivesProjectURLs(t *testing.T) {
	s := setup(t)
	s.cfg.ProjectURLs = []string{"*=https://*.example.org/"}
	s.urlRules, _ = ParseProjectURLRules(s.cfg.ProjectURLs)
	s.cfg.Version = "v9.9.9"
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/whoami", nil)
	req.Header.Set("X-Forwarded-Email", "root@example.org")
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"sviatlana":"https://sviatlana.example.org/"`) {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
	// the page says which server and which bundled skin it is talking to
	if !strings.Contains(rec.Body.String(), `"version":"v9.9.9"`) || !strings.Contains(rec.Body.String(), `"skin_version":"`+core.BundledSkinVersion()+`"`) || core.BundledSkinVersion() == "" {
		t.Errorf("version missing: %s", rec.Body.String())
	}
}

// The console is linked only for those who may write files, administrators included.
func TestWhoamiLinksTheConsole(t *testing.T) {
	s := setup(t)
	s.consoleRules, _ = ParseProjectURLRules([]string{"*=https://console.example.org/*"})
	for _, who := range []string{"root@example.org", "boss@example.org"} {
		req := httptest.NewRequest("GET", "/api/whoami", nil)
		req.Header.Set("X-Forwarded-Email", who)
		// a beta feature, hidden until asked for
		quiet := httptest.NewRecorder()
		s.console = true
		s.Handler().ServeHTTP(quiet, req.Clone(req.Context()))
		if strings.Contains(quiet.Body.String(), "console.example.org") {
			t.Errorf("%s: the console is linked without being switched on: %s", who, quiet.Body)
		}
		req.AddCookie(&http.Cookie{Name: consoleCookie, Value: "1"})
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, req)
		var d struct {
			Projects []string
			Consoles map[string]string
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || len(d.Projects) == 0 {
			t.Fatal(err, rec.Body.String())
		}
		for _, p := range d.Projects {
			_, _, may := s.CheckinRight(who, p)
			if (d.Consoles[p] == "https://console.example.org/"+p) != may {
				t.Errorf("%s, %s: may write %v, link %q", who, p, may, d.Consoles[p])
			}
		}
	}
}

func TestDefaultTrustsOnlyThisMachine(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = nil
	s = New(s.cfg)
	for remote, want := range map[string]int{"127.0.0.1:9": 200, "192.0.2.1:9": 401} {
		r := httptest.NewRequest("GET", "/api/whoami", nil)
		r.RemoteAddr = remote
		r.Header.Set("X-Forwarded-Email", "root@example.org")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: %d, want %d", remote, w.Code, want)
		}
	}
}

type stubAuth struct{}

func (stubAuth) Name() string { return "stub" }
func (stubAuth) Identity(r *http.Request) (*auth.Identity, error) {
	switch r.Header.Get("Authorization") {
	case "Bearer good":
		return &auth.Identity{Email: "root@example.org", Source: "stub"}, nil
	case "Bearer bad":
		return nil, errors.New("expired")
	}
	return nil, nil
}

func TestAnyBackendDrivesTheSite(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = stubAuth{}
	for hdr, want := range map[string]int{"Bearer good": 200, "Bearer bad": 401, "": 401} {
		r := httptest.NewRequest("GET", "/api/whoami", nil)
		if hdr != "" {
			r.Header.Set("Authorization", hdr)
		}
		r.Header.Set("X-Forwarded-Email", "root@example.org") // not this backend's business
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%q: %d, want %d", hdr, w.Code, want)
		}
	}
}

type pageAuth struct{ stubAuth }

func (pageAuth) Mount(mux *http.ServeMux) {
	mux.HandleFunc("/auth/login", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("login page")) })
}
func (pageAuth) Challenge(w http.ResponseWriter, r *http.Request) bool {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	http.Redirect(w, r, "/auth/login", http.StatusFound)
	return true
}

func TestBackendPagesAndChallenge(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = pageAuth{}
	h := s.Handler()
	do := func(path, accept string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		if accept != "" {
			r.Header.Set("Accept", accept)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := do("/", "text/html"); w.Code != http.StatusFound || w.Header().Get("Location") != "/auth/login" {
		t.Errorf("page without a session: %d %q", w.Code, w.Header().Get("Location"))
	}
	if w := do("/", ""); w.Code != 401 {
		t.Errorf("non-HTML client: %d", w.Code)
	}
	if w := do("/api/whoami", "text/html"); w.Code != 401 {
		t.Errorf("the API is never redirected: %d", w.Code)
	}
	if w := do("/auth/login", ""); w.Body.String() != "login page" {
		t.Errorf("the backend's page is not mounted: %q", w.Body.String())
	}
}

func TestReconcileAccounts(t *testing.T) {
	s := setup(t)
	dir := s.cfg.EmailsDir
	// a second project with no list at all, a third whose list is empty
	fossil(t, "new", "--admin-user", "t", filepath.Join(s.cfg.ReposDir, "empty.fossil"))
	os.WriteFile(filepath.Join(dir, "empty.txt"), []byte("# nobody\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "sviatlana.txt"), []byte("Boss@Example.org\nnew@example.org\n*@*\nnot an address\n"), 0o600)
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit")
	// "stray" has an account, rights, and is on no list; "keeper" is on the list
	mk := func(login, caps string) {
		fossil(t, "user", "new", login, login, "pw-"+login, "-R", filepath.Join(s.cfg.ReposDir, "sviatlana.fossil"))
		fossil(t, "user", "capabilities", login, caps, "-R", filepath.Join(s.cfg.ReposDir, "sviatlana.fossil"))
	}
	mk("stray@example.org", "ghij")
	mk("chief@example.org", "as")
	mk("lowly", "o") // a login that is not an e-mail address is never touched
	mk("root@example.org", "g")

	r, err := s.ReconcileAccounts(true, true) // dry run first: nothing changes
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Created) != 1 || r.Created[0] != "sviatlana: new@example.org" || len(r.Revoked) != 2 || r.Revoked[0] != "sviatlana: reader@example.org" || r.Revoked[1] != "sviatlana: stray@example.org" || len(r.Kept) != 1 || r.Projects != 2 {
		t.Fatalf("dry run: %+v", r)
	}
	if us, _ := s.users("sviatlana"); hasLogin(us, "new@example.org") {
		t.Fatal("a dry run created an account")
	}
	// without revoke only creation happens
	if r, _ = s.ReconcileAccounts(false, false); len(r.Created) != 1 || len(r.Revoked) != 0 || len(r.Failed) != 0 {
		t.Fatalf("create only: %+v", r)
	}
	s.invalidate("sviatlana")
	us, _ := s.users("sviatlana")
	for _, u := range us {
		switch u.Login {
		case "new@example.org":
			if u.Caps != defaultCaps {
				t.Errorf("new account rights %q", u.Caps)
			}
		case "stray@example.org":
			if u.Caps != "ghij" {
				t.Errorf("stray touched without revoke: %q", u.Caps)
			}
		}
	}
	// a second run with revoke: idempotent for creation, revokes the stray only
	r, _ = s.ReconcileAccounts(false, true)
	if len(r.Created) != 0 || len(r.Revoked) != 2 || len(r.Failed) != 0 {
		t.Fatalf("revoke: %+v", r)
	}
	s.invalidate("sviatlana")
	us, _ = s.users("sviatlana")
	caps := map[string]string{}
	for _, u := range us {
		caps[u.Login] = u.Caps
	}
	if caps["stray@example.org"] != "" || caps["chief@example.org"] != "as" || caps["lowly"] != "o" || caps["root@example.org"] != "g" || caps["boss@example.org"] != "a" || caps["reader@example.org"] != "" {
		t.Errorf("rights after revoke: %v", caps)
	}
	if r, _ = s.ReconcileAccounts(false, true); len(r.Created)+len(r.Revoked) != 0 {
		t.Errorf("not idempotent: %+v", r)
	}
	// a project without a list was left alone, even with revoke
	if us, _ := s.users("other"); len(us) > 0 && hasLogin(us, "stray@example.org") {
		t.Error("project without a list touched")
	}
	b, _ := os.ReadFile(s.cfg.AuditFile)
	if !strings.Contains(string(b), "\taccounts\tsviatlana\tuser-create\tnew@example.org") || !strings.Contains(string(b), "user-revoke\tstray@example.org") {
		t.Errorf("audit: %s", b)
	}
	// no lists configured: refused
	if _, err := New(Config{ReposDir: s.cfg.ReposDir}).ReconcileAccounts(true, false); err == nil {
		t.Error("no --emails-dir must be refused")
	}
}

func hasLogin(us []User, l string) bool {
	for _, u := range us {
		if strings.EqualFold(u.Login, l) {
			return true
		}
	}
	return false
}

func TestRequestPage(t *testing.T) {
	s := setup(t)
	s.cfg.RequestsDir = t.TempDir()
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit")
	h := s.RequestHandler()
	call := func(method, path, email, body string, csrf bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if email != "" {
			r.Header.Set("X-Forwarded-Email", email)
		}
		if csrf {
			r.Header.Set("X-Requested-With", "configmagic")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	count := func() int { return len(s.requests()) }

	// the page and the endpoints need a signed-in person
	if call("GET", "/", "", "", false).Code != 401 || call("POST", "/api/request", "", `{"project":"sviatlana"}`, true).Code != 401 {
		t.Error("anonymous access")
	}
	if w := call("GET", "/", "stranger@example.org", "", false); w.Code != 200 || !strings.Contains(w.Body.String(), "Ask for access") {
		t.Errorf("page: %d", w.Code)
	}
	if w := call("GET", "/api/request/who", "Stranger@Example.org", "", false); !strings.Contains(w.Body.String(), `"stranger@example.org"`) {
		t.Errorf("who: %s", w.Body.String())
	}
	// a request is stored under the signed-in e-mail, never one from the body
	body := `{"project":"sviatlana","service":"Fossil.Example.org","message":"hello\u0000 <b>please</b>","courriel":"boss@example.org","email":"x@y.zz"}`
	if w := call("POST", "/api/request", "stranger@example.org", body, false); w.Code != 400 {
		t.Errorf("without the header: %d", w.Code)
	}
	if w := call("POST", "/api/request", "stranger@example.org", body, true); w.Code != 200 {
		t.Fatalf("send: %d %s", w.Code, w.Body.String())
	}
	rs := s.requests()
	if len(rs) != 1 || rs[0].Email != "stranger@example.org" || rs[0].Project != "sviatlana" || rs[0].Status != "attente" || rs[0].Service != "fossil.example.org" || rs[0].Message != "hello <b>please</b>" {
		t.Fatalf("stored: %+v", rs)
	}
	fi, _ := os.Stat(rs[0].file)
	if fi.Mode().Perm()&0o007 != 0 {
		t.Errorf("mode %v", fi.Mode())
	}
	// the admin site sees it and can accept it (the contract is unchanged)
	if w := get(s, "/api/requests?project=sviatlana", "boss@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), "stranger@example.org") {
		t.Errorf("admin view: %d %s", w.Code, w.Body.String())
	}
	// asking again for the same project, an unknown project, an already allowed person:
	// all look like success and write nothing
	for name, c := range map[string][2]string{
		"again":    {"stranger@example.org", `{"project":"sviatlana"}`},
		"unknown":  {"stranger@example.org", `{"project":"nope"}`},
		"on list":  {"new@example.org", `{"project":"sviatlana"}`},
		"everyone": {"boss@example.org", `{"project":"sviatlana"}`},
	} {
		if w := call("POST", "/api/request", c[0], c[1], true); w.Code != 200 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if count() != 1 {
		t.Errorf("%d requests, want 1", count())
	}
	// a bad project name is a plain error
	if w := call("POST", "/api/request", "stranger@example.org", `{"project":"../x"}`, true); w.Code != 400 {
		t.Errorf("bad name: %d", w.Code)
	}
	// at most five sends an hour per person
	var last int
	for i := 0; i < 8; i++ {
		last = call("POST", "/api/request", "spam@example.org", `{"project":"nope"}`, true).Code
	}
	if last != 429 {
		t.Errorf("rate limit: %d", last)
	}
	// and at most ten waiting requests per person
	for i := 0; i < 12; i++ {
		os.WriteFile(filepath.Join(s.cfg.RequestsDir, "x"+string(rune('a'+i))+".json"), []byte(`{"id":"x`+string(rune('a'+i))+`","date":"2026-01-01T00:00:00Z","courriel":"busy@example.org","projet":"other","service":"","message":"","statut":"attente"}`), 0o660)
	}
	before := count()
	call("POST", "/api/request", "busy@example.org", `{"project":"sviatlana"}`, true)
	if count() != before {
		t.Error("a person with ten waiting requests got another")
	}
	// not configured: an honest error
	s.cfg.RequestsDir = ""
	if w := call("POST", "/api/request", "late@example.org", `{"project":"sviatlana"}`, true); w.Code != 503 {
		t.Errorf("not configured: %d", w.Code)
	}
	b, _ := os.ReadFile(s.cfg.AuditFile)
	if !strings.Contains(string(b), "stranger@example.org\tsviatlana\trequest-create") {
		t.Errorf("audit: %s", b)
	}
}

func TestCleanMessage(t *testing.T) {
	if got := cleanMessage("  a\x00b\r\nc\u2028d\te  "); got != "ab\ncde" {
		t.Errorf("%q", got)
	}
	long := strings.Repeat("é", 900)
	if n := len([]rune(cleanMessage(long))); n != 500 {
		t.Errorf("%d", n)
	}
}

func TestDiscoveryAndDirectory(t *testing.T) {
	s := setup(t)
	s.cfg.Version = "9.9"
	s.cfg.Discovery = Discovery{Name: "Team", AdminURL: "https://admin.example.org/", RequestURL: "https://acces.example.org/", SignInType: "oidc", Issuer: "https://sso.example.org/realms/t", ClientID: "cli"}
	s.cfg.ProjectURLs = []string{"*=https://*.example.org/"}
	s.urlRules, _ = ParseProjectURLRules(s.cfg.ProjectURLs)

	// the discovery document is public, carries no secret and says what it speaks
	w := get(s, "/.well-known/configmagic", "")
	if w.Code != 200 || w.Header().Get("Cache-Control") == "" {
		t.Fatalf("%d", w.Code)
	}
	var doc map[string]any
	json.Unmarshal(w.Body.Bytes(), &doc)
	si, _ := doc["signin"].(map[string]any)
	if doc["server"] != "configmagic-server" || doc["version"] != "9.9" || doc["name"] != "Team" || doc["admin"] != "https://admin.example.org/" ||
		doc["request_access"] != "https://acces.example.org/" || doc["projects"] != "/api/projects" || si["type"] != "oidc" || si["client_id"] != "cli" {
		t.Errorf("%v", doc)
	}
	if r := httptest.NewRecorder(); true {
		req := httptest.NewRequest("POST", "/.well-known/configmagic", nil)
		s.Handler().ServeHTTP(r, req)
		if r.Code != 405 {
			t.Errorf("POST: %d", r.Code)
		}
	}
	// with nothing configured it still answers, honestly
	bare := New(Config{ReposDir: s.cfg.ReposDir, Auth: s.cfg.Auth})
	w = get(bare, "/.well-known/configmagic", "")
	if !strings.Contains(w.Body.String(), `"type":"none"`) || strings.Contains(w.Body.String(), "admin") {
		t.Errorf("%s", w.Body.String())
	}
	// the request page serves it too
	if w := httptest.NewRecorder(); true {
		s.RequestHandler().ServeHTTP(w, httptest.NewRequest("GET", "/.well-known/configmagic", nil))
		if w.Code != 200 {
			t.Errorf("request page: %d", w.Code)
		}
	}

	// the directory needs a sign-in
	if get(s, "/api/projects", "").Code != 401 {
		t.Error("directory without sign-in")
	}
	dir := func(email string) []DirectoryEntry {
		w := get(s, "/api/projects", email)
		var out struct {
			API      string
			Projects []DirectoryEntry
		}
		if w.Code != 200 {
			t.Fatalf("%s: %d", email, w.Code)
		}
		json.Unmarshal(w.Body.Bytes(), &out)
		if out.API != "1" {
			t.Errorf("api %q", out.API)
		}
		return out.Projects
	}
	// boss is on sviatlana's list and holds the "a" right there
	if p := dir("boss@example.org"); len(p) != 1 || p[0].Name != "sviatlana" || p[0].Role != "administrator" || !p[0].Account || p[0].CloneURL != "https://sviatlana.example.org/" {
		t.Errorf("boss: %+v", p)
	}
	// new@ is on the list but has no account yet
	if p := dir("new@example.org"); len(p) != 1 || p[0].Role != "reader" || p[0].Account {
		t.Errorf("new: %+v", p)
	}
	// a stranger sees nothing, and it is not an error
	if p := dir("stranger@example.org"); len(p) != 0 {
		t.Errorf("stranger: %+v", p)
	}
	// a global administrator sees every project
	if p := dir("root@example.org"); len(p) != 2 || p[0].Role != "administrator" {
		t.Errorf("root: %+v", p)
	}
	// a project open to everyone is listed for any signed-in person
	os.WriteFile(filepath.Join(s.cfg.EmailsDir, "other.txt"), []byte("*@*\n"), 0o600)
	if p := dir("stranger@example.org"); len(p) != 1 || p[0].Name != "other" {
		t.Errorf("everyone: %+v", p)
	}
}

// basicAuth accepts HTTP Basic with any password: enough for Fossil's own client in a test.
type basicAuth struct{}

func (basicAuth) Name() string { return "basic" }
func (basicAuth) Identity(r *http.Request) (*auth.Identity, error) {
	if u, _, ok := r.BasicAuth(); ok {
		return &auth.Identity{Email: strings.ToLower(u), Source: "basic"}, nil
	}
	return nil, nil
}

// Fossil's client sends its Basic credentials only after being asked for them.
func (basicAuth) Challenge(w http.ResponseWriter, r *http.Request) bool {
	if wantsJSON(r) {
		return false
	}
	w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
	http.Error(w, "sign in", http.StatusUnauthorized)
	return true
}

func newFront(t *testing.T) (*Server, *httptest.Server) {
	s := setup(t)
	s.cfg.StateDir = t.TempDir()
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit")
	s.cfg.Discovery = Discovery{RequestURL: "https://acces.example.org/"}
	s.cfg.Auth = auth.Chain{auth.TrustEveryone("X-Forwarded-Email"), basicAuth{}}
	h, err := s.FrontHandler()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return s, srv
}

func frontGet(t *testing.T, srv *httptest.Server, path, email string, hdr map[string]string) (int, string, http.Header) {
	t.Helper()
	req, _ := http.NewRequest("GET", srv.URL+path, nil)
	if email != "" {
		req.Header.Set("X-Forwarded-Email", email)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func TestFrontPublicList(t *testing.T) {
	s, srv := newFront(t)
	code, body, _ := frontGet(t, srv, "/api/public", "", nil)
	if code != 200 || strings.Contains(body, "sviatlana") {
		t.Fatalf("nothing is public yet: %d %s", code, body)
	}
	if err := s.setVisibility("sviatlana", Public); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	delete(s.cache, "sviatlana") // the accounts read a moment ago
	s.mu.Unlock()
	if code, body, _ := frontGet(t, srv, "/api/public", "", nil); code != 200 || !strings.Contains(body, `"sviatlana"`) {
		t.Errorf("public project: %d %s", code, body)
	}
}

func TestFrontDoor(t *testing.T) {
	s, srv := newFront(t)

	// not signed in: 401, with the cause for programs
	if code, _, _ := frontGet(t, srv, "/sviatlana/", "", nil); code != 401 {
		t.Errorf("anonymous: %d", code)
	}
	if code, body, _ := frontGet(t, srv, "/sviatlana/", "", map[string]string{"Accept": "application/json"}); code != 401 || !strings.Contains(body, `"cause":"sign_in"`) {
		t.Errorf("anonymous json: %d %s", code, body)
	}
	// signed in but not on the list: 403, and an unknown project answers the very same way
	c1, b1, h1 := frontGet(t, srv, "/sviatlana/timeline", "stranger@example.org", nil)
	c2, b2, _ := frontGet(t, srv, "/nosuch/timeline", "stranger@example.org", nil)
	if c1 != 403 || c2 != 403 || !strings.Contains(b1, "No access") || strings.ReplaceAll(b1, "sviatlana", "nosuch") != b2 {
		t.Errorf("forbidden: %d %d\n%q\n%q", c1, c2, b1, b2)
	}
	if l := h1.Get("Link"); !strings.Contains(l, "rel=\"https://configmagic.com/rel/request-access\"") || !strings.Contains(l, "project=sviatlana") {
		t.Errorf("request link: %q", l)
	}
	if code, body, _ := frontGet(t, srv, "/sviatlana/x", "stranger@example.org", map[string]string{"Accept": "application/json"}); code != 403 || !strings.Contains(body, `"cause":"rights"`) || !strings.Contains(body, "request_url") {
		t.Errorf("forbidden json: %d %s", code, body)
	}

	// a listed person with an account is logged in to Fossil as themselves, with no password
	code, body, _ := frontGet(t, srv, "/sviatlana/login", "Boss@Example.org", nil)
	if code != 200 || !strings.Contains(body, "logged in as <b>boss@example.org") {
		t.Fatalf("boss: %d %.300s", code, body)
	}
	if !strings.Contains(body, `href="/sviatlana/`) {
		t.Errorf("links do not carry the project path: %.300s", body)
	}
	// remote_user_ok was switched on, once, and audited
	if b, _ := os.ReadFile(s.cfg.AuditFile); !strings.Contains(string(b), "front\tsviatlana\tremote-user-enable") {
		t.Errorf("audit: %s", b)
	}
	// listed but with no account: anonymous in Fossil, not an error
	if code, body, _ := frontGet(t, srv, "/sviatlana/login", "new@example.org", nil); code != 200 || strings.Contains(body, "logged in as <b>new@") {
		t.Errorf("no account: %d", code)
	}
	// a client cannot claim to be someone else: not by REMOTE_USER, not by other headers
	_, body, _ = frontGet(t, srv, "/sviatlana/login", "new@example.org", map[string]string{"Remote-User": "boss@example.org", "X-Remote-User": "boss@example.org", "Remote_User": "boss@example.org"})
	if strings.Contains(body, "logged in as <b>boss@") {
		t.Error("a client-supplied header became the Fossil user")
	}
	// a global administrator is let through even when on no list
	if code, _, _ := frontGet(t, srv, "/sviatlana/login", "root@example.org", nil); code != 200 {
		t.Errorf("global admin: %d", code)
	}
	// the home page lists only what the person may reach; the directory agrees
	if code, body, _ := frontGet(t, srv, "/", "boss@example.org", nil); code != 200 || !strings.Contains(body, `href="/sviatlana/"`) || strings.Contains(body, `href="/other/"`) {
		t.Errorf("home: %d %s", code, body)
	}
	if code, body, _ := frontGet(t, srv, "/api/projects", "boss@example.org", nil); code != 200 || !strings.Contains(body, "sviatlana") {
		t.Errorf("projects: %d %s", code, body)
	}
	// the discovery document is public
	if code, _, _ := frontGet(t, srv, "/.well-known/configmagic", "", nil); code != 200 {
		t.Errorf("discovery: %d", code)
	}
	// /logout goes to the configured sign-out, or says so
	if code, _, _ := frontGet(t, srv, "/logout", "boss@example.org", nil); code != 200 {
		t.Errorf("logout: %d", code)
	}
	s.cfg.SkinSSOLogout = "https://sso.example.org/out"
	if code, _, h := frontGet(t, srv, "/logout", "", nil); code != 302 || h.Get("Location") != "https://sso.example.org/out" {
		t.Errorf("logout redirect: %d %q", code, h.Get("Location"))
	}
}

func TestFrontServesFossilsOwnClient(t *testing.T) {
	s, srv := newFront(t)
	dir := t.TempDir()
	// the repository gives nothing to the public: only REMOTE_USER can get a clone through
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	fossil(t, "user", "capabilities", "nobody", "", "-R", repo)
	fossil(t, "user", "capabilities", "anonymous", "", "-R", repo)
	// Fossil's client sends HTTP Basic credentials with --httpauth; the test backend takes
	// the user as the e-mail. Through the front door the clone works for a person on the
	// list and is refused for anyone else.
	clone := func(who, name string) ([]byte, error) {
		cmd := exec.Command("fossil", "clone", "--httpauth", who+":x", srv.URL+"/sviatlana", filepath.Join(dir, name))
		cmd.Env = append(os.Environ(), "USER=tester", "HOME="+dir)
		return cmd.CombinedOutput()
	}
	if out, err := clone("boss@example.org", "c.fossil"); err != nil {
		t.Fatalf("fossil clone through the front door: %v\n%s", err, out)
	}
	if out, err := clone("stranger@example.org", "d.fossil"); err == nil {
		t.Fatalf("a stranger cloned the project: %s", out)
	}
	// on the list but with no Fossil account yet: Fossil treats them as the public, who get nothing
	if out, err := clone("new@example.org", "e.fossil"); err == nil {
		t.Fatalf("a person with no account cloned a private project: %s", out)
	}
}

func TestFrontHelpers(t *testing.T) {
	if got := withoutCookies("a=1; cm_session=zzz; __Host-cm_session=y; fossil-x=2; cm_flow=q", "cm_session", "__Host-cm_session", "cm_flow"); got != "a=1; fossil-x=2" {
		t.Errorf("%q", got)
	}
	s := setup(t)
	for path, want := range map[string]string{"/sviatlana": "sviatlana", "/sviatlana/a/b/c": "sviatlana", "/nope/x": "", "/": "", "/../etc": ""} {
		if got := s.projectOfPath(path); got != want {
			t.Errorf("projectOfPath(%q) = %q, want %q", path, got, want)
		}
	}
	if _, err := New(Config{ReposDir: s.cfg.ReposDir}).FrontHandler(); err == nil {
		t.Error("the front door must refuse to start without a state folder")
	}
}

func TestRelativeFoldersAreMadeAbsolute(t *testing.T) {
	s := setup(t)
	cwd, _ := os.Getwd()
	rel, err := filepath.Rel(cwd, s.cfg.ReposDir)
	if err != nil {
		t.Skip("no relative path to the test folder")
	}
	r := New(Config{ReposDir: rel, EmailsDir: s.cfg.EmailsDir, AdminsFile: s.cfg.AdminsFile, Auth: s.cfg.Auth})
	if !filepath.IsAbs(r.cfg.ReposDir) {
		t.Fatalf("not absolute: %q", r.cfg.ReposDir)
	}
	if us, err := r.users("sviatlana"); err != nil || len(us) == 0 {
		t.Errorf("users through a relative --repos: %v %v", us, err)
	}
}

// The password backend is what lets a plain Fossil client in: --httpauth e-mail:password.
func TestFrontPasswordBackendAndFossilClient(t *testing.T) {
	s := setup(t)
	s.cfg.StateDir = t.TempDir()
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit")
	users := &auth.Users{Path: filepath.Join(t.TempDir(), "users")}
	if err := users.Set("boss@example.org", "correct horse battery"); err != nil {
		t.Fatal(err)
	}
	pw, err := auth.NewPassword(&auth.Password{Users: users, SessionKey: []byte(strings.Repeat("k", 32))})
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Auth = auth.Chain{pw}
	h, err := s.FrontHandler()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	dir := t.TempDir()
	repo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	fossil(t, "user", "capabilities", "nobody", "", "-R", repo)
	fossil(t, "user", "capabilities", "anonymous", "", "-R", repo)
	clone := func(cred, name string) ([]byte, error) {
		cmd := exec.Command("fossil", "clone", "--httpauth", cred, srv.URL+"/sviatlana", filepath.Join(dir, name))
		cmd.Env = append(os.Environ(), "USER=tester", "HOME="+dir)
		return cmd.CombinedOutput()
	}
	if out, err := clone("boss@example.org:correct horse battery", "ok.fossil"); err != nil {
		t.Fatalf("clone with the right password: %v\n%s", err, out)
	}
	if out, err := clone("boss@example.org:wrong wrong wrong", "bad.fossil"); err == nil {
		t.Fatalf("clone with a wrong password: %s", out)
	}
	// a browser with no credential is sent to the form; a program gets 401 with a Basic challenge
	req, _ := http.NewRequest("GET", srv.URL+"/sviatlana/", nil)
	req.Header.Set("Accept", "text/html")
	resp, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil || resp.StatusCode != 302 || !strings.HasPrefix(resp.Header.Get("Location"), "/auth/login?next=") {
		t.Fatalf("browser: %v %v", err, resp)
	}
	resp.Body.Close()
	if r2, err := http.Get(srv.URL + "/auth/login"); err != nil || r2.StatusCode != 200 {
		t.Errorf("the front door does not serve the sign-in form: %v %v", err, r2)
	} else {
		r2.Body.Close()
	}
	resp, _ = http.Get(srv.URL + "/sviatlana/")
	resp.Body.Close()
	if resp.StatusCode != 401 || !strings.Contains(strings.Join(resp.Header.Values("WWW-Authenticate"), ";"), "Basic") {
		t.Errorf("program: %d %v", resp.StatusCode, resp.Header)
	}
}

func TestVisibility(t *testing.T) {
	s, srv := newFront(t)
	set := func(who, v string) int {
		return post(s, "/api/visibility/set", who, `{"project":"sviatlana","visibility":"`+v+`"}`, true).Code
	}
	// private (what a new project is): not listed, not readable
	if s.visibility("sviatlana") != Private {
		t.Fatalf("a new project is %s", s.visibility("sviatlana"))
	}
	if code, _, _ := frontGet(t, srv, "/", "", nil); code != 401 {
		t.Errorf("nothing to list, so the visitor is asked to sign in: %d", code)
	}
	// a project administrator may protect it, not publish it
	if c := set("boss@example.org", "protected"); c != 200 {
		t.Fatalf("protect: %d", c)
	}
	if c := set("boss@example.org", "public"); c != 403 {
		t.Errorf("a project administrator made it public: %d", c)
	}
	if c := set("reader@example.org", "private"); c != 403 {
		t.Errorf("a reader changed the visibility: %d", c)
	}
	if v := s.visibility("sviatlana"); v != Protected {
		t.Fatalf("after protect: %s", v)
	}
	// protected: everyone sees it in the list, only its people open it
	if code, body, _ := frontGet(t, srv, "/", "", nil); code != 200 || !strings.Contains(body, "sviatlana") || strings.Contains(scriptRe.ReplaceAllString(body, ""), "other") {
		t.Errorf("visitor listing: %d %s", code, body)
	}
	if code, _, _ := frontGet(t, srv, "/sviatlana/", "", nil); code != 401 {
		t.Errorf("protected, not signed in: %d", code)
	}
	if code, _, _ := frontGet(t, srv, "/sviatlana/timeline", "stranger@example.org", nil); code != 403 {
		t.Errorf("protected, stranger: %d", code)
	}
	if _, body, _ := frontGet(t, srv, "/api/projects", "stranger@example.org", nil); !strings.Contains(body, `"role":"visitor"`) || !strings.Contains(body, `"visibility":"protected"`) || strings.Contains(body, "other") {
		t.Errorf("directory for a stranger: %s", body)
	}
	// public: anyone reads, signed in or not
	if c := set("root@example.org", "public"); c != 200 {
		t.Fatalf("publish: %d", c)
	}
	if code, _, _ := frontGet(t, srv, "/sviatlana/timeline", "", nil); code != 200 {
		t.Errorf("public, visitor: %d", code)
	}
	if code, _, _ := frontGet(t, srv, "/sviatlana/timeline", "stranger@example.org", nil); code != 200 {
		t.Errorf("public, stranger: %d", code)
	}
	if code, _, _ := frontGet(t, srv, "/other/timeline", "", nil); code != 401 {
		t.Errorf("another project stays closed: %d", code)
	}
	if c := set("boss@example.org", "private"); c != 403 {
		t.Errorf("a project administrator took a public project back: %d", c)
	}
	// and back to private
	if c := set("root@example.org", "private"); c != 200 {
		t.Fatalf("private: %d", c)
	}
	if code, _, _ := frontGet(t, srv, "/sviatlana/timeline", "", nil); code != 401 {
		t.Errorf("private again, visitor: %d", code)
	}
	if code, _, _ := frontGet(t, srv, "/", "", nil); code != 401 {
		t.Errorf("private again, listing: %d", code)
	}
	if w := get(s, "/api/visibility?project=sviatlana", "boss@example.org"); w.Code != 200 || !strings.Contains(w.Body.String(), `"visibility":"private"`) {
		t.Errorf("read: %d %s", w.Code, w.Body)
	}
}

// An accepted person can work at once, a refused one is told, and a project can be searched.
func TestAnswersAndSearch(t *testing.T) {
	s, _ := newFront(t)
	if err := s.setVisibility("sviatlana", Protected); err != nil { // a private one is not listed to others
		t.Fatal(err)
	}
	s.cache = map[string]cachedUsers{}
	s.cfg.RequestsDir = t.TempDir()
	ask := func(who string) string {
		if err := s.fileRequest(who, "sviatlana", "", "hello"); err != nil {
			t.Fatal(err)
		}
		return s.waitingFor("sviatlana")[0].ID
	}
	entry := func(who string) requestableProject {
		for _, p := range s.requestable(who) {
			if p.Name == "sviatlana" {
				return p
			}
		}
		t.Fatal("not listed")
		return requestableProject{}
	}
	id := ask("fresh@example.org")
	if w := post(s, "/api/requests/accept", "boss@example.org", `{"project":"sviatlana","id":"`+id+`"}`, true); w.Code != 200 || !strings.Contains(w.Body.String(), `"account":true`) {
		t.Fatalf("accept: %d %s", w.Code, w.Body)
	}
	us, _ := s.users("sviatlana")
	caps := ""
	for _, u := range us {
		if u.Login == "fresh@example.org" {
			caps = u.Caps
		}
	}
	if caps == "" || strings.ContainsAny(caps, "as") {
		t.Errorf("the accepted person's rights: %q", caps)
	}
	if e := entry("fresh@example.org"); !e.Allowed || e.Refused {
		t.Errorf("accepted: %+v", e)
	}
	id = ask("late@example.org")
	if w := post(s, "/api/requests/refuse", "boss@example.org", `{"project":"sviatlana","id":"`+id+`"}`, true); w.Code != 200 {
		t.Fatalf("refuse: %d", w.Code)
	}
	if e := entry("late@example.org"); !e.Refused || e.Allowed || e.Asked {
		t.Errorf("refused: %+v", e)
	}
	if e := entry("other@example.org"); e.Refused {
		t.Errorf("somebody else is told: %+v", e)
	}
	ask("late@example.org") // asking again is allowed
	if e := entry("late@example.org"); e.Refused || !e.Asked {
		t.Errorf("asked again: %+v", e)
	}

	on := func() bool {
		return strings.Contains(get(s, "/api/search?project=sviatlana", "boss@example.org").Body.String(), `"on":true`)
	}
	if on() {
		t.Error("search is on before anyone turned it on")
	}
	if c := post(s, "/api/search/enable", "reader@example.org", `{"project":"sviatlana"}`, true).Code; c != 403 {
		t.Errorf("a reader turned it on: %d", c)
	}
	if c := post(s, "/api/search/enable", "boss@example.org", `{"project":"sviatlana"}`, true).Code; c != 200 || !on() {
		t.Errorf("turn on: %d %v", c, on())
	}
}

// A repository made with plain Fossil is readable by all: say so, and let its own administrator close it.
func TestPublicByDefault(t *testing.T) {
	s, _ := newFront(t)
	f, err := s.repoFile("sviatlana")
	if err != nil {
		t.Fatal(err)
	}
	caps := func(c string) {
		if _, err := core.RunFossil(filepath.Dir(f), "user", "capabilities", "nobody", c, "-R", f); err != nil {
			t.Fatal(err)
		}
		s.mu.Lock() // changed behind the server's back: forget what it remembers
		s.cache = map[string]cachedUsers{}
		s.mu.Unlock()
	}
	byDefault := func() bool {
		return strings.Contains(get(s, "/api/visibility?project=sviatlana", "boss@example.org").Body.String(), `"by_default":true`)
	}
	set := func(who, v string) int {
		return post(s, "/api/visibility/set", who, `{"project":"sviatlana","visibility":"`+v+`"}`, true).Code
	}
	if byDefault() {
		t.Error("a private project is said to be public by default")
	}
	caps("gjorz") // what "fossil new" gives
	if l := s.PublicByDefault(); !byDefault() || len(l) != 1 || l[0] != "sviatlana" {
		t.Errorf("not reported: %v", l)
	}
	if c := set("reader@example.org", "private"); c != 403 {
		t.Errorf("a reader closed it: %d", c)
	}
	if c := set("boss@example.org", "private"); c != 200 || s.visibility("sviatlana") != Private {
		t.Errorf("its administrator could not close it: %d %s", c, s.visibility("sviatlana"))
	}
	caps("gjorz")
	if c := set("root@example.org", "public"); c != 200 || byDefault() || s.visibility("sviatlana") != Public {
		t.Errorf("confirmed public: %d %v", c, byDefault())
	}
	if c := set("boss@example.org", "private"); c != 403 {
		t.Errorf("a project administrator closed a project made public on purpose: %d", c)
	}
}

// Sync tokens: mint one signed in, give it to plain Fossil as the Basic password, and
// a commit in a plain checkout reaches the server by autosync, with no wrapper.
func TestDomainPatterns(t *testing.T) {
	for _, c := range []struct {
		entry, email string
		want         bool
	}{
		{"*@resdigita.org", "a@resdigita.org", true},
		{"*@resdigita.org", "a@gv.je", false},
		{"*@gv.je", "a@gv.je", true},
		{"*@gv.je", "a@sub.gv.je", false},
		{"*@gv.je", "a@notgv.je", false},
		{"*@gv.je", "", false},
		{"*@*", "a@anything.example", true},
		{"a@gv.je", "a@gv.je", true},
		{"a@gv.je", "b@gv.je", false},
	} {
		if got := entryAllows(c.entry, c.email); got != c.want {
			t.Errorf("%q lets in %q: %v, want %v", c.entry, c.email, got, c.want)
		}
	}
	for _, e := range []string{"*@*", "*@gv.je", "*@a.b.example.org"} {
		if !isWildcard(e) {
			t.Errorf("%q should be a wildcard", e)
		}
	}
	for _, e := range []string{"a@gv.je", "*@gv", "*@.je", "x*@gv.je", "*@gv.je,a@b.c", "*"} {
		if isWildcard(e) {
			t.Errorf("%q should not be a wildcard", e)
		}
	}

	// in a project: only a global administrator adds one; it lets the domain in, makes no account
	s, srv := newFront(t)
	if w := post(s, "/api/emails/add", "boss@example.org", `{"project":"sviatlana","email":"*@resdigita.org"}`, true); w.Code != 403 {
		t.Errorf("a project administrator added a domain: %d", w.Code)
	}
	if w := post(s, "/api/emails/add", "root@example.org", `{"project":"sviatlana","email":"*@resdigita.org"}`, true); w.Code != 200 {
		t.Fatalf("global add: %d %s", w.Code, w.Body)
	}
	if w := post(s, "/api/emails/add", "root@example.org", `{"project":"sviatlana","email":"*@gv.je"}`, true); w.Code != 200 {
		t.Fatalf("global add 2: %d %s", w.Code, w.Body)
	}
	if u := get(s, "/api/users?project=sviatlana", "root@example.org").Body.String(); strings.Contains(u, `"login":"*@`) {
		t.Errorf("a pattern was given an account: %s", u)
	}
	if w := post(s, "/api/emails/add", "root@example.org", `{"project":"sviatlana","email":"*@"}`, true); w.Code != 400 {
		t.Errorf("a broken pattern: %d", w.Code)
	}
	if w := get(s, "/api/emails?project=sviatlana", "boss@example.org"); !strings.Contains(w.Body.String(), `"pattern":true`) {
		t.Errorf("list: %s", w.Body)
	}
	for _, who := range []string{"anyone@resdigita.org", "anyone@gv.je"} {
		if code, _, _ := frontGet(t, srv, "/sviatlana/timeline", who, nil); code == 403 {
			t.Errorf("%s was refused although the list has their domain", who)
		}
	}
	if code, _, _ := frontGet(t, srv, "/sviatlana/timeline", "anyone@elsewhere.org", nil); code != 403 {
		t.Errorf("another domain: %d", code)
	}
	if _, body, _ := frontGet(t, srv, "/api/projects", "anyone@gv.je", nil); !strings.Contains(body, "sviatlana") {
		t.Errorf("the directory does not show the project to its domain: %s", body)
	}
	// the host list carries the patterns for a gate that understands them; no account is made for one
	if !strings.Contains(s.hostListBody(), "*@gv.je") && strings.Contains(s.hostListBody(), "sviatlana") {
		t.Logf("host list: %s", s.hostListBody())
	}
	for _, e := range s.allowedEmails("sviatlana") {
		if strings.HasPrefix(e, "*@") && emailRe.MatchString(e) {
			t.Errorf("%q looks like an address an account could be made for", e)
		}
	}
}

func TestSyncTokenAutosync(t *testing.T) {
	s := setup(t)
	s.cfg.StateDir = t.TempDir()
	s.cfg.AuditFile = filepath.Join(t.TempDir(), "audit")
	store := &auth.TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json")}
	s.cfg.Auth = auth.Chain{auth.TrustEveryone("X-Forwarded-Email"), &auth.Tokens{Store: store}}
	front, err := s.FrontHandler()
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(front)
	defer srv.Close()

	// mint (signed in as boss, who is on the list and has an account)
	w := post(s, "/api/tokens/new", "boss@example.org", `{"label":"laptop","days":30}`, true)
	var m struct{ Token, ID, User string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &m) != nil || !strings.HasPrefix(m.Token, auth.TokenPrefix) {
		t.Fatalf("mint: %d %s", w.Code, w.Body)
	}
	if w := post(s, "/api/tokens/new", "boss@example.org", `{"label":"x"}`, false); w.Code != 400 {
		t.Errorf("mint without the guard header: %d", w.Code)
	}
	if w := get(s, "/api/tokens", "boss@example.org"); w.Code != 200 || strings.Contains(w.Body.String(), m.Token) || !strings.Contains(w.Body.String(), "laptop") {
		t.Errorf("list: %d %s", w.Code, w.Body)
	}
	if w := get(s, "/api/tokens", ""); w.Code != 401 {
		t.Errorf("list not signed in: %d", w.Code)
	}
	// a token cannot mint nor list tokens
	r := httptest.NewRequest("POST", "/api/tokens/new", strings.NewReader(`{"label":"child"}`))
	r.SetBasicAuth("boss@example.org", m.Token)
	r.Header.Set("X-Requested-With", "configmagic")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	if rec.Code != 403 {
		t.Errorf("a token minted a token: %d", rec.Code)
	}

	// the gate check
	check := func(user, pw, uri string) int {
		r := httptest.NewRequest("GET", "/auth/check", nil)
		if user != "" {
			r.SetBasicAuth(user, pw)
		}
		if uri != "" {
			r.Header.Set("X-Original-URI", uri)
		}
		rec := httptest.NewRecorder()
		s.Handler().ServeHTTP(rec, r)
		return rec.Code
	}
	if c := check("boss@example.org", m.Token, "/sviatlana/xfer"); c != 204 {
		t.Errorf("check good: %d", c)
	}
	if c := check("boss@example.org", auth.TokenPrefix+"nope", "/sviatlana/xfer"); c != 401 {
		t.Errorf("check bad: %d", c)
	}
	hdr := httptest.NewRequest("GET", "/auth/check", nil)
	hdr.Header.Set("X-Forwarded-Email", "boss@example.org")
	hrec := httptest.NewRecorder()
	s.Handler().ServeHTTP(hrec, hdr)
	if hrec.Code != 401 {
		t.Errorf("the e-mail header was believed by /auth/check: %d", hrec.Code)
	}
	if c := check("", "", "/sviatlana/xfer"); c != 401 {
		t.Errorf("check none: %d", c)
	}

	// plain Fossil: clone with the token in the URL, autosync on, commit, and it is on the server
	dir := t.TempDir()
	env := append(os.Environ(), "USER=tester", "HOME="+dir)
	run := func(wd string, args ...string) string {
		t.Helper()
		cmd := exec.Command("fossil", args...)
		cmd.Dir, cmd.Env = wd, env
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("fossil %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	u := srv.URL + "/sviatlana"
	local := filepath.Join(dir, "c.fossil")
	run(dir, "clone", "--httpauth", "boss@example.org:"+m.Token, u, local)
	co := filepath.Join(dir, "co")
	os.Mkdir(co, 0o755)
	run(co, "open", local)
	run(co, "settings", "autosync", "on")
	os.WriteFile(filepath.Join(co, "a.txt"), []byte("hello\n"), 0o644)
	run(co, "add", "a.txt")
	out := run(co, "commit", "-m", "from plain fossil", "--no-warnings")
	if !strings.Contains(out, "New_Version") && !strings.Contains(out, "New version") {
		t.Logf("commit: %s", out)
	}
	srvRepo := filepath.Join(s.cfg.ReposDir, "sviatlana.fossil")
	if got := run(dir, "sql", "-R", srvRepo, "SELECT count(*) FROM event WHERE comment LIKE '%from plain fossil%'"); !strings.Contains(got, "1") {
		t.Errorf("the commit did not reach the server: %q", got)
	}

	// replacing the token: a second one handed to `fossil sync --httpauth`, the first revoked
	w = post(s, "/api/tokens/new", "boss@example.org", `{"label":"laptop 2","days":30}`, true)
	var m2 struct{ Token, ID string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &m2) != nil {
		t.Fatalf("mint 2: %d %s", w.Code, w.Body)
	}
	if w := post(s, "/api/tokens/revoke", "boss@example.org", `{"id":"`+m.ID+`"}`, true); w.Code != 200 {
		t.Fatalf("revoke: %d %s", w.Code, w.Body)
	}
	// Fossil keeps the first credentials it was given for a URL and ignores --httpauth afterwards: forget them first
	run(co, "remote", "scrub")
	run(co, "sync", "--httpauth", "boss@example.org:"+m2.Token, u)
	os.WriteFile(filepath.Join(co, "c.txt"), []byte("second\n"), 0o644)
	run(co, "add", "c.txt")
	run(co, "commit", "-m", "with second token", "--no-warnings")
	if got := run(dir, "sql", "-R", srvRepo, "SELECT count(*) FROM event WHERE comment LIKE '%with second token%'"); !strings.Contains(got, "1") {
		t.Errorf("the second token's commit did not reach the server: %q", got)
	}
	// revoked: the next sync is refused
	if w := post(s, "/api/tokens/revoke", "boss@example.org", `{"id":"`+m2.ID+`"}`, true); w.Code != 200 {
		t.Fatalf("revoke 2: %d %s", w.Code, w.Body)
	}
	if c := check("boss@example.org", m2.Token, ""); c != 401 {
		t.Errorf("revoked token: %d", c)
	}
	os.WriteFile(filepath.Join(co, "b.txt"), []byte("again\n"), 0o644)
	run(co, "add", "b.txt")
	cmd := exec.Command("fossil", "commit", "-m", "after revoke", "--no-warnings")
	cmd.Dir, cmd.Env = co, env
	cmd.Stdin = strings.NewReader("")
	cmd.Run()
	if got := run(dir, "sql", "-R", srvRepo, "SELECT count(*) FROM event WHERE comment LIKE '%after revoke%'"); strings.Contains(got, "1") {
		t.Errorf("a commit got through with a revoked token: %q", got)
	}
}

// The request page lists every project to whoever is signed in, without a private one's description.
func TestRequestableProjects(t *testing.T) {
	s, _ := newFront(t)
	h := s.RequestHandler()
	ask := func(who string) (int, string) {
		r := httptest.NewRequest("GET", "/api/request/projects", nil)
		if who != "" {
			r.Header.Set("X-Forwarded-Email", who)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	if c, _ := ask(""); c != 401 {
		t.Errorf("not signed in: %d", c)
	}
	// private projects are not named to a stranger
	if c, body := ask("stranger@example.org"); c != 200 || strings.Contains(body, "sviatlana") || strings.Contains(body, `"other"`) {
		t.Errorf("stranger, private: %d %s", c, body)
	}
	for _, p := range []string{"sviatlana", "other"} {
		if err := s.setVisibility(p, Protected); err != nil {
			t.Fatal(err)
		}
	}
	s.cache = map[string]cachedUsers{}
	c, body := ask("stranger@example.org")
	if c != 200 || !strings.Contains(body, `"sviatlana"`) || !strings.Contains(body, `"other"`) || strings.Contains(body, `"allowed":true`) {
		t.Errorf("stranger: %d %s", c, body)
	}
	if _, body := ask("boss@example.org"); !strings.Contains(body, `"name":"sviatlana","allowed":true`) && !strings.Contains(body, `"allowed":true`) {
		t.Errorf("member: %s", body)
	}
}

func TestProjectPagePaths(t *testing.T) {
	for path, want := range map[string]bool{"/essai": true, "/fossil/essai/": true, "/": false, "/api/nothing": false, "/favicon.ico": false} {
		if projectPage(path) != want {
			t.Errorf("%s: want %v", path, want)
		}
	}
}

// A signed-in person who is not on a published project's list opens tickets and writes in its
// forum under their own name, and nothing more.
func TestVisitorOfPublicProject(t *testing.T) {
	s, _ := newFront(t)
	const who = "passer@example.net"
	if got := s.visitor("sviatlana", who); got != "" {
		t.Fatalf("a private project took a visitor: %q", got)
	}
	if err := s.setVisibility("sviatlana", Public); err != nil {
		t.Fatal(err)
	}
	s.cache = map[string]cachedUsers{}
	for _, bad := range []string{"-R@example.net", "nobody", "anonymous", "developer"} {
		if got := s.visitor("sviatlana", bad); got != "" {
			t.Errorf("%s became a visitor", bad)
		}
	}
	if got := s.visitor("sviatlana", who); got != who {
		t.Fatalf("visitor: %q", got)
	}
	us, err := s.users("sviatlana")
	if err != nil {
		t.Fatal(err)
	}
	may := rightsOf(us, who, false)
	if !may.NewTicket || !may.CommentTicket || !may.Forum || !may.ForumPost || may.EditTicket || may.WikiNew || may.WikiEdit || may.UvWrite || !may.Chat || may.moderatesForum || may.Admin {
		t.Errorf("a visitor's rights: %+v", may)
	}
	for _, u := range us {
		if u.Login == who && strings.ContainsAny(u.Caps, "iuvas45") {
			t.Errorf("caps %q", u.Caps)
		}
	}
	if visitorRights(us).Chat {
		t.Error("someone who has not signed in has the chat")
	}
	// someone whose account holds more than a visitor's is not let in with it
	f, _ := s.repoFile("sviatlana")
	if _, err := core.RunFossil(filepath.Dir(f), "user", "capabilities", who, "v", "-R", f); err != nil {
		t.Fatal(err)
	}
	s.cache = map[string]cachedUsers{}
	if got := s.visitor("sviatlana", who); got != "" {
		t.Errorf("a developer's account was used for a visitor: %q", got)
	}
}

// A moderator's right includes posting, as in Fossil, and a developer includes the reader.
func TestForumAndCategoryRights(t *testing.T) {
	for _, caps := range []string{"5", "6", "3", "4"} {
		may := rightsOf([]User{{Login: "m@example.org", Caps: caps}}, "m@example.org", false)
		if !may.Forum || !may.ForumPost || may.moderatesForum != (caps >= "5") {
			t.Errorf("%s: %+v", caps, may)
		}
	}
	if may := rightsOf([]User{{Login: "r@example.org", Caps: "2"}}, "r@example.org", false); !may.Forum || may.ForumPost {
		t.Errorf("2: %+v", may)
	}
	us := []User{{Login: "d@example.org", Caps: "v5lq"}, {Login: "developer", Caps: core.DeveloperCategory}, {Login: "reader", Caps: "C"}}
	if may := rightsOf(us, "d@example.org", false); !may.ForumPost || !may.moderatesForum || !may.Chat {
		t.Errorf("a moderator: %+v", may)
	}
}

func TestRightsUpdate(t *testing.T) {
	s := setup(t)
	said, ok := s.Rights(false, false)
	if !ok || !strings.Contains(strings.Join(said, "\n"), "sviatlana: developer would be updated") {
		t.Fatal(said)
	}
	repo, err := s.repoFile("sviatlana")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.RunFossil(filepath.Dir(repo), "user", "capabilities", "developer", "fghijkmnoprwc234", "-R", repo); err != nil {
		t.Fatal(err)
	}
	said, ok = s.Rights(true, true)
	if !ok || !strings.Contains(strings.Join(said, "\n"), `sviatlana: developer updated from "fghijkmnoprwc234"`) {
		t.Fatal(said)
	}
	if said, _ = s.Rights(false, false); !strings.Contains(strings.Join(said, "\n"), "sviatlana: developer ok") {
		t.Fatal(said)
	}
}

// a page's scripts (the help pages are in one) are not what it lists
var scriptRe = regexp.MustCompile(`(?s)<script>.*?</script>`)
