package core

// Signing in to a hub in one click: the app listens on a port of this machine only, opens the
// hub's page in the browser, and trades the one-time code the browser brings back (with a
// secret that never left this program) for a token of its own.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/auth"
)

// browserIsHere says whether the browser this program opens runs on this machine, so that it
// can reach a port here. Over SSH, in a container or without a display it does not: the code
// to type works from anywhere. A variable so tests do not depend on where they run.
var browserIsHere = func() bool {
	for _, v := range []string{"SSH_CONNECTION", "CODESPACES", "REMOTE_CONTAINERS"} {
		if os.Getenv(v) != "" {
			return false
		}
	}
	return runtime.GOOS != "linux" || os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

// OpenSignInWindow shows the sign-in page; a variable so tests do not.
var OpenSignInWindow = openInNewWindow

// appSignInFor is where the server at address connects apps, or "".
func appSignInFor(address string) string {
	if !browserIsHere() {
		return ""
	}
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	info, err := Discover(address)
	if err != nil {
		return ""
	}
	return info.AppSignIn
}

var appHTTP = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse // the code and the token go nowhere else
}}

func appPost(address string, bearer string, in, out any) error {
	b, _ := json.Marshal(in)
	req, err := http.NewRequest("POST", address, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "configmagic")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := appHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("the server answered %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<10)).Decode(out)
}

func startAppSignIn(host, endpoint string) (LoginView, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return LoginView{}, err
	}
	secret := func() string {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			panic(err)
		}
		return base64.RawURLEncoding.EncodeToString(b)
	}
	state, verifier := secret(), secret()
	sum := sha256.Sum256([]byte(verifier))
	machine, _ := os.Hostname()
	page := endpoint + "?" + url.Values{"port": {strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)}, "state": {state},
		"challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "name": {machine}}.Encode()

	loginMu.Lock()
	if login != nil && login.view.Active {
		loginMu.Unlock()
		ln.Close()
		return LoginView{}, errors.New("a sign-in is already waiting for approval; finish it or cancel it first")
	}
	ctx, cancel := context.WithTimeout(context.Background(), LoginTimeout)
	run := &loginRun{cancel: cancel, deadline: time.Now().Add(LoginTimeout), done: make(chan struct{})}
	run.view = LoginView{Active: true, Host: host, OneClick: true, URL: page, FullURL: page}
	login = run
	loginMu.Unlock()

	result := make(chan error, 1)
	codes := make(chan string, 1)
	srv := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/callback" || q.Get("state") != state || q.Get("code") == "" {
			http.NotFound(w, r)
			return
		}
		select {
		case codes <- q.Get("code"):
		default:
		}
		// the answer waits for the exchange, so that it says what happened
		ok := true
		select {
		case err := <-result:
			ok = err == nil
		case <-time.After(20 * time.Second):
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		_, _ = io.WriteString(w, signedInPage(r.Header.Get("Accept-Language"), host, ok))
	})}
	go func() { _ = srv.Serve(ln) }()

	go func() {
		defer close(run.done)
		defer cancel()
		var err error
		select {
		case <-ctx.Done():
			err = ctx.Err()
		case code := <-codes:
			var got struct {
				Token   string `json:"token"`
				User    string `json:"user"`
				Expires int64  `json:"expires"`
			}
			err = appPost(strings.TrimSuffix(endpoint, "/connect")+"/api/connect/token", "", map[string]string{"code": code, "verifier": verifier}, &got)
			if err == nil && (!strings.HasPrefix(got.Token, auth.TokenPrefix) || got.User == "") {
				err = errors.New("the server did not give a token")
			}
			if err == nil {
				st := SSOStore()
				e, _ := st.Get(host)
				e.Issuer, e.ClientID, e.Bearer, e.RefreshToken, e.IDToken = "", "", "", "", ""
				e.AccessToken, e.Email, e.Expiry = got.Token, got.User, time.Unix(got.Expires, 0)
				err = st.Put(host, e)
			}
			result <- err
		}
		loginMu.Lock()
		run.view.Active = false
		switch {
		case err == nil:
			run.view.Done = true
		case errors.Is(err, context.Canceled):
			run.view.Error = "cancelled"
		case errors.Is(err, context.DeadlineExceeded):
			run.view.Error = "the sign-in was not approved in time; start again"
		default:
			run.view.Error = err.Error()
		}
		loginMu.Unlock()
		end, stop := context.WithTimeout(context.Background(), 25*time.Second)
		defer stop()
		_ = srv.Shutdown(end) // the browser gets its answer first
	}()
	OpenSignInWindow(page)
	return LoginProgress(), nil
}

// revokeAppToken ends a hub's own token on its server when the app signs out; best effort.
func revokeAppToken(host, token string) {
	if !strings.HasPrefix(token, auth.TokenPrefix) {
		return
	}
	scheme := "https://"
	if h, _, err := net.SplitHostPort(host); err == nil && isLoopbackHost(h) {
		scheme = "http://"
	}
	_ = appPost(scheme+host+"/admin/api/connect/revoke", token, map[string]string{}, nil)
}

// appLinkTo is the link that brings the person back to the app.
func appLinkTo(host string) string {
	if d, err := url.Parse(DefaultServer); err == nil && strings.EqualFold(d.Host, host) {
		return "configmagic://" + host
	}
	return "configmagic://connect?server=" + url.QueryEscape("https://"+host)
}

// signedInPage is what the browser shows once the code is back.
func signedInPage(accept, host string, ok bool) string {
	words := map[string][4]string{ // done, failed, close, back
		"en": {"ConfigMagic is connected.", "ConfigMagic could not sign in: go back to the app and try again.", "You can close this window.", "Back to ConfigMagic"},
		"fr": {"ConfigMagic est connecté.", "Connexion impossible : revenez à l’application et recommencez.", "Vous pouvez fermer cette fenêtre.", "Revenir à ConfigMagic"},
		"ru": {"ConfigMagic подключён.", "Войти не удалось: вернитесь в приложение и попробуйте ещё раз.", "Это окно можно закрыть.", "Вернуться в ConfigMagic"},
	}
	lang := "en"
	if first := strings.ToLower(strings.TrimSpace(accept)); len(first) >= 2 {
		if _, known := words[first[:2]]; known {
			lang = first[:2]
		}
	}
	t := words[lang]
	said := t[0]
	if !ok {
		said = t[1]
	}
	return `<!doctype html><html lang="` + lang + `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>ConfigMagic</title>
<style>:root{color-scheme:light dark}body{font:1.1rem/1.6 system-ui,sans-serif;margin:0;min-height:100vh;display:grid;place-items:center;text-align:center;padding:1rem}a{display:inline-block;margin:1rem 0;padding:.6rem 1.2rem;border-radius:.5rem;background:#4a32b0;color:#fff;text-decoration:none}</style></head>
<body><main><h1>` + said + `</h1><p><a href="` + html.EscapeString(appLinkTo(host)) + `">` + t[3] + `</a></p><p>` + t[2] + `</p></main></body></html>`
}
