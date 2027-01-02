package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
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
	ConsoleURLs   []string     `json:"console_urls"`
	Auth          []AuthConfig `json:"auth"`
	// what the server says about itself to the apps (public values only)
	Discovery struct {
		Name       string `json:"name"`
		AdminURL   string `json:"admin_url"`
		RequestURL string `json:"request_url"`
		ClientID   string `json:"client_id"`
	} `json:"discovery"`
	StateDir string `json:"state_dir"`
	// what only configmagic-hub reads; each key is a flag of its own, and a flag wins
	Hub *HubFileConfig `json:"hub"`
	// e-mail the administrators about access requests (the password stays in its own file)
	Notify *struct {
		SMTP         string `json:"smtp"`
		From         string `json:"from"`
		User         string `json:"user"`
		PasswordFile string `json:"password_file"`
	} `json:"notify"`
	Services struct {
		Front *struct {
			Enabled  bool   `json:"enabled"`
			Listen   string `json:"listen"`
			HTTPS    bool   `json:"https"`
			MaxProcs int    `json:"max_procs"`
		} `json:"front"`
		Requests *struct {
			Enabled bool   `json:"enabled"`
			Listen  string `json:"listen"`
		} `json:"requests"`
		HostList *struct {
			Enabled bool   `json:"enabled"`
			Every   string `json:"every"`
		} `json:"hostlist"`
		Accounts *struct {
			Enabled      bool   `json:"enabled"`
			Every        string `json:"every"`
			RevokeStrays bool   `json:"revoke_strays"`
		} `json:"accounts"`
		Admin *struct {
			Enabled bool `json:"enabled"`
		} `json:"admin"`
	} `json:"services"`
}

// HubFileConfig is the "hub" part of the configuration file.
type HubFileConfig struct {
	PublicURL           string      `json:"public_url"`
	RootFolder          string      `json:"root_folder"`
	WWWDir              string      `json:"www_dir"`
	ConsoleStateDir     string      `json:"console_state_dir"`
	WebsiteOrigins      []string    `json:"website_origins"`
	NewProjects         *bool       `json:"new_projects"`
	ProjectTemplates    *bool       `json:"project_templates"`
	AlphaWebsocket      *bool       `json:"alpha_websocket"`
	NewProjectsFileedit string      `json:"new_projects_fileedit_glob"`
	Brand               *NamedLooks `json:"brand"`
	Host                *NamedLooks `json:"host"`
	ChatHook            *struct {
		URL       string            `json:"url"`
		TokenFile string            `json:"token_file"`
		Headers   map[string]string `json:"headers"`
		Every     string            `json:"every"`
		From      []string          `json:"from"`
		PerHour   int               `json:"per_person_hour"`
		PerDay    int               `json:"per_day"`
	} `json:"chat_hook"`
}

// NamedLooks is a name with its picture and link; color is the brand's only.
type NamedLooks struct {
	Name  string `json:"name"`
	Logo  string `json:"logo"`
	Color string `json:"color,omitempty"`
	URL   string `json:"url"`
}

// flags are the settings of the "hub" part, by the name of the flag each stands for.
func (h *HubFileConfig) flags() map[string]string {
	m := map[string]string{
		"public-url": h.PublicURL, "root-folder": h.RootFolder, "www-dir": h.WWWDir, "console-state-dir": h.ConsoleStateDir,
		"website-origin": strings.Join(h.WebsiteOrigins, ","), "new-projects-fileedit-glob": h.NewProjectsFileedit,
	}
	for name, v := range map[string]*bool{"new-projects": h.NewProjects, "project-templates": h.ProjectTemplates, "alpha-websocket": h.AlphaWebsocket} {
		if v != nil {
			m[name] = strconv.FormatBool(*v)
		}
	}
	if b := h.Brand; b != nil {
		m["brand-name"], m["brand-logo"], m["brand-color"], m["brand-url"] = b.Name, b.Logo, b.Color, b.URL
	}
	if n := h.Host; n != nil {
		m["host-name"], m["host-logo"], m["host-url"] = n.Name, n.Logo, n.URL
	}
	return m
}

// AuthConfig is one sign-in backend: "header", "bearer", "oidc" or "password".
type AuthConfig struct {
	Type           string   `json:"type"`
	Header         string   `json:"header"`
	SubjectHeader  string   `json:"subject_header"` // header only: where the proxy puts the "sub"
	TrustedProxies []string `json:"trusted_proxies"`
	// bearer
	Issuer               string `json:"issuer"`
	Audience             string `json:"audience"`
	JWKSURL              string `json:"jwks_url"`
	RequireEmailVerified bool   `json:"require_email_verified"`
	// oidc (also issuer, require_email_verified); the secrets are pointers to files or variables
	ClientID         string `json:"client_id"`
	ClientSecretFile string `json:"client_secret_file"`
	ClientSecretEnv  string `json:"client_secret_env"`
	RedirectURL      string `json:"redirect_url"`
	SessionKeyFile   string `json:"session_key_file"`
	SessionKeyEnv    string `json:"session_key_env"`
	SessionHours     int    `json:"session_hours"`
	// password (also session_key_*, session_hours): a local users file of hashes
	UsersFile string `json:"users_file"`
	// token: a file of sync tokens (HTTP Basic, for plain Fossil)
	TokensFile string `json:"tokens_file"`
	HTTPS      bool   `json:"https"` // the site is served over https: the session cookie is __Host- and Secure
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
			sec := strings.Contains(l, "secret") || strings.Contains(l, "password") || strings.Contains(l, "token") || strings.Contains(l, "key")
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

// readSecret reads a secret from a file (first line, trimmed) or an environment variable,
// whichever the configuration points to; it is an error to give both or neither.
func readSecret(label, file, env string, required bool) (string, error) {
	switch {
	case file != "" && env != "":
		return "", fmt.Errorf("%s: give a file or an environment variable, not both", label)
	case file != "":
		b, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("%s: %w", label, err)
		}
		v, _, _ := strings.Cut(string(b), "\n")
		return strings.TrimSpace(v), nil
	case env != "":
		v := strings.TrimSpace(os.Getenv(env))
		if v == "" {
			return "", fmt.Errorf("%s: the environment variable %s is empty", label, env)
		}
		return v, nil
	case required:
		return "", fmt.Errorf("%s: required (give %s_file or %s_env)", label, label, label)
	}
	return "", nil
}

var errNoBackend = errors.New("no sign-in backend is configured: the server refuses to start without one")
