package adminsrv

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// A project is private, protected or public. The repository itself says which, so the answer
// travels with the file and Fossil enforces it:
//
//	private    only the people on its list; the project is not mentioned to anyone else
//	protected  listed for everyone (name and description); any signed-in account may read it
//	public     listed for everyone, and anyone may read it, signed in or not (clone, browse, wiki, tickets)
//
// Public is the Fossil user "nobody" holding the read rights; protected is a setting in the
// repository's config table; private is neither. On a protected project, someone signed in who has
// no account of their own reads as the Fossil user signedInLogin.
const (
	Private   = "private"
	Protected = "protected"
	Public    = "public"

	publicCaps    = "gjhorz" // clone, wiki, links, files, tickets, archives: read only
	signedInLogin = "configmagic-signed-in"
	listedSetting = "configmagic-listed"
)

// visibility reads how a project is open (private when it cannot be told).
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
	case Private, Public:
		if err := dropSignedIn(dir, f); err != nil {
			return err
		}
	case Protected:
		if err := ensureSignedIn(dir, f); err != nil {
			return err
		}
	}
	switch v {
	case Private, Protected:
		for _, login := range []string{"nobody", "anonymous"} {
			if _, err := core.RunFossil(dir, "user", "capabilities", login, "", "-R", f); err != nil {
				return err
			}
		}
	case Public:
		if _, err := core.RunFossil(dir, "user", "capabilities", "nobody", publicCaps, "-R", f); err != nil {
			return err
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

// ensureSignedIn gives the repository its read-only user for signed-in visitors. Its password is
// random and kept nowhere: only the front door, which names it in REMOTE_USER, can be it.
func ensureSignedIn(dir, repo string) error {
	out, err := core.RunFossil(dir, "sql", "--readonly", "-R", repo, "SELECT count(*) FROM user WHERE login='"+signedInLogin+"'")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) == "0" {
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		if _, err := core.RunFossil(dir, "user", "new", signedInLogin, "", hex.EncodeToString(b), "-R", repo); err != nil {
			return err
		}
	}
	_, err = core.RunFossil(dir, "user", "capabilities", signedInLogin, publicCaps, "-R", repo)
	return err
}

func dropSignedIn(dir, repo string) error {
	_, err := core.RunFossil(dir, "sql", "-R", repo, "DELETE FROM user WHERE login='"+signedInLogin+"'")
	return err
}

// mayOpen says whether someone signed in may read the project: they are let through by its list,
// or it is protected or public.
func (s *Server) mayOpen(email, project string) bool {
	return s.mayReach(email, project) || s.visibility(project) != Private
}

// fossilUser is who the person is to Fossil: themselves when they have an account there, and on a
// protected project the read-only signed-in user when they have none.
func (s *Server) fossilUser(email, project string) string {
	us, err := s.users(project)
	if err != nil {
		return email
	}
	for _, u := range us {
		if strings.ToLower(u.Login) == email && u.Caps != "" && s.mayReach(email, project) {
			return email
		}
	}
	if visibilityOf(us, s.isListed(project)) != Protected {
		if s.mayReach(email, project) {
			return email
		}
		return "" // public, and no place on its list
	}
	repo, err := s.repoFile(project)
	if err != nil {
		return ""
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	if err := ensureSignedIn(filepath.Dir(repo), repo); err != nil { // projects protected before this user existed
		s.failed(project, "make the signed-in user", err, "")
		return ""
	}
	return signedInLogin
}
