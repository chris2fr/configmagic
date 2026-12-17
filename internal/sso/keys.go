package sso

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
)

// SecretStore keeps small secrets in the operating system's keychain: the
// macOS Keychain, the Windows Credential Manager, or a Secret Service such as
// GNOME Keyring or KWallet on Linux. The account is the host the login is for.
type SecretStore interface {
	Get(account string) (string, error) // ErrNotFound when there is none
	Set(account, secret string) error
	Delete(account string) error
}

// ErrNotFound means the keychain is working and holds nothing for that account.
var ErrNotFound = errors.New("not in the keychain")

const keychainService = "configmagic-sso"

// secretBlob is what goes in the keychain for one host. Everything else (issuer,
// client id, expiry, Fossil user name) stays in sso.json: it is not secret and
// is useful to read.
type secretBlob struct {
	AccessToken    string `json:"access_token,omitempty"`
	IDToken        string `json:"id_token,omitempty"`
	RefreshToken   string `json:"refresh_token,omitempty"`
	FossilPassword string `json:"fossil_password,omitempty"`
}

func (e Entry) secrets() secretBlob {
	return secretBlob{e.AccessToken, e.IDToken, e.RefreshToken, e.FossilPassword}
}

func (e Entry) hasSecrets() bool { return e.secrets() != secretBlob{} }

func (e *Entry) setSecrets(b secretBlob) {
	e.AccessToken, e.IDToken, e.RefreshToken, e.FossilPassword = b.AccessToken, b.IDToken, b.RefreshToken, b.FossilPassword
}

func (e *Entry) stripSecrets() { e.setSecrets(secretBlob{}) }

func (b secretBlob) String() string {
	j, _ := json.Marshal(b)
	return string(j)
}

var (
	probeOnce sync.Once
	probed    SecretStore
)

// KeysFromEnv chooses where secrets go. It returns the platform keychain when
// there is a usable one, and nil (keep everything in sso.json, readable by the
// owner only) when there is not: a server, a container, a session with no
// desktop. CONFIGMAGIC_KEYRING=off never uses the keychain. =require refuses to
// store a login anywhere else, so a missing keychain is an error and not a
// silent fall back to a file.
func KeysFromEnv() SecretStore {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CONFIGMAGIC_KEYRING"))) {
	case "off", "no", "0", "false", "file":
		return nil
	case "require", "required":
		probeOnce.Do(func() { probed = platformKeys() })
		if probed == nil {
			return unavailable{}
		}
		return probed
	}
	probeOnce.Do(func() { probed = platformKeys() })
	return probed
}

// unavailable is used with CONFIGMAGIC_KEYRING=require when there is no keychain.
type unavailable struct{}

var errNoKeychain = errors.New("no usable keychain here and CONFIGMAGIC_KEYRING=require is set (on Linux install libsecret's secret-tool and run a Secret Service such as GNOME Keyring)")

func (unavailable) Get(string) (string, error) { return "", errNoKeychain }
func (unavailable) Set(string, string) error   { return errNoKeychain }
func (unavailable) Delete(string) error        { return errNoKeychain }
