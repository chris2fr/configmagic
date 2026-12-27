package adminsrv

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProjectAPI(t *testing.T) {
	for in, want := range map[string]string{
		"users": "users", "users/create": "users/create",
		"access/emails/add": "emails/add", "access/keys": "keys", "settings/skin/apply": "skin/apply",
		"downloads": "repo/uv", "downloads/add": "repo/uv/add",
		"tickets": "repo/tickets", "wiki/save": "repo/wiki/save",
		// only the words listed are taken out from under access/ and settings/
		"access/users/delete": "repo/access/users/delete", "settings/trash/put": "repo/settings/trash/put",
	} {
		if got := projectAPI(in); got != want {
			t.Errorf("%s: %s, wanted %s", in, got, want)
		}
	}
}

// The address says which project is changed, whatever the body names.
func TestInProject(t *testing.T) {
	for _, body := range []string{`{"email":"a@example.org"}`, `{"project":"other","email":"a@example.org"}`, `{"Project":"other","email":"a@example.org"}`} {
		r := httptest.NewRequest(http.MethodPost, "/x?project=other", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if !inProject(httptest.NewRecorder(), r, "essai") {
			t.Fatalf("%s: refused", body)
		}
		got, _ := io.ReadAll(r.Body)
		if strings.Contains(string(got), "other") || !strings.Contains(string(got), `"project":"essai"`) || r.URL.Query().Get("project") != "essai" {
			t.Errorf("%s: sent on as %s?%s", body, got, r.URL.RawQuery)
		}
	}
}
