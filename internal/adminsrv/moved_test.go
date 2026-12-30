package adminsrv

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The app's earlier addresses lead to today's, with what was asked and posted.
func TestMovedFrom(t *testing.T) {
	for _, c := range [][3]string{{"/app/", "/app/alpha/wiki?name=fr%2FIndex", "/p/alpha/wiki?name=fr%2FIndex"}, {"/hub/app/", "/hub/app/access/?project=a", "/hub/p/access/?project=a"}} {
		to := map[string]string{"/app/": "/p/", "/hub/app/": "/hub/p/"}[c[0]]
		w := httptest.NewRecorder()
		movedFrom(c[0], to)(w, httptest.NewRequest(http.MethodPost, c[1], nil))
		if w.Code != http.StatusPermanentRedirect || w.Header().Get("Location") != c[2] {
			t.Errorf("%s: %d %s", c[1], w.Code, w.Header().Get("Location"))
		}
	}
}
