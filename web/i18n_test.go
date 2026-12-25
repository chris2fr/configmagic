package web

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// notTranslated are texts that read the same in French (names, addresses, symbols).
var notTranslated = map[string]bool{
	"ConfigMagic": true, "✨ ConfigMagic": true, "Fossil": true, "Administration": true, "Français": true,
	"English": true, "EN": true, "FR": true, "RU": true, "CMDB": true, "AR": true, "ES": true, "Español": true, "العربية": true, "resdigita.com": true, "configmagic-cli": true, "~/ConfigMagic": true, "Documentation": true, "Sites": true, "Hub": true, "www.configmagic.com": true,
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
	// what the status bar says, looked up by the thing pointed at
	if i := strings.Index(script, "const HINTS = {"); i >= 0 {
		for _, m := range regexp.MustCompile(`: '((?:[^'\\\n]|\\.)*)'`).FindAllStringSubmatch(script[i:i+strings.Index(script[i:], "};")], -1) {
			add(m[1], "status bar")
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

// Every error and check message of the app must have a translation in each language. A new
// errors.New or fmt.Errorf in internal/core or internal/sso needs a line in i18n/errors.<lang>.json.
func TestErrorsTranslated(t *testing.T) {
	// only the operating system's own words are behind these
	passThrough := map[string]bool{"CredWrite: %v": true, "CredRead: %v": true, "CredDelete: %v": true,
		"security: %s": true, "keychain: unsupported account name": true, "keychain: unexpected item": true}
	lit := regexp.MustCompile(`(?:errors\.New|fmt\.Errorf)\(\s*("(?:[^"\\\n]|\\.)*")(\s*\+)?`)
	step := regexp.MustCompile(`add\([^\n]*`)
	str := regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"`)
	files, _ := filepath.Glob("../internal/core/*.go")
	more, _ := filepath.Glob("../internal/sso/*.go")
	files = append(files, more...)
	if len(files) < 10 {
		t.Fatal("sources not found")
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range lit.FindAllStringSubmatch(string(b), -1) {
			s, err := strconv.Unquote(m[1])
			if err != nil || passThrough[s] || (s == "secret-tool: ") {
				continue
			}
			for _, l := range Languages {
				ok := false
				if _, ok = ErrorFormats[l][s]; !ok && m[2] != "" { // "text " + value
					_, ok = ErrorFormats[l][s+"%s"]
					for k := range ErrorFormats[l] {
						ok = ok || strings.HasPrefix(k, s+"%s")
					}
				}
				if !ok {
					t.Errorf("%s: no translation for the error %q in errors.%s.json", filepath.Base(f), s, l)
				}
			}
		}
		if filepath.Base(f) != "autosynccheck.go" {
			continue
		}
		for _, line := range step.FindAllString(string(b), -1) {
			for _, q := range str.FindAllString(line, -1) {
				s, _ := strconv.Unquote(q)
				if len(s) < 8 || !strings.Contains(s, " ") {
					continue
				}
				for _, l := range Languages {
					if _, ok := Translations[l][s]; !ok {
						t.Errorf("no translation for the check message %q in %s.json", s, l)
					}
				}
			}
		}
	}
	for _, l := range Languages {
		for k, v := range ErrorFormats[l] {
			verbs := regexp.MustCompile(`%[sqdvw]`)
			if len(verbs.FindAllString(k, -1)) != len(verbs.FindAllString(v, -1)) {
				t.Errorf("%s: %q and its translation do not have the same number of values", l, k)
			}
		}
	}
	if strings.Contains(string(Index), "/*errors*/") {
		t.Error("the error translations were not put into the page")
	}
}
