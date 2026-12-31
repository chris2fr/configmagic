package adminsrv

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"filippo.io/age"

	"github.com/chris2fr/configmagic/internal/core"
)

func TestUserKeys(t *testing.T) {
	s := setup(t)
	if err := s.ensureHubProject(); err != nil {
		t.Fatal(err)
	}
	id, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	pub, _, _ := ed25519.GenerateKey(nil)
	signer := base64.StdEncoding.EncodeToString(pub)
	key := func(name string) string {
		b, _ := json.Marshal(map[string]string{"name": name, "recipient": id.Recipient().String(), "signer": signer})
		return string(b)
	}
	const path = "/api/me/keys"
	if w := get(s, path, ""); w.Code != 401 {
		t.Errorf("not signed in: %d", w.Code)
	}
	if w := post(s, path, "a@example.org", key("x'; DROP TABLE user;--"), false); w.Code != 400 {
		t.Errorf("without the header: %d", w.Code)
	}
	if w := post(s, path, "a@example.org", `{"name":"x","recipient":"age1nope","signer":"AAAA"}`, true); w.Code != 400 {
		t.Errorf("not a key: %d", w.Code)
	}
	want := core.Fingerprint(id.Recipient().String(), signer)
	for range 2 { // twice is once
		w := post(s, path, "A@example.org", key("x'; DROP TABLE user;--"), true)
		if w.Code != 200 || strings.Count(w.Body.String(), want) != 1 {
			t.Fatalf("added: %d %s", w.Code, w.Body)
		}
	}
	if w := get(s, path, "b@example.org"); strings.Contains(w.Body.String(), want) {
		t.Errorf("another person reads it: %s", w.Body)
	}
	rm := `{"id":"` + want + `"}`
	if w := post(s, path+"/remove", "b@example.org", rm, true); w.Code != 200 {
		t.Errorf("another person: %d", w.Code)
	}
	if w := get(s, path, "a@example.org"); !strings.Contains(w.Body.String(), want) {
		t.Errorf("another person removed it: %s", w.Body)
	}
	if w := post(s, path+"/remove", "a@example.org", rm, true); w.Code != 200 || strings.Contains(w.Body.String(), want) {
		t.Errorf("removed: %d %s", w.Code, w.Body)
	}
}
