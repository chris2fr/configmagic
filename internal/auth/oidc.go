package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Router is implemented by a backend that has endpoints of its own (the sign-in pages).
type Router interface{ Mount(mux *http.ServeMux) }

// Challenger is implemented by a backend that can send a person to sign in. It returns
// true when it has answered the request.
type Challenger interface {
	Challenge(w http.ResponseWriter, r *http.Request) bool
}

// Mount lets every backend of the chain that has endpoints add them.
func (c Chain) Mount(mux *http.ServeMux) {
	for _, a := range c {
		if r, ok := a.(Router); ok {
			r.Mount(mux)
		}
	}
}

// HasRoutes says whether any backend of a has sign-in pages of its own.
func HasRoutes(a Authenticator) bool {
	if c, ok := a.(Chain); ok {
		for _, m := range c {
			if HasRoutes(m) {
				return true
			}
		}
		return false
	}
	_, ok := a.(Router)
	return ok
}

// HasBasic says whether a backend of a reads HTTP Basic credentials.
func HasBasic(a Authenticator) bool {
	if c, ok := a.(Chain); ok {
		for _, m := range c {
			if HasBasic(m) {
				return true
			}
		}
		return false
	}
	switch a.(type) {
	case *Tokens:
		return true
	}
	_, ok := a.(*Password)
	return ok
}

// Challenge asks the first backend that can to send the person to sign in.
func (c Chain) Challenge(w http.ResponseWriter, r *http.Request) bool {
	for _, a := range c {
		if ch, ok := a.(Challenger); ok && ch.Challenge(w, r) {
			return true
		}
	}
	return false
}

// OIDC signs people in itself, with a provider that speaks OpenID Connect (Keycloak,
// Authentik, Entra, Google…): authorization code with PKCE, the ID token checked like a
// bearer token plus its nonce, then a signed session cookie. The session holds only the
// e-mail and a few facts, is signed with SessionKey, and is bound to this backend.
type OIDC struct {
	Issuer          string
	ClientID        string
	ClientSecret    string // empty for a public client (PKCE alone)
	RedirectURL     string // the address the provider sends people back to: https://host/auth/callback
	SessionKey      []byte // at least 32 secret bytes
	SessionTTL      time.Duration
	Scopes          []string
	RequireVerified bool

	Client *http.Client
	Now    func() time.Time

	verifier *Bearer
	mu       sync.Mutex
	disc     *oidcDiscovery
	discAt   time.Time
}

type oidcDiscovery struct {
	AuthURL  string `json:"authorization_endpoint"`
	TokenURL string `json:"token_endpoint"`
	JWKSURI  string `json:"jwks_uri"`
	Issuer   string `json:"issuer"`
	// where the provider ends its own session, if it says
	LogoutURL string `json:"end_session_endpoint"`
}

const (
	sessionCookie = "cm_session"
	flowCookie    = "cm_flow"
	loginPath     = "/auth/login"
	callbackPath  = "/auth/callback"
	logoutPath    = "/auth/logout"
)

// NewOIDC checks the settings and returns the backend.
func NewOIDC(o *OIDC) (*OIDC, error) {
	if err := CheckProviderURL(o.Issuer); err != nil {
		return nil, fmt.Errorf("issuer: %w", err)
	}
	if o.ClientID == "" {
		return nil, errors.New("client_id is required")
	}
	ru, err := url.Parse(o.RedirectURL)
	if err != nil || CheckProviderURL(o.RedirectURL) != nil || ru.Path != callbackPath || ru.RawQuery != "" || ru.Fragment != "" {
		return nil, fmt.Errorf("redirect_url must be an https address ending in %s (what you registered with the provider)", callbackPath)
	}
	if len(o.SessionKey) < 32 {
		return nil, errors.New("the session key must be at least 32 bytes (for example `openssl rand -base64 48`)")
	}
	if o.SessionTTL <= 0 {
		o.SessionTTL = 8 * time.Hour
	}
	if len(o.Scopes) == 0 {
		o.Scopes = []string{"openid", "email", "profile"}
	}
	o.verifier = &Bearer{Issuer: o.Issuer, Audience: o.ClientID, RequireVerified: o.RequireVerified, Leeway: 30 * time.Second, Client: o.Client, Now: o.Now}
	return o, nil
}

// Name implements Authenticator.
func (o *OIDC) Name() string { return "oidc" }

func (o *OIDC) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o *OIDC) secure() bool { return strings.HasPrefix(o.RedirectURL, "https://") }

func (o *OIDC) cookieName() string {
	if o.secure() {
		return "__Host-" + sessionCookie
	}
	return sessionCookie
}

// ---- signed values ----

func (o *OIDC) sign(label string, v any) string { return signer{o.SessionKey}.sign(label, v) }

// open verifies a signed value made by sign with the same label.
func (o *OIDC) open(label, value string, v any) bool {
	return signer{o.SessionKey}.open(label, value, v)
}

// signer makes and checks values signed with a key (cookies the server hands out).
type signer struct{ key []byte }

func (s signer) sign(label string, v any) string {
	raw, _ := json.Marshal(v)
	p := base64.RawURLEncoding.EncodeToString(raw)
	return p + "." + s.mac(label, p)
}

func (s signer) mac(label, payload string) string {
	m := hmac.New(sha256.New, s.key)
	m.Write([]byte(label + ":" + payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (s signer) open(label, value string, v any) bool {
	p, sig, ok := strings.Cut(value, ".")
	if !ok || len(value) > 4096 || subtle.ConstantTimeCompare([]byte(sig), []byte(s.mac(label, p))) != 1 {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(p)
	return err == nil && json.Unmarshal(raw, v) == nil
}

type session struct {
	Email    string   `json:"e"`
	Subject  string   `json:"s"`
	Verified bool     `json:"v"`
	Groups   []string `json:"g,omitempty"`
	Exp      int64    `json:"x"`
	Issuer   string   `json:"i"`
}

type flow struct {
	State    string `json:"st"`
	Nonce    string `json:"no"`
	Verifier string `json:"ve"`
	Next     string `json:"nx"`
	Exp      int64  `json:"x"`
}

// Identity implements Authenticator: a valid session cookie, or nothing. An expired or
// altered cookie is simply "not signed in", so the person is sent to sign in again.
func (o *OIDC) Identity(r *http.Request) (*Identity, error) {
	c, err := r.Cookie(o.cookieName())
	if err != nil {
		return nil, nil
	}
	var s session
	if !o.open("session", c.Value, &s) || s.Issuer != o.Issuer || o.now().Unix() > s.Exp || s.Email == "" {
		return nil, nil
	}
	sub := s.Subject
	if strings.EqualFold(sub, s.Email) { // a session with no sign-in service behind it
		sub = ""
	}
	return &Identity{Email: s.Email, Subject: s.Subject, Sub: sub, EmailVerified: s.Verified, Groups: s.Groups, Source: "oidc"}, nil
}

// ---- endpoints ----

// Mount adds /auth/login, /auth/callback and /auth/logout.
func (o *OIDC) Mount(mux *http.ServeMux) {
	mux.HandleFunc(loginPath, o.login)
	mux.HandleFunc(callbackPath, o.callback)
	mux.HandleFunc(logoutPath, o.logout)
}

// Challenge implements Challenger: a browser asking for a page is sent to sign in; an
// API call (anything that does not ask for HTML) just gets the 401 the caller writes.
func (o *OIDC) Challenge(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet || !strings.Contains(r.Header.Get("Accept"), "text/html") {
		return false
	}
	http.Redirect(w, r, loginPath+"?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
	return true
}

// safeNext keeps the person on this site: a path only, never an address elsewhere.
func safeNext(n string) string {
	if n == "" || len(n) > 500 || n[0] != '/' || strings.HasPrefix(n, "//") || strings.ContainsAny(n, "\\\r\n\x00") || strings.HasPrefix(n, loginPath) || strings.HasPrefix(n, callbackPath) {
		return "/"
	}
	return n
}

func randomString() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func (o *OIDC) client() *http.Client {
	if o.Client != nil {
		return o.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (o *OIDC) discover() (*oidcDiscovery, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.disc != nil && o.now().Sub(o.discAt) < time.Hour {
		return o.disc, nil
	}
	resp, err := o.client().Get(strings.TrimRight(o.Issuer, "/") + "/.well-known/openid-configuration")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("discovery answered %d", resp.StatusCode)
	}
	var d oidcDiscovery
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxFetchedBody)).Decode(&d); err != nil {
		return nil, err
	}
	if d.Issuer != o.Issuer {
		return nil, errors.New("discovery document names another issuer")
	}
	for _, u := range []string{d.AuthURL, d.TokenURL, d.JWKSURI} {
		if err := CheckProviderURL(u); err != nil {
			return nil, fmt.Errorf("discovery: %w", err)
		}
	}
	o.verifier.JWKSURL = d.JWKSURI
	o.disc, o.discAt = &d, o.now()
	return o.disc, nil
}

func (o *OIDC) setCookie(w http.ResponseWriter, name, value, path string, ttl time.Duration) {
	c := &http.Cookie{Name: name, Value: value, Path: path, HttpOnly: true, Secure: o.secure(), SameSite: http.SameSiteLaxMode}
	if ttl > 0 {
		c.MaxAge = int(ttl.Seconds())
	} else {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (o *OIDC) login(w http.ResponseWriter, r *http.Request) {
	d, err := o.discover()
	if err != nil {
		http.Error(w, "the sign-in provider cannot be reached", http.StatusBadGateway)
		return
	}
	f := flow{State: randomString(), Nonce: randomString(), Verifier: randomString(), Next: safeNext(r.URL.Query().Get("next")), Exp: o.now().Add(10 * time.Minute).Unix()}
	chal := sha256.Sum256([]byte(f.Verifier))
	au, _ := url.Parse(d.AuthURL)
	q := au.Query()
	q.Set("response_type", "code")
	q.Set("client_id", o.ClientID)
	q.Set("redirect_uri", o.RedirectURL)
	q.Set("scope", strings.Join(o.Scopes, " "))
	q.Set("state", f.State)
	q.Set("nonce", f.Nonce)
	q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(chal[:]))
	q.Set("code_challenge_method", "S256")
	au.RawQuery = q.Encode()
	o.setCookie(w, flowCookie, o.sign("flow", f), "/auth/", 10*time.Minute)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, au.String(), http.StatusFound)
}

func (o *OIDC) callback(w http.ResponseWriter, r *http.Request) {
	fail := func(code int, msg string) {
		o.setCookie(w, flowCookie, "", "/auth/", 0)
		http.Error(w, msg+". Try again from the start: "+loginPath, code)
	}
	var f flow
	c, err := r.Cookie(flowCookie)
	if err != nil || !o.open("flow", c.Value, &f) || o.now().Unix() > f.Exp {
		fail(http.StatusBadRequest, "The sign-in attempt is unknown or too old")
		return
	}
	q := r.URL.Query()
	if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(f.State)) != 1 {
		fail(http.StatusBadRequest, "The sign-in answer does not match the request")
		return
	}
	if q.Get("error") != "" || q.Get("code") == "" {
		fail(http.StatusForbidden, "The provider did not sign you in")
		return
	}
	d, err := o.discover()
	if err != nil {
		fail(http.StatusBadGateway, "The sign-in provider cannot be reached")
		return
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {q.Get("code")}, "redirect_uri": {o.RedirectURL}, "client_id": {o.ClientID}, "code_verifier": {f.Verifier}}
	if o.ClientSecret != "" {
		form.Set("client_secret", o.ClientSecret)
	}
	resp, err := o.client().PostForm(d.TokenURL, form)
	if err != nil {
		fail(http.StatusBadGateway, "The sign-in provider cannot be reached")
		return
	}
	defer resp.Body.Close()
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, maxFetchedBody)).Decode(&tok) != nil || tok.IDToken == "" {
		fail(http.StatusForbidden, "The provider refused the sign-in")
		return
	}
	id, claims, err := o.verifier.verifyClaims(tok.IDToken)
	if err != nil {
		fail(http.StatusForbidden, "The sign-in answer was not accepted ("+err.Error()+")")
		return
	}
	if claims.Nonce == "" || subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(f.Nonce)) != 1 {
		fail(http.StatusForbidden, "The sign-in answer was not accepted (nonce)")
		return
	}
	s := session{Email: id.Email, Subject: id.Subject, Verified: id.EmailVerified, Groups: id.Groups, Exp: o.now().Add(o.SessionTTL).Unix(), Issuer: o.Issuer}
	o.setCookie(w, flowCookie, "", "/auth/", 0)
	o.setCookie(w, o.cookieName(), o.sign("session", s), "/", o.SessionTTL)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, safeNext(f.Next), http.StatusFound)
}

func (o *OIDC) logout(w http.ResponseWriter, r *http.Request) {
	o.setCookie(w, o.cookieName(), "", "/", 0)
	w.Header().Set("Cache-Control", "no-store")
	// the provider's session too, or the next page would sign the person in again without asking
	if d, err := o.discover(); err == nil && d.LogoutURL != "" && CheckProviderURL(d.LogoutURL) == nil {
		if u, err := url.Parse(d.LogoutURL); err == nil {
			q := u.Query()
			q.Set("client_id", o.ClientID)
			if back, err := url.Parse(o.RedirectURL); err == nil {
				q.Set("post_logout_redirect_uri", back.Scheme+"://"+back.Host+"/")
			}
			u.RawQuery = q.Encode()
			http.Redirect(w, r, u.String(), http.StatusFound)
			return
		}
	}
	http.Redirect(w, r, "/", http.StatusFound)
}
