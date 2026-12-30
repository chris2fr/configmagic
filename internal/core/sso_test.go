package core

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// whether the gate of ssoFixture answers a stranger 401, as configmagic.com does a sync, in place of
// sending them to the sign-in page
var gateSays401 atomic.Bool

// ssoFixture runs a real Fossil server (with an account that has a password)
// behind a gate that, like oauth2-proxy, redirects anyone without the bearer token.
func ssoFixture(t *testing.T) (gateURL, serverRepo string) {
	t.Helper()
	setup(t) // skips if fossil is missing; sets CONFIGMAGIC_HOME and USER
	dir := t.TempDir()
	serverRepo = filepath.Join(dir, "srv.fossil")
	for _, args := range [][]string{
		{"init", serverRepo, "--admin-user", "admin"},
		{"user", "new", "alice", "Alice", "secretpw", "-R", serverRepo},
		{"user", "password", "alice", "secretpw", "-R", serverRepo},
		{"user", "capabilities", "alice", "oghij", "-R", serverRepo},
		{"user", "capabilities", "nobody", "", "-R", serverRepo},
		{"user", "capabilities", "anonymous", "", "-R", serverRepo},
	} {
		if out, err := RunFossil(dir, args...); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	port := freePort(t)
	cmd := exec.Command("fossil", "server", serverRepo, "--localhost", "--port", strconv.Itoa(port))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() })
	for i := 0; i < 50; i++ {
		if c, err := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(port)); err == nil {
			c.Close()
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	up, _ := url.Parse("http://127.0.0.1:" + strconv.Itoa(port))
	rp := httputil.NewSingleHostReverseProxy(up)
	gate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good-token" {
			if gateSays401.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/oauth2/start", http.StatusFound)
			return
		}
		rp.ServeHTTP(w, r)
	}))
	t.Cleanup(gate.Close)
	return gate.URL, serverRepo
}

func putLogin(t *testing.T, gateURL, token string) {
	t.Helper()
	u, _ := url.Parse(gateURL)
	err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli",
		AccessToken: token, Expiry: time.Now().Add(time.Hour), FossilUser: "alice", FossilPassword: "secretpw"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCloneAndSyncThroughSSO(t *testing.T) {
	gate, serverRepo := ssoFixture(t)
	co := filepath.Join(t.TempDir(), "co")

	// Without a login, plain Fossil is stopped at the gate.
	if _, err := CloneGroup("nologin", gate+"/", filepath.Join(t.TempDir(), "x")); err == nil {
		t.Fatal("clone without an SSO login should fail at the gate")
	}

	// A wrong token is refused too, and nothing is leaked in the error.
	putLogin(t, gate, "stale-token")
	if _, err := CloneGroup("stale", gate+"/", filepath.Join(t.TempDir(), "y")); err == nil {
		t.Fatal("clone with a bad token should fail")
	} else if strings.Contains(err.Error(), "secretpw") {
		t.Fatalf("password leaked in error: %v", err)
	}

	// With a good login, clone works and remembers the real address, no password.
	putLogin(t, gate, "good-token")
	if _, err := CloneGroup("viasso", gate+"/", co); err != nil {
		t.Fatalf("clone through SSO: %v", err)
	}
	remote, _ := GetRemote(co)
	if !strings.HasPrefix(remote, gate) || strings.Contains(remote, "secretpw") || strings.Contains(remote, "/p-") {
		t.Fatalf("remote should be the real gate address with no credentials, got %q", remote)
	}
	if v, _ := GetSetting(co, "autosync"); !strings.HasSuffix(v, "off") {
		t.Fatalf("autosync should be off for SSO clones, got %q", v)
	}

	// Commit locally and push through the gate; the server repository must receive it.
	write(t, co, "hosts.conf", "10.0.0.9 db\n")
	if _, err := Snapshot(co, "add hosts via sso"); err != nil {
		t.Fatal(err)
	}
	out, err := SyncGroup(co)
	if err != nil {
		t.Fatalf("sync through SSO: %v\n%s", err, out)
	}
	if strings.Contains(out, "secretpw") {
		t.Fatalf("password leaked in sync output: %s", out)
	}
	tl, _ := RunFossil(filepath.Dir(serverRepo), "timeline", "-R", serverRepo, "-n", "3")
	if !strings.Contains(tl, "add hosts via sso") {
		t.Fatalf("server did not receive the commit:\n%s", tl)
	}

	// When the token stops working, sync fails cleanly instead of hanging.
	putLogin(t, gate, "revoked-token")
	if _, err := SyncGroup(co); err == nil {
		t.Fatal("sync with a revoked token should fail")
	}
	_ = os.Remove(filepath.Join(HomeDir(), "sso.json"))
}

// Auto-sync on, and Fossil holding no token the gate accepts: signed in, a commit still goes
// through and reaches the server; not signed in, nothing is committed and it says so.
func TestCommitWhenFossilsOwnAutosyncIsRefused(t *testing.T) {
	gate, serverRepo := ssoFixture(t)
	co := filepath.Join(t.TempDir(), "co")
	putLogin(t, gate, "good-token")
	if _, err := CloneGroup("stale", gate+"/", co); err != nil {
		t.Fatal(err)
	}
	if _, err := SetSetting(co, "autosync", "on"); err != nil {
		t.Fatal(err)
	}
	// Fossil's own auto-sync has nothing the gate accepts
	gateSays401.Store(true)
	t.Cleanup(func() { gateSays401.Store(false) })

	putLogin(t, gate, "revoked-token")
	write(t, co, "a.conf", "one\n")
	if _, err := RunFossil(co, "add", "a.conf"); err != nil {
		t.Fatal(err)
	}
	refused, err := CommitTracked(co, "refused one")
	// an older Fossil (2.26) says nothing of the refusal and commits on this computer anyway
	if err == nil && !autosyncFailed(refused) {
		t.Skip("this Fossil commits despite a refused auto-sync")
	}
	if err == nil || !strings.Contains(err.Error(), "nothing was committed") || strings.Contains(err.Error(), "secretpw") {
		t.Fatalf("want a plain refusal, got %v", err)
	}

	putLogin(t, gate, "good-token")
	out, err := CommitTracked(co, "signed in again")
	if err != nil {
		t.Fatalf("commit: %v\n%s", err, out)
	}
	tl, _ := RunFossil(filepath.Dir(serverRepo), "timeline", "-R", serverRepo, "-n", "3")
	if !strings.Contains(tl, "signed in again") {
		t.Fatalf("server did not receive the commit:\n%s\n%s", out, tl)
	}
}
