package adminsrv

// A project's own look: the colour of its icon and its logo. Both are kept in the project, so
// that they travel with it. The settings are a wiki page, configmagic.json, which keeps its
// history and can be read and changed by hand; keys this version does not know are kept. The
// logo is a picture, in an unversioned file.

import (
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
)

const (
	lookPage = core.LookPage
	lookLogo = core.LookLogo
	logoMax  = core.LogoMax
)

var lookColorRe = core.LookColorRe

// look is what a project chose.
type look = core.Look

var logoType = core.LogoType

// lookSettings reads the settings page of a repository, for those who want all of it.
var lookSettings = core.LookSettings

type cachedLook struct {
	at   time.Time
	look look
}

// lookOf reads a project's look (cached for a minute).
func (s *Server) lookOf(project string) look {
	s.mu.Lock()
	c, ok := s.looks[project]
	s.mu.Unlock()
	if ok && time.Since(c.at) < time.Minute {
		return c.look
	}
	var v look
	if r, err := s.reader(project); err == nil {
		var table, page, logo []string
		// no Fossil is run for a project that has neither
		_ = r.rows("SELECT json_quote(tagname) AS j FROM tag WHERE tagname='wiki-"+lookPage+"'", &page)
		if r.rows("SELECT json_quote(name) AS j FROM sqlite_master WHERE name='unversioned'", &table) == nil && len(table) > 0 {
			_ = r.rows("SELECT json_quote(name) AS j FROM unversioned WHERE hash IS NOT NULL AND name='"+lookLogo+"'", &logo)
		}
		if len(page) > 0 {
			v.Color = core.LookColor(r.file)
		}
		if len(logo) > 0 {
			v.Logo = core.LookPicture(r.file)
		}
	}
	s.mu.Lock()
	if s.looks == nil {
		s.looks = map[string]cachedLook{}
	}
	s.looks[project] = cachedLook{time.Now(), v}
	s.mu.Unlock()
	return v
}

// setLook writes what changes, as who: see core.SetLook.
func (s *Server) setLook(project, who, color string, logo []byte) error {
	repo, err := s.repoFile(project)
	if err != nil {
		return err
	}
	defer func() {
		s.mu.Lock()
		delete(s.looks, project)
		s.mu.Unlock()
	}()
	return core.SetLook(repo, who, color, logo)
}

func (s *Server) lookRoutes(mux *http.ServeMux, proj func(func(http.ResponseWriter, string, []User)) http.HandlerFunc) {
	mux.HandleFunc("/api/look", proj(func(w http.ResponseWriter, project string, _ []User) {
		v := s.lookOf(project)
		writeJSON(w, http.StatusOK, map[string]any{"color": v.Color, "logo": v.Logo})
	}))
	mux.HandleFunc("/api/look/set", s.post(func(c change, actor string, _ bool, _ []User) (any, int, error) {
		var logo []byte
		if c.Logo != nil {
			data, err := base64.StdEncoding.DecodeString(*c.Logo)
			if err != nil {
				return nil, 400, errors.New("bad picture")
			}
			logo = append([]byte{}, data...)
		}
		if err := s.setLook(c.Project, actor, c.Color, logo); err != nil {
			return nil, 400, err
		}
		s.audit(actor, c.Project, "look", c.Color)
		return map[string]any{"ok": true}, 200, nil
	}))
}
