package adminsrv

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

func TestBrand(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.svg")
	if err := os.WriteFile(logo, []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := NewBrand("Acme <Notes>", logo, "#123456", "")
	if err != nil {
		t.Fatal(err)
	}
	h := branded(b, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"a":"<a class=\"cm-brand\" href=\"x\">ConfigMagic</a>"}`))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pagestyle.Page("hub.example.org", "/hub/", "en", "T", "<p>b</p>")))
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/hub/", nil))
	page := w.Body.String()
	for _, want := range []string{"Acme &lt;Notes&gt;</a>", `<a class="cm-brand" href="/">`, "data:image/svg+xml;base64,PHN2ZyB4bWxucz0n", "--bar:#123456"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(page, "ConfigMagic</a></div>") {
		t.Error("the old name is still in the bar")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/data", nil))
	if !strings.Contains(w.Body.String(), "ConfigMagic</a>") {
		t.Error("something other than a page was changed")
	}
	for _, bad := range [][4]string{{"", "", "red", ""}, {"", "x.exe", "", ""}, {"", "", "", "javascript:alert(1)"}, {"", "", "", "//evil.example"}} {
		if _, err := NewBrand(bad[0], bad[1], bad[2], bad[3]); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestHostedBy(t *testing.T) {
	b, err := Brand{}.WithHost("Les <Voisins>", "", "https://voisins.example")
	if err != nil {
		t.Fatal(err)
	}
	page := string(b.rewrite([]byte(pagestyle.Page("hub.example.org", "/hub/", "fr", "T", "")), "en"))
	for _, want := range []string{`ConfigMagic</a><span class="cm-host">hébergé par <a href="https://voisins.example">Les &lt;Voisins&gt;</a></span>`, `href="https://www.configmagic.com/"`, ".cm-host{"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	app := string(b.rewrite([]byte(`<head></head><h1><button type="button" id="gohome">x</button></h1>`), "es-ES"))
	if !strings.Contains(app, `</h1><p class="cm-host">alojado por `) {
		t.Error("the app lacks the line:", app)
	}
	for _, bad := range [][3]string{{"", "", "https://x.example"}, {"X", "", "http://x.example"}, {"X", "a.gif", ""}} {
		if _, err := (Brand{}).WithHost(bad[0], bad[1], bad[2]); err == nil {
			t.Error("accepted", bad)
		}
	}
}
