package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// What a secret is called, in English, French and Russian. The first group is found inside
// longer names too (DB_PASSWORD, clientSecret); the second only as a word of its own.
const (
	secretInName = `password|passwd|passphrase|secret(?:[_-]?access)?[_-]?key|(?:access|private|api)[_-]?key|api key|secret|token|mots? de passe|motdepasse|парол[а-я]{1,3}`
	secretWord   = `mdp|pwd|pass|jeton|cl[ée]s? (?:api|d['’]api|secr[èe]te|priv[ée]e|d['’]acc[èe]s)|токен|секрет|ключ (?:api|доступа)|секретный ключ`
	secretNames  = `(` + secretInName + `|(?:^|[^\p{L}\p{N}])(?:` + secretWord + `))`
	space        = `[\s\p{Z}]`
	quotes       = "[\"'`*_]*" // around a name or a value in JSON, YAML, Markdown
)

var (
	keyRe = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY(?: BLOCK)?-----|^PuTTY-User-Key-File-|AGE-SECRET-KEY-1[0-9A-Z]{20,}`)
	// name = value, name: value, "name": "value", **name :** value
	assignRe = regexp.MustCompile(`(?i)` + secretNames + quotes + space + `*(?:=>|[:=])` + space + `*` + quotes + space + `*([^\s\p{Z}"'` + "`" + `]{6,})`)
	// "password for root: value", "le mot de passe est value", | password | value |
	looseRe = regexp.MustCompile(`(?i)` + secretNames + quotes + `(?:` + space + `+[\p{L}\p{N}@._'’-]+){0,4}?` + quotes +
		`(?:` + space + `*[:=|]|` + space + `+(?:is|est|это|—|–|-)` + space + `)` + space + `*` + quotes + space + `*([^\s\p{Z}"'` + "`" + `|]{8,})`)
	urlPassRe = regexp.MustCompile(`[A-Za-z][A-Za-z0-9+.-]*://[^\s/:@"'<>]*:([^\s/@"'<>]{3,})@[\p{L}\p{N}\[]`)
	bearerRe  = regexp.MustCompile(`(?i)\b(?:bearer|authorization["']?\s*[:=]\s*["']?basic)\s+([A-Za-z0-9._~+/=-]{12,})`)
	// keys that can be told by their shape alone
	knownRe = []struct {
		what string
		re   *regexp.Regexp
	}{
		{"AWS key", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
		{"GitHub token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{30,}|\bgithub_pat_[A-Za-z0-9_]{22,}`)},
		{"GitLab token", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`)},
		{"Slack token", regexp.MustCompile(`\bxox[abeprs]-[A-Za-z0-9-]{10,}`)},
		{"Google key", regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`)},
		{"npm token", regexp.MustCompile(`\bnpm_[A-Za-z0-9]{36}`)},
		{"secret key", regexp.MustCompile(`\b[sr]k_live_[A-Za-z0-9]{16,}|\bsk-(?:ant|proj)-[A-Za-z0-9_-]{20,}|\bsk-[A-Za-z0-9]{32,}`)},
		{"signed token", regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`)},
	}
	// A value that points at a secret (or says there is none) is what Configmagic wants to see.
	okValue = []string{"<", "{", "[", "$", "%", "@", "…", "vault:", "vault/", "pass:", "changeme",
		"/", "~/", "./", "../", "file:", "env:", "gpg:", "sops:", "keychain:", "op://", "secret/", "secrets/", "http://", "https://",
		"your", "my-", "my_", "example", "dummy", "sample", "placeholder", "redacted", "todo", "tbd",
		"votre", "exemple", "ваш", "пример"}
	okWord = words(`none null nil true false required optional unset empty string secret password token yes no see stored elsewhere
		vault keychain unknown generated hidden
		aucun aucune vide voir coffre coffre-fort dans demander demandez trousseau stocké gardé rangé conservé ailleurs inconnu généré masqué obligatoire facultatif
		нет см смотри смотрите хранится хранилище хранилища сейф сейфе спросить спросите скрыт неизвестен обязательно`)
	// After a word, these show a sentence ("available from Alex"), not a password.
	sentence = words(`in the a an from to by with is are at of on for and or when if it
		dans le la les un une de du des chez par à au aux avec est sont sur pour et ou qui que en
		в во у на из от к с и или не для по`)
	// In an address, words that stand for the password in an explanation.
	urlWord  = words(`pass passwd pwd pw mdp motdepasse пароль`)
	envName  = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)+$`)                                               // VAULT_TOKEN: the name of a variable, not its value
	codeName = regexp.MustCompile(`(?i)^[a-z_]\w*(\.[a-z_]\w*)*\.\w*(password|passwd|secret|token|key)[,;})]*$`) // e.FossilPassword: a variable in a program
	passPath = regexp.MustCompile(`^[\w.@-]+(/[\w.@-]+)+$`)                                                      // pass:team/db, an entry of the "pass" password store
	maskedRe = regexp.MustCompile(`^[*xX.•#_-]+$`)                                                               // ******, xxxxxx, ......
	plainRe  = regexp.MustCompile(`^\p{L}+(?:[-'’]\p{L}+)*$`)
	version  = regexp.MustCompile(`^v?\d+([.:-]\d+)+`) // v0.2.6, 2026-12-22, 10:30
)

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// AllowMark on a line says that what looks like a secret there is not one (a false positive).
// It is written in the file, so it stays visible to everyone who reads it.
const AllowMark = "configmagic:allow"

// scanSecrets flags lines that look like credentials. Configmagic documents
// where secrets live, never the secrets themselves.
func scanSecrets(dir string, files []string) []string {
	var hits []string
	for _, f := range files {
		// a KeePass file is encrypted, but every version committed would be kept for good
		if strings.EqualFold(filepath.Ext(f), ".kdbx") {
			hits = append(hits, f+": a KeePass file: keep it as the project's vault, not in its history")
			continue
		}
		p := filepath.Join(dir, f)
		fi, err := os.Stat(p)
		if err != nil || fi.IsDir() || fi.Size() > 1<<20 {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil || bytes.IndexByte(b, 0) >= 0 {
			continue
		}
		hits = append(hits, ScanText(f, string(b))...)
	}
	return hits
}

// ScanText is the same check on one text; name is only used in what it reports.
func ScanText(name, text string) []string {
	var hits []string
	for i, line := range strings.Split(text, "\n") {
		if strings.Contains(line, AllowMark) {
			continue
		}
		if what := secretIn(line); what != "" {
			hits = append(hits, fmt.Sprintf("%s:%d: %s", name, i+1, what))
		}
	}
	return hits
}

// secretIn says what kind of secret a line seems to hold, never the secret itself ("" for none).
func secretIn(line string) string {
	if keyRe.MatchString(line) {
		return "private key"
	}
	for _, m := range assignRe.FindAllStringSubmatchIndex(line, -1) {
		name, v := secretName(line[m[2]:m[3]]), line[m[4]:m[5]]
		if placeholder(v) || isSentence(v, line[m[5]:]) {
			continue
		}
		// "pass" and "pwd" are ordinary words too, so a plain word after them is not enough
		if (name == "pass" || name == "pwd") && (plainRe.MatchString(strings.TrimRight(v, ",;.")) || passPath.MatchString(v)) {
			continue
		}
		return name + " assignment"
	}
	for _, m := range looseRe.FindAllStringSubmatch(line, -1) {
		if v := strings.TrimRight(m[2], ",;.)"); mixed(v) && !placeholder(v) && !version.MatchString(v) && !strings.Contains(v, "/") {
			return secretName(m[1])
		}
	}
	for _, m := range urlPassRe.FindAllStringSubmatch(line, -1) {
		if !placeholder(m[1]) && !urlWord[strings.ToLower(m[1])] {
			return "password in an address"
		}
	}
	for _, k := range knownRe {
		if v := k.re.FindString(line); v != "" && !strings.Contains(strings.ToUpper(v), "EXAMPLE") {
			return k.what
		}
	}
	for _, m := range bearerRe.FindAllStringSubmatch(line, -1) {
		if mixed(m[1]) && !placeholder(m[1]) {
			return "authorization header"
		}
	}
	return ""
}

func secretName(s string) string {
	return strings.ToLower(strings.TrimFunc(s, func(r rune) bool { return !unicode.IsLetter(r) }))
}

// mixed: letters and digits together, as in a password and rarely in a sentence.
func mixed(v string) bool {
	return len([]rune(v)) >= 8 && strings.IndexFunc(v, unicode.IsLetter) >= 0 && strings.IndexFunc(v, unicode.IsDigit) >= 0
}

// isSentence: the value is a plain word and the rest of the line goes on in prose.
func isSentence(v, rest string) bool {
	if !plainRe.MatchString(v) {
		return false
	}
	for _, w := range strings.Fields(strings.ToLower(rest)) {
		if sentence[strings.Trim(w, ",;.:!?")] {
			return true
		}
	}
	return false
}

func placeholder(v string) bool {
	lv := strings.ToLower(strings.TrimRight(v, ",;."))
	switch {
	case okWord[lv], codeName.MatchString(v), envName.MatchString(strings.TrimRight(v, ",;")), maskedRe.MatchString(v):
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
