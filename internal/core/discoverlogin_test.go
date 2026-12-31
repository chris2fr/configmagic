package core

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A server's address is enough: it says its login service and client name itself.
func TestSignInAsksTheServer(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"server":"configmagic-server","api":["1"],"signin":{"type":"oidc","issuer":"` + ts.URL + `/realm","client_id":"app"}}`))
	}))
	defer ts.Close()
	host, err := LoginHost(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	if i, c := serverDefaults(ts.URL, host, "", ""); i != ts.URL+"/realm" || c != "app" {
		t.Fatal(i, c)
	}
	// what was typed stays, and another login service does not get this server's client name
	if i, c := serverDefaults(ts.URL, host, "https://other.example/r", ""); i != "https://other.example/r" || c != "" {
		t.Fatal(i, c)
	}
}
