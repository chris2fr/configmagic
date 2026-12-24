package core

import (
	"encoding/hex"
	"errors"
	"strings"
)

// Fossil keeps a project's name and description in the repository's config
// table (not in `fossil settings`); they appear in its page titles, header,
// home page and when someone clones. They are not copied by a normal sync.

const (
	maxProjectName = 200
	maxProjectDesc = 5000
)

// Project is a repository's name and description.
type Project struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func configValue(dir, key string) (string, error) {
	out, err := RunFossil(dir, "sql", "SELECT hex(value) FROM config WHERE name='"+key+"'")
	if err != nil {
		return "", err
	}
	// `fossil sql` prints values in SQL quote style: 'ABCD'
	h := strings.Trim(strings.TrimSpace(out), "'")
	if h == "" {
		return "", nil
	}
	b, err := hex.DecodeString(h)
	if err != nil {
		return "", errors.New("unexpected answer from Fossil: " + h)
	}
	return string(b), nil
}

// GetProject reads the repository's project name and description.
func GetProject(dir string) (Project, error) {
	n, err := configValue(dir, "project-name")
	if err != nil {
		return Project{}, err
	}
	d, err := configValue(dir, "project-description")
	return Project{Name: n, Description: d}, err
}

// SetProject stores them the way Fossil's own setup page does, timestamp included.
// Values travel as hex so no quoting can go wrong.
func SetProject(dir string, p Project) error { return SetProjectFile(dir, "", p) }

// SetProjectFile is SetProject on the repository file repo, run from dir ("" for dir's own).
func SetProjectFile(dir, repo string, p Project) error {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(strings.ReplaceAll(p.Description, "\r\n", "\n"))
	if strings.ContainsRune(p.Name+p.Description, 0) {
		return errors.New("text cannot contain a null character")
	}
	if strings.ContainsAny(p.Name, "\r\n") {
		return errors.New("the project name must be a single line")
	}
	if len([]rune(p.Name)) > maxProjectName {
		return errors.New("the project name is too long")
	}
	if len([]rune(p.Description)) > maxProjectDesc {
		return errors.New("the project description is too long")
	}
	set := func(key, val string) string {
		return "REPLACE INTO config(name,value,mtime) VALUES('" + key + "', CAST(x'" + hex.EncodeToString([]byte(val)) + "' AS TEXT), strftime('%s','now'));"
	}
	args := []string{"sql"}
	if repo != "" {
		args = append(args, "-R", repo)
	}
	_, err := RunFossil(dir, append(args, set("project-name", p.Name)+set("project-description", p.Description))...)
	return err
}

// MaxTitle is how long a new project's name (its title, not its identifier) may be.
const MaxTitle = 128

// oneLine makes a typed name or description one line.
func oneLine(v string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(v, "\x00", "")), " ")
}

// NewProject is what a new repository is told about itself.
type NewProject struct {
	Title       string // the name Fossil shows; empty leaves what is there
	Description string
	Lang        string // of the first page
	URL         string // where it is, or will be, served: Fossil's canonical URL
	User        string // who the first page is by; empty: whoever Fossil thinks
	Skin        SkinOptions
}

// DressProject finishes a new repository: its name, description and address, ConfigMagic's
// current skin, and the first page. dir is a checkout, or "" with repo the repository file.
// Every step is tried; the first thing that went wrong is returned.
func DressProject(dir, repo string, p NewProject) error {
	title, description := oneLine(p.Title), strings.TrimSpace(p.Description)
	if len([]rune(title)) > MaxTitle {
		title = string([]rune(title)[:MaxTitle])
	}
	run := projectRunner(dir, repo)
	var first error
	keep := func(err error) {
		if first == nil {
			first = err
		}
	}
	for _, c := range [][2]string{{"project-name", title}, {"project-description", description}, {"email-url", strings.TrimRight(p.URL, "/")}} {
		if c[1] != "" {
			_, err := run("sql", setConfig(c[0], c[1]))
			keep(err)
		}
	}
	_, err := ApplySkin(dir, repo, p.Skin)
	keep(err)
	if title != "" {
		keep(startPage(run, title, description, p.Lang, p.User))
	}
	return first
}

// SkinLang is the nearest language the skin speaks.
func SkinLang(lang string) string {
	if skinLangRe.MatchString(lang) {
		return lang
	}
	return "en"
}
