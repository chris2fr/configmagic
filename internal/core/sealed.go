package core

// The person's own project, "me", is kept encrypted on disk when this computer can do it:
// a Fossil built with SQLCipher ("fossipher", scripts/fossipher) and a keychain to hold the
// key. The repository is then repos/me.fossipher; only the repository is encrypted, not the
// files of its working folder. Without both, "me" is an ordinary repository, as before.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/chris2fr/configmagic/internal/fossilbin"
	"github.com/chris2fr/configmagic/internal/sso"
)

// Its own suffix: SEE's *.efossil files are a different format, which this cannot open.
const sealedSuffix = ".fossipher"

// plainMe is set while a person who chose not to encrypt "me" has it made.
var plainMe atomic.Bool

// sealedDirs are working folders of encrypted repositories that are being made, and so are
// not yet in the registry.
var sealedDirs sync.Map

// sealedKeys is the keychain; a test puts its own in its place.
var sealedKeys = sso.KeysFromEnv

// fossipherPath is the fossipher this program carries (the releases), else
// CONFIGMAGIC_FOSSIPHER, or "fossipher" beside this program or on the path.
func fossipherPath() string {
	if b := fossilbin.Sealed(HomeDir()); b != "" {
		return b
	}
	if e := os.Getenv("CONFIGMAGIC_FOSSIPHER"); e != "" {
		return e
	}
	name := "fossipher"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if me, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(me), name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	p, _ := exec.LookPath(name)
	return p
}

func sealedMe() string { return filepath.Join(HomeDir(), "repos", MyProject+sealedSuffix) }

// keyAccount names the key in the keychain, one for each Configmagic folder.
func keyAccount() string {
	sum := sha256.Sum256([]byte(HomeDir()))
	return "repository-me-" + hex.EncodeToString(sum[:6])
}

// sealedKey is the key of "me" as Fossil takes it: a raw SQLCipher key, so that no time is
// spent deriving it at each command. make creates one when the keychain holds none.
func sealedKey(create bool) (string, error) {
	if k, ok, err := keyFromFile(); ok {
		return k, err
	}
	store := sealedKeys()
	if store == nil {
		return "", errors.New("the key of \"me\" is kept in the keychain of this computer, and there is none to use here")
	}
	k, err := store.Get(keyAccount())
	if errors.Is(err, sso.ErrNotFound) && create {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		k = hex.EncodeToString(b)
		err = store.Set(keyAccount(), k)
	}
	if errors.Is(err, sso.ErrNotFound) {
		return "", errors.New("the keychain of this computer has no key for \"me\": it cannot be opened here")
	}
	if err != nil {
		return "", err
	}
	return "x'" + k + "'", nil
}

// keyFiles are where a key may be put for a machine with no keychain, such as a server: the
// one named, then the person's own, then the system's (Linux). The file holds 64 hexadecimal
// digits (openssl rand -hex 32). Configmagic only reads it, and never writes one.
var keyFiles = func() []string {
	if f := os.Getenv("CONFIGMAGIC_KEY_FILE"); f != "" {
		return []string{f}
	}
	var out []string
	if d, err := os.UserConfigDir(); err == nil {
		out = append(out, filepath.Join(d, "configmagic", "sqlcipher.aes256"))
	}
	if runtime.GOOS == "linux" {
		out = append(out, "/etc/configmagic/sqlcipher.aes256")
	}
	return out
}

// keyFromFile reads the first key file there is; ok says that there is one.
func keyFromFile() (key string, ok bool, err error) {
	for _, f := range keyFiles() {
		st, err := os.Stat(f)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", true, err
		}
		if runtime.GOOS != "windows" && st.Mode().Perm()&0o007 != 0 {
			return "", true, fmt.Errorf("the key file %s can be read by everyone on this computer: remove that right (chmod o-rwx)", f)
		}
		b, err := os.ReadFile(f)
		if err != nil {
			return "", true, err
		}
		k := strings.TrimSpace(string(b))
		if raw, err := hex.DecodeString(k); err != nil || len(raw) != 32 {
			return "", true, fmt.Errorf("the key file %s does not hold 64 hexadecimal digits", f)
		}
		return "x'" + k + "'", true, nil
	}
	return "", false, nil
}

// MyKey is the key of an encrypted "me", for the person to keep a copy of.
func MyKey() (string, error) {
	if _, err := os.Stat(sealedMe()); err != nil {
		return "", errors.New("\"me\" is not encrypted on this computer")
	}
	return sealedKey(false)
}

// KeepMePlain has a "me" made from here on left unencrypted: the person's choice.
func KeepMePlain() { plainMe.Store(true) }

// canSeal says whether a "me" made now could be encrypted.
func canSeal() bool {
	if fossipherPath() == "" {
		return false
	}
	if _, ok, err := keyFromFile(); ok {
		return err == nil
	}
	return sealedKeys() != nil
}

// sealedFor says whether this Fossil command concerns an encrypted repository: it names one,
// or it runs in the working folder of an encrypted "me".
func sealedFor(dir string, args []string) bool {
	for _, a := range args {
		if strings.HasSuffix(a, sealedSuffix) {
			return true
		}
	}
	if dir == "" {
		return false
	}
	if _, ok := sealedDirs.Load(filepath.Clean(dir)); ok {
		return true
	}
	if _, err := os.Stat(sealedMe()); err != nil {
		return false
	}
	mine, ok := LoadRegistry()[MyProject]
	if !ok {
		return false
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(mine, abs)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// fossilCommand is the Fossil program to run for these arguments in dir, and what to add to
// its environment.
func fossilCommand(dir string, args []string) (bin string, env []string, err error) {
	if !sealedFor(dir, args) {
		if bin, _ = fossilBinary(); bin == "" {
			return "", nil, errors.New(fossilMissing())
		}
		return bin, nil, nil
	}
	return sealedCommand()
}

// sealedCommand is fossipher and the key it is given in its environment.
func sealedCommand() (bin string, env []string, err error) {
	if bin = fossipherPath(); bin == "" {
		return "", nil, errors.New("the program that opens an encrypted repository (fossipher) is not on this computer")
	}
	key, err := sealedKey(false)
	if err != nil {
		return "", nil, err
	}
	return bin, append(certificates(), "FOSSIL_SEE_KEY="+key), nil
}

// certificateFiles are where Linux and macOS keep the certificates they trust.
var certificateFiles = []string{"/etc/ssl/certs/ca-certificates.crt", "/etc/pki/tls/certs/ca-bundle.crt", "/etc/ssl/ca-bundle.pem", "/etc/ssl/cert.pem"}

// certificates tells a fossipher linked with its own OpenSSL where this system keeps them, so
// that it can sync over HTTPS on a distribution unlike the one it was built on.
func certificates() []string {
	if (runtime.GOOS != "linux" && runtime.GOOS != "darwin") || os.Getenv("SSL_CERT_FILE") != "" {
		return nil
	}
	for _, f := range certificateFiles {
		if fileExists(f) {
			return []string{"SSL_CERT_FILE=" + f}
		}
	}
	return nil
}

// RunFossipher runs fossipher in dir with the key, whatever the arguments are.
func RunFossipher(dir string, args ...string) (string, error) {
	bin, env, err := sealedCommand()
	if err != nil {
		return "", err
	}
	cmd := exec.Command(bin, args...)
	hideWindow(cmd)
	cmd.Dir = dir
	cmd.Env = append(withFossilUser(os.Environ()), env...)
	out, err := cmd.CombinedOutput()
	s := strings.TrimRight(string(out), "\r\n")
	if err != nil {
		return s, fmt.Errorf("fossipher %s: %s", strings.Join(args, " "), firstNonEmpty(s, err.Error()))
	}
	return s, nil
}

// newRepository is where a new project's repository goes: encrypted for "me" when it can be,
// which creates its key.
func newRepository(name string) string {
	repos := filepath.Join(HomeDir(), "repos")
	if name == MyProject && !plainMe.Load() && fossipherPath() != "" {
		if _, err := sealedKey(true); err == nil {
			return filepath.Join(repos, name+sealedSuffix)
		}
	}
	return filepath.Join(repos, name+".fossil")
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
