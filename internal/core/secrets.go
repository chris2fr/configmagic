package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	keyRe    = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)
	assignRe = regexp.MustCompile(`(?i)(password|passwd|secret|api[_-]?key|token)\s*[:=]\s*["']?([^\s"']{6,})`)
	// A value that points at a secret (or says there is none) is what ConfigMagic wants to see.
	okValue = []string{"<", "{", "$", "%", "@", "vault:", "vault/", "pass:", "changeme",
		"/", "~/", "./", "../", "file:", "env:", "gpg:", "sops:", "keychain:", "op://", "secret/", "secrets/",
		"your", "my-", "my_", "example", "dummy", "sample", "placeholder", "redacted", "todo", "tbd"}
	okWord   = map[string]bool{"none": true, "null": true, "nil": true, "true": true, "false": true, "required": true, "optional": true, "unset": true, "empty": true, "string": true, "secret": true, "password": true, "token": true, "yes": true, "no": true, "see": true, "stored": true, "elsewhere": true}
	envName  = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)+$`) // VAULT_TOKEN: the name of a variable, not its value
	maskedRe = regexp.MustCompile(`^[*xX.•#_-]+$`)                    // ******, xxxxxx, ......
)

// scanSecrets flags lines that look like credentials. ConfigMagic documents
// where secrets live, never the secrets themselves.
func scanSecrets(dir string, files []string) []string {
	var hits []string
	for _, f := range files {
		p := filepath.Join(dir, f)
		fi, err := os.Stat(p)
		if err != nil || fi.IsDir() || fi.Size() > 1<<20 {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(b, 0) >= 0 {
			continue
		}
		for i, line := range strings.Split(string(b), "\n") {
			if keyRe.MatchString(line) {
				hits = append(hits, fmt.Sprintf("%s:%d: private key", f, i+1))
				continue
			}
			if m := assignRe.FindStringSubmatch(line); m != nil && !placeholder(m[2]) {
				hits = append(hits, fmt.Sprintf("%s:%d: %s assignment", f, i+1, strings.ToLower(m[1])))
			}
		}
	}
	return hits
}

func placeholder(v string) bool {
	lv := strings.ToLower(strings.TrimRight(v, ",;"))
	switch {
	case okWord[lv], envName.MatchString(strings.TrimRight(v, ",;")), maskedRe.MatchString(v):
		return true
	case strings.ContainsAny(v, "()"): // a call such as os.Getenv("X") or readSecret(x), not a value
		return true
	}
	for _, p := range okValue {
		if strings.HasPrefix(lv, p) {
			return true
		}
	}
	return false
}
