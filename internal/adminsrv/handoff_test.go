package adminsrv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
)

func TestHandoff(t *testing.T) {
	store := &auth.TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json")}
	pw, err := auth.NewPassword(&auth.Password{Users: &auth.Users{Path: filepath.Join(t.TempDir(), "users")}, SessionKey: []byte(strings.Repeat("k", 32))})
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{hub: true, cfg: Config{Auth: auth.Chain{pw, &auth.Tokens{Store: store}}}}
	mux := http.NewServeMux()
	s.handoffRoutes(mux)
	mux.HandleFunc("/auth/handoff", s.handoffPage)
	do := func(r *http.Request) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	token, _, err := store.Mint("Ann@Example.org", "app", 1)
	if err != nil {
		t.Fatal(err)
	}
	ask := func(next string, auth string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "https://hub.example/api/browser", strings.NewReader(`{"next":`+strconvQuote(next)+`}`))
		r.Header.Set("X-Requested-With", "configmagic")
		if auth != "" {
			r.Header.Set("Authorization", auth)
		}
		return do(r)
	}
	for _, bad := range []string{"https://elsewhere.example/", "//elsewhere.example/x", "/a\\b", "f/x", "", "/a\r\nSet-Cookie: x"} {
		if w := ask(bad, "Bearer "+token); w.Code != http.StatusBadRequest {
			t.Errorf("%q: %d", bad, w.Code)
		}
	}
	if w := ask("/f/demo", ""); w.Code != http.StatusUnauthorized {
		t.Fatal("without the app's token", w.Code)
	}
	link := func() string {
		w := ask("/f/demo", "Bearer "+token)
		var a struct{ Path string }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &a) != nil || !strings.HasPrefix(a.Path, "/auth/handoff?code=") {
			t.Fatal(w.Code, w.Body)
		}
		return a.Path
	}
	path := link()
	u, _ := url.Parse(path)
	code := u.Query().Get("code")
	// looking signs nobody in and uses nothing up
	for range 2 {
		w := do(httptest.NewRequest("GET", "https://hub.example"+path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "ann@example.org") || len(w.Result().Cookies()) != 0 && w.Result().Cookies()[0].Name != "lang" {
			t.Fatal(w.Code, w.Body)
		}
	}
	press := func(origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "https://hub.example/auth/handoff", strings.NewReader("code="+code))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		return do(r)
	}
	for _, o := range []string{"", "null", "https://elsewhere.example"} {
		if w := press(o); w.Code != http.StatusForbidden {
			t.Error("pressed from", o, w.Code)
		}
	}
	w := press("https://hub.example")
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/f/demo" {
		t.Fatal(w.Code, w.Body)
	}
	after := httptest.NewRequest("GET", "https://hub.example/f/demo", nil)
	for _, c := range w.Result().Cookies() {
		after.AddCookie(c)
	}
	if who, ok := s.identity(after); !ok || who != "ann@example.org" {
		t.Fatal("not signed in", who)
	}
	if w := press("https://hub.example"); w.Code != http.StatusGone {
		t.Error("used twice", w.Code)
	}
	// already signed in as that person: straight through, once
	again := "https://hub.example" + link()
	r := httptest.NewRequest("GET", again, nil)
	for _, c := range after.Cookies() {
		r.AddCookie(c)
	}
	if w := do(r); w.Code != http.StatusSeeOther {
		t.Error("same person", w.Code)
	}
	if w := do(httptest.NewRequest("GET", again, nil)); w.Code != http.StatusGone {
		t.Error("used", w.Code)
	}
}

func strconvQuote(s string) string { b, _ := json.Marshal(s); return string(b) }
