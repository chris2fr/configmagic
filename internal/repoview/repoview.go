// Package repoview answers the desktop app's "Base" views, from the project's repository on
// this computer or from its server: one set of requests for both.
package repoview

import (
	"bytes"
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

// What may be asked: true for what changes something.
var requests = map[string]bool{
	"home": false, "history": false, "checkin": false, "files": false, "file": false, "branches": false,
	"tags": false, "tickets": false, "ticket": false, "wiki": false, "page": false, "forum": false,
	"thread": false, "chat": false,
	"ticket/save": true, "wiki/save": true, "wiki/rename": true, "wiki/delete": true,
	"forum/save": true, "forum/act": true, "chat/send": true,
}

// Call is one request. Where is "local" or "remote". Params go with a reading request; body,
// given for the ones that change something, is what to change.
type Call struct {
	Where  string            `json:"where"`
	What   string            `json:"what"`
	Params map[string]string `json:"params"`
	Body   map[string]any    `json:"body"`
}

// Info says which of the two the project offers.
func Info(dir string) map[string]any {
	remote, err := core.RemoteUIURL(dir)
	if err != nil {
		remote = ""
	}
	return map[string]any{"remote": remote}
}

// Do answers a call about the project in dir. A server that wants a sign-in first is not an
// error: the answer says where to sign in.
func Do(dir string, c Call) (json.RawMessage, error) {
	writes, known := requests[c.What]
	if !known {
		return nil, errors.New("unknown request")
	}
	if writes != (c.Body != nil) {
		return nil, errors.New("unknown request")
	}
	status, _, data, err := ask(dir, c.Where, c.What, c.Params, c.Body)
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
	if writes && c.Where == "local" && core.SyncMode(dir) != "off" {
		go func() { _, _ = core.SyncGroup(dir) }() // as after a commit; the Server tab shows how it went
	}
	return data, nil
}

// File is one file of the project at a branch, tag or check-in, with its name.
func File(dir, where, ref, name string) ([]byte, string, error) {
	status, _, data, err := ask(dir, where, "download", map[string]string{"ref": ref, "name": name}, nil)
	if err != nil {
		return nil, "", err
	}
	if status != http.StatusOK {
		return nil, "", refusal(status, data)
	}
	base := name[strings.LastIndexByte(name, '/')+1:]
	if base == "" || base == "." || base == ".." || strings.ContainsAny(base, "\\\x00") {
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
			return errors.New("the server does not have this yet: it needs a newer ConfigMagic")
		}
		return errors.New("the server refused the request")
	}
	return errors.New(out.Error)
}

func ask(dir, where, what string, params map[string]string, body map[string]any) (int, string, []byte, error) {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	switch where {
	case "remote":
		repo, err := core.FindServerRepo(dir)
		if err != nil {
			return 0, "", nil, err
		}
		return repo.Request(what, q, body)
	case "local":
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
