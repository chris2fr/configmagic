package adminsrv

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

var projectCodeRe = regexp.MustCompile(`^[0-9a-f]{40}$`)

// matchedProject is the project of this server that is the same as a repository someone holds.
type matchedProject struct {
	Name     string `json:"name"`
	CloneURL string `json:"clone_url"`
	Access   bool   `json:"access"` // the person may already use it
}

// match finds the project with this Fossil project code, the signature every copy of a
// repository keeps. Only someone who holds a copy knows it, so they may be told its name.
func (s *Server) match(email, code string) *matchedProject {
	if !projectCodeRe.MatchString(code) {
		return nil
	}
	for _, p := range s.projects() {
		if s.projectCode(p) != code {
			continue
		}
		m := &matchedProject{Name: p, CloneURL: s.projectURL(p)}
		for _, e := range s.Directory(email) {
			if e.Name == p && e.Role != "visitor" {
				m.Access = true
			}
		}
		return m
	}
	return nil
}

func (s *Server) projectCode(project string) string {
	file, err := s.repoFile(project)
	if err != nil {
		return ""
	}
	if c, ok := s.codes.Load(file); ok {
		return c.(string)
	}
	out, err := core.RunFossil(filepath.Dir(file), "sql", "--readonly", "-R", file,
		"SELECT value FROM config WHERE name='project-code'")
	if err != nil {
		return ""
	}
	code := strings.TrimSpace(unquoteSQL(strings.TrimSpace(out)))
	if projectCodeRe.MatchString(code) {
		s.codes.Store(file, code)
	}
	return code
}
