package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Sync tokens: a long-lived secret a person mints once (signed in some other way) and gives
// to plain Fossil as the password of an HTTP Basic login, so that `fossil commit` can
// auto-sync, `fossil clone --httpauth` works and nobody needs a browser or a bearer token
// that expires in minutes. Only the SHA-256 of a token is stored (a token is 192 random bits, so
// a fast hash is enough); the token itself is shown once, at creation. Each one belongs to one
// e-mail address, has a label and an expiry, and can be revoked.

// TokenPrefix starts every sync token, so a gate can tell one from a password.
const TokenPrefix = "cmt_"

// TokenRecord is what is kept about a token (never the token).
type TokenRecord struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Sub     string `json:"sub,omitempty"` // the "sub" of who made it, when the sign-in had one
	Label   string `json:"label"`
	Hash    string `json:"hash"`
	Created int64  `json:"created"`
	Expires int64  `json:"expires"`
}

// TokenStore is the file of tokens (mode 0600, rewritten atomically).
type TokenStore struct {
	Path string
	Now  func() time.Time // for tests

	mu sync.Mutex
}

func (s *TokenStore) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func (s *TokenStore) load() ([]TokenRecord, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var l []TokenRecord
	if len(strings.TrimSpace(string(b))) == 0 {
		return nil, nil
	}
	return l, json.Unmarshal(b, &l)
}

func (s *TokenStore) save(l []TokenRecord) error {
	b, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return err
	}
	return writeShared(s.Path, b)
}

// MaxTokenDays is the longest a token may live.
const MaxTokenDays = 365

// Mint makes a token for email, valid for days (1 to MaxTokenDays). The token is returned
// once and never stored.
func (s *TokenStore) Mint(email, label string, days int) (string, TokenRecord, error) {
	return s.MintFor(email, "", label, days)
}

// MintFor is Mint for a person whose "sub" is known: the token then says it too.
func (s *TokenStore) MintFor(email, sub, label string, days int) (string, TokenRecord, error) {
	if !validSub(sub) {
		return "", TokenRecord{}, errors.New("not an identifier")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if !validEmail(email) {
		return "", TokenRecord{}, errors.New("a token needs an e-mail address")
	}
	if days < 1 || days > MaxTokenDays {
		return "", TokenRecord{}, errors.New("a token lives from 1 to 365 days")
	}
	label = strings.Join(strings.Fields(label), " ")
	if r := []rune(label); len(r) > 60 {
		label = string(r[:60])
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", TokenRecord{}, err
	}
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	tok := TokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	rec := TokenRecord{ID: hex.EncodeToString(id), Email: email, Sub: sub, Label: label, Hash: hashToken(tok), Created: now.Unix(), Expires: now.Add(time.Duration(days) * 24 * time.Hour).Unix()}
	s.mu.Lock()
	defer s.mu.Unlock()
	unlock, err := lockFile(s.Path)
	if err != nil {
		return "", TokenRecord{}, err
	}
	defer unlock()
	l, err := s.load()
	if err != nil {
		return "", TokenRecord{}, err
	}
	// forget the expired ones while we are here
	keep := l[:0]
	for _, r := range l {
		if r.Expires > now.Unix() {
			keep = append(keep, r)
		}
	}
	if err := s.save(append(keep, rec)); err != nil {
		return "", TokenRecord{}, err
	}
	rec.Hash = ""
	return tok, rec, nil
}

// List gives the live tokens of one person (without hashes).
func (s *TokenStore) List(email string) ([]TokenRecord, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	s.mu.Lock()
	defer s.mu.Unlock()
	l, err := s.load()
	if err != nil {
		return nil, err
	}
	out := []TokenRecord{}
	for _, r := range l {
		if r.Email == email && r.Expires > s.now().Unix() {
			r.Hash = ""
			out = append(out, r)
		}
	}
	return out, nil
}

// Revoke removes one token of this person; it reports whether there was one.
func (s *TokenStore) Revoke(email, id string) (bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	s.mu.Lock()
	defer s.mu.Unlock()
	unlock, err := lockFile(s.Path)
	if err != nil {
		return false, err
	}
	defer unlock()
	l, err := s.load()
	if err != nil {
		return false, err
	}
	found := false
	keep := l[:0]
	for _, r := range l {
		if r.ID == id && r.Email == email {
			found = true
			continue
		}
		keep = append(keep, r)
	}
	if !found {
		return false, nil
	}
	return true, s.save(keep)
}

// Check says whether token is a live token of email.
func (s *TokenStore) Check(email, token string) bool {
	email = strings.ToLower(strings.TrimSpace(email))
	want := hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	l, err := s.load()
	if err != nil {
		return false
	}
	ok := false
	for _, r := range l { // no early exit: the time does not say which token matched
		if subtle.ConstantTimeCompare([]byte(r.Hash), []byte(want)) == 1 && r.Email == email && r.Expires > s.now().Unix() {
			ok = true
		}
	}
	return ok
}

// Lookup gives the live token's record (without its hash).
func (s *TokenStore) Lookup(token string) (TokenRecord, bool) {
	if !strings.HasPrefix(token, TokenPrefix) {
		return TokenRecord{}, false
	}
	want := hashToken(token)
	s.mu.Lock()
	defer s.mu.Unlock()
	l, err := s.load()
	if err != nil {
		return TokenRecord{}, false
	}
	var found TokenRecord
	ok := false
	for _, r := range l { // no early exit, as in Check
		if subtle.ConstantTimeCompare([]byte(r.Hash), []byte(want)) == 1 && r.Expires > s.now().Unix() {
			found, ok = r, true
		}
	}
	found.Hash = ""
	return found, ok
}

// Tokens is the sign-in backend for plain programs: HTTP Basic with the e-mail address as the
// user name and a sync token as the password. A Basic password that is not a token is not its
// business ("nothing here"), so it can sit in front of the "password" backend; a wrong token is an error.
type Tokens struct{ Store *TokenStore }

// Name implements Authenticator.
func (t *Tokens) Name() string { return "token" }

// Identity implements Authenticator.
func (t *Tokens) Identity(r *http.Request) (*Identity, error) {
	// a connected app sends its token as a bearer token
	if tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && strings.HasPrefix(tok, TokenPrefix) {
		rec, found := t.Store.Lookup(tok)
		if !found {
			return nil, errors.New("wrong, expired or revoked token")
		}
		return tokenIdentity(rec.Email, rec.Sub), nil
	}
	email, pw, ok := r.BasicAuth()
	if !ok || !strings.HasPrefix(pw, TokenPrefix) {
		return nil, nil
	}
	if !t.Store.Check(email, pw) {
		return nil, errors.New("wrong, expired or revoked token")
	}
	rec, _ := t.Store.Lookup(pw)
	return tokenIdentity(strings.ToLower(strings.TrimSpace(email)), rec.Sub), nil
}

func tokenIdentity(email, sub string) *Identity {
	id := &Identity{Email: email, Subject: email, Sub: sub, Source: "token"}
	if sub != "" {
		id.Subject = sub
	}
	return id
}

// FindTokens returns the token store of an authenticator (or of a backend inside a chain).
func FindTokens(a Authenticator) *TokenStore {
	switch m := a.(type) {
	case *Tokens:
		return m.Store
	case Chain:
		for _, x := range m {
			if s := FindTokens(x); s != nil {
				return s
			}
		}
	}
	return nil
}
