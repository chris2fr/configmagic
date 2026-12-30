package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chris2fr/configmagic/templates"
)

// Starting a project from a template (design/templates.md): wiki pages, files and ticket types,
// written once when the project is made. Nothing links the project to the template afterwards.

// TemplateInfo is one template as it is offered to a person.
type TemplateInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
}

type tplSection struct{ kind, id, title, about, body string }

var tplHeadRe = regexp.MustCompile(`(?m)^@@ (\w+)(?: (\w+))?(?: \| ([^|\n]+?))?(?: \| ([^|\n]+?))?[ \t]*\r?\n`)

// templateText reads the sections in one language; an unknown language is English.
func templateText(lang string) []tplSection {
	b, err := templates.FS.ReadFile(lang + ".txt")
	if err != nil {
		b, _ = templates.FS.ReadFile("en.txt")
	}
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	heads := tplHeadRe.FindAllStringSubmatchIndex(s, -1)
	var out []tplSection
	for i, h := range heads {
		at := func(n int) string {
			if h[n] < 0 {
				return ""
			}
			return s[h[n]:h[n+1]]
		}
		end := len(s)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		out = append(out, tplSection{at(2), at(4), at(6), at(8), strings.TrimSpace(s[h[1]:end]) + "\n"})
	}
	return out
}

// Templates lists what a project can start from.
func Templates(lang string) []TemplateInfo {
	out := []TemplateInfo{}
	for _, s := range templateText(lang) {
		if s.kind == "template" {
			out = append(out, TemplateInfo{s.id, s.title, s.about})
		}
	}
	return out
}

type tplPage struct{ name, text string }

type projectTemplate struct {
	readme  string
	pages   []tplPage // the home page first; it is called like the project, which is how Fossil finds it
	files   []tplPage
	tickets []string
}

// loadTemplate fills a template in for one project.
func loadTemplate(id, lang, project string) (projectTemplate, error) {
	var t projectTemplate
	all := templateText(lang)
	find := func(kind, id string) (tplSection, bool) {
		for _, s := range all {
			if s.kind == kind && s.id == id {
				return s, true
			}
		}
		return tplSection{}, false
	}
	tpl, ok := find("template", id)
	if !ok {
		return t, fmt.Errorf("unknown template %q", id)
	}
	links := []string{}
	for _, line := range strings.Split(tpl.body, "\n") {
		key, list, _ := strings.Cut(line, ":")
		switch key {
		case "tickets":
			for _, v := range strings.Split(list, "|") {
				t.tickets = append(t.tickets, strings.TrimSpace(v))
			}
		case "pages", "files":
			for _, one := range strings.Fields(list) {
				s, ok := find(strings.TrimSuffix(key, "s"), one)
				if !ok {
					return t, fmt.Errorf("template %q: no %s", id, one)
				}
				if key == "files" {
					t.files = append(t.files, tplPage{s.title, s.body})
				} else {
					t.pages = append(t.pages, tplPage{s.title, s.body})
					links = append(links, "- ["+s.title+"]("+s.title+"): "+s.about)
				}
			}
		}
	}
	fill := strings.NewReplacer("{{name}}", project, "{{pages}}", strings.Join(links, "\n"))
	home, _ := find("home", "")
	readme, _ := find("readme", "")
	t.readme = fill.Replace(readme.body)
	t.pages = append([]tplPage{{project, fill.Replace(home.body)}}, t.pages...)
	return t, nil
}

// writeFiles puts the template's files in a checkout; the caller adds and commits them.
func (t projectTemplate) writeFiles(dir string) ([]string, error) {
	names := []string{}
	for _, f := range append([]tplPage{{"README.md", t.readme}}, t.files...) {
		p := filepath.Join(dir, filepath.FromSlash(f.name))
		if _, err := os.Lstat(p); err == nil {
			names = append(names, f.name) // kept as it is
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, []byte(f.text), 0o644); err != nil {
			return nil, err
		}
		names = append(names, f.name)
	}
	return names, nil
}

// ticketCommon is the script Fossil's ticket pages take their lists from. Status, priority and
// the like are Fossil's own values, which its reports and colours expect; the types change, and
// importance (severity) and urgency
// (priority) are numbers from 1 (the most) to 5.
const ticketCommon = `set type_choices {%s}
set priority_choices {1 2 3 4 5}
set severity_choices {1 2 3 4 5}
set resolution_choices {Open Fixed Rejected Workaround Unable_To_Reproduce Works_As_Designed External_Bug Not_A_Bug Duplicate Overcome_By_Events Drive_By_Patch Misconfiguration}
set status_choices {Open Verified Review Deferred Fixed Tested Closed}
set subsystem_choices {app www com admin sysadmin net org info gov misc}
`

// writeRepo stores the wiki pages and the ticket types in the repository.
func (t projectTemplate) writeRepo(dir, repo, user string) error {
	tmp, err := os.MkdirTemp("", "configmagic-template-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "page")
	for _, p := range t.pages {
		if err := os.WriteFile(file, []byte(p.text), 0o600); err != nil {
			return err
		}
		args := []string{"wiki", "create", p.name, file, "--mimetype", "text/x-markdown", "-R", repo}
		if user != "" {
			args = append(args, "--user", user)
		}
		if _, err := RunFossil(dir, args...); err != nil {
			return err
		}
	}
	if _, err := RunFossil(dir, "sql", "-R", repo, setConfig(ticketCommonKey, ticketScript(t.tickets))); err != nil {
		return err
	}
	_, err = setUpTickets(projectRunner("", repo))
	return err
}

// ticketScript is ticket-common with these types.
func ticketScript(types []string) string {
	words := []string{}
	for _, v := range types {
		if strings.Contains(v, " ") {
			v = "{" + v + "}"
		}
		words = append(words, v)
	}
	return fmt.Sprintf(ticketCommon, strings.Join(words, " "))
}

// FillRepository starts a repository that has nothing in it yet from a template, under a
// person's name. It is for a repository made on a server, where there is no checkout.
func FillRepository(repo, user string, p Project, id, lang string) error {
	repo, err := filepath.Abs(repo)
	if err != nil {
		return err
	}
	t, err := loadTemplate(id, lang, p.Name)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "configmagic-template-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if out, err := RunFossil(tmp, "sql", "--readonly", "-R", repo, "SELECT count(*) FROM event WHERE type='w' OR (type='ci' AND objid<>(SELECT min(objid) FROM event WHERE type='ci'))"); err != nil {
		return err
	} else if strings.TrimSpace(out) != "0" {
		return fmt.Errorf("this project already has something in it: a template is only for a new one")
	}
	open := []string{"open", repo, "--user", user}
	if _, err := RunFossil(tmp, open...); err != nil {
		return err
	}
	defer func() { _, _ = RunFossil(tmp, "close", "--force") }()
	if err := SetProject(tmp, p); err != nil {
		return err
	}
	names, err := t.writeFiles(tmp)
	if err != nil {
		return err
	}
	if _, err := RunFossil(tmp, append([]string{"add"}, names...)...); err != nil {
		return err
	}
	if _, err := RunFossil(tmp, "commit", "-m", "Initialize "+p.Name, "--user", user, "--no-warnings"); err != nil {
		return err
	}
	return t.writeRepo(tmp, repo, user)
}
