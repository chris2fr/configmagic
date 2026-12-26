package adminsrv

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// "Build from the sources": the themes the Hub's project holds, in src/hub/skin/ (for itself)
// and src/app/skin/ (for the other projects), are copied into the Hub's state folder and laid
// over the built-in skin. A theme runs code on the projects that wear it, so nothing changes
// until a Hub Admin builds, and only while Hub Admins alone may change the files.

var skinSources = []string{"header.txt", "footer.txt", "css.txt", "details.txt"}

// skinExtra is a stylesheet added after the built-in one, for a small change.
const skinExtra = "extra.css"

func (s *Server) skinDir(target string) string {
	if s.cfg.StateDir == "" {
		return ""
	}
	return filepath.Join(s.cfg.StateDir, "skinsrc", target)
}

// skinOpts adds to o what was built for this project's theme.
func (s *Server) skinOpts(project string, o core.SkinOptions) core.SkinOptions {
	target := "app"
	if p := s.hubProject(); p != "" && project == p {
		target = "hub"
	}
	if dir := s.skinDir(target); dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			o.Overlay = dir
		}
	}
	return o
}

// buildSkins writes the themes of the sources and says which files it took.
func (s *Server) buildSkins() (taken []string, err error) {
	project := s.hubProject()
	if project == "" || s.cfg.StateDir == "" {
		return nil, errors.New("this Hub has no project of its own")
	}
	writers, err := s.siteWriters(project)
	if err != nil {
		return nil, err
	}
	if len(writers) > 0 {
		return nil, errors.New("nothing was built: these accounts are no Hub Admin’s and may change the files: " + strings.Join(writers, ", "))
	}
	s.mu.Lock()
	s.site = nil // read the sources again
	s.mu.Unlock()
	c, err := s.siteFiles(project)
	if err != nil {
		return nil, err
	}
	taken = []string{}
	for _, target := range []string{"hub", "app"} {
		from := "src/" + target + "/skin/"
		files := map[string][]byte{}
		for _, name := range append([]string{skinExtra}, skinSources...) {
			if !c.all[from+name] {
				continue
			}
			b, err := c.readFile(from+name, sitePageLimit)
			if err != nil {
				return nil, errors.New(from + name + " could not be read")
			}
			files[name] = b
			taken = append(taken, from+name)
		}
		if extra, ok := files[skinExtra]; ok {
			css := files["css.txt"]
			if css == nil {
				if css, err = core.BundledSkinFile("css.txt"); err != nil {
					return nil, err
				}
			}
			files["css.txt"] = append(append(append([]byte{}, css...), '\n'), extra...)
			delete(files, skinExtra)
		}
		// the folder holds only what this build took
		dir := s.skinDir(target)
		for _, name := range skinSources {
			if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
		}
		if len(files) == 0 {
			continue
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		for name, b := range files {
			if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
				return nil, err
			}
		}
	}
	return taken, nil
}

// buildRoute is the Hub Admin's button: build, then dress the Hub's own project.
func (s *Server) buildRoute(mux *http.ServeMux, who func(http.ResponseWriter, *http.Request) (string, bool)) {
	mux.HandleFunc("/api/build", func(w http.ResponseWriter, r *http.Request) {
		actor, ok := who(w, r)
		if !ok {
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Requested-With") != "configmagic" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return
		}
		taken, err := s.buildSkins()
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		repo, err := s.repoFile(HubProject)
		if err == nil {
			writeMu.Lock()
			s.hubSkin(filepath.Dir(repo), repo)
			writeMu.Unlock()
		}
		problems := []string{}
		if c, _, _ := s.siteState(); c != nil {
			problems = append(problems, c.problems...)
		}
		s.audit(actor, HubProject, "build", strings.Join(taken, " "))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "taken": taken, "problems": problems})
	})
}
