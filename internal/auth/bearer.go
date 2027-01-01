package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Bearer accepts an OpenID Connect access token (a signed JWT) in the Authorization
// header: what the CLI, the desktop app and the phone apps hold after their device-flow
// sign-in. It checks the signature against the provider's published keys (JWKS), the
// issuer, the audience and the dates, and reads the e-mail claim.
//
// Only RS256 and ES256 are accepted, whatever the token's header claims: "none" and
// symmetric algorithms are refused so a token can never be forged with a public key.
type Bearer struct {
	Issuer          string // the provider's issuer address, exactly as in its tokens
	Audience        string // what the token must have been issued for
	JWKSURL         string // optional; otherwise found through the provider's discovery document
	RequireVerified bool   // refuse tokens whose email_verified is not true
	Leeway          time.Duration

	Client *http.Client     // for the two fetches (tests set one); default has a 10 s timeout
	Now    func() time.Time // tests only

	mu        sync.Mutex
	keys      map[string]crypto.PublicKey
	fetchedAt time.Time
	triedAt   time.Time
	jwksURL   string
}

const (
	maxTokenBytes  = 8192
	keyCacheTTL    = 10 * time.Minute
	refetchPause   = 30 * time.Second
	maxFetchedBody = 1 << 20
)

// Name implements Authenticator.
func (b *Bearer) Name() string { return "bearer" }

func (b *Bearer) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

// Identity implements Authenticator.
func (b *Bearer) Identity(r *http.Request) (*Identity, error) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return nil, nil
	}
	scheme, tok, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return nil, nil // Basic and the rest belong to other backends
	}
	return b.Verify(strings.TrimSpace(tok))
}

// Verify checks one token and returns who it is for.
func (b *Bearer) Verify(token string) (*Identity, error) {
	id, _, err := b.verifyClaims(token)
	return id, err
}

// verifyClaims is Verify that also hands back the claims (the sign-in flow needs the nonce).
func (b *Bearer) verifyClaims(token string) (*Identity, *tokenClaims, error) {
	if len(token) > maxTokenBytes {
		return nil, nil, errors.New("token too long")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, nil, errors.New("not a signed token")
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := decodePart(parts[0], &hdr); err != nil {
		return nil, nil, errors.New("unreadable token header")
	}
	if hdr.Alg != "RS256" && hdr.Alg != "ES256" {
		return nil, nil, fmt.Errorf("signature algorithm %q is not accepted", hdr.Alg)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, nil, errors.New("unreadable signature")
	}
	key, err := b.key(hdr.Kid)
	if err != nil {
		return nil, nil, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	switch k := key.(type) {
	case *rsa.PublicKey:
		if hdr.Alg != "RS256" || rsa.VerifyPKCS1v15(k, crypto.SHA256, digest[:], sig) != nil {
			return nil, nil, errors.New("bad signature")
		}
	case *ecdsa.PublicKey:
		if hdr.Alg != "ES256" || len(sig) != 64 ||
			!ecdsa.Verify(k, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
			return nil, nil, errors.New("bad signature")
		}
	default:
		return nil, nil, errors.New("bad signature")
	}
	c, err := b.checkClaims(parts[1])
	if err != nil {
		return nil, nil, err
	}
	e := strings.ToLower(strings.TrimSpace(c.Email))
	if e == "" || len(e) > 254 || !strings.Contains(e, "@") || strings.ContainsAny(e, " \t\r\n,;<>\"'") {
		return nil, nil, errors.New("token has no usable e-mail claim")
	}
	verified := c.EmailVerified == true || c.EmailVerified == "true"
	if b.RequireVerified && !verified {
		return nil, nil, errors.New("the e-mail address is not verified")
	}
	return &Identity{Email: e, Subject: c.Sub, Sub: c.Sub, EmailVerified: verified, Groups: c.Groups, Source: "bearer"}, c, nil
}

type tokenClaims struct {
	Iss           string          `json:"iss"`
	Sub           string          `json:"sub"`
	Aud           json.RawMessage `json:"aud"`
	Exp           *float64        `json:"exp"`
	Nbf           *float64        `json:"nbf"`
	Nonce         string          `json:"nonce"`
	Email         string          `json:"email"`
	EmailVerified any             `json:"email_verified"`
	Groups        []string        `json:"groups"`
}

func (b *Bearer) checkClaims(payload string) (*tokenClaims, error) {
	var c tokenClaims
	if err := decodePart(payload, &c); err != nil {
		return nil, errors.New("unreadable token claims")
	}
	if c.Iss != b.Issuer {
		return nil, errors.New("token from another issuer")
	}
	if !audienceHas(c.Aud, b.Audience) {
		return nil, errors.New("token for another audience")
	}
	now := float64(b.now().Unix())
	leeway := b.Leeway.Seconds()
	if c.Exp == nil || now > *c.Exp+leeway {
		return nil, errors.New("token expired")
	}
	if c.Nbf != nil && now < *c.Nbf-leeway {
		return nil, errors.New("token not valid yet")
	}
	return &c, nil
}

func decodePart(s string, v any) error {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, v)
}

func audienceHas(raw json.RawMessage, want string) bool {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return one == want
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		for _, a := range many {
			if a == want {
				return true
			}
		}
	}
	return false
}

// key returns the provider's key with this id, fetching the set when it is old or the id
// is unknown (at most once every 30 seconds, so a flood of bad tokens costs nothing).
func (b *Bearer) key(kid string) (crypto.PublicKey, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	find := func() (crypto.PublicKey, bool) {
		if k, ok := b.keys[kid]; ok {
			return k, true
		}
		if kid == "" && len(b.keys) == 1 {
			for _, k := range b.keys {
				return k, true
			}
		}
		return nil, false
	}
	if b.keys != nil && now.Sub(b.fetchedAt) < keyCacheTTL {
		if k, ok := find(); ok {
			return k, nil
		}
	}
	if !b.triedAt.IsZero() && now.Sub(b.triedAt) < refetchPause && b.keys != nil {
		if k, ok := find(); ok {
			return k, nil
		}
		return nil, errors.New("no key with that id")
	}
	b.triedAt = now
	keys, err := b.fetchKeys()
	if err != nil {
		return nil, err
	}
	b.keys, b.fetchedAt = keys, now
	if k, ok := find(); ok {
		return k, nil
	}
	return nil, errors.New("no key with that id")
}

func (b *Bearer) client() *http.Client {
	if b.Client != nil {
		return b.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (b *Bearer) getJSON(u string, v any) error {
	resp, err := b.client().Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s answered %d", u, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, maxFetchedBody)).Decode(v)
}

func (b *Bearer) fetchKeys() (map[string]crypto.PublicKey, error) {
	if b.jwksURL == "" {
		b.jwksURL = b.JWKSURL
	}
	if b.jwksURL == "" {
		var d struct {
			Issuer  string `json:"issuer"`
			JWKSURI string `json:"jwks_uri"`
		}
		if err := b.getJSON(strings.TrimRight(b.Issuer, "/")+"/.well-known/openid-configuration", &d); err != nil {
			return nil, fmt.Errorf("discovery: %w", err)
		}
		if d.Issuer != b.Issuer {
			return nil, errors.New("discovery document names another issuer")
		}
		if err := CheckProviderURL(d.JWKSURI); err != nil {
			return nil, fmt.Errorf("discovery: jwks_uri: %w", err)
		}
		b.jwksURL = d.JWKSURI
	}
	var set struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			Use string `json:"use"`
			Crv string `json:"crv"`
			N   string `json:"n"`
			E   string `json:"e"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := b.getJSON(b.jwksURL, &set); err != nil {
		return nil, fmt.Errorf("keys: %w", err)
	}
	out := map[string]crypto.PublicKey{}
	for _, k := range set.Keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		switch k.Kty {
		case "RSA":
			n, e := b64int(k.N), b64int(k.E)
			if n == nil || e == nil || n.BitLen() < 2048 || !e.IsInt64() || e.Int64() < 3 || e.Int64() > 1<<31-1 {
				continue
			}
			out[k.Kid] = &rsa.PublicKey{N: n, E: int(e.Int64())}
		case "EC":
			x, y := b64int(k.X), b64int(k.Y)
			if k.Crv != "P-256" || x == nil || y == nil || !elliptic.P256().IsOnCurve(x, y) {
				continue
			}
			out[k.Kid] = &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("the provider publishes no usable signing key")
	}
	return out, nil
}

func b64int(s string) *big.Int {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || len(raw) == 0 {
		return nil
	}
	return new(big.Int).SetBytes(raw)
}

// CheckProviderURL accepts an https address, or http on this machine (for tests and local
// providers), with no user name or password in it.
func CheckProviderURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.User != nil {
		return errors.New("not a plain web address")
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" {
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
			return nil
		}
	}
	return errors.New("must be https")
}
