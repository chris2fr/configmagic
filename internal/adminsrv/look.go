package adminsrv

// A project's own look: the colour of its icon and its logo. Both are kept in the project, so
// that they travel with it. The settings are a wiki page, configmagic.json, which keeps its
// history and can be read and changed by hand; keys this version does not know are kept. The
// logo is a picture, in an unversioned file.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
)

const (
	lookPage = "configmagic.json"  // the wiki page of the project's settings
	lookLogo = "configmagic-logo" // the unversioned file of its picture
	logoMax  = 64 << 10           // a logo is sent with every list of projects
)

var lookColorRe = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// look is what a project chose; "" where it chose nothing.
type look struct {
	Color string `json:"color,omitempty"`
	Logo  string `json:"logo,omitempty"` // a data: address
}

type cachedLook struct {
	at   time.Time
	look look
}

// logoType says what kind of picture data is, from its content; "" if none taken here. A
// picture is only ever shown as an image, where an SVG runs no script.
func logoType(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}):
		return "image/jpeg"
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "image/gif"
	case len(data) > 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	case len(data) > 12 && string(data[4:12]) == "ftypavif":
		return "image/avif"
	case bytes.HasPrefix(data, []byte{0, 0, 1, 0}):
		return "image/x-icon"
	}
	head := strings.TrimSpace(strings.TrimPrefix(string(data[:min(len(data), 2048)]), "\ufeff"))
	if (strings.HasPrefix(head, "<svg") || strings.HasPrefix(head, "<?xml") || strings.HasPrefix(head, "<!--") || strings.HasPrefix(head, "<!DOCTYPE svg")) && bytes.Contains(data, []byte("<svg")) {
		return "image/svg+xml"
	}
	return ""
}

// exported runs a Fossil export of the project into a file and gives its content, nil if there
// is none or it is too big.
func exported(repo string, args ...string) []byte {
	dir, err := os.MkdirTemp("", "configmagic-look-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "file")
	if _, err := core.RunFossil(dir, append(args, out, "-R", repo)...); err != nil {
		return nil
	}
	data, err := os.ReadFile(out)
	if err != nil || len(data) > logoMax {
		return nil
	}
	return data
}

// lookSettings reads the settings page. ok is false when a page is there that is not a JSON
// object: it was written by hand and must not be overwritten.
func lookSettings(repo string) (set map[string]any, ok bool) {
	text := bytes.TrimSpace(exported(repo, "wiki", "export", lookPage))
	if len(text) == 0 {
		return map[string]any{}, true
	}
	if json.Unmarshal(text, &set) != nil || set == nil {
		return map[string]any{}, false
	}
	return set, true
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
			set, _ := lookSettings(r.file)
			if color, _ := set["color"].(string); lookColorRe.MatchString(color) {
				v.Color = color
			}
		}
		if len(logo) > 0 {
			// what a copy of the project sent is not trusted: only a real picture is shown
			if data := exported(r.file, "uv", "export", lookLogo); data != nil && logoType(data) != "" {
				v.Logo = "data:" + logoType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
			}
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

// setLook writes what changes, as who: a colour ("-" to have none of its own), a logo (nil: as
// it is, empty: none).
func (s *Server) setLook(project, who, color string, logo []byte) error {
	repo, err := s.repoFile(project)
	if err != nil {
		return err
	}
	if color != "" && color != "-" && !lookColorRe.MatchString(color) {
		return errors.New("a colour is written #rrggbb")
	}
	if len(logo) > 0 && (len(logo) > logoMax || logoType(logo) == "") {
		return errors.New("a logo is an SVG, PNG, JPEG, GIF, WebP, AVIF or ICO picture of 64 KB at most")
	}
	dir, err := os.MkdirTemp("", "configmagic-look-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "file")
	defer func() {
		s.mu.Lock()
		delete(s.looks, project)
		s.mu.Unlock()
	}()
	if color != "" {
		set, ok := lookSettings(repo)
		if !ok {
			return errors.New("the wiki page " + lookPage + " is not valid JSON: correct it first")
		}
		verb := "commit"
		if len(exported(repo, "wiki", "export", lookPage)) == 0 {
			verb = "create"
		}
		if color == "-" {
			delete(set, "color")
		} else {
			set["color"] = color
		}
		data, err := json.MarshalIndent(set, "", "  ")
		if err != nil {
			return err
		}
		if hits := core.ScanText(lookPage, string(data)); len(hits) > 0 {
			return errors.New("the wiki page " + lookPage + " seems to hold a password or key (" + hits[0] + "): write where it is kept instead")
		}
		if err := os.WriteFile(file, append(data, '\n'), 0o600); err != nil {
			return err
		}
		if _, err := core.RunFossil(dir, "wiki", verb, lookPage, file, "-M", "text/plain", "-R", repo, "--user", who); err != nil {
			// a page emptied by hand is still there
			if _, err := core.RunFossil(dir, "wiki", "commit", lookPage, file, "-M", "text/plain", "-R", repo, "--user", who); err != nil {
				return err
			}
		}
	}
	switch {
	case logo == nil:
	case len(logo) == 0:
		if exported(repo, "uv", "export", lookLogo) != nil {
			_, err = core.RunFossil(dir, "uv", "rm", lookLogo, "--user", who, "-R", repo)
		}
	default:
		if err := os.WriteFile(file, logo, 0o600); err != nil {
			return err
		}
		_, err = core.RunFossil(dir, "uv", "add", file, "--as", lookLogo, "--user", who, "-R", repo)
	}
	return err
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
