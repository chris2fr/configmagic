package core

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

func jwt(claims string) string {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	return enc(`{"alg":"none"}`) + "." + enc(claims) + ".sig"
}

func TestClassifyDenied(t *testing.T) {
	for in, want := range map[string][2]string{
		"Error: not authorized to clone":         {"clone", "rights"},
		"server says: not authorized to read":    {"read", "rights"},
		"Error: not authorized to write":         {"write", "rights"},
		"Error: login failed":                    {"", "login"},
		"server says: 403 Forbidden":             {"", "gate"},
		"server says: 401 Unauthorized":          {"", "login"},
		"server says: 502 Bad Gateway":           {"", ""},
		"Round-trips: 2 sent: 0 received: 401":   {"", ""},
		"abc4031def artifact 403f00 transferred": {"", ""},
	} {
		need, cause, _ := classifyDenied(in)
		if need != want[0] || cause != want[1] {
			t.Errorf("%q -> %q/%q, want %v", in, need, cause, want)
		}
	}
}

func TestIdentityFromTheToken(t *testing.T) {
	e := sso.Entry{IDToken: jwt(`{"email":"alice@example.org","preferred_username":"alice"}`)}
	if em, u := sso.Identity(e); em != "alice@example.org" || u != "alice" {
		t.Fatalf("%q %q", em, u)
	}
	if em, u := sso.Identity(sso.Entry{AccessToken: "not-a-jwt"}); em != "" || u != "" {
		t.Fatalf("garbage gave %q %q", em, u)
	}
}

func TestTheMessageNamesThePersonAndHowToAsk(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	SSOStore().Put("srv.example.org", sso.Entry{Issuer: "https://i", ClientID: "c", FossilUser: "alice",
		IDToken: jwt(`{"email":"alice@example.org","preferred_username":"alice"}`)})
	a := explainDenied("https://srv.example.org/sviatlana", "Error: not authorized to write")
	if a == nil {
		t.Fatal("not recognised")
	}
	msg := a.Error()
	for _, want := range []string{"alice@example.org", "Fossil account alice", "sviatlana", "srv.example.org", "send changes", "send this to the person who runs srv.example.org", "> Please give"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
	if a.Need != "write" || a.Info()["email"] != "alice@example.org" {
		t.Fatalf("%+v", a.Info())
	}
	// not signed in: say so instead of leaving the name blank
	b := explainDenied("https://other.example.org/p", "server says: 403 Forbidden")
	if b == nil || b.Cause != "gate" || !strings.Contains(b.Error(), "not signed in") || !strings.Contains(b.Error(), "not on the list") {
		t.Fatalf("gate: %v", b)
	}
	// a sign-in problem is not a request for rights
	c := explainDenied("https://srv.example.org/p", "Error: login failed")
	if c == nil || strings.Contains(c.Error(), "To ask for access") || !strings.Contains(c.Error(), "Sign in again") {
		t.Fatalf("login: %v", c)
	}
	// something unrelated stays as it was
	if explainDenied("https://srv.example.org/p", "server says: 502 Bad Gateway") != nil {
		t.Fatal("a 502 is not an access problem")
	}
	// a password in the address never reaches the message
	d := explainDenied("https://bob:secretpw@fresh.example.org/p", "Error: not authorized to clone https://bob:secretpw@fresh.example.org/p")
	if d == nil || strings.Contains(d.Error(), "secretpw") || strings.Contains(d.Detail, "secretpw") || d.FossilUser != "bob" {
		t.Fatalf("masking: %+v", d)
	}
}

// the real thing: a Fossil server whose user has no clone right
func TestRealFossilRefusalIsExplained(t *testing.T) {
	bin, _ := fossilBinary()
	if bin == "" {
		t.Skip("no fossil")
	}
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	dir := t.TempDir()
	repo := dir + "/r.fossil"
	for _, args := range [][]string{{"new", repo, "--admin-user", "admin"}, {"user", "new", "bob", "bob@x.org", "bobpw", "-R", repo}, {"user", "capabilities", "bob", "", "-R", repo}, {"user", "capabilities", "nobody", "", "-R", repo}, {"user", "capabilities", "anonymous", "", "-R", repo}} {
		if out, err := RunFossil(dir, args...); err != nil {
			t.Fatalf("%v: %s %v", args, out, err)
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	srv := exec.Command(bin, "server", repo, "--port", fmt.Sprint(port), "--localhost")
	srv.Env = append(srv.Environ(), "FOSSIL_USER=tester")
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Process.Kill()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
			c.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	url := fmt.Sprintf("http://bob:bobpw@127.0.0.1:%d/", port)
	_, err = CloneGroup("denied", url, t.TempDir()+"/w")
	var ae *AccessError
	if !errors.As(err, &ae) {
		t.Fatalf("want an AccessError, got %v", err)
	}
	if ae.Need != "clone" || ae.Cause != "rights" || ae.FossilUser != "bob" || !strings.Contains(ae.Error(), "bob") || strings.Contains(ae.Error(), "bobpw") {
		t.Fatalf("%v", ae)
	}
	// wrong password: a sign-in problem, not a missing right
	_, err = CloneGroup("denied2", fmt.Sprintf("http://bob:nope@127.0.0.1:%d/", port), t.TempDir()+"/w2")
	if !errors.As(err, &ae) || ae.Cause != "login" {
		t.Fatalf("bad password: %v", err)
	}
}

func TestProjectNameInTheExplanation(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	for url, want := range map[string]string{
		"https://configmagic.configmagic.com/": "configmagic", // one project per sub-domain
		"https://example.org/sviatlana":        "sviatlana",
		"http://127.0.0.1:8080/":               "",
		"http://localhost:8080/":               "",
	} {
		a := explainDenied(url, "Error: not authorized to read")
		if a == nil || a.Project != want {
			t.Errorf("%s -> %+v, want project %q", url, a, want)
		}
	}
}
