package auth

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

// fakeProvider is a minimal OpenID provider: discovery and a key set, nothing else.
type fakeProvider struct {
	srv     *httptest.Server
	rsaKey  *rsa.PrivateKey
	ecKey   *ecdsa.PrivateKey
	hits    atomic.Int32 // fetches of the key set
	hideRSA bool

	// OpenID sign-in
	email     string
	badNonce  bool
	codes     map[string]authReq
	tokenHits atomic.Int32
}

type authReq struct{ challenge, nonce, redirect, client string }

func newProvider(t *testing.T) *fakeProvider {
	p := &fakeProvider{codes: map[string]authReq{}, email: "Boss@Example.org"}
	p.rsaKey, _ = rsa.GenerateKey(rand.Reader, 2048)
	p.ecKey, _ = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"issuer": p.srv.URL, "jwks_uri": p.srv.URL + "/keys",
			"authorization_endpoint": p.srv.URL + "/authorize", "token_endpoint": p.srv.URL + "/token"})
	})
	// the person is always "already signed in" and approves at once
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("nonce") == "" || q.Get("state") == "" {
			http.Error(w, "bad request", 400)
			return
		}
		code := fmt.Sprint("code", len(p.codes))
		p.codes[code] = authReq{q.Get("code_challenge"), q.Get("nonce"), q.Get("redirect_uri"), q.Get("client_id")}
		http.Redirect(w, r, q.Get("redirect_uri")+"?code="+code+"&state="+url.QueryEscape(q.Get("state")), 302)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		p.tokenHits.Add(1)
		r.ParseForm()
		req, ok := p.codes[r.Form.Get("code")]
		delete(p.codes, r.Form.Get("code")) // a code works once
		v := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if !ok || b64(v[:]) != req.challenge || r.Form.Get("redirect_uri") != req.redirect || r.Form.Get("client_id") != "app" || r.Form.Get("client_secret") != "shh" {
			http.Error(w, `{"error":"invalid_grant"}`, 400)
			return
		}
		nonce := req.nonce
		if p.badNonce {
			nonce = "other"
		}
		id := p.token(t, "RS256", "rsa1", p.claims(map[string]any{"aud": "app", "nonce": nonce, "email": p.email}))
		json.NewEncoder(w).Encode(map[string]string{"id_token": id, "access_token": "x"})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		p.hits.Add(1)
		keys := []map[string]string{{"kty": "EC", "kid": "ec1", "use": "sig", "crv": "P-256",
			"x": b64(p.ecKey.X.Bytes()), "y": b64(p.ecKey.Y.Bytes())}}
		if !p.hideRSA {
			keys = append(keys, map[string]string{"kty": "RSA", "kid": "rsa1", "use": "sig",
				"n": b64(p.rsaKey.N.Bytes()), "e": b64(big.NewInt(int64(p.rsaKey.E)).Bytes())})
		}
		json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	})
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	return p
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func (p *fakeProvider) token(t *testing.T, alg, kid string, claims map[string]any) string {
	h, _ := json.Marshal(map[string]string{"alg": alg, "kid": kid, "typ": "JWT"})
	c, _ := json.Marshal(claims)
	in := b64(h) + "." + b64(c)
	d := sha256.Sum256([]byte(in))
	var sig []byte
	switch alg {
	case "RS256":
		sig, _ = rsa.SignPKCS1v15(rand.Reader, p.rsaKey, crypto.SHA256, d[:])
	case "ES256":
		r, s, _ := ecdsa.Sign(rand.Reader, p.ecKey, d[:])
		sig = make([]byte, 64)
		r.FillBytes(sig[:32])
		s.FillBytes(sig[32:])
	case "none":
		return in + "."
	case "HS256":
		sig = []byte("whatever")
	}
	return in + "." + b64(sig)
}

func (p *fakeProvider) claims(extra map[string]any) map[string]any {
	c := map[string]any{"iss": p.srv.URL, "aud": "configmagic", "sub": "u1", "email": "Boss@Example.org",
		"email_verified": true, "exp": time.Now().Add(time.Hour).Unix()}
	for k, v := range extra {
		if v == nil {
			delete(c, k)
		} else {
			c[k] = v
		}
	}
	return c
}

func TestBearerAccepts(t *testing.T) {
	p := newProvider(t)
	b := &Bearer{Issuer: p.srv.URL, Audience: "configmagic", RequireVerified: true}
	for _, tc := range []struct{ alg, kid string }{{"RS256", "rsa1"}, {"ES256", "ec1"}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Authorization", "Bearer "+p.token(t, tc.alg, tc.kid, p.claims(map[string]any{"groups": []string{"team"}})))
		id, err := b.Identity(r)
		if err != nil || id == nil || id.Email != "boss@example.org" || id.Subject != "u1" || !id.EmailVerified || id.Source != "bearer" || len(id.Groups) != 1 {
			t.Errorf("%s: %+v %v", tc.alg, id, err)
		}
	}
	// an audience list works too
	if _, err := b.Verify(p.token(t, "RS256", "rsa1", p.claims(map[string]any{"aud": []string{"x", "configmagic"}}))); err != nil {
		t.Errorf("audience list: %v", err)
	}
	if p.hits.Load() != 1 {
		t.Errorf("keys fetched %d times, want 1 (cached)", p.hits.Load())
	}
}

func TestBearerRefuses(t *testing.T) {
	p := newProvider(t)
	b := &Bearer{Issuer: p.srv.URL, Audience: "configmagic", RequireVerified: true}
	good := p.claims(nil)
	other := newProvider(t)
	cases := map[string]string{
		"wrong issuer":     p.token(t, "RS256", "rsa1", p.claims(map[string]any{"iss": "https://evil.example"})),
		"wrong audience":   p.token(t, "RS256", "rsa1", p.claims(map[string]any{"aud": "other"})),
		"no audience":      p.token(t, "RS256", "rsa1", p.claims(map[string]any{"aud": nil})),
		"expired":          p.token(t, "RS256", "rsa1", p.claims(map[string]any{"exp": time.Now().Add(-time.Minute).Unix()})),
		"no expiry":        p.token(t, "RS256", "rsa1", p.claims(map[string]any{"exp": nil})),
		"not yet":          p.token(t, "RS256", "rsa1", p.claims(map[string]any{"nbf": time.Now().Add(time.Hour).Unix()})),
		"no e-mail":        p.token(t, "RS256", "rsa1", p.claims(map[string]any{"email": nil})),
		"bad e-mail":       p.token(t, "RS256", "rsa1", p.claims(map[string]any{"email": "a@b.c, d@e.f"})),
		"unverified":       p.token(t, "RS256", "rsa1", p.claims(map[string]any{"email_verified": false})),
		"alg none":         p.token(t, "none", "rsa1", good),
		"alg HS256":        p.token(t, "HS256", "rsa1", good),
		"unknown key id":   p.token(t, "RS256", "nope", good),
		"signed by others": other.token(t, "RS256", "rsa1", good),
		"alg mismatch":     p.token(t, "ES256", "rsa1", good), // EC signature, RSA key
		"garbage":          "a.b.c",
		"two parts":        "a.b",
	}
	for name, tok := range cases {
		if id, err := b.Verify(tok); err == nil || id != nil {
			t.Errorf("%s must be refused: %+v", name, id)
		}
	}
	// a tampered payload keeps the old signature
	tok := p.token(t, "RS256", "rsa1", good)
	forged := p.token(t, "RS256", "rsa1", p.claims(map[string]any{"email": "root@example.org"}))
	mix := splitJoin(forged, tok)
	if _, err := b.Verify(mix); err == nil {
		t.Error("payload swapped under another signature")
	}
	// and not every Authorization header is ours
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Basic dTpw")
	if id, err := b.Identity(r); id != nil || err != nil {
		t.Errorf("Basic: %+v %v", id, err)
	}
	if id, err := b.Identity(httptest.NewRequest("GET", "/", nil)); id != nil || err != nil {
		t.Errorf("none: %+v %v", id, err)
	}
}

func splitJoin(payloadFrom, sigFrom string) string {
	a, b := dots(payloadFrom), dots(sigFrom)
	return payloadFrom[:a[1]] + sigFrom[b[1]:]
}

func dots(s string) (out []int) {
	for i, c := range s {
		if c == '.' {
			out = append(out, i)
		}
	}
	return
}

func TestBearerUnverifiedAllowedWhenNotRequired(t *testing.T) {
	p := newProvider(t)
	b := &Bearer{Issuer: p.srv.URL, Audience: "configmagic"}
	id, err := b.Verify(p.token(t, "RS256", "rsa1", p.claims(map[string]any{"email_verified": nil})))
	if err != nil || id.EmailVerified {
		t.Errorf("%+v %v", id, err)
	}
}

func TestBearerKeyRotationAndRateLimit(t *testing.T) {
	p := newProvider(t)
	now := time.Now()
	b := &Bearer{Issuer: p.srv.URL, Audience: "configmagic", Now: func() time.Time { return now }}
	p.hideRSA = true
	if _, err := b.Verify(p.token(t, "ES256", "ec1", p.claims(nil))); err != nil {
		t.Fatal(err)
	}
	// the provider adds a key; an unknown id triggers one refetch ...
	p.hideRSA = false
	now = now.Add(time.Minute)
	if _, err := b.Verify(p.token(t, "RS256", "rsa1", p.claims(map[string]any{"exp": now.Add(time.Hour).Unix()}))); err != nil {
		t.Fatalf("rotated key: %v", err)
	}
	hits := p.hits.Load()
	// ... but a flood of unknown ids does not hammer the provider
	for i := 0; i < 20; i++ {
		b.Verify(p.token(t, "RS256", fmt.Sprintf("bogus%d", i), p.claims(nil)))
	}
	if p.hits.Load() != hits {
		t.Errorf("unknown key ids caused %d extra fetches", p.hits.Load()-hits)
	}
}

func TestBearerExplicitKeyURLAndDiscoveryChecks(t *testing.T) {
	p := newProvider(t)
	b := &Bearer{Issuer: p.srv.URL, Audience: "configmagic", JWKSURL: p.srv.URL + "/keys"}
	if _, err := b.Verify(p.token(t, "RS256", "rsa1", p.claims(nil))); err != nil {
		t.Error(err)
	}
	// a discovery document naming another issuer is refused
	liar := &Bearer{Issuer: p.srv.URL + "/", Audience: "configmagic"}
	if _, err := liar.Verify(p.token(t, "RS256", "rsa1", p.claims(map[string]any{"iss": p.srv.URL + "/"}))); err == nil {
		t.Error("issuer mismatch in discovery accepted")
	}
	for _, bad := range []string{"http://evil.example/k", "ftp://x", "https://u:p@x/k", "", "/relative"} {
		if CheckProviderURL(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	for _, ok := range []string{"https://sso.example.org/k", "http://127.0.0.1:1/k", "http://localhost/k"} {
		if err := CheckProviderURL(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}
