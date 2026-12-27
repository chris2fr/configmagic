package core

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// MyRequest is something the person asked of the Hub, and where it stands.
type MyRequest struct {
	Kind  string `json:"kind"`  // "access" or "project"
	Name  string `json:"name"`
	State string `json:"state"` // "waiting", "accepted", "refused" or "failed"
	Date  string `json:"date"`
}

// MyRequests is what the person signed in has asked for. "unsupported" says the Hub is too
// old to tell: the request pages in the browser are then the way.
func MyRequests() (map[string]any, error) {
	call, err := hubRequests()
	if err != nil {
		return nil, err
	}
	var out struct {
		Requests  []MyRequest `json:"requests"`
		MayCreate bool        `json:"may_create"`
	}
	status, err := call("GET", "/mine", "", &out)
	switch {
	case status == http.StatusNotFound:
		return map[string]any{"unsupported": true}, nil
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return nil, errors.New("sign in to the Hub first (My account)")
	case err != nil || status != http.StatusOK:
		return nil, errors.New("the Hub could not be asked")
	}
	return map[string]any{"requests": out.Requests, "may_create": out.MayCreate}, nil
}

// AskAccess asks to be let into a project of the Hub.
func AskAccess(project, message string) error {
	project = strings.TrimSpace(project)
	if project == "" {
		return errors.New("name the project")
	}
	return askHubFor("", map[string]string{"project": project, "message": message, "service": ""})
}

// AskNewProject asks the Hub for a new project.
func AskNewProject(name, description, visibility string) error {
	return askHubFor("/new-project", map[string]string{"name": strings.TrimSpace(name), "description": description, "visibility": visibility})
}

func askHubFor(at string, what map[string]string) error {
	call, err := hubRequests()
	if err != nil {
		return err
	}
	body, _ := json.Marshal(what)
	status, err := call("POST", at, string(body), nil)
	if msg := RequestProblem(status); msg != "" {
		return errors.New(msg)
	}
	if err != nil {
		return errors.New("the Hub could not be asked")
	}
	return nil
}

// RequestProblem says in words why the Hub did not take a request; "" when it did.
func RequestProblem(status int) string {
	switch status {
	case http.StatusOK:
		return ""
	case http.StatusBadRequest:
		return "the Hub does not accept that name"
	case http.StatusConflict:
		return "that name is taken"
	case http.StatusTooManyRequests:
		return "too many requests: try again later"
	case http.StatusNotFound:
		return "this Hub does not take that request"
	case http.StatusUnauthorized, http.StatusForbidden:
		return "sign in to the Hub first (My account)"
	}
	return "the Hub could not be asked"
}
