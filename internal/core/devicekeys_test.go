package core

import (
	"os"
	"strings"
	"testing"
)

func TestDeviceKeys(t *testing.T) {
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	if k, err := DeviceKeys(); k != nil || err != nil {
		t.Fatalf("nothing yet: %+v %v", k, err)
	}
	k, err := MakeDeviceKeys()
	if err != nil || !strings.HasPrefix(k.Recipient, "age1") || len(k.Fingerprint) != 39 || k.InKeyring {
		t.Fatalf("made: %+v %v", k, err)
	}
	again, err := MakeDeviceKeys()
	if err != nil || *again != *k {
		t.Errorf("keys were replaced: %+v %v", again, err)
	}
	if fi, err := os.Stat(deviceKeyFile()); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("who may read the private key: %v %v", fi.Mode(), err)
	}
}
