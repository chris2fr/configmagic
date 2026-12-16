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
func SetProject(dir string, p Project) error {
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
	_, err := RunFossil(dir, "sql", set("project-name", p.Name)+set("project-description", p.Description))
	return err
}
