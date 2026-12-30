// Package console is Configmagic in a browser on working copies kept on the server
// (design/console.md). Project files and settings are written by people with write access,
// so everything in a copy is treated as untrusted: no path leaves the copy, no link is
// followed, and Fossil is never let run a command or use the network from it.
package console

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/chris2fr/configmagic/internal/core"
)

// Access answers who may change what; adminsrv.Server is one.
type Access interface {
	Projects() []string
	CheckinRight(email, project string) (login, repo string, ok bool)
}

// Config says where the copies live and how large they may grow.
type Config struct {
	StateDir  string
	Version   string // shown at the bottom of the page
	PerPerson bool   // also offer each person a copy of their own (off for now)
	MaxFile   int64  // largest file written through the console
	MaxCopy   int64  // largest working copy
	MaxTotal  int64  // all copies together
	Reserve   int64  // free space that must remain on the disk
	IdleAfter time.Duration
	Audit     string
	Links     func(email, project string) Links // the project's other views; nil for none
}

// Links are the addresses of a project's other views, "" for those this person has not.
type Links struct {
	Fossil string `json:"fossil,omitempty"`
	Access string `json:"access,omitempty"`
	Admin  string `json:"admin,omitempty"`
	// who may see it: public, protected or private ("" where the server does not say)
	Visibility string `json:"visibility,omitempty"`
	// the project's long name and what it is for, where the server knows them
	Title string `json:"title,omitempty"`
	About string `json:"about,omitempty"`
}

// Defaults fills what was not given.
func (c *Config) Defaults() {
	set := func(p *int64, v int64) {
		if *p == 0 {
			*p = v
		}
	}
	set(&c.MaxFile, 5<<20)
	set(&c.MaxCopy, 200<<20)
	set(&c.MaxTotal, 1<<30)
	set(&c.Reserve, 500<<20)
	if c.IdleAfter == 0 {
		c.IdleAfter = 30 * 24 * time.Hour
	}
}

// The kinds of working copy: one per project that its writers share and, when switched on,
// one per person.
const (
	Mine   = "mine"
	Shared = "shared"
)

const (
	textLimit = 1 << 20 // largest file edited as text
	maxFiles  = 5000
)

// Console holds the copies.
type Console struct {
	cfg    Config
	access Access

	mu    sync.Mutex
	locks map[string]*sync.Mutex // one change at a time in a copy
	disk  sync.Mutex             // one size check and write at a time

	seq     map[string]int // changes made to each copy, for those who wait (wait.go)
	waiting int
}

// New prepares the state folder.
func New(cfg Config, access Access) (*Console, error) {
	cfg.Defaults()
	abs, err := filepath.Abs(cfg.StateDir)
	if err != nil {
		return nil, err
	}
	cfg.StateDir = abs
	if err := os.MkdirAll(filepath.Join(abs, "copies"), 0o700); err != nil {
		return nil, err
	}
	return &Console{cfg: cfg, access: access, locks: map[string]*sync.Mutex{}}, nil
}

// userError is something the person can act on; its text is shown as it is.
type userError struct {
	code int
	text string
}

func (e userError) Error() string { return e.text }

func refuse(code int, format string, a ...any) error {
	return userError{code, fmt.Sprintf(format, a...)}
}

// copyRef is one working copy, for one request by one person who may write.
type copyRef struct {
	project, area, email, login, repo string
	base, dir                         string // base holds the checkout folder and its record
}

// ref checks the person's rights, now, on every request.
func (c *Console) ref(email, project, area string) (copyRef, error) {
	r := copyRef{project: project, area: area, email: strings.ToLower(email)}
	login, repo, ok := c.access.CheckinRight(r.email, project)
	if !ok {
		return r, refuse(403, "you may not change the files of this project")
	}
	r.login, r.repo = login, repo
	owner := "shared"
	switch {
	case area == Shared:
	case area == Mine && c.cfg.PerPerson:
		h := sha256.Sum256([]byte(r.email))
		owner = "u-" + hex.EncodeToString(h[:12])
	default:
		return r, refuse(400, "no such working copy")
	}
	r.base = filepath.Join(c.cfg.StateDir, "copies", owner, strings.ReplaceAll(project, "/", "~"))
	r.dir = filepath.Join(r.base, "files")
	return r, nil
}

func (c *Console) lock(r copyRef) func() {
	c.mu.Lock()
	m := c.locks[r.base]
	if m == nil {
		m = &sync.Mutex{}
		c.locks[r.base] = m
	}
	c.mu.Unlock()
	m.Lock()
	return m.Unlock
}

func (c *Console) audit(r copyRef, action, what string) {
	if c.cfg.Audit == "" {
		return
	}
	f, err := os.OpenFile(c.cfg.Audit, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s console %s %s %s %q\n", time.Now().UTC().Format(time.RFC3339), r.email, r.project, r.area, action, what)
}

// ---- Fossil ----

func fossil(dir string, args ...string) (string, error) { return core.RunFossil(dir, args...) }

func projectCode(repo string) string {
	out, err := fossil(filepath.Dir(repo), "sql", "--readonly", "-R", repo, "SELECT value FROM config WHERE name='project-code'")
	if err != nil {
		return ""
	}
	return strings.Trim(strings.TrimSpace(out), "'")
}

// opened says whether the copy is there and still belongs to the repository of that name.
func (c *Console) opened(r copyRef) (bool, error) {
	b, err := os.ReadFile(filepath.Join(r.base, "project-code"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".fslckout")); err != nil {
		if _, err := os.Stat(filepath.Join(r.dir, "_FOSSIL_")); err != nil {
			return false, nil // never let Fossil look for a checkout higher up
		}
	}
	if string(b) != projectCode(r.repo) {
		return true, refuse(409, "this project was replaced by another of the same name: close the copy and open it again")
	}
	return true, nil
}

// need is opened for every action on a copy.
func (c *Console) need(r copyRef) error {
	ok, err := c.opened(r)
	if err == nil && !ok {
		err = refuse(409, "open the project first")
	}
	if err == nil {
		touch(r.base)
	}
	return err
}

func touch(base string) {
	now := time.Now()
	_ = os.Chtimes(filepath.Join(base, "project-code"), now, now)
}

func dirSize(dir string) (n int64) {
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, e := d.Info(); e == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

// room says whether add more bytes fit in the copy, among all copies and on the disk.
func (c *Console) room(r copyRef, add int64) error {
	if free, ok := freeSpace(c.cfg.StateDir); ok && free-add < c.cfg.Reserve {
		return refuse(507, "the server is short of disk space")
	}
	if dirSize(r.base)+add > c.cfg.MaxCopy {
		return refuse(507, "this working copy would be larger than allowed")
	}
	if dirSize(filepath.Join(c.cfg.StateDir, "copies"))+add > c.cfg.MaxTotal {
		return refuse(507, "the working copies of this server have reached their limit")
	}
	return nil
}

// Open creates the copy if it is not there.
func (c *Console) open(r copyRef) error {
	if ok, err := c.opened(r); ok || err != nil {
		return err
	}
	c.disk.Lock()
	defer c.disk.Unlock()
	if err := c.room(r, 0); err != nil {
		return err
	}
	_ = os.RemoveAll(r.base) // a half-made copy
	if err := os.MkdirAll(r.dir, 0o700); err != nil {
		return err
	}
	code := projectCode(r.repo)
	if _, err := fossil(r.dir, "open", r.repo, "--nosync"); err != nil {
		_ = os.RemoveAll(r.base)
		return fmt.Errorf("open: %w", err)
	}
	if err := c.room(r, 0); err != nil {
		_ = os.RemoveAll(r.base)
		return err
	}
	c.audit(r, "open", "")
	updated(r.base)
	return os.WriteFile(filepath.Join(r.base, "project-code"), []byte(code), 0o600)
}

// ---- paths ----

var reserved = map[string]bool{".fslckout": true, "_fossil_": true, ".fossil-settings": true}

// cleanPath accepts a relative path with plain names, as a browser writes it.
func cleanPath(p string) (string, error) {
	bad := refuse(400, "this file name is not accepted")
	if p == "" || len(p) > 500 || !utf8.ValidString(p) || strings.ContainsAny(p, `\:*?"<>|`) || path.Clean(p) != p || path.IsAbs(p) {
		return "", bad
	}
	if strings.IndexFunc(p, unicode.IsControl) >= 0 {
		return "", bad
	}
	for _, part := range strings.Split(p, "/") {
		l := strings.ToLower(part)
		if part == "." || part == ".." || len(part) > 200 || reserved[l] || strings.HasPrefix(l, ".fslckout") || strings.TrimSpace(part) != part {
			return "", bad
		}
	}
	return p, nil
}

// inside gives the place of a path in the copy, refusing to pass through a link.
func (r copyRef) inside(p string) (string, error) {
	p, err := cleanPath(p)
	if err != nil {
		return "", err
	}
	full := r.dir
	for _, part := range strings.Split(p, "/") {
		full = filepath.Join(full, part)
		st, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", refuse(400, "this file name is not accepted")
		}
		if !st.IsDir() && !st.Mode().IsRegular() {
			return "", refuse(403, "links and special files cannot be used here")
		}
	}
	return full, nil
}

// arg is a path as Fossil takes it, never mistaken for an option.
func arg(p string) string { return "./" + p }

// ---- reading ----

// File is one file of a copy and what happened to it since the last commit.
type File struct {
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	State string `json:"state"` // "", modified, added, new, deleted, conflict, renamed
}

// Status is what a copy holds.
type Status struct {
	Files   []File `json:"files"`
	Branch  string `json:"branch"`
	Changed int    `json:"changed"`
	More    bool   `json:"more"`
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// changes maps each changed path to its state.
func changes(dir string) (map[string]string, error) {
	out, err := fossil(dir, "changes", "--hash", "--classify")
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, l := range lines(out) {
		word, rest, ok := strings.Cut(l, " ")
		rest = strings.TrimLeft(rest, " ")
		if !ok || rest == "" || word != strings.ToUpper(word) {
			continue
		}
		if _, to, moved := strings.Cut(rest, "  ->  "); moved {
			rest = to
		}
		switch {
		case word == "CONFLICT":
			m[rest] = "conflict"
		case word == "MISSING" || word == "DELETED":
			m[rest] = "deleted"
		case strings.HasPrefix(word, "ADDED"):
			m[rest] = "added"
		case word == "RENAMED":
			m[rest] = "renamed"
		case word == "MERGED_WITH" || word == "CHERRYPICK" || word == "BACKOUT" || word == "INTEGRATE":
		default:
			m[rest] = "modified"
		}
	}
	extra, err := fossil(dir, "extras", "--dotfiles")
	if err != nil {
		return nil, err
	}
	for _, p := range lines(extra) {
		m[p] = "new"
	}
	return m, nil
}

func (c *Console) status(r copyRef) (Status, error) {
	var st Status
	ch, err := changes(r.dir)
	if err != nil {
		return st, err
	}
	tracked, err := fossil(r.dir, "ls")
	if err != nil {
		return st, err
	}
	all := map[string]bool{}
	for _, p := range lines(tracked) {
		all[p] = true
	}
	for p := range ch {
		all[p] = true
	}
	names := make([]string, 0, len(all))
	for p := range all {
		names = append(names, p)
	}
	sort.Strings(names)
	st.Changed, st.Files = len(ch), []File{}
	for _, p := range names {
		if len(st.Files) >= maxFiles && ch[p] == "" {
			st.More = true
			continue
		}
		f := File{Path: p, State: ch[p]}
		if fi, err := os.Lstat(filepath.Join(r.dir, filepath.FromSlash(p))); err == nil {
			f.Size = fi.Size()
		}
		st.Files = append(st.Files, f)
	}
	if out, err := fossil(r.dir, "branch", "current"); err == nil {
		st.Branch = strings.TrimSpace(out)
	}
	return st, nil
}

func hashOf(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:16]) }

// Text is a file opened for editing.
type Text struct {
	Path   string `json:"path"`
	Text   string `json:"text"`
	Base   string `json:"base"` // what the edit starts from
	Binary bool   `json:"binary"`
}

func (c *Console) read(r copyRef, p string) (Text, error) {
	t := Text{Path: p}
	full, err := r.inside(p)
	if err != nil {
		return t, err
	}
	st, err := os.Lstat(full)
	if err != nil || !st.Mode().IsRegular() {
		return t, refuse(404, "no such file")
	}
	if st.Size() > textLimit {
		t.Binary = true
		return t, nil
	}
	b, err := os.ReadFile(full)
	if err != nil {
		return t, err
	}
	if !utf8.Valid(b) || strings.IndexByte(string(b), 0) >= 0 {
		t.Binary = true
		return t, nil
	}
	t.Text, t.Base = string(b), hashOf(b)
	return t, nil
}

// ---- changing ----

// write stores a file. base is what the writer started from: "" means the file must be new,
// and anything else must still be what is there, so that nobody overwrites another unseen.
func (c *Console) write(r copyRef, p string, data []byte, base string, edited bool) error {
	full, err := r.inside(p)
	if err != nil {
		return err
	}
	if int64(len(data)) > c.cfg.MaxFile {
		return refuse(413, "the file is too large")
	}
	old, err := os.ReadFile(full)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if base != "" {
			return refuse(409, "the file was removed meanwhile")
		}
	case err != nil:
		return refuse(400, "this file name is not accepted")
	case base == "":
		return refuse(409, "a file of that name exists already")
	case base != hashOf(old):
		return refuse(409, "the file was changed meanwhile: reload it, your text is still here")
	default:
		// text typed in the browser keeps the line ends the file had; a file sent is kept as it is
		if edited && strings.Contains(string(old), "\r\n") && utf8.Valid(data) {
			data = []byte(strings.ReplaceAll(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n", "\r\n"))
		}
	}
	c.disk.Lock()
	defer c.disk.Unlock()
	if err := c.room(r, int64(len(data)-len(old))); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
		return refuse(400, "a file is in the way of that folder")
	}
	mode := fs.FileMode(0o600)
	var before time.Time
	if st, err := os.Stat(full); err == nil {
		mode, before = st.Mode().Perm(), st.ModTime()
	}
	if err := os.WriteFile(full, data, mode); err != nil {
		return refuse(400, "the file could not be written")
	}
	// Fossil tells an edited file by its size and its time in seconds: the time always moves on,
	// or an edit of the same length within a second would go unseen, and an update overwrite it
	if next := before.Add(time.Second); !before.IsZero() && time.Now().Before(next) {
		_ = os.Chtimes(full, next, next)
	}
	c.audit(r, "write", p)
	return nil
}

func tracked(dir, p string) bool {
	out, err := fossil(dir, "ls", arg(p))
	if err != nil {
		return false
	}
	for _, l := range lines(out) {
		if l == p {
			return true
		}
	}
	return false
}

func (c *Console) rename(r copyRef, from, to string) error {
	a, err := r.inside(from)
	if err != nil {
		return err
	}
	b, err := r.inside(to)
	if err != nil {
		return err
	}
	if st, err := os.Lstat(a); err != nil || !st.Mode().IsRegular() {
		return refuse(404, "no such file")
	}
	if _, err := os.Lstat(b); err == nil || tracked(r.dir, to) {
		return refuse(409, "a file of that name exists already")
	}
	if err := os.MkdirAll(filepath.Dir(b), 0o700); err != nil {
		return refuse(400, "a file is in the way of that folder")
	}
	if tracked(r.dir, from) {
		if _, err := fossil(r.dir, "mv", "--hard", arg(from), arg(to)); err != nil {
			return err
		}
	} else if err := os.Rename(a, b); err != nil {
		return err
	}
	c.audit(r, "rename", from+" > "+to)
	return nil
}

func (c *Console) remove(r copyRef, p string) error {
	full, err := r.inside(p)
	if err != nil {
		return err
	}
	if tracked(r.dir, p) {
		if _, err := fossil(r.dir, "rm", "--hard", arg(p)); err != nil {
			return err
		}
	}
	if st, err := os.Lstat(full); err == nil {
		if !st.Mode().IsRegular() {
			return refuse(400, "delete the files of a folder one by one")
		}
		if err := os.Remove(full); err != nil {
			return err
		}
	}
	c.audit(r, "delete", p)
	return nil
}

// discard drops the changes to one path, or to everything.
func (c *Console) discard(r copyRef, p string) error {
	if p == "" {
		if _, err := fossil(r.dir, "revert"); err != nil {
			return err
		}
		if _, err := fossil(r.dir, "clean", "--force", "--dotfiles"); err != nil {
			return err
		}
		c.audit(r, "discard", "")
		return nil
	}
	full, err := r.inside(p)
	if err != nil {
		return err
	}
	ch, err := changes(r.dir)
	if err != nil {
		return err
	}
	switch ch[p] {
	case "":
		return nil
	case "new":
		if err := os.Remove(full); err != nil {
			return err
		}
	case "added":
		if _, err := fossil(r.dir, "revert", arg(p)); err != nil {
			return err
		}
		_ = os.Remove(full)
	default:
		if _, err := fossil(r.dir, "revert", arg(p)); err != nil {
			return err
		}
	}
	c.audit(r, "discard", p)
	return nil
}

func (c *Console) diff(r copyRef, p string) (string, error) {
	args := []string{"diff", "--internal"}
	if p != "" {
		if _, err := r.inside(p); err != nil {
			return "", err
		}
		args = append(args, arg(p))
	}
	out, err := fossil(r.dir, args...)
	if len(out) > textLimit {
		out = out[:textLimit] + "\n…"
	}
	return out, err
}

func hasLink(dir string) (found bool) {
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !d.Type().IsRegular() {
			found = true
		}
		return nil
	})
	return found
}

// secrets looks at the message, the names and the whole of each changed text file.
func secrets(dir, message string, ch map[string]string) []string {
	hits := core.ScanText("commit message", message)
	names := make([]string, 0, len(ch))
	for p := range ch {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		hits = append(hits, core.ScanText("file name", p)...)
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(f, 20<<20))
		f.Close()
		if err == nil && !strings.ContainsRune(string(b), 0) {
			hits = append(hits, core.ScanText(p, string(b))...)
		}
	}
	return hits
}

func (c *Console) commit(r copyRef, message string) error {
	message = strings.TrimSpace(message)
	if message == "" || len(message) > 4000 {
		return refuse(400, "say what changed, and why")
	}
	if hasLink(r.dir) {
		return refuse(403, "this project holds links, which the console does not commit: use the Configmagic app")
	}
	if _, err := fossil(r.dir, "addremove", "--dotfiles"); err != nil {
		return err
	}
	ch, err := changes(r.dir)
	if err != nil {
		return err
	}
	if len(ch) == 0 {
		return refuse(409, "nothing to commit")
	}
	if hits := secrets(r.dir, message, ch); len(hits) > 0 {
		return refuse(422, "possible secrets (write where the secret is kept, not the secret; for a false alarm, write %s on that line):\n%s", core.AllowMark, strings.Join(hits, "\n"))
	}
	// no sync (no network), no signature (it would run a command from the project's settings),
	// and recorded under the person's own login
	out, err := fossil(r.dir, "commit", "--hash", "-m", message, "--no-warnings", "--no-prompt", "--nosync", "--nosign", "--user", r.login, "--user-override", r.login)
	if err != nil {
		switch low := strings.ToLower(out); {
		case strings.Contains(low, "would fork"):
			return refuse(409, "others committed since: update first")
		case strings.Contains(low, "conflict"):
			return refuse(409, "resolve the conflicts first: look for the <<<<<<< marks")
		}
		return err
	}
	c.audit(r, "commit", "")
	return nil
}

func (c *Console) update(r copyRef) (string, error) {
	c.disk.Lock()
	defer c.disk.Unlock()
	if err := c.room(r, 0); err != nil {
		return "", err
	}
	if _, err := changes(r.dir); err != nil { // compares contents, so that no edit is missed
		return "", err
	}
	out, err := fossil(r.dir, "update", "--nosync", "--user", r.login)
	if err != nil {
		return "", err
	}
	c.audit(r, "update", "")
	updated(r.base)
	return out, nil
}

// freshEvery is how old a copy may get before it takes in what others committed. A commit made
// here needs no sending: the copy is opened on the server's own repository.
const freshEvery = 15 * time.Minute

func updated(base string) { _ = os.WriteFile(filepath.Join(base, "updated"), nil, 0o600) }

// refresh updates a copy that has grown old, and only one with nothing uncommitted, so that
// nobody's work is ever merged into unasked.
func (c *Console) refresh(r copyRef) {
	if st, err := os.Stat(filepath.Join(r.base, "updated")); err == nil && time.Since(st.ModTime()) < freshEvery {
		return
	}
	if ch, err := changes(r.dir); err != nil || len(ch) > 0 {
		return
	}
	_, _ = c.update(r) // a failure leaves the copy as it was; "Update" says why
}

// close removes a copy. One with uncommitted work goes only when force says so.
func (c *Console) close(r copyRef, force bool) error {
	ok, err := c.opened(r)
	if ok && err == nil && !force {
		ch, err := changes(r.dir)
		if err != nil {
			return err
		}
		if len(ch) > 0 {
			return refuse(409, "this copy has changes that were not committed")
		}
	}
	c.audit(r, "close", "")
	return os.RemoveAll(r.base)
}

// Tidy removes copies left idle that have nothing uncommitted. A copy with work in it stays.
func (c *Console) Tidy() (removed int) {
	bases, _ := filepath.Glob(filepath.Join(c.cfg.StateDir, "copies", "*", "*"))
	for _, base := range bases {
		st, err := os.Stat(filepath.Join(base, "project-code"))
		if err != nil || time.Since(st.ModTime()) < c.cfg.IdleAfter {
			continue
		}
		unlock := c.lock(copyRef{base: base})
		dir := filepath.Join(base, "files")
		if _, err := os.Stat(filepath.Join(dir, ".fslckout")); err == nil {
			if ch, err := changes(dir); err == nil && len(ch) == 0 && os.RemoveAll(base) == nil {
				removed++
			}
		}
		unlock()
	}
	return removed
}

// Project is one line of the list a person sees.
type Project struct {
	Name   string `json:"name"`
	Opened bool   `json:"opened"` // the shared copy is there
	Links  Links  `json:"links"`
}

func (c *Console) projects(email string) []Project {
	out := []Project{}
	for _, name := range c.access.Projects() {
		r, err := c.ref(email, name, Shared)
		if err != nil {
			continue
		}
		_, e := os.Stat(filepath.Join(r.base, "project-code"))
		p := Project{Name: name, Opened: e == nil}
		if c.cfg.Links != nil {
			p.Links = c.cfg.Links(email, name)
		}
		out = append(out, p)
	}
	return out
}
