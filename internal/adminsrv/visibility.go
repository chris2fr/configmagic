package adminsrv

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// A project is private, protected or public. The repository itself says which, so the answer
// travels with the file and Fossil enforces it:
//
//	private    only the people on its list; the project is not mentioned to anyone else
//	protected  listed for everyone (name and description), but only the people on its list may open it
//	public     listed for everyone, and anyone may read it, signed in or not (clone, browse, wiki, tickets)
//
// Public is the Fossil user "nobody" holding the read rights; protected is a setting in the
// repository's config table; private is neither.
const (
	Private   = "private"
	Protected = "protected"
	Public    = "public"

	publicCaps    = "gjhorz2" // clone, wiki, links, files, tickets, archives, forum: read only
	oldPublicCaps = "gjhorz"  // as made before v0.4.4: the same without the forum
	listedSetting = "configmagic-listed"
)

// visibility reads how a project is open (private when it cannot be told).
// Visibility says who may see the project: public, protected or private.
func (s *Server) Visibility(project string) string { return s.visibility(project) }

func (s *Server) visibility(project string) string {
	us, err := s.users(project)
	if err != nil {
		return Private
	}
	return visibilityOf(us, s.isListed(project))
}

func visibilityOf(us []User, listed bool) string {
	for _, u := range us {
		if u.Login == "nobody" && strings.Contains(u.Caps, "o") {
			return Public
		}
	}
	if listed {
		return Protected
	}
	return Private
}

// publicByDefault: everyone may read the project, but nobody decided it here. Fossil gives
// "nobody" the read rights in every new repository, so one made with plain Fossil is public
// even when it has a list of allowed people. Making a project public here leaves two marks
// (the setting, and exactly publicCaps); an unmarked one is worth a question.
func publicByDefault(us []User, listed bool) bool {
	if visibilityOf(us, listed) != Public || listed {
		return false
	}
	for _, u := range us {
		if u.Login == "nobody" {
			return u.Caps != publicCaps && u.Caps != oldPublicCaps
		}
	}
	return false
}

// PublicByDefault names the projects everyone may read although nobody chose so.
func (s *Server) PublicByDefault() []string {
	var out []string
	for _, p := range s.projects() {
		if us, err := s.users(p); err == nil && publicByDefault(us, s.isListed(p)) {
			out = append(out, p)
		}
	}
	return out
}

func (s *Server) isListed(project string) bool {
	f, err := s.repoFile(project)
	if err != nil {
		return false
	}
	out, err := core.RunFossil(s.cfg.ReposDir, "sql", "--readonly", "-R", f, "SELECT value FROM config WHERE name='"+listedSetting+"'")
	return err == nil && strings.Trim(strings.TrimSpace(out), "'") == "1"
}

// setVisibility changes how a project is open.
func (s *Server) setVisibility(project, v string) error {
	f, err := s.repoFile(project)
	if err != nil {
		return err
	}
	dir := filepath.Dir(f)
	switch v {
	case Private, Protected:
		for _, login := range []string{"nobody", "anonymous"} {
			if _, err := core.RunFossil(dir, "user", "capabilities", login, "", "-R", f); err != nil {
				return err
			}
		}
	case Public:
		for _, c := range [][2]string{{"nobody", publicCaps}, {"anonymous", ""}} {
			if _, err := core.RunFossil(dir, "user", "capabilities", c[0], c[1], "-R", f); err != nil {
				return err
			}
		}
	default:
		return errors.New("visibility must be private, protected or public")
	}
	q := "DELETE FROM config WHERE name='" + listedSetting + "'"
	if v != Private {
		q = "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('" + listedSetting + "','1',now())"
	}
	_, err = core.RunFossil(dir, "sql", "-R", f, q)
	return err
}

// listedFor says whether everyone may see that the project exists.
func (s *Server) listedFor(project string) bool { return s.visibility(project) != Private }
