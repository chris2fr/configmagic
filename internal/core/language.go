package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The interface language last chosen, kept beside the other settings: the desktop's menu starts
// in it, and a window that has forgotten it (`configmagic gui` changes its port) gets it back.
var languages = []string{"en", "fr", "ru", "ar", "es"}

func languageFile() string { return filepath.Join(HomeDir(), "lang") }

// SavedLanguage is the language last chosen, or "".
func SavedLanguage() string {
	b, err := os.ReadFile(languageFile())
	if l := strings.TrimSpace(string(b)); err == nil && slices.Contains(languages, l) {
		return l
	}
	return ""
}

// SaveLanguage remembers lang; an unknown one is ignored.
func SaveLanguage(lang string) {
	if slices.Contains(languages, lang) {
		_ = os.MkdirAll(HomeDir(), 0o700)
		_ = os.WriteFile(languageFile(), []byte(lang), 0o600)
	}
}
