package adminsrv

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// A person's settings are kept in the Hub's own file, each reading only their own.
func TestUserSettings(t *testing.T) {
	s := setup(t)
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	ask := func(email, body string) *httptest.ResponseRecorder {
		if body == "" {
			return get(s, "/api/me/settings", email)
		}
		return post(s, "/api/me/settings", email, body, true)
	}
	if w := ask("", ""); w.Code != 401 {
		t.Errorf("not signed in: %d", w.Code)
	}
	if w := ask("A@example.org", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"settings":{}`) {
		t.Errorf("nothing yet: %d %s", w.Code, w.Body)
	}
	for _, bad := range []string{`{"name":"timezone","value":"x'; DROP TABLE user;--"}`, `{"name":"other","value":"UTC"}`} {
		if w := ask("a@example.org", bad); w.Code != 400 {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
	if w := ask("A@example.org", `{"name":"timezone","value":"Europe/Paris"}`); w.Code != 200 {
		t.Fatalf("set: %d %s", w.Code, w.Body)
	}
	if w := ask("a@example.org", ""); !strings.Contains(w.Body.String(), `"timezone":"Europe/Paris"`) {
		t.Errorf("read back: %s", w.Body)
	}
	if w := ask("b@example.org", ""); strings.Contains(w.Body.String(), "Paris") {
		t.Errorf("another person's setting is shown: %s", w.Body)
	}
}
