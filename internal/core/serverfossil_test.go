package core

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerFossil(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	said := "22000"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/f/acme/xfer" || !strings.HasPrefix(string(body), "pragma client-version ") {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, "pragma server-version "+said+" 20220101 000000\n# timestamp\n")
	}))
	defer s.Close()
	v := ServerFossil(s.URL + "/f/acme")
	if v.Server != "2.20" || (v.Mine != "" && !v.Differ) {
		t.Errorf("an older server: %+v", v)
	}
	if v := ServerFossil(s.URL + "/f/other"); v.Server != "" || v.Differ {
		t.Errorf("no answer must not warn: %+v", v)
	}
	if _, err := ProjectFossil("", "../x"); err == nil {
		t.Error("a path out of the projects was taken")
	}
}
