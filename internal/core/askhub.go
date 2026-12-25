package core

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// HubAnswer is what came of asking the Hub for a project of this computer.
type HubAnswer struct {
	// "linked": the Hub has it and it is now this project's server; "requested": the Hub has it
	// and access was asked for; "new": the Hub does not have it; "unsupported": this Hub cannot say.
	State string `json:"state"`
	Name  string `json:"name,omitempty"` // the project's name on the Hub
}

// AskHub looks for this project on the Hub by its Fossil project code, which every copy keeps,
// then links it or asks for access to it. It makes nothing: "new" leaves that to the caller.
func AskHub(dir string) (HubAnswer, error) {
	var out HubAnswer
	file, err := RepositoryFile(dir)
	if err != nil {
		return out, err
	}
	code, err := repoQuery(dir, file, "SELECT value FROM config WHERE name='project-code'")
	if err != nil || len(code) != 1 {
		return out, errors.New("this folder is not a project")
	}
	call, err := hubRequests()
	if err != nil {
		return out, err
	}
	var found struct {
		Match *struct {
			Name     string `json:"name"`
			CloneURL string `json:"clone_url"`
			Access   bool   `json:"access"`
		} `json:"match"`
	}
	status, err := call("GET", "/match?code="+url.QueryEscape(code[0]), "", &found)
	switch {
	case status == http.StatusNotFound:
		return HubAnswer{State: "unsupported"}, nil
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return out, errors.New("sign in to the Hub first (My account)")
	case err != nil || status != http.StatusOK:
		return out, errors.New("the Hub could not be asked")
	case found.Match == nil:
		return HubAnswer{State: "new"}, nil
	}
	m := found.Match
	out.Name = m.Name
	if !m.Access {
		body, _ := json.Marshal(map[string]string{"project": m.Name, "message": "Asked from ConfigMagic by a holder of a copy."})
		if status, err := call("POST", "", string(body), nil); err != nil || status != http.StatusOK {
			return out, errors.New("the Hub could not be asked")
		}
		out.State = "requested"
		return out, nil
	}
	if _, err := SetRemote(dir, projectAddress(m.CloneURL, CloneBase(), m.Name)); err != nil {
		return out, err
	}
	out.State = "linked"
	return out, nil
}

// hubRequests asks the Hub's request pages as the person signed in; at is what follows api/request.
func hubRequests() (func(method, at, body string, into any) (int, error), error) {
	admin, _ := AdminSite()
	a, err := url.Parse(admin)
	if err != nil || a.Host == "" || (a.Scheme != "https" && !(a.Scheme == "http" && isLoopbackHost(a.Hostname()))) {
		return nil, errors.New("no Hub is set: set one in ConfigMagic Settings")
	}
	tok, _, err := TokenFor(context.Background(), a.Host)
	if err != nil {
		return nil, errors.New("sign in to the Hub first (My account)")
	}
	base := strings.TrimRight(admin, "/") + "/api/request"
	return func(method, at, body string, into any) (int, error) {
		req, err := http.NewRequest(method, base+at, strings.NewReader(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Accept", "application/json")
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Requested-With", "configmagic")
		}
		resp, err := adminHTTP.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()
		if into != nil && resp.StatusCode == http.StatusOK {
			err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(into)
		}
		return resp.StatusCode, err
	}, nil
}

// HubAdmin tells whether the person signed in administers the Hub or one of its projects, so
// that administration is only offered to them. Unknown counts as no.
func HubAdmin() bool {
	call, err := hubRequests()
	if err != nil {
		return false
	}
	var who struct {
		Admin bool `json:"admin"`
	}
	status, err := call("GET", "/who", "", &who)
	return err == nil && status == http.StatusOK && who.Admin
}
