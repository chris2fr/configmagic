//go:build linux

package sso

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// secretTool talks to the Secret Service (GNOME Keyring, KWallet, KeePassXC)
// through libsecret's secret-tool. The secret goes in on standard input and
// comes back on standard output, never on a command line.
type secretTool struct{ bin string }

func platformKeys() SecretStore {
	bin, err := exec.LookPath("secret-tool")
	if err != nil {
		return nil
	}
	// no session bus (SSH, a service, a container): there is nobody to ask
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		if rd := os.Getenv("XDG_RUNTIME_DIR"); rd == "" {
			return nil
		} else if _, err := os.Stat(filepath.Join(rd, "bus")); err != nil {
			return nil
		}
	}
	return secretTool{bin}
}

func (s secretTool) run(stdin string, args ...string) (string, error) {
	// generous: unlocking the keyring may ask the person for a password
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.bin, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 && out.Len() == 0 && errb.Len() == 0 {
			return "", ErrNotFound
		}
		return "", errors.New("secret-tool: " + strings.TrimSpace(firstLine(errb.String(), err.Error())))
	}
	return out.String(), nil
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

func (s secretTool) Get(account string) (string, error) {
	return s.run("", "lookup", "service", keychainService, "account", account)
}

func (s secretTool) Set(account, secret string) error {
	_, err := s.run(secret, "store", "--label=ConfigMagic login for "+account, "service", keychainService, "account", account)
	return err
}

func (s secretTool) Delete(account string) error {
	_, err := s.run("", "clear", "service", keychainService, "account", account)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}
