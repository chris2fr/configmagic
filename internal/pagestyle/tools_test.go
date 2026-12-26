package pagestyle

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPageFor(t *testing.T) {
	r := httptest.NewRequest("GET", "https://hub.example.org/hub/?tab=group", nil)
	out := PageFor(r, "fr", "T", "<p>b</p>", Account{SignIn: "/?signin=1"})
	for _, want := range []string{`class="cm-tools"`, `href="/hub/?lang=en&amp;tab=group"`, `href="/?signin=1"`, "Se connecter", ".cm-tools{"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q", want)
		}
	}
	out = PageFor(r, "en", "T", "", Account{Email: `a<b@example.org`})
	if strings.Contains(out, "a<b") || !strings.Contains(out, `href="/logout"`) {
		t.Error("signed in: the address is not escaped, or there is no way out")
	}
	r = httptest.NewRequest("GET", "https://hub.example.org/www/en/services", nil)
	if got := languageLink(r, "fr", nil); got != "/www/fr/services?lang=fr" {
		t.Errorf("website: %q", got)
	}
}

func TestLanguagesOffered(t *testing.T) {
	r := httptest.NewRequest("GET", "https://hub.example.org/www/fr/", nil)
	out := PageFor(r, "fr", "T", "", Account{Offer: []string{"en", "fr", "es"}})
	if strings.Contains(out, "Русский") || !strings.Contains(out, "Español") {
		t.Error("the menu must offer the page's languages and no other")
	}
}

// Russian and Arabic have their own folder of the website only where the website has them.
func TestLanguageLinkRussianArabic(t *testing.T) {
	r := httptest.NewRequest("GET", "/www/en/why", nil)
	if got := languageLink(r, "ru", nil); got != "/www/en/why?lang=ru" {
		t.Errorf("without Russian pages: %q", got)
	}
	if got := languageLink(r, "ar", []string{"en", "ar"}); got != "/www/ar/why?lang=ar" {
		t.Errorf("with Arabic pages: %q", got)
	}
}
