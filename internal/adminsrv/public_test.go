package adminsrv

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWWWHandler(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"index.html": "home", "404.html": "lost", "en/index.html": "english", "img/a.txt": "a"} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := wwwHandler(dir)
	for _, c := range []struct {
		path string
		code int
		body string
	}{{"/", 200, "home"}, {"/en/", 200, "english"}, {"/img/a.txt", 200, "a"}, {"/img/", 404, "lost"}, {"/nothing", 404, "lost"}, {"/../public_test.go", 404, "lost"}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "http://hub/", nil)
		r.URL.Path = c.path
		h.ServeHTTP(w, r)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s: %d %q, want %d %q", c.path, w.Code, w.Body.String(), c.code, c.body)
		}
	}
}
