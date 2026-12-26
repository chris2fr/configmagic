package core

import (
	"errors"
	"net/url"
	"time"

	"github.com/chris2fr/configmagic/internal/sso"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func init() { probeRequestURL = nil } // no network from tests unless one sets it

func TestRequestURLFromLinkHeader(t *testing.T) {
	good := `<https://www.resdigita.org/fr/demande?service=a.example.org&projet=p>; rel="https://configmagic.com/rel/request-access"`
	cases := []struct {
		name string
		link []string
		body string
		want string
	}{
		{"full rel", []string{good}, "", "https://www.resdigita.org/fr/demande?service=a.example.org&projet=p"},
		{"short rel among others", []string{`<https://x.example/ask>; rel="help request-access"`}, "", "https://x.example/ask"},
		{"second of two links", []string{`<https://x.example/next>; rel="next", <https://x.example/ask>; rel="request-access"`}, "", "https://x.example/ask"},
		{"another rel is ignored", []string{`<https://x.example/next>; rel="next"`}, "", ""},
		{"json body", nil, `{"error":"access_denied","cause":"gate","request_url":"https://x.example/ask"}`, "https://x.example/ask"},
		{"header wins over body", []string{good}, `{"request_url":"https://other.example/"}`, "https://www.resdigita.org/fr/demande?service=a.example.org&projet=p"},
		{"javascript refused", []string{`<javascript:alert(1)>; rel="request-access"`}, "", ""},
		{"plain http refused", []string{`<http://x.example/ask>; rel="request-access"`}, "", ""},
		{"password in the address refused", []string{`<https://u:pw@x.example/ask>; rel="request-access"`}, "", ""},
		{"loopback http allowed (tests)", nil, `{"request_url":"http://127.0.0.1:9/ask"}`, "http://127.0.0.1:9/ask"},
		{"not json", nil, `<html>nope</html>`, ""},
		{"too long", []string{`<https://x.example/` + strings.Repeat("a", 3000) + `>; rel="request-access"`}, "", ""},
	}
	for _, c := range cases {
		h := http.Header{}
		for _, l := range c.link {
			h.Add("Link", l)
		}
		if got := requestURLFrom(h, []byte(c.body)); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestAccessErrorTellsWhereToAsk(t *testing.T) {
	a := &AccessError{Host: "p.example.org", Project: "p", Cause: "gate", Email: "a@b.example", RequestURL: "https://www.resdigita.org/ask"}
	msg := a.Error()
	if !strings.Contains(msg, "open: https://www.resdigita.org/ask") || !strings.Contains(msg, "send this to the person") {
		t.Fatalf("message: %s", msg)
	}
	if a.Info()["request_url"] != "https://www.resdigita.org/ask" {
		t.Fatal("Info lacks request_url")
	}
	a.RequestURL = ""
	if strings.Contains(a.Error(), "open:") {
		t.Fatal("no address, no 'open:' line")
	}
	if l := (&AccessError{Host: "h", Cause: "login", RequestURL: "https://x.example/"}); strings.Contains(l.Error(), "x.example") {
		t.Fatal("a sign-in problem is not asked for at the request page")
	}
}

// A bare gate refusal that names a request page: the clone/sync refusal reads it by probing the host.
func TestProbeReadsRefusalLink(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", `<https://www.resdigita.org/ask?service=h>; rel="https://configmagic.com/rel/request-access"`)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	if got := probeHost(srv.URL + "/team/x"); got != "https://www.resdigita.org/ask?service=h" {
		t.Fatalf("probe: %q", got)
	}
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer ok.Close()
	if got := probeHost(ok.URL); got != "" {
		t.Fatalf("a 200 names no page, got %q", got)
	}
}

// The administration site's gate refuses with a Link header: the refusal names where to ask.
func TestAdminRefusalNamesRequestPage(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	asked := "https://www.resdigita.org/ask?service=admin"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", "<"+asked+`>; rel="https://configmagic.com/rel/request-access"`)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"error":"access_denied","cause":"gate","request_url":"` + asked + `"}`))
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	if err := SetPrefs(Prefs{HubDomain: srv.URL}); err != nil {
		t.Fatal(err)
	}
	if err := SSOStore().Put(u.Host, sso.Entry{Issuer: "http://unused.invalid", ClientID: "cli", AccessToken: "tok", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	_, err := AdminOp("users", map[string]string{"project": "p"})
	var ae *AccessError
	if !errors.As(err, &ae) || ae.RequestURL != asked {
		t.Fatalf("want request url %q, got %#v", asked, err)
	}
	if !strings.Contains(ae.Error(), "open: "+asked) {
		t.Fatalf("CLI text lacks the address: %s", ae.Error())
	}
}
