package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Access keys: a short-lived secret for one project, or for a few named ones, to hand to a
// script or an assistant.
// Unlike a sync token it is nobody's sign-in: only the gate in front of Fossil looks at it
// (/auth/check), so it opens neither the administration site nor anything else. It has its own
// prefix, so the sign-in backends never take it for a token. Only the SHA-256 is stored.

// KeyPrefix starts every access key.
const KeyPrefix = "cmk_"

// MaxKeyHours is the longest an access key may live: a week.
const MaxKeyHours = 7 * 24

// AccessKey is what is kept about a key (never the key).
type AccessKey struct {
	ID      string `json:"id"`
	Project string `json:"project"`
	// More names the other projects the key opens, with the same rights. Only an
	// administrator of every project makes such a key.
	More    []string `json:"more,omitempty"`
	Write   bool     `json:"write"`
	Label   string   `json:"label"`
	By      string   `json:"by"` // who made it; it stops with their rights
	Hash    string   `json:"hash,omitempty"`
	Created int64    `json:"created"`
	Expires int64    `json:"expires"`
}

// MaxKeyProjects is how many projects one key may open.
const MaxKeyProjects = 10

// Opens says whether this key is for the project.
func (k AccessKey) Opens(project string) bool {
	return project != "" && (k.Project == project || slices.Contains(k.More, project))
}

// Projects are all the projects the key opens.
func (k AccessKey) Projects() []string { return append([]string{k.Project}, k.More...) }

// KeyStore is the file of access keys, kept beside the sync tokens.
type KeyStore struct {
	Path string
	Now  func() time.Time // for tests
}

// one lock for every store: two of them may name the same file
var keysMu sync.Mutex

// Keys is the store of access keys that goes with a token store.
func (s *TokenStore) Keys() *KeyStore {
	return &KeyStore{Path: filepath.Join(filepath.Dir(s.Path), "access-keys.json"), Now: s.Now}
}

func (s *KeyStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// live reads the keys that have not expired.
func (s *KeyStore) live() ([]AccessKey, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(strings.TrimSpace(string(b))) == 0) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []AccessKey
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	keep := all[:0]
	for _, k := range all {
		if k.Expires > s.now().Unix() {
			keep = append(keep, k)
		}
	}
	return keep, nil
}

func (s *KeyStore) save(l []AccessKey) error {
	b, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return err
	}
	return writeShared(s.Path, b)
}

// Mint makes a key for a project, and for the others named, valid for hours (1 to MaxKeyHours). It is returned once.
func (s *KeyStore) Mint(project string, write bool, hours int, label, by string, more ...string) (string, AccessKey, error) {
	if project == "" || by == "" {
		return "", AccessKey{}, errors.New("a key needs a project and a person")
	}
	if hours < 1 || hours > MaxKeyHours {
		return "", AccessKey{}, errors.New("an access key lives from 1 hour to 7 days")
	}
	var others []string
	for _, p := range more {
		if p != "" && p != project && !slices.Contains(others, p) {
			others = append(others, p)
		}
	}
	if len(others) >= MaxKeyProjects {
		return "", AccessKey{}, errors.New("one key opens ten projects at most")
	}
	label = strings.Join(strings.Fields(label), " ")
	if r := []rune(label); len(r) > 60 {
		label = string(r[:60])
	}
	raw, id := make([]byte, 24), make([]byte, 6)
	if _, err := rand.Read(raw); err != nil {
		return "", AccessKey{}, err
	}
	if _, err := rand.Read(id); err != nil {
		return "", AccessKey{}, err
	}
	key := KeyPrefix + base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	rec := AccessKey{ID: hex.EncodeToString(id), Project: project, More: others, Write: write, Label: label, By: strings.ToLower(by),
		Hash: hashToken(key), Created: now.Unix(), Expires: now.Add(time.Duration(hours) * time.Hour).Unix()}
	keysMu.Lock()
	defer keysMu.Unlock()
	unlock, err := lockFile(s.Path)
	if err != nil {
		return "", AccessKey{}, err
	}
	defer unlock()
	l, err := s.live()
	if err != nil {
		return "", AccessKey{}, err
	}
	if len(l) >= 200 {
		return "", AccessKey{}, errors.New("too many access keys: revoke some first")
	}
	if err := s.save(append(l, rec)); err != nil {
		return "", AccessKey{}, err
	}
	rec.Hash = ""
	return key, rec, nil
}

// List gives the live keys that open a project (without hashes).
func (s *KeyStore) List(project string) ([]AccessKey, error) {
	keysMu.Lock()
	defer keysMu.Unlock()
	l, err := s.live()
	out := []AccessKey{}
	for _, k := range l {
		if k.Opens(project) {
			k.Hash = ""
			out = append(out, k)
		}
	}
	return out, err
}

// Revoke removes one key that opens the project, for all the projects it opens; it reports
// whether there was one.
func (s *KeyStore) Revoke(project, id string) (bool, error) {
	keysMu.Lock()
	defer keysMu.Unlock()
	unlock, err := lockFile(s.Path)
	if err != nil {
		return false, err
	}
	defer unlock()
	l, err := s.live()
	if err != nil {
		return false, err
	}
	for i, k := range l {
		if k.ID == id && k.Opens(project) {
			return true, s.save(append(l[:i], l[i+1:]...))
		}
	}
	return false, nil
}

// Find gives the live key that this secret is.
func (s *KeyStore) Find(key string) (AccessKey, bool) {
	want := hashToken(key)
	keysMu.Lock()
	defer keysMu.Unlock()
	l, err := s.live()
	found, ok := AccessKey{}, false
	for _, k := range l { // no early exit: the time does not say which key matched
		if subtle.ConstantTimeCompare([]byte(k.Hash), []byte(want)) == 1 {
			found, ok = k, true
		}
	}
	found.Hash = ""
	return found, ok && err == nil
}
