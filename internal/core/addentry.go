package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// "Add…" inside a project (design/templates.md, step 2): a computer, a subscription, a server
// and the like become a file, an access becomes a line of the Access page. The questions are read from the templates, so
// they are the lines of the files in the same three languages.

// AddKinds are what can be added.
var AddKinds = []string{"computer", "equipment", "subscription", "vault", "server", "service", "access",
	"change", "incident", "problem", "release", "campaign", "environment", "component", "order"}

var lineRe = regexp.MustCompile(`(?m)^- ([^:\n]+?)( ?:) …$`)

func section(lang, kind, id string) (tplSection, bool) {
	for _, s := range templateText(lang) {
		if s.kind == kind && s.id == id {
			return s, true
		}
	}
	return tplSection{}, false
}

// accessTable finds the header of the table of accesses: its columns are the questions.
func accessTable(lang string) (title string, header string, cols []string) {
	s, _ := section(lang, "page", "access")
	for _, l := range strings.Split(s.body, "\n") {
		if strings.HasPrefix(l, "|") {
			for _, c := range strings.Split(strings.Trim(l, "| "), "|") {
				cols = append(cols, strings.TrimSpace(c))
			}
			return s.title, l, cols
		}
	}
	return s.title, "", nil
}

// AddFields are the questions for one kind of thing, the name aside.
func AddFields(kind, lang string) []string {
	out := []string{}
	switch {
	case kind == "access":
		if _, _, cols := accessTable(lang); len(cols) > 1 {
			out = append(out, cols[1:]...)
		}
	case slices.Contains(AddKinds, kind):
		s, _ := section(lang, "file", kind)
		for _, m := range lineRe.FindAllStringSubmatch(s.body, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// fileName makes a safe file name from what a person typed.
func fileName(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_':
			b.WriteRune(r)
			dash = false
		case !dash:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-.")
}

// AddEntry writes one thing or access in the project in dir and says where. The
// answers are in the order of AddFields; an empty one stays to be filled in.
func AddEntry(dir, kind, lang, name string, values []string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	fields := AddFields(kind, lang)
	if len(fields) == 0 {
		return "", errors.New("unknown kind of thing to add")
	}
	if name == "" || len([]rune(name)) > 80 {
		return "", errors.New("give it a name, of 80 characters at most")
	}
	answers := make([]string, len(fields))
	for i := range answers {
		if i < len(values) {
			answers[i] = strings.Join(strings.Fields(values[i]), " ")
		}
		if len([]rune(answers[i])) > 300 {
			return "", errors.New("each answer is 300 characters at most")
		}
	}
	// each answer with its question, so that "password" followed by a value is seen
	all := name
	for i, a := range answers {
		all += "\n" + fields[i] + ": " + a
	}
	if len(ScanText("entry", all)) > 0 {
		return "", errors.New("this looks like a password or key: write where it is kept, not the secret itself")
	}
	if kind == "access" {
		return addAccess(dir, lang, name, answers)
	}
	s, _ := section(lang, "file", kind)
	slug := fileName(name)
	if slug == "" {
		return "", errors.New("the name needs letters or digits")
	}
	// the folder the project already has, in whichever language it was started
	folder := filepath.Dir(filepath.FromSlash(s.title))
	for _, l := range []string{lang, "en", "fr", "ru"} {
		o, ok := section(l, "file", kind)
		if d := filepath.Dir(filepath.FromSlash(o.title)); ok {
			if st, err := os.Lstat(filepath.Join(dir, d)); err == nil && st.IsDir() {
				folder = d
				break
			}
		}
	}
	if st, err := os.Lstat(filepath.Join(dir, folder)); err == nil && !st.IsDir() {
		return "", fmt.Errorf("%s is not a folder of this project", folder)
	}
	rel := filepath.ToSlash(filepath.Join(folder, slug+".md"))
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if _, err := os.Lstat(full); err == nil {
		return "", fmt.Errorf("%s is already there", rel)
	}
	i := 0
	body := lineRe.ReplaceAllStringFunc(s.body, func(l string) string {
		m := lineRe.FindStringSubmatch(l)
		a := answers[i]
		i++
		if a == "" {
			return l
		}
		return "- " + m[1] + m[2] + " " + a
	})
	// the example's title and its "copy this file" give way to the name
	lines := strings.Split(body, "\n")
	for n := 0; n < len(lines); n++ {
		if strings.HasPrefix(lines[n], "- ") {
			body = "# " + name + "\n\n" + strings.Join(lines[n:], "\n")
			break
		}
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "add", rel); err != nil {
		return "", err
	}
	return rel, nil
}

func addAccess(dir, lang, name string, answers []string) (string, error) {
	// the page the project already has, in whichever language it was started
	out, err := RunFossil(dir, "wiki", "list")
	if err != nil {
		return "", err
	}
	have := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		have[strings.TrimSpace(l)] = true
	}
	page, header, cols := accessTable(lang)
	found := have[page]
	for _, l := range []string{"en", "fr", "ru"} {
		if p, h, c := accessTable(l); !found && have[p] {
			page, header, cols, found = p, h, c, true
		}
	}
	tmp, err := os.MkdirTemp("", "configmagic-add-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "page")
	text := ""
	if found {
		if _, err := RunFossil(dir, "wiki", "export", page, file); err != nil {
			return "", err
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		text = strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	cell := func(s string) string {
		if s == "" {
			return "…"
		}
		return strings.ReplaceAll(s, "|", `\|`)
	}
	row := "| " + cell(name)
	for _, a := range answers {
		row += " | " + cell(a)
	}
	row += " |"
	empty := "|" + strings.Repeat(" … |", len(cols))
	lines := strings.Split(text, "\n")
	at := -1
	for i, l := range lines {
		if l == header {
			for at = i; at+1 < len(lines) && strings.HasPrefix(lines[at+1], "|"); at++ {
			}
			break
		}
	}
	switch {
	case at < 0:
		text = strings.TrimRight(text, "\n") + "\n\n" + header + "\n|" + strings.Repeat("---|", len(cols)) + "\n" + row + "\n"
		text = strings.TrimLeft(text, "\n")
	case lines[at] == empty:
		lines[at] = row
		text = strings.Join(lines, "\n")
	default:
		text = strings.Join(append(lines[:at+1], append([]string{row}, lines[at+1:]...)...), "\n")
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		return "", err
	}
	verb := "create"
	if found {
		verb = "commit"
	}
	if _, err := RunFossil(dir, "wiki", verb, page, file, "--mimetype", "text/x-markdown"); err != nil {
		return "", err
	}
	return page, nil
}
