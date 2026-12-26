package core

import (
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
	Overlay   string // a folder whose files take the place of the built-in skin's of the same name
	Lang      string // default language of the pages: fr, en or ar
	SSOLogout string // where the sign-in proxy signs people out; empty = Fossil's own login
	Wiki      bool   // also create the starter wiki pages that do not exist yet
	DryRun    bool   // only report what would change; write nothing
	IndexPage string // also set Fossil's index-page (what "/" shows), e.g. /wiki?name=en/Index; empty = leave it alone
}

var skinNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var indexPageRe = regexp.MustCompile(`^/[A-Za-z0-9._~/%+=,:@?&-]{0,198}$`)
var skinLangRe = regexp.MustCompile(`^(fr|en|ar)$`)

// ValidIndexPage says whether a path may be used as a project's index page.
func ValidIndexPage(p string) bool {
	return indexPageRe.MatchString(p) && !strings.HasPrefix(p, "//")
}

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

// BundledSkinVersion is the version of the skin this program carries and applies by default.
func BundledSkinVersion() string {
	sf, err := skinFS(SkinOptions{})
	if err != nil {
		return ""
	}
	return skinVersion(sf)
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
	if o.Overlay != "" {
		return overlayFS{os.DirFS(o.Overlay), sub}, nil
	}
	return sub, nil
}

// overlayFS gives a file of top where it has one, else base's. Folders are base's.
type overlayFS struct{ top, base fs.FS }

func (o overlayFS) Open(name string) (fs.File, error) {
	if st, err := fs.Stat(o.top, name); err == nil && st.Mode().IsRegular() {
		if _, err := fs.Stat(o.base, name); err == nil {
			return o.top.Open(name)
		}
	}
	return o.base.Open(name)
}

// BundledSkinFile is a file of the built-in skin.
func BundledSkinFile(name string) ([]byte, error) {
	sf, err := skinFS(SkinOptions{})
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(sf, name)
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
//
// Before it changes anything it keeps the project's previous skin (one backup,
// see SkinRestore), and afterwards it stamps the project with what was applied
// (see SkinStatus). With DryRun it only reports.
func ApplySkin(dir, repoFile string, o SkinOptions) (string, error) {
	sf, err := skinFS(o)
	if err != nil {
		return "", err
	}
	run := projectRunner(dir, repoFile)

	texts, order, srcHash, err := buildSkin(sf, o)
	if err != nil {
		return "", err
	}
	if o.IndexPage != "" && !ValidIndexPage(o.IndexPage) {
		return "", errors.New("the index page must be a path on the project, starting with / (for example /wiki?name=en/Index)")
	}
	cur, err := readConfig(run)
	if err != nil {
		return "", err
	}
	var changes []string
	differs := false
	for _, k := range order {
		old, has := cur[k]
		switch {
		case !has:
			changes = append(changes, k+": new")
			differs = true
		case old == texts[k]:
			changes = append(changes, k+": unchanged")
		default:
			changes = append(changes, fmt.Sprintf("%s: changed (%d -> %d bytes)", k, len(old), len(texts[k])))
			differs = true
		}
	}
	if o.IndexPage != "" {
		switch old, has := cur[indexKey]; {
		case !has:
			changes = append(changes, indexKey+": new")
			differs = true
		case old == o.IndexPage:
			changes = append(changes, indexKey+": unchanged")
		default:
			changes = append(changes, fmt.Sprintf("%s: changed (%s -> %s)", indexKey, old, o.IndexPage))
			differs = true
		}
	}
	stamp := newStamp(skinLabel(o), skinVersion(sf), srcHash, o.Lang, texts, order)
	stamp.Index = o.IndexPage
	if stamp.Index == "" {
		stamp.Index = parseStamp(cur[stampKey]).Index // left alone, so still the one recorded
	}

	if o.DryRun {
		msg := "dry run, nothing written. " + strings.Join(changes, "; ")
		if st := parseStamp(cur[stampKey]); st.Skin != "" {
			msg += fmt.Sprintf(". Now: %s v%s (%s)", st.Skin, st.Version, st.Hash)
		} else {
			msg += ". Now: no ConfigMagic skin recorded"
		}
		msg += fmt.Sprintf(". After: %s v%s (%s)", stamp.Skin, stamp.Version, stamp.Hash)
		if differs {
			msg += ". The current skin would be kept as a backup (skin restore)"
		}
		msg += ". Ticket settings the project has not set itself would be set"
		if o.Wiki {
			have := map[string]bool{}
			if out, err := run("wiki", "list"); err == nil {
				for _, l := range strings.Split(out, "\n") {
					have[strings.TrimSpace(l)] = true
				}
			}
			var would []string
			_ = fs.WalkDir(sf, "wiki", func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() && !have[strings.TrimPrefix(p, "wiki/")] {
					would = append(would, strings.TrimPrefix(p, "wiki/"))
				}
				return nil
			})
			if len(would) > 0 {
				msg += ". Wiki pages that would be created: " + strings.Join(would, ", ")
			}
		}
		return msg, nil
	}

	var sql strings.Builder
	if differs {
		exp, err := exportSkin(run)
		if err != nil {
			return "", err
		}
		sql.WriteString(setConfig(backupKey, backupText(cur, exp)))
	}
	for _, k := range order {
		sql.WriteString(setConfig(k, texts[k]))
	}
	if o.IndexPage != "" {
		sql.WriteString(setConfig(indexKey, o.IndexPage))
	}
	sql.WriteString(setConfig(stampKey, stamp.String()))
	if _, err := run("sql", sql.String()); err != nil {
		return "", err
	}
	msg := "skin applied: " + strings.Join(order, ", ") + fmt.Sprintf(" (%s v%s)", stamp.Skin, stamp.Version)
	if differs {
		msg += "; the previous skin is kept as a backup"
	}
	// only what is not set yet: a project's own /tktsetup stays
	if set, err := setUpTickets(run); err != nil {
		return msg + "; the ticket settings could not be set: " + err.Error(), nil
	} else if len(set) > 0 {
		msg += "; ticket settings added: " + strings.Join(set, ", ")
	}

	if o.Wiki {
		have := map[string]bool{}
		if out, err := run("wiki", "list"); err == nil {
			for _, l := range strings.Split(out, "\n") {
				have[strings.TrimSpace(l)] = true
			}
		}
		// the page is recorded under a real user of the project: one who may administer it
		author := ""
		out, aerr := run("sql", "SELECT login FROM user WHERE cap LIKE '%s%' OR cap LIKE '%a%' ORDER BY login LIMIT 1")
		if aerr != nil {
			// not "no administrator": we could not look
			return msg + "; wiki pages not created (could not read the project's accounts: " + aerr.Error() + ")", nil
		}
		author = strings.ReplaceAll(strings.Trim(strings.TrimSpace(out), "'"), "''", "'")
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
