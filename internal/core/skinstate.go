package core

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/release"
)

// A skin applied by ConfigMagic leaves two extra rows in the project's Fossil
// `config` table: a stamp saying what was applied, and one backup of whatever
// skin was there before. Fossil ignores both.
const (
	stampKey  = "configmagic-skin"
	backupKey = "configmagic-skin-backup"
	indexKey  = "index-page" // Fossil's own row: what the project's "/" shows
)

var skinKeys = []string{"header", "footer", "css", "details"}

// SkinStamp is what a project's skin was made from.
type SkinStamp struct {
	Skin    string // built-in name, or dir:<folder>
	Version string // the skin's own VERSION file, or "custom"
	Hash    string // of the skin's source files: changes whenever the skin does
	Applied string // of the values written: tells whether someone edited them since
	Lang    string
	At      string
	Index   string // the index-page this apply set, if it did
}

func (s SkinStamp) String() string {
	return fmt.Sprintf("skin=%s\nversion=%s\nhash=%s\napplied=%s\nlang=%s\nat=%s\nindex=%s\n", s.Skin, s.Version, s.Hash, s.Applied, s.Lang, s.At, s.Index)
}

func parseStamp(text string) SkinStamp {
	var s SkinStamp
	for _, l := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if !ok {
			continue
		}
		switch k {
		case "skin":
			s.Skin = v
		case "version":
			s.Version = v
		case "hash":
			s.Hash = v
		case "applied":
			s.Applied = v
		case "lang":
			s.Lang = v
		case "at":
			s.At = v
		case "index":
			s.Index = v
		}
	}
	return s
}

func short(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:6]) }

func appliedHash(texts map[string]string, order []string) string {
	var b strings.Builder
	for _, k := range order {
		b.WriteString(k + "\x00" + texts[k] + "\x00")
	}
	return short([]byte(b.String()))
}

func newStamp(label, version, srcHash, lang string, texts map[string]string, order []string) SkinStamp {
	if lang == "" {
		lang = "-"
	}
	return SkinStamp{Skin: label, Version: version, Hash: srcHash, Applied: appliedHash(texts, order), Lang: lang, At: time.Now().UTC().Format(time.RFC3339)}
}

func skinLabel(o SkinOptions) string {
	if o.Dir != "" {
		return "dir:" + filepath.Base(o.Dir)
	}
	if o.Name != "" {
		return o.Name
	}
	return DefaultSkin
}

func skinVersion(sf fs.FS) string {
	if b, err := fs.ReadFile(sf, "VERSION"); err == nil {
		if v := strings.TrimSpace(string(b)); v != "" && len(v) <= 20 && !strings.ContainsAny(v, "\n\r=") {
			return v
		}
	}
	return "custom"
}

// buildSkin reads a skin's files and tunes them. order lists the keys in write order.
func buildSkin(sf fs.FS, o SkinOptions) (texts map[string]string, order []string, srcHash string, err error) {
	texts = map[string]string{}
	var src strings.Builder
	for _, f := range []struct{ key, file string }{{"header", "header.txt"}, {"footer", "footer.txt"}, {"css", "css.txt"}, {"details", "details.txt"}} {
		b, e := fs.ReadFile(sf, f.file)
		if e != nil {
			if f.key == "details" {
				continue
			}
			return nil, nil, "", fmt.Errorf("the skin has no %s", f.file)
		}
		if len(b) > 200000 || strings.ContainsRune(string(b), 0) {
			return nil, nil, "", fmt.Errorf("%s is too large or not text", f.file)
		}
		src.WriteString(f.key + "\x00" + string(b) + "\x00")
		text := strings.ReplaceAll(string(b), "{{version}}", release.Number)
		if f.key == "header" {
			if text, e = tune(text, o); e != nil {
				return nil, nil, "", e
			}
		}
		texts[f.key] = text
		order = append(order, f.key)
	}
	return texts, order, short([]byte(src.String())), nil
}

func setConfig(name, text string) string {
	return fmt.Sprintf("REPLACE INTO config(name,value,mtime) VALUES('%s',CAST(x'%s' AS TEXT),strftime('%%s','now'));", name, hex.EncodeToString([]byte(text)))
}

func delConfig(name string) string { return fmt.Sprintf("DELETE FROM config WHERE name='%s';", name) }

// readConfig returns the skin rows (and the stamp and backup) that exist.
func readConfig(run func(args ...string) (string, error)) (map[string]string, error) {
	names := append(append([]string{}, skinKeys...), stampKey, backupKey, indexKey)
	q := "SELECT name||'='||hex(value) FROM config WHERE name IN ('" + strings.Join(names, "','") + "')"
	out, err := run("sql", q)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		l = strings.Trim(strings.TrimSpace(l), "'")
		k, h, ok := strings.Cut(l, "=")
		if !ok {
			continue
		}
		b, e := hex.DecodeString(h)
		if e != nil {
			continue
		}
		m[k] = string(b)
	}
	return m, nil
}

const skinExportHead = "# The \"skin\" configuration exported from"

// exportSkin returns the project's whole skin area, as Fossil itself writes it with
// `fossil configuration export skin`: header, footer, CSS and details, but also the
// JavaScript, logo, background and icon a hand-made skin may carry.
func exportSkin(run func(args ...string) (string, error)) (string, error) {
	f, err := os.CreateTemp("", "cmskin")
	if err != nil {
		return "", err
	}
	f.Close()
	defer os.Remove(f.Name())
	if _, err := run("configuration", "export", "skin", f.Name()); err != nil {
		return "", err
	}
	b, err := os.ReadFile(f.Name())
	return string(b), err
}

// importSkin puts an exported skin area back, after wiping the area to Fossil's defaults.
func importSkin(run func(args ...string) (string, error), export string) error {
	if !strings.HasPrefix(export, skinExportHead) {
		return errors.New("the backup is not a Fossil skin export")
	}
	f, err := os.CreateTemp("", "cmskin")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(export)
	f.Close()
	if err != nil {
		return err
	}
	if _, err := run("configuration", "reset", "skin"); err != nil {
		return err
	}
	_, err = run("configuration", "import", f.Name())
	return err
}

// backupText records the current skin (Fossil's export of the skin area) and stamp.
func backupText(cur map[string]string, export string) string {
	var b strings.Builder
	b.WriteString("at=" + time.Now().UTC().Format(time.RFC3339) + "\n")
	if v, ok := cur[stampKey]; ok {
		b.WriteString("stamp=" + hex.EncodeToString([]byte(v)) + "\n")
	}
	if v, ok := cur[indexKey]; ok {
		b.WriteString("index=" + hex.EncodeToString([]byte(v)) + "\n")
	}
	b.WriteString("export=" + hex.EncodeToString([]byte(export)) + "\n")
	return b.String()
}

func parseBackup(text string) (rows map[string]string, at string) {
	rows = map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if !ok {
			continue
		}
		if k == "at" {
			at = v
			continue
		}
		if b, err := hex.DecodeString(v); err == nil {
			rows[k] = string(b)
		}
	}
	return
}

// ErrNoProject is what a skin command says when it is not inside a project folder.
var ErrNoProject = errors.New("this folder is not an open project: give a project name (skin apply NAME), run the command from the project's folder, or use --repo FILE for a repository file")

func projectRunner(dir, repoFile string) func(args ...string) (string, error) {
	base := []string{}
	if repoFile != "" {
		base = []string{"-R", repoFile}
	}
	return func(args ...string) (string, error) {
		out, err := RunFossil(dir, append(args, base...)...)
		if err != nil && repoFile == "" && strings.Contains(err.Error(), "use --repository or -R") {
			return out, ErrNoProject
		}
		return out, err
	}
}

// SkinRestore puts back the skin that was in place before the last apply. The skin
// it replaces becomes the new backup, so running it twice goes back and forth.
func SkinRestore(dir, repoFile string) (string, error) {
	// `configuration reset` leaves a config-backup-* file in the current folder; run it
	// from a scratch folder when we have a repository file, else clean up after it.
	var before map[string]bool
	if repoFile != "" {
		abs, err := filepath.Abs(repoFile)
		if err != nil {
			return "", err
		}
		repoFile = abs
		tmp, err := os.MkdirTemp("", "cmrestore")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(tmp)
		dir = tmp
	} else {
		before = map[string]bool{}
		old, _ := filepath.Glob(filepath.Join(dir, "config-backup-*"))
		for _, f := range old {
			before[f] = true
		}
		defer func() {
			now, _ := filepath.Glob(filepath.Join(dir, "config-backup-*"))
			for _, f := range now {
				if !before[f] {
					os.Remove(f)
				}
			}
		}()
	}
	run := projectRunner(dir, repoFile)
	cur, err := readConfig(run)
	if err != nil {
		return "", err
	}
	bk, ok := cur[backupKey]
	if !ok {
		return "", errors.New("there is no backup: no skin was applied with ConfigMagic yet")
	}
	rows, _ := parseBackup(bk)
	now, err := exportSkin(run)
	if err != nil {
		return "", err
	}
	if err := importSkin(run, rows["export"]); err != nil {
		return "", err
	}
	var sql strings.Builder
	sql.WriteString(setConfig(backupKey, backupText(cur, now)))
	// the index page is put back only if the skin being replaced was the one that set it
	if parseStamp(cur[stampKey]).Index != "" {
		if v, ok := rows["index"]; ok {
			sql.WriteString(setConfig(indexKey, v))
		} else {
			sql.WriteString(delConfig(indexKey))
		}
	}
	if v, ok := rows["stamp"]; ok {
		sql.WriteString(setConfig(stampKey, v))
	} else {
		sql.WriteString(delConfig(stampKey))
	}
	if _, err := run("sql", sql.String()); err != nil {
		return "", err
	}
	return "previous skin restored; the one it replaced is kept as the backup", nil
}

// SkinState says what a project's skin is and whether it is current.
type SkinState struct {
	Applied   bool   `json:"applied"` // ConfigMagic recorded a skin
	Skin      string `json:"skin"`    // name
	Version   string `json:"version"` // version applied
	Latest    string `json:"latest"`  // version in this program
	Lang      string `json:"lang"`
	At        string `json:"at"`         // when it was applied
	Newer     bool   `json:"newer"`      // the project has a newer version than this program carries: update the program, not the project
	UpToDate  bool   `json:"up_to_date"` // the applied skin's files equal this program's
	Edited    bool   `json:"edited"`     // someone changed the skin since (Fossil's own editor)
	HasBackup bool   `json:"has_backup"`
	BackupAt  string `json:"backup_at"`
	IndexPage string `json:"index_page"` // what "/" shows now, when a ConfigMagic apply set it
}

// SkinStatus compares a project with the built-in (or given) skin.
func SkinStatus(dir, repoFile string, o SkinOptions) (SkinState, error) {
	var st SkinState
	sf, err := skinFS(o)
	if err != nil {
		return st, err
	}
	texts, order, srcHash, err := buildSkin(sf, o)
	if err != nil {
		return st, err
	}
	cur, err := readConfig(projectRunner(dir, repoFile))
	if err != nil {
		return st, err
	}
	st.Latest = skinVersion(sf)
	if bk, ok := cur[backupKey]; ok {
		st.HasBackup = true
		_, st.BackupAt = parseBackup(bk)
	}
	stamp, ok := cur[stampKey]
	if !ok {
		return st, nil
	}
	p := parseStamp(stamp)
	st.Applied, st.Skin, st.Version, st.Lang, st.At = true, p.Skin, p.Version, p.Lang, p.At
	st.IndexPage = p.Index
	st.UpToDate = p.Skin == skinLabel(o) && p.Hash == srcHash
	st.Newer = !st.UpToDate && p.Skin == skinLabel(o) && versionNewer(p.Version, st.Latest)
	have := map[string]string{}
	for _, k := range order {
		have[k] = cur[k]
	}
	st.Edited = appliedHash(have, order) != p.Applied
	_ = texts
	return st, nil
}

// versionNewer says whether version a is a larger whole number than b ("4" is newer than "3").
// Anything else (a "custom" skin, a word) is never newer.
func versionNewer(a, b string) bool {
	x, err1 := strconv.Atoi(a)
	y, err2 := strconv.Atoi(b)
	return err1 == nil && err2 == nil && x > y
}
