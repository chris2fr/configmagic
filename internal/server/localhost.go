package server

// The localhost mode of the hub (--localhost), to try and debug it on one's own machine: HTTPS
// with a certificate the hub signs itself, on this machine only, and no login service. A link
// printed at start lets whoever can read the program's output sign in as any address, to see
// what an administrator, a member or a stranger sees.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"html"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/auth"
)

const (
	localListen = "127.0.0.1:8443"
	localAdmin  = "admin@example.test"
	localKeyed  = "__Host-cm_local_key" // this browser followed the printed link
	localWho    = "__Host-cm_local"     // and is signed in as this address
)

var localEmail = regexp.MustCompile(`^[a-z0-9._%+'-]+@[a-z0-9.-]+\.[a-z]{2,}$`)

// localhostArgs puts what the localhost mode needs in front of what was typed (the later flag
// wins), with everything in one folder that is made the first time.
func localhostArgs(prog string, args []string) (dir string, out []string, err error) {
	for _, a := range args {
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		switch name {
		case "config", "trusted-proxy", "user-header", "public-url":
			return "", nil, fmt.Errorf("%s: --localhost does not go with --%s", prog, name)
		}
	}
	for i, a := range args { // --localhost-dir says where, and is wanted before the flags are read
		if v, ok := strings.CutPrefix(strings.TrimPrefix(a, "-"), "-localhost-dir="); ok {
			dir = v
		} else if strings.TrimLeft(a, "-") == "localhost-dir" && i+1 < len(args) {
			dir = args[i+1]
		}
	}
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w (give --localhost-dir)", prog, err)
		}
		dir = filepath.Join(base, "configmagic-hub-localhost")
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return "", nil, err
	}
	for _, d := range []string{"repos", "emails", "state", "console", "requests/demandes"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return "", nil, fmt.Errorf("%s: %w", prog, err)
		}
	}
	admins := filepath.Join(dir, "admins.txt")
	if _, err := os.Stat(admins); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(admins, []byte(localAdmin+"\n"), 0o600); err != nil {
			return "", nil, fmt.Errorf("%s: %w", prog, err)
		}
	}
	return dir, append([]string{
		"--listen", localListen,
		"--repos", filepath.Join(dir, "repos"),
		"--emails-dir", filepath.Join(dir, "emails"),
		"--admins", admins,
		"--state-dir", filepath.Join(dir, "state"),
		"--console-state-dir", filepath.Join(dir, "console"),
		"--requests-dir", filepath.Join(dir, "requests", "demandes"),
		"--audit", filepath.Join(dir, "audit.log"),
		"--new-projects",
		"--skin-sso-logout", "/auth/logout",
	}, args...), nil
}

// localSignIn is the sign-in of the localhost mode. It implements auth.Authenticator, Router
// and Challenger.
type localSignIn struct {
	key    []byte // kept in the folder, so that a restart does not sign the browser out
	origin string // https://localhost:port
}

func newLocalSignIn(dir, origin string) (*localSignIn, error) {
	name := filepath.Join(dir, "localhost.key")
	b, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		raw := make([]byte, 24)
		if _, err = rand.Read(raw); err != nil {
			return nil, err
		}
		b = []byte(hex.EncodeToString(raw))
		err = os.WriteFile(name, b, 0o600)
	}
	if err != nil {
		return nil, err
	}
	if len(b) < 32 {
		return nil, fmt.Errorf("%s is too short: remove it", name)
	}
	return &localSignIn{key: b, origin: origin}, nil
}

// Link is what is printed: following it lets a browser sign in.
func (l *localSignIn) Link() string { return l.origin + "/auth/login?key=" + string(l.key) }

func (l *localSignIn) Name() string { return "localhost" }

func (l *localSignIn) mac(email string) string {
	m := hmac.New(sha256.New, l.key)
	m.Write([]byte(email))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (l *localSignIn) Identity(r *http.Request) (*auth.Identity, error) {
	c, err := r.Cookie(localWho)
	if err != nil {
		return nil, nil
	}
	enc, mac, _ := strings.Cut(c.Value, ".")
	b, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil || !hmac.Equal([]byte(mac), []byte(l.mac(string(b)))) {
		return nil, nil // an old or foreign cookie is no sign-in
	}
	return &auth.Identity{Email: string(b), Subject: string(b), EmailVerified: true, Source: "localhost"}, nil
}

func (l *localSignIn) keyed(r *http.Request) bool {
	c, err := r.Cookie(localKeyed)
	return err == nil && hmac.Equal([]byte(c.Value), []byte(l.mac("")))
}

func (l *localSignIn) cookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: age, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

func (l *localSignIn) Challenge(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
	return true
}

func (l *localSignIn) Mount(mux *http.ServeMux) {
	mux.HandleFunc("/auth/login", l.login)
	mux.HandleFunc("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		l.cookie(w, localWho, "", -1) // the browser stays allowed to sign in again
		http.Redirect(w, r, "/auth/login", http.StatusFound)
	})
}

// nextPage is where to go after signing in: a path of this server, never another address.
func nextPage(v string) string {
	if !strings.HasPrefix(v, "/") || strings.HasPrefix(v, "//") || strings.ContainsAny(v, "\\\r\n") {
		return "/hub/"
	}
	return v
}

func (l *localSignIn) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "same-origin") // "no-referrer" would send the form with Origin: null
	next := nextPage(r.FormValue("next"))
	if k := r.URL.Query().Get("key"); k != "" && hmac.Equal([]byte(k), l.key) {
		l.cookie(w, localKeyed, l.mac(""), 30*24*3600)
		http.Redirect(w, r, "/auth/login?next="+url.QueryEscape(next), http.StatusFound)
		return
	}
	page := func(code int, body string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'")
		w.WriteHeader(code)
		_, _ = fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Localhost sign-in</title><body style="font-family:system-ui;max-width:32rem;margin:3rem auto;padding:0 1rem"><h1>Localhost sign-in</h1>`+body)
	}
	if !l.keyed(r) {
		page(http.StatusForbidden, `<p>Open the link that <code>configmagic-hub --localhost</code> printed when it started.</p>`)
		return
	}
	if r.Method == http.MethodPost {
		email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
		if r.Header.Get("Origin") == l.origin && len(email) <= 254 && localEmail.MatchString(email) {
			l.cookie(w, localWho, base64.RawURLEncoding.EncodeToString([]byte(email))+"."+l.mac(email), 30*24*3600)
			http.Redirect(w, r, next, http.StatusSeeOther)
			return
		}
	}
	page(http.StatusOK, `<p>For trying the hub on this machine: sign in as anyone. <code>`+localAdmin+`</code> is its administrator.</p><form method="post" action="/auth/login"><input type="hidden" name="next" value="`+html.EscapeString(next)+`"><input type="email" name="email" required value="`+localAdmin+`" style="font-size:1rem;padding:.4rem;width:100%;box-sizing:border-box"><p><button style="font-size:1rem;padding:.4rem 1.2rem">Sign in</button></p></form>`)
}

// localOnly refuses what did not come from this machine, or was asked for under another name
// (a web site whose name is pointed at this machine).
func localOnly(port string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		from, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(from)
		switch {
		case ip == nil || !ip.IsLoopback():
			http.Error(w, "This server is for this machine only.", http.StatusForbidden)
		case r.Host == "127.0.0.1:"+port && r.Method == http.MethodGet:
			http.Redirect(w, r, "https://localhost:"+port+r.URL.RequestURI(), http.StatusFound)
		case r.Host != "localhost:"+port:
			http.Error(w, "Open this server as https://localhost:"+port+"/", http.StatusMisdirectedRequest)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// selfSigned is the certificate of the localhost mode, made the first time and kept in dir.
func selfSigned(dir string) (cert tls.Certificate, file string, err error) {
	file, keyFile := filepath.Join(dir, "localhost.crt"), filepath.Join(dir, "localhost.tls-key")
	if cert, err = tls.LoadX509KeyPair(file, keyFile); err == nil {
		if leaf, perr := x509.ParseCertificate(cert.Certificate[0]); perr == nil && time.Until(leaf.NotAfter) > 24*time.Hour {
			return cert, file, nil
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return cert, file, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return cert, file, err
	}
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "ConfigMagic Hub localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true, // no authority: trusting it trusts nothing else
		DNSNames:              []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	if err != nil {
		return cert, file, err
	}
	kb, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return cert, file, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb})
	if err := os.WriteFile(keyFile, keyPEM, 0o600); err != nil {
		return cert, file, err
	}
	if err := os.WriteFile(file, certPEM, 0o644); err != nil {
		return cert, file, err
	}
	cert, err = tls.X509KeyPair(certPEM, keyPEM)
	return cert, file, err
}
