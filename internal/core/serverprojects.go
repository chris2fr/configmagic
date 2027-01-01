package core

import (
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

// DefaultAdminSite answers for DefaultServer, which may not say so itself (it can be plain Fossil).
const DefaultAdminSite = "https://configmagic.com/admin/"

// ServerProject is a project on the hub server that this person may clone.
type ServerProject struct {
	Name        string `json:"name"` // the name it would have here
	Path        string `json:"path"` // its name on the server
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url"`
	Local       string `json:"local,omitempty"`      // the name of its copy on this computer, "" for none
	Visibility  string `json:"visibility,omitempty"` // "public", "protected" or "private"; "" when the server does not say
	Mine        string `json:"mine,omitempty"`       // on its team: "private", "shared", "protected", "team" or "public"
	Color       string `json:"color,omitempty"`      // of its icon, when it chose one
	Logo        string `json:"logo,omitempty"`       // a data: address
	Size        int64  `json:"size,omitempty"`       // of its repository on the server, in bytes
}

// ServerProjects is the answer of the hub server.
type ServerProjects struct {
	Server   string          `json:"server"`
	SignIn   bool            `json:"sign_in"`           // nothing can be listed until the person signs in
	Address  string          `json:"address,omitempty"` // where to sign in
	Problem  string          `json:"problem,omitempty"` // why there is no list, when signing in is not the reason
	Projects []ServerProject `json:"projects"`
	Ask      []ServerProject `json:"ask,omitempty"` // protected projects this person may ask to join
}

// the projects of the last listings, so that the page names one without giving its address
var listed sync.Map

// ListedProject is a server project of the last listing, by its name on the server.
func ListedProject(path string) (ServerProject, bool) {
	v, ok := listed.Load(path)
	if !ok {
		return ServerProject{}, false
	}
	return v.(ServerProject), true
}

// ListServerProjects lists the projects of the hub server (Settings, else Configmagic's) that the
// person may use, saying which of them have a copy here. Nothing is asked of any server unless they have signed
// in to it: without a sign-in the answer only says so.
func ListServerProjects() ServerProjects {
	hub := CloneBase()
	out := ServerProjects{Server: hub, Projects: []ServerProject{}}
	u, err := url.Parse(hub)
	if err != nil || u.Host == "" {
		return out
	}
	admin, _ := AdminSite()
	stored := func(address string) bool {
		a, err := url.Parse(address)
		return err == nil && a.Host != "" && SignedInFor(a.Host)
	}
	if !stored(hub) && !stored(admin) {
		out.SignIn, out.Address = true, hub
		if admin != "" {
			out.Address = strings.TrimRight(admin, "/") + "/"
		}
		return out
	}
	var places []string // where a list may be had, the hub's own word first
	if info, err := Discover(u.Scheme + "://" + u.Host); err == nil {
		if info.Projects != "" {
			places = append(places, info.Projects)
		}
		if admin == "" && info.Admin != "" {
			admin, _ = AdminURL(info.Admin)
		}
	}
	if admin != "" {
		places = append(places, strings.TrimRight(admin, "/")+"/api/projects")
	}
	out.Problem = errors.New("this server gives no list of projects").Error()
	have := LoadRegistry()
	// a project already here may go by another name: its server address tells
	cloned := map[string]string{} // its address: the name of the copy here
	for name, dir := range have {
		if r, err := GetRemote(dir); err == nil {
			if k := remoteKey(r); k != "" {
				cloned[k] = name
			}
		}
	}
	for _, place := range places {
		a, err := url.Parse(place)
		if err != nil || a.Host == "" || (a.Scheme != "https" && !(a.Scheme == "http" && isLoopbackHost(a.Hostname()))) {
			continue
		}
		tok, _, err := TokenFor(context.Background(), a.Host)
		if err != nil {
			out.SignIn, out.Address, out.Problem = true, a.Scheme+"://"+a.Host+"/", ""
			continue
		}
		req, _ := http.NewRequest("GET", place, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Accept", "application/json")
		resp, err := adminHTTP.Do(req)
		if err != nil {
			out.Problem = fmt.Errorf("cannot reach %s: %v", a.Host, err).Error()
			continue
		}
		var list struct {
			Projects []struct {
				Name        string `json:"name"`
				Title       string `json:"title"`
				Description string `json:"description"`
				Role        string `json:"role"`
				Visibility  string `json:"visibility"`
				CloneURL    string `json:"clone_url"`
				Mine        string `json:"mine"`
				Color       string `json:"color"`
				Logo        string `json:"logo"`
				Size        int64  `json:"size"`
			} `json:"projects"`
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&list)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || err != nil {
			out.Problem = fmt.Errorf("%s did not send its list of projects (it answered %v)", a.Host, resp.StatusCode).Error()
			continue
		}
		out.SignIn, out.Address, out.Problem = false, "", ""
		taken := map[string]bool{}
		for _, p := range list.Projects {
			name := keyFromServer(p.Name, hub)
			if taken[name] {
				name = Slug(strings.ReplaceAll(p.Name, "/", "-"))
			}
			taken[name] = true
			if name != "" && p.Role == "visitor" && p.Visibility == "protected" {
				out.Ask = append(out.Ask, ServerProject{Name: name, Path: p.Name, Title: p.Title, Description: p.Description, Visibility: p.Visibility})
			}
			if name == "" || (p.Role == "visitor" && p.Visibility != "public") {
				continue // listed only so that access can be asked for
			}
			address := projectAddress(p.CloneURL, hub, p.Name)
			if checkURL(address) != nil {
				continue
			}
			local := cloned[remoteKey(address)]
			if local == "" && have[name] != "" {
				continue // another project of that name is here: it is under "Local", to be linked
			}
			found := ServerProject{Name: name, Path: p.Name, Title: p.Title, Description: p.Description, URL: address, Local: local, Visibility: p.Visibility, Mine: p.Mine, Color: p.Color, Logo: p.Logo, Size: p.Size}
			listed.Store(found.Path, found)
			out.Projects = append(out.Projects, found)
		}
		return out
	}
	return out
}

// keyFromServer is the name the person knows a server project by, and so its name here and
// its file name. The server keeps some projects in a folder named like its own host
// (fossil/chris, also written fossil~chris, on fossil.example.org): that folder is not part
// of the name.
func keyFromServer(name, hub string) string {
	name = strings.ReplaceAll(name, "~", "/")
	if u, err := url.Parse(hub); err == nil {
		if folder := serverFolder(u); folder != "" {
			name = strings.TrimPrefix(name, folder+"/")
		}
	}
	return Slug(strings.ReplaceAll(name, "/", "-"))
}

// serverFolder is the folder of projects that is not part of their names: the one named like
// the server's own host, and on Configmagic's hub the folder it had as fossil.configmagic.com.
func serverFolder(u *url.URL) string {
	if isDefaultServer(u.Host) {
		return "fossil"
	}
	folder, _, _ := strings.Cut(u.Hostname(), ".")
	return folder
}

// projectAddress is where a listed project is served. The administration server lists a
// project kept in a folder as "fossil/essai", while fossil.example.org serves it as /essai: a
// first folder named like the hub's own host is not part of the address.
func projectAddress(cloneURL, hub, name string) string {
	address := cloneURL
	if address == "" {
		address = strings.TrimRight(hub, "/") + "/" + name
	}
	u, err := url.Parse(address)
	if err != nil {
		return address
	}
	folder := serverFolder(u)
	for _, under := range []string{"/", "/f/"} { // the hub serves projects under /f/
		if strings.HasPrefix(name, folder+"/") && strings.HasPrefix(u.Path, under+folder+"/") {
			u.Path, u.RawPath = under+strings.TrimPrefix(u.Path, under+folder+"/"), ""
			return u.String()
		}
	}
	return address
}

// remoteKey is what two addresses of the same project share: the host and the project's path,
// whatever the scheme, the user name or a trailing slash. "" for what is no server address.
func remoteKey(address string) string {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Host == "" {
		return ""
	}
	host, path := strings.ToLower(u.Host), strings.TrimSuffix(strings.Trim(u.Path, "/"), ".fossil")
	// Configmagic's server had another name, and another path, for the same projects
	if isDefaultServer(host) {
		if d, err := url.Parse(DefaultServer); err == nil {
			host, path = d.Host, strings.TrimPrefix(strings.TrimPrefix(path, "f/"), "fossil/")
		}
	}
	return host + "/" + path
}

// defaultNewProjectPage is where Configmagic's hub takes requests for new projects.
const defaultNewProjectPage = "https://configmagic.com/admin/permissions/new"

// NewProjectPage is the page of the hub server where a new project is asked for.
func NewProjectPage() (string, error) {
	hub := CloneBase()
	if strings.TrimRight(hub, "/") == strings.TrimRight(DefaultServer, "/") {
		return defaultNewProjectPage, nil
	}
	none := errors.New("this server has no page to ask for a new project")
	u, err := url.Parse(hub)
	if err != nil || u.Host == "" {
		return "", none
	}
	info, err := Discover(u.Scheme + "://" + u.Host)
	if err != nil || info.RequestAccess == "" {
		return "", none
	}
	return strings.TrimRight(info.RequestAccess, "/") + "/nouveau", nil
}

// AskOnServer points a new project at its future address on the hub server and gives the page
// where it is asked for. Nothing is sent: the person fills in that page, then publishes.
func AskOnServer(dir, name string) (string, error) {
	page, err := NewProjectPage()
	if err != nil {
		return "", err
	}
	if _, err := SetRemote(dir, strings.TrimRight(CloneBase(), "/")+"/"+Slug(name)); err != nil {
		return "", err
	}
	// the page may fill in its form from this
	q := url.Values{"project": {Slug(name)}}
	if p, err := GetProject(dir); err == nil {
		if p.Name != "" && p.Name != name {
			q.Set("title", p.Name)
		}
		if p.Description != "" && len(p.Description) <= 900 {
			q.Set("description", p.Description)
		}
	}
	return page + "?" + q.Encode(), nil
}

// PublicProjects lists what anyone may read on the hub server, without any sign-in. A server
// that cannot say (an older hub, plain Fossil) is an error, and the page offers its web page.
func PublicProjects() ([]ServerProject, error) {
	hub := CloneBase()
	u, err := url.Parse(hub)
	if err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname()))) {
		return nil, errors.New("this server gives no list of projects")
	}
	req, _ := http.NewRequest("GET", u.Scheme+"://"+u.Host+"/api/public", nil)
	req.Header.Set("Accept", "application/json")
	resp, err := adminHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cannot reach %s: %v", u.Host, err)
	}
	defer resp.Body.Close()
	var list struct {
		Projects []struct {
			Name        string `json:"name"`
			Title       string `json:"title"`
			Description string `json:"description"`
			CloneURL    string `json:"clone_url"`
			Color       string `json:"color"`
			Logo        string `json:"logo"`
		} `json:"projects"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&list) != nil {
		return nil, errors.New("this server gives no list of projects")
	}
	out := []ServerProject{}
	for _, p := range list.Projects {
		address := projectAddress(p.CloneURL, hub, p.Name)
		name := keyFromServer(p.Name, hub)
		if name == "" || checkURL(address) != nil {
			continue
		}
		out = append(out, ServerProject{Name: name, Path: p.Name, Title: p.Title, Description: p.Description, URL: address, Visibility: "public", Color: p.Color, Logo: p.Logo})
	}
	return out, nil
}
