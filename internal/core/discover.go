package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ServerInfo is what a ConfigMagic server says about itself at /.well-known/configmagic.
type ServerInfo struct {
	Name          string   `json:"name"`
	Server        string   `json:"server"`
	Version       string   `json:"version"`
	API           []string `json:"api"`
	SignIn        SignIn   `json:"signin"`
	Admin         string   `json:"admin,omitempty"`
	RequestAccess string   `json:"request_access,omitempty"`
	Projects      string   `json:"projects,omitempty"`   // an absolute address once Discover has resolved it
	AppSignIn     string   `json:"app_signin,omitempty"` // where the browser connects an app in one click
	WebSocket     bool     `json:"websocket,omitempty"`  // alpha: the server offers a WebSocket
}

// SignIn says how to sign in: "oidc" or "bearer" (an issuer and the public client id of
// the device flow), or "none".
type SignIn struct {
	Type     string `json:"type"`
	Issuer   string `json:"issuer,omitempty"`
	ClientID string `json:"client_id,omitempty"`
}

// Discover asks a server who it is. A site that is not a ConfigMagic server (a plain Fossil
// server, a web page) answers with an error that says so; it is no reason to stop using it
// by its address. Every address in the answer must be a plain https one (http on this
// machine), or it is dropped.
func Discover(base string) (*ServerInfo, error) {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname()))) {
		return nil, errors.New("a server address must be a plain https address")
	}
	origin := &url.URL{Scheme: u.Scheme, Host: u.Host}
	cl := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || r.URL.Host != origin.Host {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	resp, err := cl.Get(origin.String() + "/.well-known/configmagic")
	if err != nil {
		return nil, fmt.Errorf("cannot reach %s: %v", origin.Host, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s does not say it is a ConfigMagic server (it answered %d); it can still be used by its address", origin.Host, resp.StatusCode)
	}
	var si ServerInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&si); err != nil || si.Server != "configmagic-server" {
		return nil, fmt.Errorf("%s does not say it is a ConfigMagic server; it can still be used by its address", origin.Host)
	}
	// it must be on the server itself: the app gets its token from there
	if a, err := url.Parse(si.AppSignIn); err != nil || a.Host != origin.Host || a.Scheme != origin.Scheme || a.RawQuery != "" || a.User != nil || !strings.HasSuffix(a.Path, "/connect") {
		si.AppSignIn = ""
	}
	ok := false
	for _, v := range si.API {
		if v == "1" {
			ok = true
		}
	}
	if !ok {
		return nil, fmt.Errorf("this server speaks version(s) %s of the ConfigMagic interface and this program speaks 1: update one of them", strings.Join(si.API, ", "))
	}
	if len(si.Name) > 100 || len(si.Version) > 50 {
		return nil, errors.New("the server's answer is not valid")
	}
	si.Admin, si.RequestAccess = safeRequestURL(si.Admin), safeRequestURL(si.RequestAccess)
	si.SignIn.Issuer = safeRequestURL(si.SignIn.Issuer)
	if si.SignIn.Type != "oidc" && si.SignIn.Type != "bearer" {
		si.SignIn = SignIn{Type: "none"}
	}
	if len(si.SignIn.ClientID) > 200 || strings.ContainsAny(si.SignIn.ClientID, " \t\r\n") {
		si.SignIn.ClientID = ""
	}
	if strings.HasPrefix(si.Projects, "/") && !strings.HasPrefix(si.Projects, "//") && len(si.Projects) < 200 {
		si.Projects = origin.String() + si.Projects
	} else {
		si.Projects = ""
	}
	return &si, nil
}

func isLoopbackHost(h string) bool { return h == "localhost" || h == "127.0.0.1" || h == "::1" }
