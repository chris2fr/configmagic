package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"

	"github.com/chris2fr/configmagic/internal/sso"
)

// The keys of this device, for sharing a vault's password with its members (design/vault-keys.md):
// one to receive (age, X25519) and one to sign (Ed25519). The private halves never leave the
// device: they are in the system's keyring, or without one in a file only this account reads.

// DeviceKey is what may be told: the public halves.
type DeviceKey struct {
	Recipient   string `json:"recipient"`
	Signer      string `json:"signer"`
	Fingerprint string `json:"fingerprint"`
	InKeyring   bool   `json:"keyring"`
}

type deviceSecret struct {
	Age  string `json:"age"`
	Sign string `json:"sign"`
}

const deviceKeyAccount = "device-keys"

// deviceKeyFile says which keys this device has; without a keyring it holds the private ones too.
func deviceKeyFile() string { return filepath.Join(HomeDir(), "devicekeys.json") }

// Fingerprint is what two people compare by another route.
func Fingerprint(recipient, signer string) string {
	sum := sha256.Sum256([]byte(recipient + "\n" + signer))
	h := strings.ToUpper(hex.EncodeToString(sum[:16]))
	var groups []string
	for i := 0; i < len(h); i += 4 {
		groups = append(groups, h[i:i+4])
	}
	return strings.Join(groups, " ")
}

// DeviceKeys returns this device's public keys, or nil when it has none yet.
func DeviceKeys() (*DeviceKey, error) {
	var f struct {
		DeviceKey
		Secret *deviceSecret `json:"secret,omitempty"`
	}
	b, err := os.ReadFile(deviceKeyFile())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s cannot be read: %w", deviceKeyFile(), err)
	}
	// the private half must be there too: a public key nobody can answer to is worse than none
	if f.Secret == nil {
		store := sso.KeysFromEnv()
		if store == nil {
			return nil, errors.New("this device's private keys are in the system keyring, which cannot be reached now")
		}
		if _, err := store.Get(deviceKeyAccount); err != nil {
			return nil, fmt.Errorf("this device's private keys cannot be read from the system keyring: %w", err)
		}
	}
	return &f.DeviceKey, nil
}

// MakeDeviceKeys returns this device's keys, making them the first time. Keys that are there
// are never replaced.
func MakeDeviceKeys() (*DeviceKey, error) {
	if k, err := DeviceKeys(); k != nil || err != nil {
		return k, err
	}
	id, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	out := struct {
		DeviceKey
		Secret *deviceSecret `json:"secret,omitempty"`
	}{DeviceKey: DeviceKey{Recipient: id.Recipient().String(), Signer: base64.StdEncoding.EncodeToString(pub)}}
	out.Fingerprint = Fingerprint(out.Recipient, out.Signer)
	secret := &deviceSecret{Age: id.String(), Sign: base64.StdEncoding.EncodeToString(priv.Seed())}
	if store := sso.KeysFromEnv(); store != nil {
		b, _ := json.Marshal(secret)
		if err := store.Set(deviceKeyAccount, string(b)); err != nil {
			return nil, fmt.Errorf("the keys could not be kept in the system keyring: %w", err)
		}
		out.InKeyring = true
	} else {
		out.Secret = secret
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	if err := os.MkdirAll(HomeDir(), 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(deviceKeyFile(), b, 0o600); err != nil {
		return nil, err
	}
	return &out.DeviceKey, nil
}

// PublishedKey is a device key as the Hub holds it under an account.
type PublishedKey struct {
	ID        string `json:"id"` // the fingerprint
	Name      string `json:"name"`
	Recipient string `json:"recipient"`
	Signer    string `json:"signer"`
	Added     int64  `json:"added"`
}

// MyKeys is what the account page shows: this device's key and those the Hub has for the person.
type MyKeys struct {
	Here      *DeviceKey     `json:"here"`
	Published []PublishedKey `json:"published"`
	Problem   string         `json:"problem,omitempty"` // why the Hub's list could not be read
}

func publishedFrom(b []byte, err error) ([]PublishedKey, error) {
	if err != nil {
		return nil, err
	}
	var r struct {
		Keys []PublishedKey `json:"keys"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	// the fingerprint is worked out here, never taken on the Hub's word
	for i := range r.Keys {
		r.Keys[i].ID = Fingerprint(r.Keys[i].Recipient, r.Keys[i].Signer)
	}
	return r.Keys, nil
}

// ReadMyKeys reads both sides.
func ReadMyKeys() (MyKeys, error) {
	here, err := DeviceKeys()
	if err != nil {
		return MyKeys{}, err
	}
	out := MyKeys{Here: here, Published: []PublishedKey{}}
	list, err := publishedFrom(AdminOp("keys", nil))
	if err != nil {
		out.Problem = err.Error()
	} else if list != nil {
		out.Published = list
	}
	return out, nil
}

// PublishDeviceKey makes this device's keys if needed and gives the Hub their public halves.
func PublishDeviceKey() error {
	k, err := MakeDeviceKeys()
	if err != nil {
		return err
	}
	name, _ := os.Hostname()
	_, err = AdminOp("keys-add", map[string]string{"name": name, "recipient": k.Recipient, "signer": k.Signer})
	return err
}

// UnpublishKey takes a key off the account.
func UnpublishKey(id string) error {
	_, err := AdminOp("keys-remove", map[string]string{"id": id})
	return err
}
