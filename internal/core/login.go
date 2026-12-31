package core

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
)

// The desktop app and the browser interface sign in the way `configmagic login`
// does (the device authorization grant), but cannot print a code in a terminal:
// they show it, and the page polls LoginProgress.

// LoginView is what the page shows while a sign-in runs, and after it.
type LoginView struct {
	Active  bool   `json:"active"`
	Host    string `json:"host,omitempty"`
	Code    string `json:"code,omitempty"`
	URL     string `json:"url,omitempty"`      // where to type the code
	FullURL string `json:"full_url,omitempty"` // with the code in it, when the provider gives one
	Left    int    `json:"left,omitempty"`     // seconds
	// the browser only asks to allow it: there is no code
	OneClick bool   `json:"one_click,omitempty"`
	Done     bool   `json:"done,omitempty"` // signed in
	Error    string `json:"error,omitempty"`
	Hint     string `json:"hint,omitempty"`
}

// LoginTimeout is how long a sign-in waits for the person to approve.
var LoginTimeout = 10 * time.Minute

// OpenLoginPage opens the approval page in the browser; a variable so tests do not.
var OpenLoginPage = openInBrowser

type loginRun struct {
	view     LoginView
	cancel   context.CancelFunc
	deadline time.Time
	done     chan struct{}
}

var (
	loginMu sync.Mutex
	login   *loginRun
)

// SSOHost is one signed-in (or signed-out) host, without any secret.
type SSOHost struct {
	Host       string `json:"host"`
	Issuer     string `json:"issuer"`
	ClientID   string `json:"client_id"`
	FossilUser string `json:"fossil_user,omitempty"`
	State      string `json:"state"` // signed-in, refreshable, expired, signed-out
	Where      string `json:"where,omitempty"`
	Expiry     string `json:"expiry,omitempty"`
	Who        string `json:"who,omitempty"` // the e-mail or user name of that sign-in
	Team       bool   `json:"team"`          // the server this program is for, or one of Configmagic's sites
}

// SSOHosts lists the hosts with a stored login.
func SSOHosts() []SSOHost {
	st := SSOStore()
	out := []SSOHost{}
	for h, e := range st.Hosts() {
		s := SSOHost{Host: h, Issuer: e.Issuer, ClientID: e.ClientID, FossilUser: e.FossilUser, Where: st.Where(h)}
		switch {
		case e.AccessToken == "":
			s.State = "signed-out"
		case time.Now().Before(e.Expiry):
			s.State = "signed-in"
		case e.RefreshToken != "":
			s.State = "refreshable"
		default:
			s.State = "expired"
		}
		email, user := sso.Identity(e)
		s.Who = firstNonEmpty(email, user)
		s.Team = teamHost(h)
		if !e.Expiry.IsZero() {
			s.Expiry = e.Expiry.Local().Format("2006-01-02 15:04")
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Host < out[j].Host })
	return out
}

// teamHost says whether host is the server this program is built for, or one of Configmagic's.
func teamHost(host string) bool {
	if u, err := url.Parse(DefaultServer); err == nil && u.Host == host {
		return true
	}
	for _, h := range ownSites {
		if h == host {
			return true
		}
	}
	return false
}

// SetFossilAccount keeps the Fossil user and password used with the sign-in when syncing on
// host. An empty password leaves the stored one.
func SetFossilAccount(host, user, password string) error {
	user = strings.TrimSpace(user)
	if host == "" {
		return errors.New("this project has no server yet: clone it from one, or set its remote address first")
	}
	if strings.ContainsAny(user+password, "\r\n") {
		return errors.New("settings must be a single line")
	}
	st := SSOStore()
	e, _ := st.Get(host)
	e.FossilUser = user
	if password != "" {
		e.FossilPassword = password
	}
	return st.Put(host, e)
}

// SSOLogout forgets the login for a host (its tokens and stored Fossil password).
func SSOLogout(host string) error {
	if host == "" {
		return errors.New("which host?")
	}
	st := SSOStore()
	if !SignedInFor(host) {
		return errors.New("no login stored for " + host)
	}
	if e, ok := st.Get(host); ok {
		revokeAppToken(host, e.AccessToken)
	}
	// one sign-in serves Configmagic's sites, so signing out leaves none of them
	for _, h := range siblings(host) {
		if err := st.Delete(h); err != nil {
			return err
		}
	}
	if _, ok := st.Get(host); ok {
		return st.Delete(host)
	}
	return nil
}

// LoginHost reads the host from an address or a bare host.
func LoginHost(arg string) (string, error) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return "", errors.New("give the address of the server, for example https://admin.example.org/")
	}
	if !strings.Contains(arg, "://") {
		return arg, nil
	}
	u, err := url.Parse(arg)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("cannot read a server address from " + arg)
	}
	return u.Host, nil
}

// serverDefaults fills in, for a server not signed in to before, what was not given: the
// server says its login service and client name itself, and the build's default server has
// its own even when it cannot be asked.
func serverDefaults(address, host, issuer, clientID string) (string, string) {
	issuer, clientID = strings.TrimSpace(issuer), strings.TrimSpace(clientID)
	kept, _ := SSOStore().Get(host)
	needIssuer, needClient := issuer == "" && kept.Issuer == "", clientID == "" && kept.ClientID == ""
	if !needIssuer && !needClient {
		return issuer, clientID
	}
	said, client := ServerSignIn(address)
	if said == "" {
		if u, err := url.Parse(DefaultServer); err == nil && u.Host == host {
			said, client = DefaultIssuer, DefaultClientID
		}
	}
	// a client name belongs to its login service: never one with another's
	if needClient && (needIssuer || issuer == said || kept.Issuer == said) {
		clientID = client
	}
	if needIssuer {
		issuer = said
	}
	return issuer, clientID
}

// StartLogin begins a sign-in and returns once the code is known (or after a few
// seconds, when the page should keep polling). Empty issuer, client id or Fossil
// user fall back to what is stored for the host.
func StartLogin(address, issuer, clientID, fossilUser, fossilPassword string) (LoginView, error) {
	host, err := LoginHost(address)
	if err != nil {
		return LoginView{}, err
	}
	// a server that connects apps itself needs no code to type, whatever was filled in
	if endpoint := appSignInFor(address); endpoint != "" {
		return startAppSignIn(host, endpoint)
	}
	issuer, clientID = serverDefaults(address, host, issuer, clientID)
	loginMu.Lock()
	if login != nil && login.view.Active {
		loginMu.Unlock()
		return LoginView{}, errors.New("a sign-in is already waiting for approval; finish it or cancel it first")
	}
	st := SSOStore()
	e, _ := st.Get(host)
	set := func(dst *string, v string) {
		if v = strings.TrimSpace(v); v != "" {
			*dst = v
		}
	}
	set(&e.Issuer, issuer)
	set(&e.ClientID, clientID)
	set(&e.FossilUser, fossilUser)
	if fossilPassword != "" {
		e.FossilPassword = fossilPassword
	}
	if e.Issuer == "" || e.ClientID == "" {
		loginMu.Unlock()
		return LoginView{}, errors.New("the first sign-in to " + host + " needs the login service's address (issuer) and the client name")
	}
	if u, err := url.Parse(e.Issuer); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		loginMu.Unlock()
		return LoginView{}, errors.New("the issuer must be an address such as https://login.example.org/realms/main")
	}
	ctx, cancel := context.WithTimeout(context.Background(), LoginTimeout)
	run := &loginRun{cancel: cancel, deadline: time.Now().Add(LoginTimeout), done: make(chan struct{})}
	run.view = LoginView{Active: true, Host: host, Hint: sso.SignOutHint}
	login = run
	loginMu.Unlock()

	announced := make(chan struct{})
	go func() {
		defer close(run.done)
		defer cancel()
		err := sso.DeviceLogin(ctx, st, host, e, func(code, uri, full string) {
			loginMu.Lock()
			run.view.Code, run.view.URL, run.view.FullURL = code, uri, full
			loginMu.Unlock()
			open := full
			if open == "" {
				open = uri
			}
			if u, err := url.Parse(open); err == nil && (u.Scheme == "https" || u.Scheme == "http") {
				OpenLoginPage(open)
			}
			close(announced) // StartLogin returns after the page was asked to open
		})
		if err == nil {
			supersede(host) // before the page is told the sign-in is done
		}
		loginMu.Lock()
		run.view.Active = false
		if err != nil {
			run.view.Error = err.Error()
			if errors.Is(ctx.Err(), context.Canceled) {
				run.view.Error = "cancelled"
			} else if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				run.view.Error = "the sign-in was not approved in time; start again"
			}
		} else {
			run.view.Done = true
		}
		loginMu.Unlock()
		select { // an error before the code: let StartLogin stop waiting
		case <-announced:
		default:
			close(announced)
		}
	}()
	select {
	case <-announced:
	case <-time.After(15 * time.Second):
	}
	return LoginProgress(), nil
}

// LoginProgress is the state of the current or last sign-in.
func LoginProgress() LoginView {
	loginMu.Lock()
	defer loginMu.Unlock()
	if login == nil {
		return LoginView{}
	}
	v := login.view
	if v.Active {
		if left := time.Until(login.deadline); left > 0 {
			v.Left = int(left.Round(time.Second) / time.Second)
		}
	}
	return v
}

// CancelLogin stops a sign-in that is waiting.
func CancelLogin() LoginView {
	loginMu.Lock()
	run := login
	loginMu.Unlock()
	if run != nil {
		run.cancel()
		select {
		case <-run.done:
		case <-time.After(5 * time.Second):
		}
	}
	return LoginProgress()
}

// ReopenLoginPage opens the approval page of the sign-in that is waiting.
func ReopenLoginPage() {
	v := LoginProgress()
	open := v.FullURL
	if open == "" {
		open = v.URL
	}
	if u, err := url.Parse(open); v.Active && err == nil && (u.Scheme == "https" || u.Scheme == "http") {
		OpenLoginPage(open)
	}
}

func openInBrowser(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", u)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	_ = c.Start()
}
