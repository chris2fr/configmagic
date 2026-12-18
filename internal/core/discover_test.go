package core

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiscover(t *testing.T) {
	body := `{"name":"Team","server":"configmagic-server","version":"1.2","api":["1"],
	  "signin":{"type":"oidc","issuer":"https://sso.example.org/realms/t","client_id":"configmagic-cli"},
	  "admin":"https://admin.example.org/","request_access":"javascript:alert(1)","projects":"/api/projects"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/configmagic":
			w.Write([]byte(body))
		case "/other":
			http.Redirect(w, r, "https://elsewhere.example/x", 302)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	si, err := Discover(srv.URL + "/some/path")
	if err != nil {
		t.Fatal(err)
	}
	if si.Name != "Team" || si.SignIn.Type != "oidc" || si.SignIn.ClientID != "configmagic-cli" || si.Admin != "https://admin.example.org/" ||
		si.RequestAccess != "" || si.Projects != srv.URL+"/api/projects" {
		t.Errorf("%+v", si)
	}
	// not a ConfigMagic server / wrong version / bad address
	body = `{"server":"nginx"}`
	if _, err := Discover(srv.URL); err == nil || !strings.Contains(err.Error(), "does not say it is a ConfigMagic server") {
		t.Errorf("%v", err)
	}
	body = `{"server":"configmagic-server","api":["2"]}`
	if _, err := Discover(srv.URL); err == nil || !strings.Contains(err.Error(), "speaks version") {
		t.Errorf("%v", err)
	}
	body = `{"server":"configmagic-server","api":["1"],"signin":{"type":"password"},"projects":"//evil.example/x"}`
	if si, err := Discover(srv.URL); err != nil || si.SignIn.Type != "none" || si.Projects != "" {
		t.Errorf("%+v %v", si, err)
	}
	for _, bad := range []string{"", "ftp://x", "http://example.org", "https://u:p@example.org", "nonsense"} {
		if _, err := Discover(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
