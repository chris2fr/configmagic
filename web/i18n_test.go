package web

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// notTranslated are texts that read the same in French (names, addresses, symbols).
var notTranslated = map[string]bool{
	"ConfigMagic": true, "✨ ConfigMagic": true, "Fossil": true, "Administration": true, "Français": true,
	"English": true, "EN": true, "FR": true, "RU": true, "resdigita.org": true, "configmagic-cli": true, "~/ConfigMagic": true, "Documentation": true, "Sites": true, "www.configmagic.com": true,
}

func texts(t *testing.T) map[string]string {
	t.Helper()
	page, _ := assets.ReadFile("index.html")
	html := string(page)
	found := map[string]string{} // text -> where
	add := func(s, where string) {
		s = strings.TrimSpace(s)
		if len(s) < 2 || !regexp.MustCompile(`[A-Za-z]{2}`).MatchString(s) || strings.Contains(s, "${") || strings.HasPrefix(s, "http") {
			return
		}
		if _, ok := found[s]; !ok {
			found[s] = where
		}
	}
	// markup: text between tags and the attributes the page translates
	markup := regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<!--.*?-->`).ReplaceAllString(html, "")
	for _, m := range regexp.MustCompile(`>([^<>{}]+)<`).FindAllStringSubmatch(markup, -1) {
		add(m[1], "page text")
	}
	for _, m := range regexp.MustCompile(`(?:placeholder|title|aria-label)="([^"]+)"`).FindAllStringSubmatch(markup, -1) {
		add(m[1], "attribute")
	}
	// script: t('…'), toast('…'), and the menu bar
	script := html[strings.Index(html, "let cur = null;"):]
	for _, m := range regexp.MustCompile(`\b(?:t|toast)\('((?:[^'\\\n]|\\.)+)'`).FindAllStringSubmatch(script, -1) {
		add(strings.ReplaceAll(m[1], `\'`, `'`), "t()/toast()")
	}
	if i := strings.Index(script, "const MENU = ["); i >= 0 {
		menu := script[i : i+strings.Index(script[i:], "];\nfunction buildMenubar")]
		for _, m := range regexp.MustCompile(`\['((?:[^'\\]|\\.)+)'`).FindAllStringSubmatch(menu, -1) {
			add(strings.ReplaceAll(m[1], `\'`, `'`), "menu bar")
		}
		for _, m := range regexp.MustCompile(`\["((?:[^"\\]|\\.)+)"`).FindAllStringSubmatch(menu, -1) {
			add(m[1], "menu bar")
		}
	}
	// the desktop's native menu
	if b, err := os.ReadFile("../desktop/menu.go"); err == nil {
		for _, m := range regexp.MustCompile(`\btr\("((?:[^"\\]|\\.)+)"\)`).FindAllStringSubmatch(string(b), -1) {
			add(m[1], "desktop/menu.go")
		}
	}
	return found
}

// Every English text of the interface must have a translation in each language file.
func TestEveryTextTranslated(t *testing.T) {
	var missing []string
	for s, where := range texts(t) {
		for _, l := range Languages {
			if _, ok := Translations[l][s]; !ok && !notTranslated[s] {
				missing = append(missing, l+" "+where+": "+s)
			}
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Error("no French translation for " + m + "  (add it to web/i18n/<lang>.json)")
	}
}

// The translation files must be sound: no empty entries, no stray keys, and the page gets them.
func TestTranslationFiles(t *testing.T) {
	known := texts(t)
	for _, l := range Languages {
		tr := Translations[l]
		if len(tr) < 100 {
			t.Fatalf("%s: only %d translations loaded", l, len(tr))
		}
		for k, v := range tr {
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s: empty translation for %q", l, k)
			}
			if _, ok := Translations["fr"][k]; !ok {
				t.Errorf("%s: %q is not in fr.json (the files must list the same texts)", l, k)
			}
		}
		for k := range Translations["fr"] {
			if _, ok := tr[k]; !ok {
				t.Errorf("%s: missing %q (present in fr.json)", l, k)
			}
		}
	}
	_ = known
	if strings.Contains(string(Index), "/*i18n*/") {
		t.Error("the translations were not put into the page")
	}
}
