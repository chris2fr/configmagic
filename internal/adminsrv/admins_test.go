package adminsrv

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
)

func TestSiteAdministrators(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = auth.TrustEveryone("X-Forwarded-Email")
	h := s.Handler()
	call := func(who, method, path, email string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(`{"email":"`+email+`"}`))
		r.Header.Set("X-Forwarded-Email", who+"@example.org")
		r.Header.Set("X-Requested-With", "configmagic")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	// the administrator of one project is not one of ConfigMagic
	if code, _ := call("boss", "GET", "/api/admins", ""); code != 403 {
		t.Error("a project administrator saw the list", code)
	}
	if code, _ := call("boss", "POST", "/api/admins/add", "boss@example.org"); code != 403 {
		t.Error("a project administrator named themselves", code)
	}
	if code, body := call("root", "POST", "/api/admins/add", "Second@Example.org"); code != 200 {
		t.Fatal(code, body)
	}
	if !s.isGlobalAdmin("second@example.org") || !s.mayReach("second@example.org", "sviatlana") {
		t.Error("the added administrator is not one")
	}
	if _, body := call("second", "GET", "/api/admins", ""); !strings.Contains(body, `"added":["second@example.org"]`) || !strings.Contains(body, `"permanent":["root@example.org"]`) {
		t.Error(body)
	}
	if code, _ := call("second", "POST", "/api/admins/add", "second@example.org"); code != 409 {
		t.Error("twice", code)
	}
	if code, _ := call("second", "POST", "/api/admins/remove", "root@example.org"); code != 409 {
		t.Error("removed the server's own administrator", code)
	}
	if code, _ := call("root", "POST", "/api/admins/add", "not an address"); code != 400 {
		t.Error("bad address", code)
	}
	if code, body := call("root", "POST", "/api/admins/remove", "second@example.org"); code != 200 || s.isGlobalAdmin("second@example.org") {
		t.Error("remove", code, body)
	}
}
