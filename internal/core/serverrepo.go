package core

// The project's pages on its server (tickets, wiki, chat, forum, files…), for the desktop
// app's "Base" views: the same requests the phone app makes, with the stored sign-in.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// ServerRepo is a project on a server that has Configmagic's interface.
type ServerRepo struct {
	Site    string // the administration site, without a final slash
	Project string // the project's name there
}

// NeedSignIn says where to sign in before anything can be asked of a server.
type NeedSignIn struct{ Address string }

func (e *NeedSignIn) Error() string { return "sign in to the server first" }

var serverRepos sync.Map // the checkout's server address -> ServerRepo

// RepositoryFile is the repository file behind a checkout.
func RepositoryFile(dir string) (string, error) {
	out, err := RunFossil(dir, "info")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(line, "repository:"); ok {
			return strings.TrimSpace(v), nil
		}
	}
	return "", errors.New("this folder is not a project")
}

// oldServers are names Configmagic's server had, which it still answers: existing working
// copies have them as their remote.
var oldServers = map[string]string{"fossil.configmagic.com": "configmagic.com", "hub.configmagic.com": "configmagic.com"}

// isDefaultServer says whether host is the default server, under its name or an old one.
func isDefaultServer(host string) bool {
	def, err := url.Parse(DefaultServer)
	return err == nil && (strings.EqualFold(def.Host, host) || strings.EqualFold(def.Host, oldServers[strings.ToLower(host)]))
}

// adminSiteFor is the administration site of the server at address, never one of another server:
// a sign-in is only ever sent where it belongs.
func adminSiteFor(address *url.URL) string {
	if isDefaultServer(address.Host) {
		return strings.TrimRight(DefaultAdminSite, "/")
	}
	if info, err := Discover(address.Scheme + "://" + address.Host); err == nil && info.Admin != "" {
		if a, err := AdminURL(info.Admin); err == nil {
			return a
		}
	}
	// the Hub named in Settings, for its own projects
	if hub, err := url.Parse(CloneBase()); err == nil && strings.EqualFold(hub.Host, address.Host) {
		if a, err := AdminSite(); err == nil {
			return a
		}
	}
	return ""
}

// HubRepo is the Hub's own project, asked for by name: its chat is everyone's, while the
// server lists the project only to its members.
func HubRepo(web string) (ServerRepo, error) {
	u, err := url.Parse(web)
	if err != nil || (u.Scheme != "https" && !isLoopbackHost(u.Hostname())) || adminSiteFor(u) == "" {
		return ServerRepo{}, ErrNotListed
	}
	return ServerRepo{Site: adminSiteFor(u), Project: "hub"}, nil
}

// FindServerRepo finds the checkout's project on its server.
func FindServerRepo(dir string) (ServerRepo, error) {
	web, err := RemoteUIURL(dir)
	if err != nil {
		return ServerRepo{}, err
	}
	return FindServerRepoAt(web)
}

// FindServerRepoAt finds the project served at the address web (without credentials).
func FindServerRepoAt(web string) (ServerRepo, error) {
	if v, ok := serverRepos.Load(web); ok {
		return v.(ServerRepo), nil
	}
	u, err := url.Parse(web)
	if err != nil || (u.Scheme != "https" && !isLoopbackHost(u.Hostname())) {
		return ServerRepo{}, errors.New("this project's server has no Configmagic pages: it can be used in Local")
	}
	site := adminSiteFor(u)
	if site == "" {
		return ServerRepo{}, errors.New("this project's server has no Configmagic pages: it can be used in Local")
	}
	status, _, data, err := serverRequest(site, "GET", "/api/projects", nil)
	if err != nil {
		return ServerRepo{}, err
	}
	var list struct {
		Projects []struct {
			Name     string `json:"name"`
			CloneURL string `json:"clone_url"`
		} `json:"projects"`
	}
	if status != http.StatusOK || json.Unmarshal(data, &list) != nil {
		return ServerRepo{}, fmt.Errorf("%s did not send its list of projects (it answered %v)", site, status)
	}
	for _, p := range list.Projects {
		if remoteKey(projectAddress(p.CloneURL, u.Scheme+"://"+u.Host+"/", p.Name)) == remoteKey(web) {
			found := ServerRepo{Site: site, Project: p.Name}
			serverRepos.Store(web, found)
			return found, nil
		}
	}
	return ServerRepo{}, ErrNotListed
}

// Request asks one thing about the project: GET /api/repo/<what>?…, or POST with a JSON body.
// The project's name is filled in.
func (r ServerRepo) Request(what string, params url.Values, body map[string]any) (int, string, []byte, error) {
	if status, data, done, err := r.live(what, params, body); done {
		return status, "application/json", data, err
	}
	if body != nil {
		body["project"] = r.Project
		b, err := json.Marshal(body)
		if err != nil {
			return 0, "", nil, err
		}
		return serverRequest(r.Site, "POST", "/api/repo/"+what, b)
	}
	q := url.Values{}
	for k, v := range params {
		q[k] = v
	}
	q.Set("project", r.Project)
	status, kind, data, err := serverRequest(r.Site, "GET", "/api/repo/"+what+"?"+q.Encode(), nil)
	if what == "wait" && err == nil && status == http.StatusOK {
		var offer struct {
			Socket bool `json:"socket"`
		}
		if json.Unmarshal(data, &offer) == nil && offer.Socket {
			_ = r.openSocket(context.Background()) // if it fails, the plain requests go on
		}
	}
	return status, kind, data, err
}

func serverRequest(site, method, path string, body []byte) (int, string, []byte, error) {
	u, err := url.Parse(site)
	if err != nil {
		return 0, "", nil, err
	}
	signIn := &NeedSignIn{Address: site + "/"}
	tok, _, err := TokenFor(context.Background(), u.Host)
	if err != nil {
		return 0, "", nil, signIn
	}
	req, err := http.NewRequest(method, site+path, bytes.NewReader(body))
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Requested-With", "configmagic")
	}
	resp, err := adminHTTP.Do(req)
	if err != nil {
		return 0, "", nil, fmt.Errorf("cannot reach %s: %v", u.Host, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 60<<20))
	if err != nil {
		return 0, "", nil, fmt.Errorf("cannot reach %s: %v", u.Host, err)
	}
	// the sign-in gate answers with a redirect or a page of its own
	if resp.StatusCode >= 300 && resp.StatusCode < 400 || resp.StatusCode == http.StatusUnauthorized {
		return 0, "", nil, signIn
	}
	return resp.StatusCode, resp.Header.Get("Content-Type"), data, nil
}
