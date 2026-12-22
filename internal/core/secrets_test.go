package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanSecrets(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) []string {
		os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600)
		return scanSecrets(dir, []string{name})
	}
	// what must be flagged
	for name, body := range map[string]string{
		"a": "password: hunter22\n", "b": "api_key = AKIA1234567890ABCD\n", "c": "token=ghp_abcdefghijklmnop\n",
		"d": "-----BEGIN RSA PRIVATE KEY-----\n", "e": "secret: correcthorsebatterystaple\n",
	} {
		if len(write(name, body)) == 0 {
			t.Errorf("%q must be flagged", body)
		}
	}
	// what documents where a secret lives, or says there is none, must not
	for _, body := range []string{
		"password: /run/credentials/app/password\n", "token: ~/.config/app/token\n", "secret = ${VAULT_SECRET}\n",
		"password: $DB_PASSWORD\n", "api_key: VAULT_API_KEY\n", "token = os.Getenv(\"TOKEN\")\n", "password: ********\n",
		"password: required\n", "token: <your token here>\n", "secret: vault:kv/app#key\n", "password: file:/etc/app/pw\n",
		"token: example-token-value\n", "password: none\n", "password: see the keychain\n", "api_key: op://vault/item/field\n",
	} {
		if h := write("ok", body); len(h) != 0 {
			t.Errorf("%q must not be flagged: %v", body, h)
		}
	}
}

func TestAllowMarkOnALine(t *testing.T) {
	got := ScanText("a", "token = abcdef123456 # configmagic:allow\ntoken = abcdef123456\n")
	if len(got) != 1 || got[0] != "a:2: token assignment" {
		t.Fatal(got)
	}
}
