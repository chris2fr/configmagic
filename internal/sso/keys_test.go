package sso

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// memKeys is an in-memory keychain; broken makes every call fail like a locked or
// missing one.
type memKeys struct {
	m      map[string]string
	broken bool
}

func newMem() *memKeys { return &memKeys{m: map[string]string{}} }

func (k *memKeys) Get(a string) (string, error) {
	if k.broken {
		return "", errors.New("locked")
	}
	v, ok := k.m[a]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}
func (k *memKeys) Set(a, v string) error {
	if k.broken {
		return errors.New("locked")
	}
	k.m[a] = v
	return nil
}
func (k *memKeys) Delete(a string) error {
	if k.broken {
		return errors.New("locked")
	}
	delete(k.m, a)
	return nil
}

func fileText(t *testing.T, st *Store) string {
	b, err := os.ReadFile(st.path())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var secretEntry = Entry{Issuer: "https://i", ClientID: "cli", FossilUser: "alice", FossilPassword: "fossil-pw",
	AccessToken: "access-tok", IDToken: "id-tok", RefreshToken: "refresh-tok", Expiry: time.Now().Add(time.Hour)}

func TestSecretsGoToTheKeychainNotTheFile(t *testing.T) {
	k := newMem()
	st := &Store{Dir: t.TempDir(), Keys: k}
	if err := st.Put("h.example", secretEntry); err != nil {
		t.Fatal(err)
	}
	f := fileText(t, st)
	for _, s := range []string{"access-tok", "id-tok", "refresh-tok", "fossil-pw"} {
		if strings.Contains(f, s) {
			t.Errorf("sso.json holds %q:\n%s", s, f)
		}
	}
	if !strings.Contains(f, "https://i") || !strings.Contains(f, "alice") {
		t.Errorf("the non-secret parts should stay readable in sso.json:\n%s", f)
	}
	got, ok := st.Get("h.example")
	if !ok || got.AccessToken != "access-tok" || got.RefreshToken != "refresh-tok" || got.FossilPassword != "fossil-pw" || got.FossilUser != "alice" {
		t.Fatalf("Get lost something: %+v", got)
	}
	if w := st.Where("h.example"); w != "keychain" {
		t.Fatalf("Where = %q", w)
	}
	if h := st.Hosts()["h.example"]; h.AccessToken != "access-tok" {
		t.Fatalf("Hosts did not fill in secrets: %+v", h)
	}
}

func TestOlderFileIsMovedToTheKeychain(t *testing.T) {
	dir := t.TempDir()
	old := &Store{Dir: dir} // what v0.1.10 did: everything in the file
	if err := old.Put("h.example", secretEntry); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fileText(t, old), "refresh-tok") {
		t.Fatal("setup: the old store should keep tokens in the file")
	}
	k := newMem()
	st := &Store{Dir: dir, Keys: k}
	got, ok := st.Get("h.example")
	if !ok || got.RefreshToken != "refresh-tok" {
		t.Fatalf("migration lost the login: %+v", got)
	}
	if strings.Contains(fileText(t, st), "refresh-tok") {
		t.Fatal("tokens are still in sso.json after moving")
	}
	if !strings.Contains(k.m["h.example"], "refresh-tok") {
		t.Fatalf("keychain does not hold them: %v", k.m)
	}
	if st.Where("h.example") != "keychain" {
		t.Fatal("Where should now say keychain")
	}
}

func TestKeychainThatRefusesFallsBackToTheFile(t *testing.T) {
	dir := t.TempDir()
	k := newMem()
	k.broken = true
	st := &Store{Dir: dir, Keys: k}
	if err := st.Put("h.example", secretEntry); err != nil {
		t.Fatalf("a locked keychain must not lose the login: %v", err)
	}
	if !strings.Contains(fileText(t, st), "refresh-tok") || st.Where("h.example") != "file" {
		t.Fatal("secrets should be in the file when the keychain refuses")
	}
	if g, _ := st.Get("h.example"); g.AccessToken != "access-tok" {
		t.Fatalf("Get while locked: %+v", g)
	}
	// later the keychain works: the next read moves them over
	k.broken = false
	if g, _ := st.Get("h.example"); g.AccessToken != "access-tok" {
		t.Fatalf("Get after unlock: %+v", g)
	}
	if strings.Contains(fileText(t, st), "refresh-tok") || st.Where("h.example") != "keychain" {
		t.Fatal("they should have moved to the keychain")
	}
}

func TestStaleKeychainEntryDoesNotBeatNewerFile(t *testing.T) {
	k := newMem()
	st := &Store{Dir: t.TempDir(), Keys: k}
	if err := st.Put("h.example", secretEntry); err != nil {
		t.Fatal(err)
	}
	k.broken = true // a refresh while locked lands in the file
	fresh := secretEntry
	fresh.AccessToken = "access-NEW"
	if err := st.Put("h.example", fresh); err != nil {
		t.Fatal(err)
	}
	k.broken = false
	k.m["h.example"] = secretBlob{AccessToken: "access-OLD"}.String() // what the keychain still held
	if g, _ := st.Get("h.example"); g.AccessToken != "access-NEW" {
		t.Fatalf("an old keychain value beat the newer file: %q", g.AccessToken)
	}
}

func TestDeleteClearsTheKeychain(t *testing.T) {
	k := newMem()
	st := &Store{Dir: t.TempDir(), Keys: k}
	st.Put("h.example", secretEntry)
	if err := st.Delete("h.example"); err != nil {
		t.Fatal(err)
	}
	if len(k.m) != 0 {
		t.Fatalf("keychain still holds: %v", k.m)
	}
	if _, ok := st.Get("h.example"); ok {
		t.Fatal("entry still there")
	}
}

func TestRequireRefusesToFallBack(t *testing.T) {
	st := &Store{Dir: t.TempDir(), Keys: unavailable{}}
	err := st.Put("h.example", secretEntry)
	if err == nil || !strings.Contains(err.Error(), "CONFIGMAGIC_KEYRING") {
		t.Fatalf("want a clear refusal, got %v", err)
	}
	if _, err := os.Stat(st.path()); err == nil {
		t.Fatal("a refused login must not be written to the file")
	}
}

func TestKeysFromEnvOff(t *testing.T) {
	t.Setenv("CONFIGMAGIC_KEYRING", "off")
	if KeysFromEnv() != nil {
		t.Fatal("off must mean no keychain")
	}
}

// the whole login and refresh cycle with the keychain in the middle
func TestLoginAndRefreshThroughTheKeychain(t *testing.T) {
	fast()
	m := newMock(t)
	k := newMem()
	st := &Store{Dir: t.TempDir(), Keys: k}
	e := Entry{Issuer: m.srv.URL, ClientID: "cli", FossilUser: "alice", FossilPassword: "pw"}
	if err := DeviceLogin(context.Background(), st, "h.example", e, func(string, string, string) {}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fileText(t, st), "access-1") {
		t.Fatal("token landed in the file")
	}
	if tok, err := Token(context.Background(), st, "h.example"); err != nil || tok != "access-1" {
		t.Fatalf("tok=%q err=%v", tok, err)
	}
	got, _ := st.Get("h.example")
	got.Expiry = time.Now().Add(-time.Minute)
	st.Put("h.example", got)
	if tok, err := Token(context.Background(), st, "h.example"); err != nil || tok != "access-2" {
		t.Fatalf("refresh through the keychain: tok=%q err=%v", tok, err)
	}
	if g, _ := st.Get("h.example"); g.AccessToken != "access-2" || g.FossilPassword != "pw" || strings.Contains(fileText(t, st), "access-2") {
		t.Fatalf("after refresh: %+v", g)
	}
}

// secret-tool cuts values at 8 KiB; a half-kept login must stay in the file.
type cutKeys struct {
	*memKeys
	max int
}

func (k cutKeys) Set(a, v string) error {
	if len(v) > k.max {
		v = v[:k.max]
	}
	return k.memKeys.Set(a, v)
}

func TestKeychainThatCutsLongSecretsKeepsThemInTheFile(t *testing.T) {
	k := cutKeys{newMem(), 100}
	st := &Store{Dir: t.TempDir(), Keys: k}
	e := secretEntry
	e.AccessToken = strings.Repeat("x", 500)
	if err := st.Put("h.example", e); err != nil {
		t.Fatal(err)
	}
	if st.Where("h.example") != "file" {
		t.Fatal("a secret the keychain cut must stay in the file")
	}
	if g, _ := st.Get("h.example"); g.AccessToken != e.AccessToken {
		t.Fatal("the login was damaged")
	}
	if _, err := k.memKeys.Get("h.example"); !errors.Is(err, ErrNotFound) {
		t.Fatal("the cut copy should have been removed from the keychain")
	}
}
