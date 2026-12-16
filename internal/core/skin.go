package core

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/chris2fr/configmagic/skins"
)

// DefaultSkin is the skin used when none is named.
const DefaultSkin = "configmagic-multilingual"

// SkinOptions says how a skin is applied.
type SkinOptions struct {
	Name      string // a built-in skin; default DefaultSkin
	Dir       string // or a folder of skin files (header.txt, footer.txt, css.txt, details.txt, wiki/...)
	Lang      string // default language of the pages: fr, en or ar
	SSOLogout string // where the sign-in proxy signs people out; empty = Fossil's own login
	Wiki      bool   // also create the starter wiki pages that do not exist yet
}

var skinNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var skinLangRe = regexp.MustCompile(`^(fr|en|ar)$`)

// ListSkins names the built-in skins.
func ListSkins() []string {
	ents, _ := fs.ReadDir(skins.FS, ".")
	var out []string
	for _, e := range ents {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}

func skinFS(o SkinOptions) (fs.FS, error) {
	if o.Dir != "" {
		st, err := os.Stat(o.Dir)
		if err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s is not a folder", o.Dir)
		}
		return os.DirFS(o.Dir), nil
	}
	n := o.Name
	if n == "" {
		n = DefaultSkin
	}
	if !skinNameRe.MatchString(n) {
		return nil, errors.New("unknown skin")
	}
	sub, err := fs.Sub(skins.FS, n)
	if err != nil {
		return nil, errors.New("unknown skin")
	}
	if _, err := fs.Stat(sub, "header.txt"); err != nil {
		return nil, errors.New("unknown skin")
	}
	return sub, nil
}

// tune sets the skin's own variables: its default language and sign-out address.
func tune(header string, o SkinOptions) (string, error) {
	if o.Lang != "" {
		if !skinLangRe.MatchString(o.Lang) {
			return "", errors.New("language must be fr, en or ar")
		}
		header = strings.Replace(header, `set lang "fr"`, `set lang "`+o.Lang+`"`, 1)
	}
	if o.SSOLogout != "" {
		u := o.SSOLogout
		if len(u) > 500 || !(strings.HasPrefix(u, "/") || strings.HasPrefix(u, "https://")) || strings.ContainsAny(u, "\"'<>\\{}[]$ \r\n\t") {
			return "", errors.New("the sign-out address must start with / or https:// and hold no quotes or spaces")
		}
		header = strings.Replace(header, `set sso_logout ""`, `set sso_logout "`+u+`"`, 1)
	}
	return header, nil
}

// ApplySkin writes a skin into a project's repository. The project is given as a
// checkout folder (dir) or, on a server, as a repository file (repoFile).
func ApplySkin(dir, repoFile string, o SkinOptions) (string, error) {
	sf, err := skinFS(o)
	if err != nil {
		return "", err
	}
	base := []string{}
	if repoFile != "" {
		base = []string{"-R", repoFile}
	}
	run := func(args ...string) (string, error) { return RunFossil(dir, append(args, base...)...) }

	var sql strings.Builder
	var done []string
	for _, f := range []struct{ key, file string }{{"header", "header.txt"}, {"footer", "footer.txt"}, {"css", "css.txt"}, {"details", "details.txt"}} {
		b, err := fs.ReadFile(sf, f.file)
		if err != nil {
			if f.key == "details" {
				continue
			}
			return "", fmt.Errorf("the skin has no %s", f.file)
		}
		if len(b) > 200000 || strings.ContainsRune(string(b), 0) {
			return "", fmt.Errorf("%s is too large or not text", f.file)
		}
		text := string(b)
		if f.key == "header" {
			if text, err = tune(text, o); err != nil {
				return "", err
			}
		}
		fmt.Fprintf(&sql, "REPLACE INTO config(name,value,mtime) VALUES('%s',CAST(x'%s' AS TEXT),strftime('%%s','now'));", f.key, hex.EncodeToString([]byte(text)))
		done = append(done, f.key)
	}
	if _, err := run("sql", sql.String()); err != nil {
		return "", err
	}
	msg := "skin applied: " + strings.Join(done, ", ")

	if o.Wiki {
		have := map[string]bool{}
		if out, err := run("wiki", "list"); err == nil {
			for _, l := range strings.Split(out, "\n") {
				have[strings.TrimSpace(l)] = true
			}
		}
		// the page is recorded under a real user of the project: one who may administer it
		author := ""
		if out, err := run("sql", "SELECT login FROM user WHERE cap LIKE '%s%' OR cap LIKE '%a%' ORDER BY login LIMIT 1"); err == nil {
			author = strings.ReplaceAll(strings.Trim(strings.TrimSpace(out), "'"), "''", "'")
		}
		if author == "" {
			return msg + "; wiki pages not created (the project has no administrator account)", nil
		}
		var made []string
		_ = fs.WalkDir(sf, "wiki", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			page := strings.TrimPrefix(p, "wiki/")
			if have[page] || len(page) > 100 {
				return nil
			}
			b, _ := fs.ReadFile(sf, p)
			tmp, e := os.CreateTemp("", "cmwiki")
			if e != nil {
				return nil
			}
			defer os.Remove(tmp.Name())
			tmp.Write(b)
			tmp.Close()
			if _, e := run("wiki", "create", page, tmp.Name(), "-M", "text/x-markdown", "-U", author); e == nil {
				made = append(made, path.Base(path.Dir(p))+"/"+path.Base(p))
			}
			return nil
		})
		if len(made) > 0 {
			msg += "; wiki pages created: " + strings.Join(made, ", ")
		}
	}
	return msg, nil
}
