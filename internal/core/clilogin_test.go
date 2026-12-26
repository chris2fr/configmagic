package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
)

// The command line signs in through the hub when it connects apps, and no login service is
// asked for anything.
func TestStartAppSignIn(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	old := browserIsHere
	browserIsHere = func() bool { return true }
	t.Cleanup(func() { browserIsHere = old })
	var srv *httptest.Server
	connects := true
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/configmagic":
			si := map[string]any{"server": "configmagic-server", "api": []string{"1"},
				"signin": map[string]string{"type": "oidc", "issuer": "https://sso.example.org/realms/a", "client_id": "one"}}
			if connects {
				si["app_signin"] = srv.URL + "/admin/connect"
			}
			json.NewEncoder(w).Encode(si)
		case "/admin/api/connect/token":
			json.NewEncoder(w).Encode(map[string]any{"token": auth.TokenPrefix + "aaaa", "user": "a@example.org", "expires": 4102444800})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	view, offered, err := StartAppSignIn(srv.URL, func(page string) {
		u, _ := url.Parse(page)
		q := u.Query()
		go http.Get("http://127.0.0.1:" + q.Get("port") + "/callback?code=x&state=" + q.Get("state")) // the person approves
	})
	if err != nil || !offered {
		t.Fatalf("offered %v: %v", offered, err)
	}
	if view.Active {
		view = WaitLogin()
	}
	u, _ := url.Parse(srv.URL)
	if e, _ := SSOStore().Get(u.Host); !view.Done || e.Email != "a@example.org" || e.ClientID != "" {
		t.Fatalf("done %v %q: %+v", view.Done, view.Error, e)
	}
	if i, c := ServerSignIn(srv.URL); i != "https://sso.example.org/realms/a" || c != "one" {
		t.Errorf("server sign-in: %q %q", i, c)
	}

	connects = false
	if _, offered, err := StartAppSignIn(srv.URL, func(string) { t.Error("nothing to open") }); offered || err != nil {
		t.Errorf("not offered: %v %v", offered, err)
	}
}
