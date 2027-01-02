// Package repoview answers the desktop app's "Base" views, from the project's repository on
// this computer or from its server: one set of requests for both.
package repoview

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/core"
)

const hubProject = "hub" // as adminsrv.HubProject

func hubWeb() string { return strings.TrimRight(core.CloneBase(), "/") + "/" + hubProject }

// What may be asked: true for what changes something.
var requests = map[string]bool{
	"home": false, "search": false, "find": false, "history": false, "checkin": false, "files": false, "file": false, "branches": false,
	"tags": false, "tickets": false, "ticket": false, "wiki": false, "page": false, "forum": false,
	"thread": false, "chat": false, "wait": false,
	"ticket/save": true, "ticket/attach": true, "wiki/save": true, "wiki/rename": true, "wiki/delete": true,
	"forum/save": true, "forum/act": true, "chat/send": true,
	"uv": false, "uv/add": true, "uv/delete": true, "uv/sync": true, "uv/copy": true,
}

// Call is one request. Where is "local" or "remote". Params go with a reading request; body,
// given for the ones that change something, is what to change.
type Call struct {
	Where  string            `json:"where"`
	What   string            `json:"what"`
	Params map[string]string `json:"params"`
	Body   map[string]any    `json:"body"`
}

// Target is the project asked about: a copy on this computer, or only an address on a server
// (a project not cloned, or whose copy is gone).
type Target struct{ Dir, Web string }

// Resolve turns what the page names into a target: a project of the list, or with server set,
// a project of the server's listing by its name there.
func Resolve(group, server string) (Target, error) {
	if server != "" {
		p, ok := core.ListedProject(server)
		// the Hub's own project, for its chat: everyone signed in may read it there, listed
		// or not, and the Hub decides what they may do
		if !ok && server == hubProject {
			return Target{Web: hubWeb()}, nil
		}
		if !ok {
			return Target{}, errors.New("the server does not list this project for your account")
		}
		return Target{Web: p.URL}, nil
	}
	dir, err := core.GroupDir(group)
	if err != nil {
		return Target{}, err
	}
	if st := core.ProjectState(group, dir); st.Missing != "" {
		return Target{Web: st.Remote}, nil
	}
	return Target{Dir: dir}, nil
}

// Info says which of the two the project offers.
func Info(t Target) map[string]any {
	remote := t.Web
	if t.Dir != "" {
		var err error
		if remote, err = core.RemoteUIURL(t.Dir); err != nil {
			remote = ""
		}
	}
	return map[string]any{"remote": remote, "local": t.Dir != ""}
}

// Do answers a call about the project. A server that wants a sign-in first is not an
// error: the answer says where to sign in.
func Do(t Target, c Call) (json.RawMessage, error) {
	writes, known := requests[c.What]
	if !known {
		return nil, errors.New("unknown request")
	}
	if writes != (c.Body != nil) {
		return nil, errors.New("unknown request")
	}
	// between this computer's repository and the server: nothing to ask of either
	if c.What == "uv/sync" {
		if c.Where != "local" || t.Dir == "" {
			return nil, errors.New("this project has no copy on this computer")
		}
		if _, err := core.SyncDownloads(t.Dir); err != nil {
			return nil, err
		}
		return json.Marshal(map[string]any{"ok": true})
	}
	what, body := c.What, c.Body
	// one unversioned file from the other side to this one, so that the page need not carry it
	if what == "uv/copy" {
		if t.Dir == "" {
			return nil, errors.New("this project has no copy on this computer")
		}
		name, _ := body["name"].(string)
		as, _ := body["as"].(string)
		if as == "" {
			as = name
		}
		from := "local"
		if c.Where == "local" {
			from = "remote"
		}
		data, _, err := File(t, from, UvRef, name)
		var signIn *core.NeedSignIn
		if errors.As(err, &signIn) {
			return json.Marshal(map[string]any{"signin": signIn.Address})
		}
		if err != nil {
			return nil, err
		}
		what, body = "uv/add", map[string]any{"name": as, "data": base64.StdEncoding.EncodeToString(data)}
	}
	status, _, data, err := ask(t, c.Where, what, c.Params, body)
	var signIn *core.NeedSignIn
	if errors.As(err, &signIn) {
		return json.Marshal(map[string]any{"signin": signIn.Address})
	}
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, refusal(status, data)
	}
	if !json.Valid(data) {
		return nil, errors.New("the server's answer is not valid")
	}
	if writes && c.Where == "local" && core.SyncMode(t.Dir) != "off" {
		dir := t.Dir
		sync := core.SyncGroup // as after a commit; the Server tab shows how it went
		if !strings.HasPrefix(c.What, "uv/") {
			go func() { _, _ = sync(dir) }()
		}
	}
	return data, nil
}

// UvRef, given to File as the ref, asks for an unversioned file (a download of the project).
// No branch or tag can have this name.
const UvRef = ":uv"

// TicketRef followed by a ticket's id asks for a file attached to that ticket.
const TicketRef = ":ticket:"

// File is one file of the project at a branch, tag or check-in, with its name.
func File(t Target, where, ref, name string) ([]byte, string, error) {
	what, params := "download", map[string]string{"ref": ref, "name": name}
	if ref == UvRef {
		what = "uv/file"
	} else if id, ok := strings.CutPrefix(ref, TicketRef); ok {
		what, params = "ticket/file", map[string]string{"id": id, "name": name}
	}
	status, _, data, err := ask(t, where, what, params, nil)
	if err != nil {
		return nil, "", err
	}
	if status != http.StatusOK {
		return nil, "", refusal(status, data)
	}
	base := name[strings.LastIndexByte(name, '/')+1:]
	if base == "" || base == "." || base == ".." || strings.ContainsAny(base, "\\:\x00") {
		return nil, "", errors.New("unknown request")
	}
	return data, base, nil
}

// Attachment is the header under which a browser saves a file.
func Attachment(name string) string {
	return mime.FormatMediaType("attachment", map[string]string{"filename": name})
}

func refusal(status int, data []byte) error {
	var out struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(data, &out) != nil || out.Error == "" {
		if status == http.StatusNotFound {
			return errors.New("the server does not have this yet: it needs a newer Configmagic")
		}
		return errors.New("the server refused the request")
	}
	return errors.New(out.Error)
}

func ask(t Target, where, what string, params map[string]string, body map[string]any) (int, string, []byte, error) {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	switch where {
	case "remote":
		var repo core.ServerRepo
		var err error
		if t.Dir != "" {
			repo, err = core.FindServerRepo(t.Dir)
		} else {
			repo, err = core.FindServerRepoAt(t.Web)
			if errors.Is(err, core.ErrNotListed) && t.Web == hubWeb() {
				repo, err = core.HubRepo(t.Web)
			}
		}
		if err != nil {
			return 0, "", nil, err
		}
		return repo.Request(what, q, body)
	case "local":
		dir := t.Dir
		if dir == "" {
			return 0, "", nil, errors.New("this project has no copy on this computer")
		}
		if strings.HasPrefix(what, "chat") {
			return 0, "", nil, errors.New("the chat lives on the server: switch to Remote")
		}
		file, err := core.RepositoryFile(dir)
		if err != nil {
			return 0, "", nil, err
		}
		// the default user of the checkout, else the person at this computer, else the owner
		set, err := core.RunFossil(dir, "user", "default")
		if err != nil {
			set = ""
		}
		user, err := adminsrv.LocalUser(file, strings.TrimSpace(set), os.Getenv("FOSSIL_USER"), os.Getenv("USER"), os.Getenv("USERNAME"))
		if err != nil {
			return 0, "", nil, err
		}
		var req *http.Request
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				return 0, "", nil, err
			}
			req = httptest.NewRequest("POST", "/api/repo/"+what, bytes.NewReader(b))
			req.Header.Set("X-Requested-With", "configmagic")
		} else {
			q.Set("project", "local")
			req = httptest.NewRequest("GET", "/api/repo/"+what+"?"+q.Encode(), nil)
		}
		w := httptest.NewRecorder()
		adminsrv.Local(file, user).ServeHTTP(w, req)
		res := w.Result()
		data, err := io.ReadAll(res.Body)
		return res.StatusCode, res.Header.Get("Content-Type"), data, err
	}
	return 0, "", nil, errors.New("unknown request")
}
