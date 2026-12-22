package core

import (
	"os"
	"path/filepath"
	"strings"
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

func TestSecretsInOurLanguages(t *testing.T) {
	// shapes of keys are put together here so that no tool takes this file for a leak
	j := func(p ...string) string { return strings.Join(p, "") }
	for _, l := range []string{
		"mot de passe : Tr0ub4dor99", "Mot de passe\u00a0: soleil12", "mot de passe\u202f: soleil", "mdp = Tr0ub4dor99", "MDP: soleil",
		"пароль: Солнце2024", "Пароль = qwerty77", "pwd=hunter22", "pass: hunter22", "DB_PASS=hunter22", "passphrase: correct horse battery staple",
		`"password": "hunter22"`, `  'token' => 'abcdef123456',`, "**Mot de passe :** Tr0ub4dor99", "- **password**: `hunter22`",
		"clé API : abcd1234efgh", "clé d'accès = abcd1234efgh", "jeton : abcd1234efgh", "токен: abcd1234efgh", "ключ доступа: abcd1234efgh",
		"SECRET_KEY = 'abcd1234efgh'", "AWS_SECRET_ACCESS_KEY=abcd1234efgh",
		"password for root: hunter22", "mot de passe du serveur db : Tr0ub4dor99", "le mot de passe est Tr0ub4dor99", "| mot de passe | Tr0ub4dor99 |", "пароль от сервера: qwerty77",
		"postgres://bob:hunter22@db/app", "https://bob:s3cr@example.org/", "redis://:hunter22@cache:6379",
		j("AKIA", "ABCDEFGHIJKLMNOP"), j("ghp", "_", strings.Repeat("aB3", 12)), j("glpat", "-", strings.Repeat("aB3", 7)), j("xoxb", "-1234567890-abc"),
		j("Authorization: Bear", "er abcdef0123456789"), j("Authorization: Bas", "ic Ym9iOmh1bnRlcjIy"), j("eyJhbGciOiJI.", "eyJzdWIiOiIx.", "abcdefgh12"),
		j("-----BEGIN PGP PRIV", "ATE KEY BLOCK-----"),
	} {
		if len(ScanText("a", l)) == 0 {
			t.Errorf("%q must be flagged", l)
		}
	}
	for _, l := range []string{
		"password: in the team vault", "le mot de passe est dans le coffre", "mot de passe : dans le coffre", "mot de passe : demander à Alex", "mot de passe : coffre équipe",
		"mot de passe : disponible chez Alex", "mdp : voir le trousseau", "mdp : <votre mot de passe>", "mot de passe : ********", "Mot de passe oublié : écrire à l'administrateur",
		"пароль: спросить у Алекса", "пароль: хранится в сейфе", "Пароль: нет", "db = pass:team/db", "password: pass:team/db", "tests pass: everything", "pass: optional", "PWD=/home/bob",
		"| Password | Where it is kept |", "| mot de passe | coffre, dossier Production |", "clé : valeur-quelconque", "The token is valid until 2026-12-22", "password check: v0.2.6-rc1",
		"postgres://bob:$DB_PASSWORD@db/app", "https://user:password@host/", "https://user:<token>@host/", "https://example.org:8080/a@b", "ssh://git@example.org:22/x",
		"Authorization: Bearer $TOKEN", "Authorization: Bearer <token>", "AKIAIOSFODNN7EXAMPLE", "e.FossilPassword = b.FossilPassword", "disk-usage and task-force",
		"password: https://vault.example.org/item/12", "Jeton de synchronisation : créé dans l'application",
	} {
		if h := ScanText("a", l); len(h) != 0 {
			t.Errorf("%q must not be flagged: %v", l, h)
		}
	}
	if h := ScanText("a", "x\nmot de passe : Tr0ub4dor99"); len(h) != 1 || h[0] != "a:2: mot de passe assignment" {
		t.Error(h) // says where and what, never the secret
	}
}
