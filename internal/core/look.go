package core

// A project's own look: the colour of its icon and its logo. Both are kept in the project, so
// that they travel with it, on a Hub as in a file on this computer. The settings are a wiki
// page, configmagic.json, which keeps its history and can be read and changed by hand; keys
// this version does not know are kept. The logo is a picture, in an unversioned file.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	LookPage = "configmagic.json" // the wiki page of the project's settings
	LookLogo = "configmagic-logo" // the unversioned file of its picture
	LogoMax  = 64 << 10           // a logo is sent with every list of projects
)

// LookColorRe is how a colour is written.
var LookColorRe = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// Look is what a project chose; "" where it chose nothing.
type Look struct {
	Color string `json:"color,omitempty"`
	Logo  string `json:"logo,omitempty"` // a data: address
}

// LogoType says what kind of picture data is, from its content; "" if none taken here. A
// picture is only ever shown as an image, where an SVG runs no script.
func LogoType(data []byte) string {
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

// exportOf runs a Fossil export of the repository into a file and gives its content, nil if
// there is none or it is too big.
func exportOf(repo string, args ...string) []byte {
	dir, err := os.MkdirTemp("", "configmagic-look-")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "file")
	if _, err := RunFossil(dir, append(args, out, "-R", repo)...); err != nil {
		return nil
	}
	data, err := os.ReadFile(out)
	if err != nil || len(data) > LogoMax {
		return nil
	}
	return data
}

// LookSettings reads the settings page. ok is false when a page is there that is not a JSON
// object: it was written by hand and must not be overwritten.
func LookSettings(repo string) (set map[string]any, ok bool) {
	text := bytes.TrimSpace(exportOf(repo, "wiki", "export", LookPage))
	if len(text) == 0 {
		return map[string]any{}, true
	}
	if json.Unmarshal(text, &set) != nil || set == nil {
		return map[string]any{}, false
	}
	return set, true
}

// LookColor is the colour the repository chose, "" for none.
func LookColor(repo string) string {
	set, _ := LookSettings(repo)
	if color, _ := set["color"].(string); LookColorRe.MatchString(color) {
		return color
	}
	return ""
}

// LookPicture is the repository's logo as a data: address, "" for none. What a copy of the
// project sent is not trusted: only a real picture is shown.
func LookPicture(repo string) string {
	data := exportOf(repo, "uv", "export", LookLogo)
	if data == nil || LogoType(data) == "" {
		return ""
	}
	return "data:" + LogoType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
}

type seenLook struct {
	at   time.Time
	size int64
	look Look
}

var (
	looksMu sync.Mutex
	looks   = map[string]seenLook{}
)

// ReadLook reads the look of a repository file, kept until the file changes: a list of
// projects asks for every one.
func ReadLook(repo string) Look {
	st, err := os.Stat(repo)
	if err != nil {
		return Look{}
	}
	looksMu.Lock()
	c, ok := looks[repo]
	looksMu.Unlock()
	if ok && c.at.Equal(st.ModTime()) && c.size == st.Size() {
		return c.look
	}
	var v Look
	// no export is run for a project that has neither
	there, err := RunFossil(filepath.Dir(repo), "sql", "-R", repo, "SELECT 'page' FROM tag WHERE tagname='wiki-"+LookPage+"' UNION ALL SELECT 'uv' FROM sqlite_schema WHERE name='unversioned'")
	if err == nil && strings.Contains(there, "page") {
		v.Color = LookColor(repo)
	}
	if err == nil && strings.Contains(there, "uv") {
		v.Logo = LookPicture(repo)
	}
	looksMu.Lock()
	looks[repo] = seenLook{st.ModTime(), st.Size(), v}
	looksMu.Unlock()
	return v
}

// GroupLook is the look of the project of a group.
func GroupLook(name string) (Look, error) {
	repo, err := groupRepo(name)
	if err != nil {
		return Look{}, err
	}
	return ReadLook(repo), nil
}

// SetGroupLook changes it and says what it is now. logo is a picture in base64; nil leaves
// it, "" removes it.
func SetGroupLook(name, color string, logo *string) (Look, error) {
	repo, err := groupRepo(name)
	if err != nil {
		return Look{}, err
	}
	var data []byte
	if logo != nil {
		data, err = base64.StdEncoding.DecodeString(*logo)
		if err != nil {
			return Look{}, errors.New("bad picture")
		}
		data = append([]byte{}, data...)
	}
	if err := SetLook(repo, "", color, data); err != nil {
		return Look{}, err
	}
	return ReadLook(repo), nil
}

func groupRepo(name string) (string, error) {
	dir, err := GroupDir(name)
	if err != nil {
		return "", err
	}
	return RepositoryFile(dir)
}

// SetLook writes what changes in the repository, as who ("" for whoever Fossil thinks): a
// colour ("-" to have none of its own), a logo (nil: as it is, empty: none).
func SetLook(repo, who, color string, logo []byte) error {
	if color != "" && color != "-" && !LookColorRe.MatchString(color) {
		return errors.New("a colour is written #rrggbb")
	}
	if len(logo) > 0 && (len(logo) > LogoMax || LogoType(logo) == "") {
		return errors.New("a logo is an SVG, PNG, JPEG, GIF, WebP, AVIF or ICO picture of 64 KB at most")
	}
	dir, err := os.MkdirTemp("", "configmagic-look-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "file")
	defer func() {
		looksMu.Lock()
		delete(looks, repo)
		looksMu.Unlock()
	}()
	as := func(args ...string) []string {
		if who != "" {
			args = append(args, "--user", who)
		}
		return args
	}
	if color != "" {
		set, ok := LookSettings(repo)
		if !ok {
			return errors.New("the wiki page " + LookPage + " is not valid JSON: correct it first")
		}
		verb := "commit"
		if len(exportOf(repo, "wiki", "export", LookPage)) == 0 {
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
		if hits := ScanText(LookPage, string(data)); len(hits) > 0 {
			return errors.New("the wiki page " + LookPage + " seems to hold a password or key (" + hits[0] + "): write where it is kept instead")
		}
		if err := os.WriteFile(file, append(data, '\n'), 0o600); err != nil {
			return err
		}
		if _, err := RunFossil(dir, as("wiki", verb, LookPage, file, "-M", "text/plain", "-R", repo)...); err != nil {
			// a page emptied by hand is still there
			if _, err := RunFossil(dir, as("wiki", "commit", LookPage, file, "-M", "text/plain", "-R", repo)...); err != nil {
				return err
			}
		}
	}
	switch {
	case logo == nil:
	case len(logo) == 0:
		if exportOf(repo, "uv", "export", LookLogo) != nil {
			_, err = RunFossil(dir, as("uv", "rm", LookLogo, "-R", repo)...)
		}
	default:
		if err := os.WriteFile(file, logo, 0o600); err != nil {
			return err
		}
		_, err = RunFossil(dir, as("uv", "add", file, "--as", LookLogo, "-R", repo)...)
	}
	return err
}
