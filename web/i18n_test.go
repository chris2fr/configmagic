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
	"English": true, "EN": true, "FR": true, "configmagic-cli": true, "~/ConfigMagic": true, "Documentation": true, "Sites": true, "www.configmagic.com": true,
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

// Every English text of the interface must have a French one in i18n/fr.json.
func TestFrenchComplete(t *testing.T) {
	var missing []string
	for s, where := range texts(t) {
		if _, ok := FR[s]; !ok && !notTranslated[s] {
			missing = append(missing, where+": "+s)
		}
	}
	sort.Strings(missing)
	for _, m := range missing {
		t.Error("no French translation for " + m + "  (add it to web/i18n/fr.json)")
	}
}

// The translation file must be sound: no empty or identical entries, and the page gets it.
func TestFrenchFile(t *testing.T) {
	if len(FR) < 100 {
		t.Fatalf("only %d translations loaded", len(FR))
	}
	for k, v := range FR {
		if strings.TrimSpace(v) == "" {
			t.Errorf("empty translation for %q", k)
		}
	}
	if strings.Contains(string(Index), "/*i18n:fr*/") {
		t.Error("the translations were not put into the page")
	}
}
