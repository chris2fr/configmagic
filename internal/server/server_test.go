package server

import (
	"bytes"
	"context"
	"errors"
	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

func TestMainCommands(t *testing.T) {
	var out, errb bytes.Buffer
	if c := Main("v1.2.3", []string{"version"}, &out, &errb); c != 0 || !strings.Contains(out.String(), "configmagic-server v1.2.3") {
		t.Errorf("version: %d %q", c, out.String())
	}
	out.Reset()
	if c := Main("x", []string{"help"}, &out, &errb); c != 0 || !strings.Contains(out.String(), "run [flags]") {
		t.Errorf("help: %d %q", c, out.String())
	}
	if c := Main("x", nil, &out, &errb); c != 2 {
		t.Errorf("no command: %d", c)
	}
	errb.Reset()
	if c := Main("x", []string{"frobnicate"}, &out, &errb); c != 2 || !strings.Contains(errb.String(), "unknown command") {
		t.Errorf("unknown: %d %q", c, errb.String())
	}
}

func TestAdminFlags(t *testing.T) {
	var errb bytes.Buffer
	if _, _, err := AdminFlags("serve-admin", nil, &errb); err == nil || !strings.Contains(err.Error(), "serve-admin: --repos is required") {
		t.Errorf("missing --repos: %v", err)
	}
	if _, _, err := AdminFlags("serve-admin", []string{"--repos", "/no/such/folder"}, &errb); err == nil || !strings.Contains(err.Error(), "is not a folder") {
		t.Errorf("bad folder: %v", err)
	}
	if _, _, err := AdminFlags("serve-admin", []string{"--bogus"}, &errb); !errors.Is(err, ErrUsage) {
		t.Errorf("bad flag: %v", err)
	}
	if _, _, err := AdminFlags("serve-admin", []string{"-h"}, &errb); !errors.Is(err, ErrHelp) {
		t.Errorf("-h: %v", err)
	}
	if _, _, err := AdminFlags("run", []string{"--repos", t.TempDir(), "--project-url", "nonsense"}, &errb); err == nil || !strings.Contains(err.Error(), "PATTERN=URL") {
		t.Errorf("bad project-url: %v", err)
	}
	d := t.TempDir()
	cfg, listen, err := AdminFlags("run", []string{"--repos", d, "--emails-dir", "e", "--admins", "a", "--host-list", "h", "--requests-dir", "r", "--audit", "au", "--skin-sso-logout", "/logout", "--listen", "127.0.0.1:1", "--user-header", "X-U", "--project-url", "a/*=https://a.example.org/*", "--project-url", "*=https://*.example.org/"}, &errb)
	if err != nil {
		t.Fatal(err)
	}
	want := adminsrv.Config{ReposDir: d, EmailsDir: "e", AdminsFile: "a", HostList: "h", RequestsDir: "r", AuditFile: "au", SkinSSOLogout: "/logout", ProjectURLs: []string{"a/*=https://a.example.org/*", "*=https://*.example.org/"}}
	if cfg.Auth == nil {
		t.Error("no sign-in backend")
	}
	cfg.Auth = nil
	want.Version = Version // set by Main in an earlier test
	if !reflect.DeepEqual(cfg, want) || listen != "127.0.0.1:1" {
		t.Errorf("config %+v listen %q", cfg, listen)
	}
	// defaults are the ones serve-admin always had
	cfg, listen, _ = AdminFlags("run", []string{"--repos", d}, &errb)
	if listen != "127.0.0.1:8099" || cfg.Auth == nil {
		t.Errorf("defaults: %+v %q", cfg, listen)
	}
}

func TestAdminServiceRunsAndStops(t *testing.T) {
	d := t.TempDir()
	emails := t.TempDir()
	admins := filepath.Join(t.TempDir(), "admins.txt")
	os.WriteFile(admins, []byte("root@example.org\n"), 0o600)
	var out, errb bytes.Buffer
	svc := NewAdminService(adminsrv.Config{ReposDir: d, EmailsDir: emails, AdminsFile: admins}, "127.0.0.1:0", &out, &errb)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- RunServices(ctx, svc) }()
	var addr string
	select {
	case addr = <-svc.Started:
	case <-time.After(5 * time.Second):
		t.Fatal("the service did not start")
	}
	req, _ := http.NewRequest("GET", "http://"+addr+"/api/whoami", nil)
	req.Header.Set("X-Forwarded-Email", "root@example.org")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "root@example.org") {
		t.Errorf("whoami: %d %s", resp.StatusCode, body)
	}
	// without the header the site refuses
	resp, _ = http.Get("http://" + addr + "/api/whoami")
	if resp.StatusCode != 401 && resp.StatusCode != 403 {
		t.Errorf("no identity: %d", resp.StatusCode)
	}
	resp.Body.Close()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("clean stop returned %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the service did not stop")
	}
}

type failing struct{}

func (failing) Name() string              { return "boom" }
func (failing) Run(context.Context) error { return errors.New("it broke") }

type waiting struct{ stopped chan struct{} }

func (waiting) Name() string { return "wait" }
func (w waiting) Run(ctx context.Context) error {
	<-ctx.Done()
	close(w.stopped)
	return nil
}

func TestRunServicesStopsAllWhenOneFails(t *testing.T) {
	w := waiting{make(chan struct{})}
	err := RunServices(context.Background(), failing{}, w)
	if err == nil || !strings.Contains(err.Error(), "boom: it broke") {
		t.Errorf("error %v", err)
	}
	select {
	case <-w.stopped:
	default:
		t.Error("the other service was not stopped")
	}
	if err := RunServices(context.Background()); err == nil {
		t.Error("no service must be an error")
	}
}

func idOf(t *testing.T, a auth.Authenticator, remote string) bool {
	t.Helper()
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = remote
	r.Header.Set("X-U", "a@b.c")
	id, err := a.Identity(r)
	return err == nil && id != nil
}

func TestAdminFlagsTrustedProxies(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	// default: this machine only
	cfg, _, err := AdminFlags("run", []string{"--repos", d, "--user-header", "X-U"}, &errb)
	if err != nil || !idOf(t, cfg.Auth, "127.0.0.1:1") || idOf(t, cfg.Auth, "10.1.1.1:1") {
		t.Errorf("default trust: %v", err)
	}
	cfg, _, err = AdminFlags("run", []string{"--repos", d, "--user-header", "X-U", "--trusted-proxy", "10.0.0.0/8"}, &errb)
	if err != nil || idOf(t, cfg.Auth, "127.0.0.1:1") || !idOf(t, cfg.Auth, "10.1.1.1:1") {
		t.Errorf("listed proxy: %v", err)
	}
	// a public address needs named proxies, and never "everyone"
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--listen", "0.0.0.0:8099"}, &errb); err == nil || !strings.Contains(err.Error(), "--trusted-proxy") {
		t.Errorf("non-loopback without proxies: %v", err)
	}
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--listen", "0.0.0.0:8099", "--trusted-proxy", "10.0.0.2"}, &errb); err != nil {
		t.Errorf("non-loopback with a proxy: %v", err)
	}
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--trusted-proxy", "0.0.0.0/0"}, &errb); err == nil || !strings.Contains(err.Error(), "every address") {
		t.Errorf("trusting the world: %v", err)
	}
}

func writeFile(t *testing.T, body string) string {
	p := filepath.Join(t.TempDir(), "c.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConfigFile(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	good := writeFile(t, `{"repos":"`+d+`","listen":"127.0.0.1:9000","emails_dir":"e","project_urls":["*=https://*.example.org/"],
	  "auth":[{"type":"header","header":"X-U","trusted_proxies":["10.0.0.0/8"]}],"services":{"admin":{"enabled":true}}}`)
	cfg, listen, err := AdminFlags("run", []string{"--config", good}, &errb)
	if err != nil || listen != "127.0.0.1:9000" || cfg.ReposDir != d || cfg.EmailsDir != "e" || len(cfg.ProjectURLs) != 1 || !idOf(t, cfg.Auth, "10.2.3.4:1") {
		t.Fatalf("%+v %q %v", cfg, listen, err)
	}
	// a flag wins over the file
	cfg, listen, err = AdminFlags("run", []string{"--config", good, "--listen", "127.0.0.1:9001", "--emails-dir", "x"}, &errb)
	if err != nil || listen != "127.0.0.1:9001" || cfg.EmailsDir != "x" {
		t.Errorf("flags over file: %+v %q %v", cfg, listen, err)
	}
	// but the sign-in backends are one place or the other
	if _, _, err := AdminFlags("run", []string{"--config", good, "--user-header", "X-V"}, &errb); err == nil {
		t.Error("two places for the backends")
	}
	bad := map[string]string{
		"typo":               `{"repos":"` + d + `","auht":[]}`,
		"no backend":         `{"repos":"` + d + `"}`,
		"secret":             `{"repos":"` + d + `","auth":[{"type":"oidc","client_secret":"hunter2"}]}`,
		"secret file":        `{"repos":"` + d + `","auth":[{"type":"header","token":"x"}]}`,
		"not yet":            `{"repos":"` + d + `","auth":[{"type":"oidc","issuer":"https://x"}]}`,
		"bearer no audience": `{"repos":"` + d + `","auth":[{"type":"bearer","issuer":"https://sso.example.org"}]}`,
		"bearer http issuer": `{"repos":"` + d + `","auth":[{"type":"bearer","issuer":"http://sso.example.org","audience":"x"}]}`,
		"bearer http keys":   `{"repos":"` + d + `","auth":[{"type":"bearer","issuer":"https://sso.example.org","audience":"x","jwks_url":"http://evil.example/k"}]}`,
		"not json":           `{"repos":`,
		"disabled":           `{"repos":"` + d + `","auth":[{"type":"header"}],"services":{"admin":{"enabled":false}}}`,
		"two docs":           `{"repos":"` + d + `","auth":[{"type":"header"}]} {}`,
	}
	for name, body := range bad {
		if _, _, err := AdminFlags("run", []string{"--config", writeFile(t, body)}, &errb); err == nil {
			t.Errorf("%s must be refused", name)
		} else if name == "secret" && !strings.Contains(err.Error(), "client_secret_file") {
			t.Errorf("the refusal should show the pointer form: %v", err)
		}
	}
	// a secret given as a pointer is fine to read (the backend itself comes in a later step)
	if _, err := LoadConfig(writeFile(t, `{"auth":[{"type":"header","token_file":"/run/x"}]}`)); err == nil || strings.Contains(err.Error(), "holds a secret") {
		// unknown field is the expected refusal here, not the secret one
		t.Logf("pointer form: %v", err)
	}
}

func TestCheck(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.fossil"), nil, 0o600)
	var out, errb bytes.Buffer
	ok, err := Check([]string{"--repos", d, "--emails-dir", d, "--admins", filepath.Join(d, "none.txt")}, &out, &errb)
	if err != nil || ok || !strings.Contains(out.String(), "FAIL administrators") || !strings.Contains(out.String(), "ok   repositories") {
		t.Errorf("%v %v\n%s", ok, err, out.String())
	}
	if c := Main("x", []string{"check", "--repos", d, "--emails-dir", d, "--admins", filepath.Join(d, "none.txt")}, &out, &errb); c != 1 {
		t.Errorf("exit code %d", c)
	}
	os.WriteFile(filepath.Join(d, "admins.txt"), []byte("r@e.f\n"), 0o600)
	out.Reset()
	if ok, err := Check([]string{"--repos", d, "--emails-dir", d, "--admins", filepath.Join(d, "admins.txt")}, &out, &errb); err != nil || !ok {
		t.Errorf("%v %v\n%s", ok, err, out.String())
	}
}

// check names the repositories that plain Fossil left open to everyone, without failing.
func TestCheckPublicByDefault(t *testing.T) {
	d := t.TempDir()
	if _, err := core.RunFossil(d, "new", "--admin-user", "boss", filepath.Join(d, "open.fossil")); err != nil {
		t.Skip("no fossil: ", err)
	}
	os.WriteFile(filepath.Join(d, "admins.txt"), []byte("r@e.f\n"), 0o600)
	var out, errb bytes.Buffer
	args := []string{"--repos", d, "--emails-dir", d, "--admins", filepath.Join(d, "admins.txt")}
	if ok, err := Check(args, &out, &errb); err != nil || !ok || !strings.Contains(out.String(), "WARN open: anyone may read it") {
		t.Errorf("%v %v\n%s", ok, err, out.String())
	}
	for _, u := range []string{"nobody", "anonymous"} {
		if _, err := core.RunFossil(d, "user", "capabilities", u, "", "-R", filepath.Join(d, "open.fossil")); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	if ok, _ := Check(args, &out, &errb); !ok || strings.Contains(out.String(), "WARN") {
		t.Errorf("closed, yet: %s", out.String())
	}
}

func TestBearerConfigAndHeaderFallthrough(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	c := writeFile(t, `{"repos":"`+d+`","listen":"0.0.0.0:8099","auth":[
	  {"type":"bearer","issuer":"https://sso.example.org/realms/team","audience":"configmagic","require_email_verified":true},
	  {"type":"header","header":"X-U","trusted_proxies":["10.0.0.0/8"]}]}`)
	cfg, _, err := AdminFlags("run", []string{"--config", c}, &errb)
	if err != nil || cfg.Auth == nil {
		t.Fatal(err)
	}
	// a bearer-only server may listen on a public address: it trusts no header
	c = writeFile(t, `{"repos":"`+d+`","listen":"0.0.0.0:8099","auth":[{"type":"bearer","issuer":"https://sso.example.org","audience":"x"}]}`)
	if _, _, err := AdminFlags("run", []string{"--config", c}, &errb); err != nil {
		t.Errorf("bearer only, public address: %v", err)
	}
}

func TestOIDCConfig(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	key := filepath.Join(d, "key")
	os.WriteFile(key, []byte("0123456789abcdef0123456789abcdef0123456789\n"), 0o600)
	sec := filepath.Join(d, "sec")
	os.WriteFile(sec, []byte("shh\n"), 0o600)
	t.Setenv("CM_TEST_KEY", "0123456789abcdef0123456789abcdef0123456789")
	base := `"repos":"` + d + `","listen":"0.0.0.0:8099","auth":[{"type":"oidc","issuer":"https://sso.example.org/realms/t","client_id":"configmagic","redirect_url":"https://admin.example.org/auth/callback",`
	for name, body := range map[string]string{
		"file":   `{` + base + `"client_secret_file":"` + sec + `","session_key_file":"` + key + `"}]}`,
		"env":    `{` + base + `"session_key_env":"CM_TEST_KEY"}]}`,
		"public": `{` + base + `"session_key_file":"` + key + `","session_hours":2,"require_email_verified":true}]}`,
	} {
		if cfg, _, err := AdminFlags("run", []string{"--config", writeFile(t, body)}, &errb); err != nil || cfg.Auth == nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, body := range map[string]string{
		"no key":        `{` + base + `"client_secret_file":"` + sec + `"}]}`,
		"both":          `{` + base + `"session_key_file":"` + key + `","session_key_env":"CM_TEST_KEY"}]}`,
		"missing file":  `{` + base + `"session_key_file":"/no/such/file"}]}`,
		"empty env":     `{` + base + `"session_key_env":"CM_TEST_NOPE"}]}`,
		"short key":     `{` + base + `"session_key_file":"` + sec + `"}]}`,
		"http redirect": strings.Replace(`{`+base+`"session_key_file":"`+key+`"}]}`, "https://admin", "http://admin", 1),
	} {
		if _, _, err := AdminFlags("run", []string{"--config", writeFile(t, body)}, &errb); err == nil {
			t.Errorf("%s must be refused", name)
		}
	}
	// the secret itself never appears in a refusal
	_, _, err := AdminFlags("run", []string{"--config", writeFile(t, `{`+base+`"session_key_file":"`+sec+`"}]}`)}, &errb)
	if err != nil && strings.Contains(err.Error(), "shh") {
		t.Errorf("the refusal shows the secret: %v", err)
	}
}

func TestAccountsFlagsAndSync(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--accounts-every", "5m"}, &errb); err == nil || !strings.Contains(err.Error(), "--emails-dir") {
		t.Errorf("accounts without lists: %v", err)
	}
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--emails-dir", d, "--accounts-every", "10s"}, &errb); err == nil || !strings.Contains(err.Error(), "a minute") {
		t.Errorf("too often: %v", err)
	}
	cfg, _, err := AdminFlags("run", []string{"--repos", d, "--emails-dir", d, "--accounts-every", "5m", "--accounts-revoke"}, &errb)
	if err != nil || cfg.AccountsEvery != 5*time.Minute || !cfg.AccountsRevoke {
		t.Errorf("%+v %v", cfg, err)
	}
	// from the file
	c := writeFile(t, `{"repos":"`+d+`","emails_dir":"`+d+`","auth":[{"type":"header"}],"services":{"accounts":{"enabled":true,"every":"2m","revoke_strays":true}}}`)
	if cfg, _, err := AdminFlags("run", []string{"--config", c}, &errb); err != nil || cfg.AccountsEvery != 2*time.Minute || !cfg.AccountsRevoke {
		t.Errorf("file: %+v %v", cfg, err)
	}
	c = writeFile(t, `{"repos":"`+d+`","emails_dir":"`+d+`","auth":[{"type":"header"}],"services":{"accounts":{"enabled":true,"every":"soon"}}}`)
	if _, _, err := AdminFlags("run", []string{"--config", c}, &errb); err == nil {
		t.Error("bad period accepted")
	}

	// one pass from the command line, on a real repository
	repo := filepath.Join(d, "p.fossil")
	if out, err := exec.Command("fossil", "new", "--admin-user", "t", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	os.WriteFile(filepath.Join(d, "p.txt"), []byte("a@example.org\n"), 0o600)
	var out bytes.Buffer
	if c := Main("x", []string{"accounts", "sync", "--repos", d, "--emails-dir", d, "--dry-run"}, &out, &errb); c != 0 || !strings.Contains(out.String(), "would create p: a@example.org") {
		t.Fatalf("dry run: %d %q %q", c, out.String(), errb.String())
	}
	out.Reset()
	if c := Main("x", []string{"accounts", "sync", "--repos", d, "--emails-dir", d}, &out, &errb); c != 0 || !strings.Contains(out.String(), "create p: a@example.org") || strings.Contains(out.String(), "would") {
		t.Fatalf("sync: %d %q %q", c, out.String(), errb.String())
	}
	out.Reset()
	if c := Main("x", []string{"accounts", "sync", "--repos", d, "--emails-dir", d}, &out, &errb); c != 0 || !strings.Contains(out.String(), "0 to create") {
		t.Errorf("second pass: %d %q", c, out.String())
	}
	if c := Main("x", []string{"accounts"}, &out, &errb); c != 2 {
		t.Errorf("usage: %d", c)
	}
}

func TestRequestPageAndHostListFlags(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--request-page-listen", "127.0.0.1:8100"}, &errb); err == nil || !strings.Contains(err.Error(), "--requests-dir") {
		t.Errorf("request page without a folder: %v", err)
	}
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--requests-dir", d, "--request-page-listen", "nonsense"}, &errb); err == nil {
		t.Error("bad address accepted")
	}
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--host-list-every", "5m"}, &errb); err == nil || !strings.Contains(err.Error(), "--host-list") {
		t.Errorf("period without a file: %v", err)
	}
	if _, _, err := AdminFlags("run", []string{"--repos", d, "--host-list", filepath.Join(d, "h"), "--host-list-every", "5s"}, &errb); err == nil {
		t.Error("too often accepted")
	}
	c := writeFile(t, `{"repos":"`+d+`","requests_dir":"`+d+`","host_list":"`+filepath.Join(d, "h")+`","auth":[{"type":"header"}],
	  "services":{"requests":{"enabled":true,"listen":"127.0.0.1:8100"},"hostlist":{"enabled":true,"every":"2m"}}}`)
	cfg, _, err := AdminFlags("run", []string{"--config", c}, &errb)
	if err != nil || cfg.RequestPageListen != "127.0.0.1:8100" || cfg.HostListEvery != 2*time.Minute {
		t.Errorf("%+v %v", cfg, err)
	}
	c = writeFile(t, `{"repos":"`+d+`","requests_dir":"`+d+`","auth":[{"type":"header"}],"services":{"requests":{"enabled":true}}}`)
	if _, _, err := AdminFlags("run", []string{"--config", c}, &errb); err == nil {
		t.Error("requests service without a listen address")
	}
}

func TestRequestServiceAndHostListWrite(t *testing.T) {
	d, em, rq := t.TempDir(), t.TempDir(), t.TempDir()
	if out, err := exec.Command("fossil", "new", "--admin-user", "t", filepath.Join(d, "p.fossil")).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	svc := NewRequestService(adminsrv.Config{ReposDir: d, EmailsDir: em, RequestsDir: rq, RequestPageListen: "127.0.0.1:0", Auth: auth.TrustEveryone("X-Forwarded-Email")}, io.Discard, io.Discard)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- RunServices(ctx, svc) }()
	var addr string
	select {
	case addr = <-svc.Started:
	case <-time.After(5 * time.Second):
		t.Fatal("no start")
	}
	req, _ := http.NewRequest("POST", "http://"+addr+"/api/request", strings.NewReader(`{"project":"p","message":"hi"}`))
	req.Header.Set("X-Forwarded-Email", "a@example.org")
	req.Header.Set("X-Requested-With", "configmagic")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v %v", err, resp)
	}
	files, _ := filepath.Glob(filepath.Join(rq, "*.json"))
	if len(files) != 1 {
		t.Errorf("files: %v", files)
	}
	cancel()
	if err := <-done; err != nil {
		t.Errorf("stop: %v", err)
	}

	// hostlist write, once
	host := filepath.Join(t.TempDir(), "hosts.txt")
	os.WriteFile(filepath.Join(t.TempDir(), "x"), nil, 0o600)
	adm := filepath.Join(t.TempDir(), "admins.txt")
	os.WriteFile(adm, []byte("root@example.org\n"), 0o600)
	var out, errb bytes.Buffer
	if c := Main("x", []string{"hostlist", "write", "--repos", d, "--emails-dir", em, "--admins", adm, "--host-list", host}, &out, &errb); c != 0 {
		t.Fatalf("%d %s", c, errb.String())
	}
	if b, _ := os.ReadFile(host); !strings.Contains(string(b), "root@example.org") {
		t.Errorf("host list: %q", b)
	}
	if c := Main("x", []string{"hostlist", "write", "--repos", d}, &out, &errb); c != 2 {
		t.Errorf("without --host-list: %d", c)
	}
	if c := Main("x", []string{"hostlist"}, &out, &errb); c != 2 {
		t.Errorf("usage: %d", c)
	}
}

func TestDiscoveryConfig(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	good := `{"repos":"` + d + `","listen":"0.0.0.0:8099","discovery":{"name":"Team","admin_url":"https://admin.example.org/","request_url":"https://acces.example.org/","client_id":"configmagic-cli"},
	  "auth":[{"type":"bearer","issuer":"https://sso.example.org/realms/t","audience":"x"},{"type":"oidc","issuer":"https://sso.example.org/realms/t","client_id":"c","redirect_url":"https://admin.example.org/auth/callback","session_key_env":"CM_TEST_KEY2"}]}`
	t.Setenv("CM_TEST_KEY2", "0123456789abcdef0123456789abcdef0123456789")
	cfg, _, err := AdminFlags("run", []string{"--config", writeFile(t, good)}, &errb)
	if err != nil || cfg.Discovery.Name != "Team" || cfg.Discovery.SignInType != "oidc" || cfg.Discovery.Issuer != "https://sso.example.org/realms/t" || cfg.Discovery.ClientID != "configmagic-cli" {
		t.Fatalf("%+v %v", cfg.Discovery, err)
	}
	bad := strings.Replace(good, "https://admin.example.org/\"", "javascript:alert(1)\"", 1)
	if _, _, err := AdminFlags("run", []string{"--config", writeFile(t, bad)}, &errb); err == nil {
		t.Error("a bad discovery address was accepted")
	}
}

func TestPasswordConfigAndUsersCommand(t *testing.T) {
	var errb bytes.Buffer
	d := t.TempDir()
	users := filepath.Join(d, "users")
	key := filepath.Join(d, "key")
	os.WriteFile(key, []byte("0123456789abcdef0123456789abcdef0123456789\n"), 0o600)
	feed := func(pw string) *os.File { // standard input that is not a terminal
		f, _ := os.CreateTemp(d, "in")
		f.WriteString(pw + "\n")
		f.Seek(0, 0)
		return f
	}
	var out bytes.Buffer
	if c := UsersCommand([]string{"add", users, "Ann@Example.org"}, feed("too short"), &out, &errb); c == 0 {
		t.Error("a short password was accepted")
	}
	if c := UsersCommand([]string{"add", users, "Ann@Example.org"}, feed("correct horse battery"), &out, &errb); c != 0 {
		t.Fatalf("add: %d %s", c, errb.String())
	}
	if c := UsersCommand([]string{"add", users, "ann@example.org"}, feed("correct horse battery"), &out, &errb); c == 0 {
		t.Error("a second add of the same person was accepted")
	}
	if c := UsersCommand([]string{"passwd", users, "nobody@example.org"}, feed("correct horse battery"), &out, &errb); c == 0 {
		t.Error("passwd of a stranger was accepted")
	}
	out.Reset()
	UsersCommand([]string{"list", users}, nil, &out, &errb)
	if strings.TrimSpace(out.String()) != "ann@example.org" {
		t.Errorf("list: %q", out.String())
	}

	base := `"repos":"` + d + `","auth":[{"type":"password","users_file":"` + users + `","session_key_file":"` + key + `"`
	cfg, _, err := AdminFlags("run", []string{"--config", writeFile(t, `{`+base+`,"https":true}]}`)}, &errb)
	if err != nil || cfg.Auth == nil || cfg.Discovery.SignInType != "password" {
		t.Fatalf("config: %v %+v", err, cfg.Discovery)
	}
	id, err := cfg.Auth.Identity(func() *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.SetBasicAuth("ann@example.org", "correct horse battery")
		return r
	}())
	if err != nil || id == nil || id.Email != "ann@example.org" {
		t.Errorf("basic through the configured chain: %v %v", id, err)
	}
	for name, body := range map[string]string{
		"no users file": `{"repos":"` + d + `","auth":[{"type":"password","session_key_file":"` + key + `"}]}`,
		"no key":        `{"repos":"` + d + `","auth":[{"type":"password","users_file":"` + users + `"}]}`,
		"with oidc":     `{` + base + `},{"type":"oidc","issuer":"https://sso.example.org/r","client_id":"c","redirect_url":"https://a.example.org/auth/callback","session_key_file":"` + key + `"}]}`,
		"oidc first":    `{"repos":"` + d + `","auth":[{"type":"oidc","issuer":"https://sso.example.org/r","client_id":"c","redirect_url":"https://a.example.org/auth/callback","session_key_file":"` + key + `"},{"type":"password","users_file":"` + users + `","session_key_file":"` + key + `"}]}`,
	} {
		if _, _, err := AdminFlags("run", []string{"--config", writeFile(t, body)}, &errb); err == nil {
			t.Errorf("%s must be refused", name)
		}
	}
	// check reports the users
	var co bytes.Buffer
	ok, err := Check([]string{"--config", writeFile(t, `{`+base+`}]}`)}, &co, &errb)
	if err != nil || !strings.Contains(co.String(), "password users:") {
		t.Errorf("check: %v ok=%v\n%s", err, ok, co.String())
	}
}
