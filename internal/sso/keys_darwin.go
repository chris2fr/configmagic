//go:build darwin

package sso

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// macKeychain uses the `security` tool that ships with macOS. Adding an item
// goes through `security -i` so the secret is read from standard input and never
// appears in the list of running programs. The secret is stored hex-encoded so
// quoting cannot damage it.
type macKeychain struct{ bin string }

func platformKeys() SecretStore {
	bin, err := exec.LookPath("security")
	if err != nil {
		return nil
	}
	return macKeychain{bin}
}

func okAccount(a string) bool { return a != "" && !strings.ContainsAny(a, "\"\\\n\r\x00") }

func (m macKeychain) Get(account string) (string, error) {
	if !okAccount(account) {
		return "", errors.New("keychain: unsupported account name")
	}
	var out, errb bytes.Buffer
	cmd := exec.Command(m.bin, "find-generic-password", "-s", keychainService, "-a", account, "-w")
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 44 { // errSecItemNotFound
			return "", ErrNotFound
		}
		return "", fmt.Errorf("security: %s", firstLine(errb.String(), err.Error()))
	}
	b, err := hex.DecodeString(strings.TrimSpace(out.String()))
	if err != nil {
		return "", errors.New("keychain: unexpected item")
	}
	return string(b), nil
}

func (m macKeychain) Set(account, secret string) error {
	if !okAccount(account) {
		return errors.New("keychain: unsupported account name")
	}
	cmd := exec.Command(m.bin, "-i")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("add-generic-password -U -s \"%s\" -a \"%s\" -l \"ConfigMagic login for %s\" -w \"%s\"\n", keychainService, account, account, hex.EncodeToString([]byte(secret))))
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("security: %s", firstLine(errb.String(), err.Error()))
	}
	if strings.TrimSpace(errb.String()) != "" { // -i reports errors on stderr and exits 0
		return fmt.Errorf("security: %s", firstLine(errb.String(), ""))
	}
	return nil
}

func (m macKeychain) Delete(account string) error {
	if !okAccount(account) {
		return nil
	}
	cmd := exec.Command(m.bin, "delete-generic-password", "-s", keychainService, "-a", account)
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 44 {
			return nil
		}
		return err
	}
	return nil
}

func firstLine(s, def string) string {
	if s = strings.TrimSpace(s); s == "" {
		return def
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
