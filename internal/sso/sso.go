// Package sso logs in to an OpenID Connect provider (such as Keycloak) with the
// device authorization grant (RFC 8628) and keeps the tokens, so that Fossil
// hosts behind an SSO proxy such as oauth2-proxy can be reached. Fossil itself
// cannot do an OIDC login.
package sso

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Entry is the SSO setup and the stored credentials for one host.
type Entry struct {
	Issuer   string `json:"issuer"`
	ClientID string `json:"client_id"`
	Scopes   string `json:"scopes,omitempty"` // default "openid"
	Bearer   string `json:"bearer,omitempty"` // "access_token" (default) or "id_token"

	AccessToken  string    `json:"access_token,omitempty"`
	IDToken      string    `json:"id_token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	Expiry       time.Time `json:"expiry,omitempty"`
	// who is signed in, when the token does not say (a hub's own token)
	Email string `json:"email,omitempty"`

	// Fossil's own account on that host. Fossil authenticates inside its sync
	// messages, and `fossil remote` never shows the password, so the wrapper
	// keeps what it needs to hand to Fossil.
	FossilUser     string `json:"fossil_user,omitempty"`
	FossilPassword string `json:"fossil_password,omitempty"`
}

// Store keeps entries in <Dir>/sso.json, readable by the owner only. When Keys
// is set, the secrets of a login (tokens and the Fossil password) go to the
// operating system's keychain instead, and sso.json keeps only what is not
// secret. Without a keychain, or when it refuses, everything stays in sso.json.
type Store struct {
	Dir  string
	Keys SecretStore // nil: no keychain, keep everything in the file
	mu   sync.Mutex
}

func (s *Store) path() string { return filepath.Join(s.Dir, "sso.json") }

func (s *Store) load() map[string]Entry {
	m := map[string]Entry{}
	if b, err := os.ReadFile(s.path()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func (s *Store) save(m map[string]Entry) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	tmp := s.path() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path())
}

// keep stores a login's secrets in the keychain and reads them back: some
// backends cut long values (secret-tool stops at 8 KiB), and a login that was
// stored half would be lost once sso.json no longer has it.
func (s *Store) keep(host string, b secretBlob) error {
	want := b.String()
	if err := s.Keys.Set(host, want); err != nil {
		return err
	}
	if got, err := s.Keys.Get(host); err != nil || got != want {
		_ = s.Keys.Delete(host)
		if err != nil {
			return err
		}
		return errors.New("the keychain did not keep the whole secret")
	}
	return nil
}

// resolve returns the entry with its secrets filled in. Secrets still in the
// file (from an older version, or because the keychain was unavailable) win and
// are moved to the keychain when it will take them.
func (s *Store) resolve(host string, e Entry, m map[string]Entry) Entry {
	if s.Keys == nil {
		return e
	}
	if e.hasSecrets() {
		if s.keep(host, e.secrets()) == nil {
			stripped := e
			stripped.stripSecrets()
			m[host] = stripped
			_ = s.save(m)
		}
		return e
	}
	raw, err := s.Keys.Get(host)
	if err != nil || raw == "" {
		return e
	}
	var b secretBlob
	if json.Unmarshal([]byte(raw), &b) == nil {
		e.setSecrets(b)
	}
	return e
}

// Get returns the entry for a host (host or host:port).
func (s *Store) Get(host string) (Entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.load()
	e, ok := m[host]
	if !ok {
		return e, false
	}
	return s.resolve(host, e, m), true
}

// Put stores an entry.
func (s *Store) Put(host string, e Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.load()
	stored := e
	if s.Keys != nil {
		if !e.hasSecrets() {
			_ = s.Keys.Delete(host)
		} else if err := s.keep(host, e.secrets()); err == nil {
			stored.stripSecrets()
		} else if _, required := s.Keys.(unavailable); required {
			return err
		}
		// otherwise the keychain refused: keep the secrets in the file
	}
	m[host] = stored
	return s.save(m)
}

// Delete removes an entry, and its secrets from the keychain.
func (s *Store) Delete(host string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.load()
	delete(m, host)
	if s.Keys != nil {
		_ = s.Keys.Delete(host)
	}
	return s.save(m)
}

// Hosts lists configured hosts.
func (s *Store) Hosts() map[string]Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.load()
	out := make(map[string]Entry, len(m))
	for h, e := range m {
		out[h] = s.resolve(h, e, m)
	}
	return out
}

// Where says where a host's secrets are kept: "keychain", "file" (sso.json,
// readable by you only), or "" when the host has no secrets.
func (s *Store) Where(host string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.load()[host]
	if !ok {
		return ""
	}
	if e.hasSecrets() {
		return "file"
	}
	if s.Keys != nil {
		if raw, err := s.Keys.Get(host); err == nil && raw != "" {
			return "keychain"
		}
	}
	return ""
}

// HTTPClient and the intervals are variables so tests can speed them up.
var (
	HTTPClient   = &http.Client{Timeout: 30 * time.Second}
	MinInterval  = 1 * time.Second
	SlowDownStep = 5 * time.Second
	// RemindEvery is how often a waiting login repeats the address and code.
	RemindEvery = time.Minute
)

type discovery struct {
	DeviceEndpoint string `json:"device_authorization_endpoint"`
	TokenEndpoint  string `json:"token_endpoint"`
}

func discover(ctx context.Context, issuer string) (discovery, error) {
	var d discovery
	req, _ := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(issuer, "/")+"/.well-known/openid-configuration", nil)
	resp, err := HTTPClient.Do(req)
	if err != nil {
		return d, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return d, fmt.Errorf("discovery: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
		return d, err
	}
	if d.TokenEndpoint == "" {
		return d, errors.New("discovery: no token_endpoint")
	}
	if d.DeviceEndpoint == "" {
		return d, errors.New("this provider/client does not offer the device authorization grant; enable it on the Keycloak client")
	}
	return d, nil
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	IDToken      string `json:"id_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Error        string `json:"error"`
	Description  string `json:"error_description"`
}

func postForm(ctx context.Context, endpoint string, v url.Values) (tokenResponse, error) {
	var tr tokenResponse
	req, _ := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := HTTPClient.Do(req)
	if err != nil {
		return tr, err
	}
	defer resp.Body.Close()
	_ = json.NewDecoder(resp.Body).Decode(&tr)
	return tr, nil
}

func (e *Entry) apply(tr tokenResponse) {
	e.AccessToken = tr.AccessToken
	if tr.IDToken != "" {
		e.IDToken = tr.IDToken
	}
	if tr.RefreshToken != "" {
		e.RefreshToken = tr.RefreshToken
	}
	ttl := time.Duration(tr.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	e.Expiry = time.Now().Add(ttl)
}

// DeviceLogin runs the device authorization grant and stores the tokens.
// SignOutHint is printed with the first address and with every reminder: the
// login service refuses a browser whose session belongs to someone else.
const SignOutHint = "If the page says you are already authenticated as a different user, sign out of that login session or open the address in a private window."

// Announcement is what `configmagic login` prints once, when the code is known.
func Announcement(code, uri, full string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "To log in, open %s and enter the code %s\n", uri, code)
	if full != "" {
		fmt.Fprintf(&b, "(or go straight to %s)\n", full)
	}
	b.WriteString("Waiting for you to approve the login…\n")
	b.WriteString(SignOutHint + "\n")
	return b.String()
}

// announce is called once with the code and URL the user must visit.
// DeviceLogin runs the device authorization grant. announce is called once with
// the code and addresses; remind (optional) is called about every RemindEvery
// while nobody has approved yet, with the time left before the code expires.
func DeviceLogin(ctx context.Context, st *Store, host string, e Entry, announce func(userCode, verifyURL, verifyURLComplete string), remind ...func(userCode, verifyURL, verifyURLComplete string, left time.Duration)) error {
	if e.Issuer == "" || e.ClientID == "" {
		return errors.New("issuer and client id are required")
	}
	d, err := discover(ctx, e.Issuer)
	if err != nil {
		return err
	}
	scopes := e.Scopes
	if scopes == "" {
		scopes = "openid"
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", d.DeviceEndpoint, strings.NewReader(url.Values{"client_id": {e.ClientID}, "scope": {scopes}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := HTTPClient.Do(req)
	if err != nil {
		return err
	}
	var dc struct {
		DeviceCode              string `json:"device_code"`
		UserCode                string `json:"user_code"`
		VerificationURI         string `json:"verification_uri"`
		VerificationURIComplete string `json:"verification_uri_complete"`
		ExpiresIn               int    `json:"expires_in"`
		Interval                int    `json:"interval"`
		Error                   string `json:"error"`
	}
	err = json.NewDecoder(resp.Body).Decode(&dc)
	resp.Body.Close()
	if err != nil || dc.DeviceCode == "" {
		return fmt.Errorf("device authorization failed: %s %s", resp.Status, dc.Error)
	}
	announce(dc.UserCode, dc.VerificationURI, dc.VerificationURIComplete)

	interval := time.Duration(dc.Interval) * time.Second
	if interval < MinInterval {
		interval = MinInterval
	}
	deadline := time.Now().Add(time.Duration(dc.ExpiresIn) * time.Second)
	if dc.ExpiresIn <= 0 {
		deadline = time.Now().Add(10 * time.Minute)
	}
	lastNote := time.Now()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
		if time.Now().After(deadline) {
			return errors.New("login timed out")
		}
		if len(remind) > 0 && remind[0] != nil && time.Since(lastNote) >= RemindEvery {
			lastNote = time.Now()
			remind[0](dc.UserCode, dc.VerificationURI, dc.VerificationURIComplete, time.Until(deadline))
		}
		tr, err := postForm(ctx, d.TokenEndpoint, url.Values{
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {dc.DeviceCode},
			"client_id":   {e.ClientID},
		})
		if err != nil {
			return err
		}
		switch tr.Error {
		case "":
			e.apply(tr)
			return st.Put(host, e)
		case "authorization_pending":
		case "slow_down":
			interval += SlowDownStep
		case "access_denied":
			return errors.New("login was denied")
		case "expired_token":
			return errors.New("the login code expired; run login again")
		default:
			return fmt.Errorf("login failed: %s %s", tr.Error, tr.Description)
		}
	}
}

// Token returns a valid bearer token for the host, refreshing it if needed.
func Token(ctx context.Context, st *Store, host string) (string, error) {
	e, ok := st.Get(host)
	if !ok {
		return "", fmt.Errorf("no SSO login for %s; run: configmagic login", host)
	}
	if e.AccessToken == "" || time.Now().Add(30*time.Second).After(e.Expiry) {
		if e.RefreshToken == "" {
			return "", fmt.Errorf("SSO session for %s expired; run: configmagic login", host)
		}
		d, err := discover(ctx, e.Issuer)
		if err != nil {
			return "", err
		}
		tr, err := postForm(ctx, d.TokenEndpoint, url.Values{
			"grant_type": {"refresh_token"}, "refresh_token": {e.RefreshToken}, "client_id": {e.ClientID},
		})
		if err != nil {
			return "", err
		}
		if tr.Error != "" || tr.AccessToken == "" {
			return "", fmt.Errorf("SSO session for %s expired (%s); run: configmagic login", host, tr.Error)
		}
		e.apply(tr)
		if err := st.Put(host, e); err != nil {
			return "", err
		}
	}
	if e.Bearer == "id_token" {
		if e.IDToken == "" {
			return "", errors.New("no id_token stored; add the openid scope and log in again")
		}
		return e.IDToken, nil
	}
	return e.AccessToken, nil
}
