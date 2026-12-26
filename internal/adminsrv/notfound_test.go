package adminsrv

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

func TestFriendly404(t *testing.T) {
	h := friendly404(func(w http.ResponseWriter, r *http.Request) {
		writeNotFound(w, r, pagestyle.Account{Email: "ana@example.test"}, "")
	}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/json":
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
		case "/there":
			_, _ = w.Write([]byte("here"))
		default:
			http.NotFound(w, r)
		}
	}))
	get := func(path, accept string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept", accept)
		r.Header.Set("Accept-Language", "fr-FR")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := get("/nowhere", "text/html,*/*")
	body := w.Body.String()
	if w.Code != 404 || !strings.Contains(body, "à la plage") || strings.Contains(body, "404 page not found") || !strings.Contains(body, `class="surfer"`) || !strings.Contains(body, animals()["cat"]) {
		t.Errorf("a browser: %d, %d bytes", w.Code, len(body))
	}
	for _, want := range []string{`class="cm-bar"`, `class="cm-bar cm-foot"`, "ana@example.test"} {
		if !strings.Contains(body, want) {
			t.Errorf("the usual header and footer: lacks %q", want)
		}
	}
	// the page's script is the one its policy lets run
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src "+beachTuneHash()) || !strings.Contains(body, "<script>"+beachTune+"</script>") {
		t.Errorf("the tune would not play: %q", csp)
	}
	if w := get("/nowhere", "*/*"); !strings.Contains(w.Body.String(), "404 page not found") {
		t.Error("a program no longer gets the plain answer")
	}
	for _, p := range []string{"/json", "/api/x"} {
		if w := get(p, "text/html"); strings.Contains(w.Body.String(), "à la plage") {
			t.Errorf("%s: replaced", p)
		}
	}
	if w := get("/there", "text/html"); w.Code != 200 || w.Body.String() != "here" {
		t.Error("a page that is there was changed")
	}
}
