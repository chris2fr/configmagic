package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// FileConfig is the JSON configuration file (design/configmagic-server.md, section 6).
// Every path is a pointer to a file or folder; a secret is never a value here.
type FileConfig struct {
	Listen        string       `json:"listen"`
	Repos         string       `json:"repos"`
	EmailsDir     string       `json:"emails_dir"`
	Admins        string       `json:"admins"`
	HostList      string       `json:"host_list"`
	RequestsDir   string       `json:"requests_dir"`
	Audit         string       `json:"audit"`
	SkinSSOLogout string       `json:"skin_sso_logout"`
	ProjectURLs   []string     `json:"project_urls"`
	Auth          []AuthConfig `json:"auth"`
	Services      struct {
		Admin *struct {
			Enabled bool `json:"enabled"`
		} `json:"admin"`
	} `json:"services"`
}

// AuthConfig is one sign-in backend: "header" or "bearer" so far.
type AuthConfig struct {
	Type           string   `json:"type"`
	Header         string   `json:"header"`
	TrustedProxies []string `json:"trusted_proxies"`
	// bearer
	Issuer               string `json:"issuer"`
	Audience             string `json:"audience"`
	JWKSURL              string `json:"jwks_url"`
	RequireEmailVerified bool   `json:"require_email_verified"`
}

// LoadConfig reads and checks a configuration file: unknown keys are refused (a typo must
// not silently turn a protection off) and so is any secret written as a value.
func LoadConfig(path string) (*FileConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(b, &generic); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if k := inlineSecret(generic); k != "" {
		return nil, fmt.Errorf("%s: %q holds a secret as a value: write the secret in a file and give it as %q (or an environment variable name as %q)", path, k, k+"_file", k+"_env")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var c FileConfig
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%s: more than one JSON document", path)
	}
	return &c, nil
}

// inlineSecret finds a key that looks like it holds a secret but is not a pointer to one.
func inlineSecret(v any) string {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			l := strings.ToLower(k)
			sec := strings.Contains(l, "secret") || strings.Contains(l, "password") || strings.Contains(l, "token")
			ptr := strings.HasSuffix(l, "_file") || strings.HasSuffix(l, "_env")
			if sec && !ptr {
				return k
			}
			if r := inlineSecret(val); r != "" {
				return r
			}
		}
	case []any:
		for _, val := range x {
			if r := inlineSecret(val); r != "" {
				return r
			}
		}
	}
	return ""
}

var errNoBackend = errors.New("no sign-in backend is configured: the server refuses to start without one")
