// Package help holds the short page each animal opens: the ladybug on getting started, the
// cat on a project, the mouse on asking, the dog on administration.
package help

import (
	"embed"
	"encoding/json"
	"html"
	"regexp"
	"strings"
)

// The pages are also the Android app's (its build reads this folder).
//
//go:embed pages
var pages embed.FS

// Animals are the pages' names, each the animal it belongs to.
var Animals = []string{"ladybug", "cat", "mouse", "dog"}

// Languages the pages are written in; another language reads the English one.
var Languages = []string{"en", "fr", "es"}

var bold = regexp.MustCompile(`\*\*([^*]+)\*\*`)

// HTML is the animal's page in lang: a heading, paragraphs and one kind of list is all they
// use. "" for an unknown animal.
func HTML(lang, animal string) string {
	b, err := pages.ReadFile("pages/" + lang + "/" + animal + ".md")
	if err != nil {
		if b, err = pages.ReadFile("pages/en/" + animal + ".md"); err != nil {
			return ""
		}
	}
	var out strings.Builder
	list := false
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		item := strings.HasPrefix(line, "- ")
		if list && !item {
			out.WriteString("</ul>")
			list = false
		}
		text := bold.ReplaceAllString(html.EscapeString(strings.TrimPrefix(strings.TrimPrefix(line, "# "), "- ")), "<strong>$1</strong>")
		switch {
		case line == "":
		case strings.HasPrefix(line, "# "):
			out.WriteString("<h2>" + text + "</h2>")
		case item:
			if !list {
				out.WriteString("<ul>")
				list = true
			}
			out.WriteString("<li>" + text + "</li>")
		default:
			out.WriteString("<p>" + text + "</p>")
		}
	}
	if list {
		out.WriteString("</ul>")
	}
	return out.String()
}

// JSON is every page as {lang: {animal: html}}, safe to put inside a script.
func JSON() string {
	all := map[string]map[string]string{}
	for _, l := range Languages {
		all[l] = map[string]string{}
		for _, a := range Animals {
			all[l][a] = HTML(l, a)
		}
	}
	b, _ := json.Marshal(all) // escapes <, > and &
	return string(b)
}
