package adminsrv

import (
	"net/http/httptest"
	"net/url"
	"testing"
)

// The hub's own website (/www/) asks to be come back to, whether or not it is named.
func TestSiteLoginComesBack(t *testing.T) {
	s := setup(t)
	s.cfg.PublicURL = "https://hub.example.org"
	s.cfg.WebsiteOrigins = []string{"https://www.example.org"}
	for back, code := range map[string]int{
		"https://hub.example.org/www/fr/":       401, // accepted: now to sign in
		"https://www.example.org/en/":           401,
		"/www/":                                 401,
		"https://evil.example/":                 400,
		"http://hub.example.org/www/":           400,
		"https://hub.example.org.evil.example/": 400,
		"//evil.example/":                       400,
	} {
		w := httptest.NewRecorder()
		s.siteLogin(w, httptest.NewRequest("GET", "/site/login?back="+url.QueryEscape(back), nil))
		if w.Code != code {
			t.Errorf("%s: %d, want %d", back, w.Code, code)
		}
	}
}
