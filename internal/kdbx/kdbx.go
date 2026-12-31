// Package kdbx reads and writes the entries of a KeePass file (.kdbx) in Configmagic's own
// screens. It does not merge two files: that stays KeePassXC's work.
package kdbx

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	keepass "github.com/tobischo/gokeepasslib/v3"
	w "github.com/tobischo/gokeepasslib/v3/wrappers"
)

// Item is one entry, as a list shows it: never its password.
type Item struct {
	ID     string `json:"id"`
	Group  string `json:"group"` // "a/b" under the root group, "" for the root itself
	Title  string `json:"title"`
	User   string `json:"user"`
	URL    string `json:"url"`
	Binned bool   `json:"binned"` // in the recycle bin
}

// Entry is one entry in full.
type Entry struct {
	Item
	Password string   `json:"password"`
	Notes    string   `json:"notes"`
	Stamp    string   `json:"stamp"`           // when it was last changed: given back when saving
	Other    []string `json:"other,omitempty"` // names of further fields and attachments, kept as they are
}

const binName = "Recycle Bin"

var (
	ErrPassword = errors.New("wrong password, or not a KeePass file that can be read")
	errGone     = errors.New("that entry is no longer in the vault")
	errStale    = errors.New("the entry was changed since you opened it: open it again")
	errCheck    = errors.New("the file as written did not read back the same: nothing was changed")
)

func open(path, password string) (*keepass.Database, []byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	db, err := decode(b, password)
	return db, b, err
}

func decode(b []byte, password string) (db *keepass.Database, err error) {
	// a damaged file must not stop the program
	defer func() {
		if recover() != nil {
			db, err = nil, ErrPassword
		}
	}()
	db = keepass.NewDatabase()
	db.Credentials = keepass.NewPasswordCredentials(password)
	if err := keepass.NewDecoder(bytes.NewReader(b)).Decode(db); err != nil {
		return nil, ErrPassword
	}
	if err := db.UnlockProtectedEntries(); err != nil {
		return nil, ErrPassword
	}
	if db.Content == nil || db.Content.Root == nil || len(db.Content.Root.Groups) == 0 {
		return nil, ErrPassword
	}
	return db, nil
}

func idOf(u keepass.UUID) string { return base64.RawURLEncoding.EncodeToString(u[:]) }

// walk calls f for every entry, with its group, the group's path and whether it is in the bin.
func walk(db *keepass.Database, f func(g *keepass.Group, i int, path string, binned bool)) {
	bin := db.Content.Meta.RecycleBinUUID
	var into func(g *keepass.Group, path string, binned bool)
	into = func(g *keepass.Group, path string, binned bool) {
		for i := range g.Entries {
			f(g, i, path, binned)
		}
		for i := range g.Groups {
			c := &g.Groups[i]
			p := c.Name
			if path != "" {
				p = path + "/" + c.Name
			}
			into(c, p, binned || c.UUID == bin && bin != keepass.UUID{})
		}
	}
	for i := range db.Content.Root.Groups {
		into(&db.Content.Root.Groups[i], "", false)
	}
}

func get(e *keepass.Entry, key string) string { return e.GetContent(key) }

func full(e *keepass.Entry, group string, binned bool) Entry {
	out := Entry{Item: Item{ID: idOf(e.UUID), Group: group, Title: get(e, "Title"), User: get(e, "UserName"), URL: get(e, "URL"), Binned: binned},
		Password: e.GetPassword(), Notes: get(e, "Notes")}
	if t := e.Times.LastModificationTime; t != nil {
		out.Stamp = t.Time.UTC().Format("2006-01-02T15:04:05Z")
	}
	for _, v := range e.Values {
		switch v.Key {
		case "Title", "UserName", "Password", "URL", "Notes":
		default:
			out.Other = append(out.Other, v.Key)
		}
	}
	for _, b := range e.Binaries {
		out.Other = append(out.Other, b.Name)
	}
	return out
}

func all(db *keepass.Database) []Entry {
	out := []Entry{}
	walk(db, func(g *keepass.Group, i int, path string, binned bool) {
		out = append(out, full(&g.Entries[i], path, binned))
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// List gives the entries, by group then title.
func List(path, password string) ([]Item, error) {
	db, _, err := open(path, password)
	if err != nil {
		return nil, err
	}
	out := []Item{}
	for _, e := range all(db) {
		out = append(out, e.Item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Binned != b.Binned {
			return b.Binned
		}
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
	return out, nil
}

// Read gives one entry in full.
func Read(path, password, id string) (Entry, error) {
	db, _, err := open(path, password)
	if err != nil {
		return Entry{}, err
	}
	for _, e := range all(db) {
		if e.ID == id {
			return e, nil
		}
	}
	return Entry{}, errGone
}

func set(e *keepass.Entry, key, value string, secret bool) {
	for i := range e.Values {
		if e.Values[i].Key == key {
			e.Values[i].Value.Content = value
			return
		}
	}
	v := keepass.ValueData{Key: key, Value: keepass.V{Content: value}}
	if secret {
		v.Value.Protected = w.NewBoolWrapper(true)
	}
	e.Values = append(e.Values, v)
}

// now is a time written the way the file writes its own.
func now(like *w.TimeWrapper) *w.TimeWrapper {
	t := w.Now()
	if like != nil {
		t.Formatted = like.Formatted
	}
	return &t
}

// group finds the group at path, making what is missing.
func group(db *keepass.Database, path string) *keepass.Group {
	g := &db.Content.Root.Groups[0]
	for _, name := range strings.Split(path, "/") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		at := -1
		for i := range g.Groups {
			if g.Groups[i].Name == name {
				at = i
				break
			}
		}
		if at < 0 {
			g.Groups = append(g.Groups, newGroup(db, name))
			at = len(g.Groups) - 1
		}
		g = &g.Groups[at]
	}
	return g
}

func newGroup(db *keepass.Database, name string) keepass.Group {
	n := keepass.NewGroup()
	n.Name = name
	like := db.Content.Root.Groups[0].Times.CreationTime
	n.Times.CreationTime, n.Times.LastModificationTime = now(like), now(like)
	n.Times.LastAccessTime, n.Times.LocationChanged, n.Times.ExpiryTime = now(like), now(like), now(like)
	return n
}

// Save adds an entry (no ID) or changes one. The earlier state of a changed entry goes to its
// history, as KeePass does. It returns the entry's ID.
func Save(path, password string, in Entry) (string, error) {
	var id string
	err := change(path, password, func(db *keepass.Database) error {
		if in.ID == "" {
			e := keepass.NewEntry()
			id = idOf(e.UUID)
			like := db.Content.Root.Groups[0].Times.CreationTime
			e.Times.CreationTime, e.Times.LastModificationTime = now(like), now(like)
			e.Times.LastAccessTime, e.Times.LocationChanged, e.Times.ExpiryTime = now(like), now(like), now(like)
			for _, f := range []struct {
				key, value string
				secret     bool
			}{{"Title", in.Title, false}, {"UserName", in.User, false}, {"Password", in.Password, true}, {"URL", in.URL, false}, {"Notes", in.Notes, false}} {
				set(&e, f.key, f.value, f.secret)
			}
			g := group(db, in.Group)
			g.Entries = append(g.Entries, e)
			return nil
		}
		var found *keepass.Entry
		var was string
		walk(db, func(g *keepass.Group, i int, p string, _ bool) {
			if idOf(g.Entries[i].UUID) == in.ID {
				found, was = &g.Entries[i], p
			}
		})
		if found == nil {
			return errGone
		}
		if full(found, was, false).Stamp != in.Stamp {
			return errStale
		}
		old := found.Clone()
		old.UUID, old.Histories = found.UUID, nil
		if len(found.Histories) == 0 {
			found.Histories = []keepass.History{{}}
		}
		found.Histories[0].Entries = append(found.Histories[0].Entries, old)
		set(found, "Title", in.Title, false)
		set(found, "UserName", in.User, false)
		set(found, "Password", in.Password, true)
		set(found, "URL", in.URL, false)
		set(found, "Notes", in.Notes, false)
		found.Times.LastModificationTime = now(found.Times.LastModificationTime)
		id = in.ID
		return nil
	})
	return id, err
}

// Remove moves an entry to the recycle bin. Nothing is deleted for good here.
func Remove(path, password, id string) error {
	return change(path, password, func(db *keepass.Database) error {
		var from *keepass.Group
		at, inBin := -1, false
		walk(db, func(g *keepass.Group, i int, _ string, binned bool) {
			if idOf(g.Entries[i].UUID) == id {
				from, at, inBin = g, i, binned
			}
		})
		if from == nil {
			return errGone
		}
		if inBin {
			return errors.New("it is in the recycle bin already: empty the bin in KeePassXC")
		}
		e := from.Entries[at]
		from.Entries = append(from.Entries[:at:at], from.Entries[at+1:]...)
		e.Times.LocationChanged = now(e.Times.LocationChanged)
		root := &db.Content.Root.Groups[0]
		bin := -1
		for i := range root.Groups {
			if root.Groups[i].UUID == db.Content.Meta.RecycleBinUUID {
				bin = i
			}
		}
		if bin < 0 {
			g := newGroup(db, binName)
			root.Groups = append(root.Groups, g)
			bin = len(root.Groups) - 1
			db.Content.Meta.RecycleBinUUID = g.UUID
			db.Content.Meta.RecycleBinEnabled = w.NewBoolWrapper(true)
		}
		root.Groups[bin].Entries = append(root.Groups[bin].Entries, e)
		return nil
	})
}

// Create makes a new, empty vault (KDBX 4, Argon2d over 64 MiB). A file there is never replaced.
func Create(path, password string) error {
	if len([]rune(password)) < 12 {
		return errors.New("choose a master password of 12 characters or more")
	}
	db := keepass.NewDatabase(keepass.WithDatabaseKDBXVersion40())
	db.Credentials = keepass.NewPasswordCredentials(password)
	k := db.Header.FileHeaders.KdfParameters
	k.Memory, k.Iterations, k.Parallelism = 64<<20, 10, 2
	db.Content.Root.Groups = []keepass.Group{keepass.NewGroup()}
	root := &db.Content.Root.Groups[0]
	root.Name = "Root"
	b, err := encode(db)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func encode(db *keepass.Database) ([]byte, error) {
	if err := db.LockProtectedEntries(); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := keepass.NewEncoder(&out).Encode(db); err != nil {
		return nil, fmt.Errorf("the vault could not be written: %w", err)
	}
	return out.Bytes(), nil
}

// Before is where the file as it was before the last change is kept.
func Before(path string) string { return strings.TrimSuffix(path, ".kdbx") + "~before.kdbx" }

// change reads the file, lets do alter it, and replaces it only if what was written reads back
// with every entry as intended.
func change(path, password string, do func(*keepass.Database) error) error {
	db, had, err := open(path, password)
	if err != nil {
		return err
	}
	if err := do(db); err != nil {
		return err
	}
	want := all(db)
	b, err := encode(db)
	if err != nil {
		return err
	}
	back, err := decode(b, password)
	if err != nil || !reflect.DeepEqual(all(back), want) {
		return errCheck
	}
	if now, err := os.ReadFile(path); err != nil || !bytes.Equal(now, had) {
		return errors.New("the file was changed by another program meanwhile: try again")
	}
	if err := os.WriteFile(Before(path), had, 0o600); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kdbx-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if serr := tmp.Sync(); err == nil {
		err = serr
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
