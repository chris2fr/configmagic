package adminsrv

// Unversioned files are what Fossil keeps without history: installers, manuals and the like,
// offered for download. Its web pages only list them; here they can also be added and deleted,
// by people with the right y. A change cannot be undone.

import (
	"encoding/base64"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/chris2fr/configmagic/internal/core"
)

// uvMax is the largest file taken or handed out here; bigger ones go through fossil itself.
const uvMax = 20 << 20

type uvFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Date string `json:"date"`
	Hash string `json:"hash"` // of its content: the same on two sides means the same file
}

// uvName says whether n can safely name an unversioned file: nothing Fossil's command line
// would read as an option or a pattern, and nothing that climbs out of a folder.
func uvName(n string) bool {
	if n == "" || !utf8.ValidString(n) || utf8.RuneCountInString(n) > 200 || strings.ContainsAny(n, `\:*?[]`) {
		return false
	}
	for _, part := range strings.Split(n, "/") {
		if part == "" || part == "." || part == ".." || part != strings.TrimSpace(part) || strings.HasPrefix(part, "-") {
			return false
		}
	}
	return !strings.ContainsFunc(n, unicode.IsControl)
}

// downloads lists the unversioned files that are there (a deleted one keeps a row without content).
func (r *repoReader) downloads() ([]uvFile, error) {
	list := []uvFile{}
	var table []string
	if err := r.rows("SELECT json_quote(name) AS j FROM sqlite_master WHERE name='unversioned'", &table); err != nil || len(table) == 0 {
		return list, err
	}
	err := r.rows("SELECT json_object('name',name,'size',sz,'hash',hash,'date',datetime(mtime,'unixepoch')) AS j FROM unversioned WHERE hash IS NOT NULL AND name<>'"+lookLogo+"' ORDER BY name LIMIT 2000", &list)
	return list, err
}

func (r *repoReader) download1(name string) (uvFile, error) {
	list, err := r.downloads()
	if err != nil {
		return uvFile{}, err
	}
	for _, f := range list {
		if f.Name == name {
			return f, nil
		}
	}
	return uvFile{}, errNotFound
}

// sendDownload hands a file over as something to save, never to be shown on this address.
func (r *repoReader) sendDownload(w http.ResponseWriter, name string) error {
	f, err := r.download1(name)
	if err != nil {
		return err
	}
	if !uvName(name) {
		return errNotFound
	}
	if f.Size > uvMax {
		return errTooBig
	}
	dir, err := os.MkdirTemp("", "configmagic-uv-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "file")
	if _, err := core.RunFossil(dir, "uv", "export", name, out, "-R", r.file); err != nil {
		return err
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(name)}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "sandbox")
	_, _ = w.Write(data)
	return nil
}

type uvChange struct {
	Project string `json:"project"`
	Name    string `json:"name"`
	Data    string `json:"data"` // the file, in base64
}

func (s *Server) uvRoutes(mux *http.ServeMux) {
	change := func(add bool) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			fail := func(code int, msg string) { writeJSON(w, code, map[string]any{"error": msg}) }
			var c uvChange
			limit := int64(4096)
			if add {
				limit += uvMax * 4 / 3
			}
			who, ok := s.writerUpTo(w, req, &c, func() string { return c.Project }, limit)
			if !ok {
				return
			}
			if !who.may.UvWrite {
				fail(http.StatusForbidden, "your account on this project may not change its downloads")
				return
			}
			if !uvName(c.Name) {
				fail(http.StatusBadRequest, `a file name is at most 200 characters, without \ : * ? [ ] or a leading dash`)
				return
			}
			// a project's secrets are its administrators' to change
			if strings.EqualFold(c.Name, core.VaultName) && !who.may.Admin {
				fail(http.StatusForbidden, "only a project administrator may change the project's vault")
				return
			}
			// whoever writes it, a vault is not put where anyone can fetch it (design/vault.md)
			if add && strings.EqualFold(c.Name, core.VaultName) {
				us, err := s.users(c.Project)
				if err != nil || visitorRights(us).Code {
					fail(http.StatusForbidden, "this project's files can be read by anyone: a vault belongs in a private project only")
					return
				}
			}
			var data []byte
			if c.Name == lookLogo {
				fail(http.StatusBadRequest, "that file is the project's logo: use Project Admin")
				return
			}
			if add {
				var err error
				if data, err = base64.StdEncoding.DecodeString(c.Data); err != nil || len(data) > uvMax {
					fail(http.StatusBadRequest, "the file is too big: 20 MB at most")
					return
				}
				hits := core.ScanText("name", c.Name)
				if len(data) <= textLimit && utf8.Valid(data) {
					hits = append(hits, core.ScanText(c.Name, string(data))...)
				}
				if len(hits) > 0 {
					fail(http.StatusForbidden, "Not saved: this looks like a password or key ("+hits[0]+"). Write where the secret is kept, not the secret itself. If it is not a secret, add "+core.AllowMark+" on that line.")
					return
				}
			}

			writeMu.Lock()
			defer writeMu.Unlock()
			dir, err := os.MkdirTemp("", "configmagic-uv-")
			if err == nil {
				defer os.RemoveAll(dir)
				if add {
					in := filepath.Join(dir, "file")
					if err = os.WriteFile(in, data, 0o600); err == nil {
						_, err = core.RunFossil(dir, "uv", "add", in, "--as", c.Name, "--user", who.login, "-R", who.repo)
					}
				} else {
					var r *repoReader
					if r, err = s.reader(c.Project); err == nil {
						if _, e := r.download1(c.Name); e != nil {
							fail(http.StatusNotFound, "not found")
							return
						}
						_, err = core.RunFossil(dir, "uv", "rm", c.Name, "--user", who.login, "-R", who.repo)
					}
				}
			}
			if err != nil {
				s.failed(c.Project, "change downloads", err, "", c.Name)
				fail(http.StatusInternalServerError, "could not change the downloads (details in the server log)")
				return
			}
			action := "uv-delete"
			if add {
				action = "uv-add"
			}
			s.audit(who.email, c.Project, action, c.Name)
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": c.Name})
		}
	}
	mux.HandleFunc("/api/repo/uv/add", change(true))
	mux.HandleFunc("/api/repo/uv/delete", change(false))
}
