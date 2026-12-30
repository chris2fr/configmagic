package help

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
)

// Write puts the four pages of lang in dir as files that link to one another, for a window
// of their own, and returns the animal's. picture gives an animal's drawing as an address.
func Write(dir, lang, animal string, picture func(string) string) (string, error) {
	if !slices.Contains(Animals, animal) {
		return "", errors.New("unknown page")
	}
	if !slices.Contains(Languages, lang) {
		lang = "en"
	}
	for _, a := range Animals {
		nav := ""
		for _, o := range Animals {
			current := ""
			if o == a {
				current = ` aria-current="page"`
			}
			nav += `<a href="` + lang + "-" + o + `.html"` + current + ` aria-label="` + o + `"><img src="` + picture(o) + `" alt=""></a>`
		}
		page := `<!doctype html><html lang="` + lang + `"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Configmagic</title>` +
			`<style>:root{color-scheme:light dark}body{font:17px/1.55 system-ui,sans-serif;max-width:34rem;margin:2rem auto;padding:0 1rem}nav{display:flex;gap:10px}nav a{padding:8px;border:1px solid transparent;border-radius:10px}nav a[aria-current]{border-color:#5b3fd1}nav img{height:40px;width:auto;display:block}</style>` +
			`<nav>` + nav + `</nav><main>` + HTML(lang, a) + `</main>`
		if err := os.WriteFile(filepath.Join(dir, lang+"-"+a+".html"), []byte(page), 0o600); err != nil {
			return "", err
		}
	}
	return filepath.Join(dir, lang+"-"+animal+".html"), nil
}
