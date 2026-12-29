package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// A style rule written outside <style> shows on the page as text.
func TestNoStyleRulesAsText(t *testing.T) {
	hidden := regexp.MustCompile(`(?s)<style[^>]*>.*?</style>|<script[^>]*>.*?</script>|<svg[^>]*>.*?</svg>|<!--.*?-->`)
	rule := regexp.MustCompile(`[\w\])]\{[a-z-]+:[^{}<>]*\}`)
	pages, err := fs.Glob(FS, "*.html")
	if err != nil || len(pages) == 0 {
		t.Fatal("no pages found", err)
	}
	for _, p := range pages {
		b, err := fs.ReadFile(FS, p)
		if err != nil {
			t.Fatal(err)
		}
		if found := rule.FindString(hidden.ReplaceAllString(string(b), "")); found != "" {
			t.Errorf("%s shows a style rule as text: %s", p, strings.TrimSpace(found))
		}
	}
}
