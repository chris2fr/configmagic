package adminsrv

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestUvName(t *testing.T) {
	for n, want := range map[string]bool{"a.pdf": true, "docs/a b.pdf": true, "": false, "../a": false, "a/../b": false, "/a": false,
		"-a": false, "d/-a": false, "a*": false, `a\b`: false, "a:b": false, "a\nb": false, " a": false} {
		if uvName(n) != want {
			t.Errorf("uvName(%q) = %v", n, !want)
		}
	}
}

func TestDownloads(t *testing.T) {
	s := setup(t)
	body := func(name, text string) string {
		b, _ := json.Marshal(map[string]string{"project": "sviatlana", "name": name, "data": base64.StdEncoding.EncodeToString([]byte(text))})
		return string(b)
	}
	if w := post(s, "/api/repo/uv/add", "reader@example.org", body("a.txt", "x"), true); w.Code != 403 {
		t.Fatal(w.Code, w.Body)
	}
	if w := post(s, "/api/repo/uv/add", "boss@example.org", body("../a.txt", "x"), true); w.Code != 400 {
		t.Fatal(w.Code, w.Body)
	}
	if w := post(s, "/api/repo/uv/add", "boss@example.org", body("a.txt", "password = hunter2hunter2"), true); w.Code != 403 {
		t.Fatal("a secret was taken", w.Code, w.Body)
	}
	for _, text := range []string{"first", "second\x00binary"} {
		if w := post(s, "/api/repo/uv/add", "boss@example.org", body("docs/a.txt", text), true); w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
	}
	w := get(s, "/api/repo/uv?project=sviatlana", "boss@example.org")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"name":"docs/a.txt","size":13`) || !strings.Contains(w.Body.String(), `"uv_write":true`) {
		t.Fatal(w.Code, w.Body)
	}
	w = get(s, "/api/repo/uv/file?project=sviatlana&name=docs/a.txt", "boss@example.org")
	if w.Code != 200 || w.Body.String() != "second\x00binary" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal(w.Code, w.Body)
	}
	if w := post(s, "/api/repo/uv/delete", "boss@example.org", `{"project":"sviatlana","name":"docs/a.txt"}`, true); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	if w := get(s, "/api/repo/uv?project=sviatlana", "boss@example.org"); strings.Contains(w.Body.String(), "a.txt") {
		t.Fatal(w.Body)
	}
	if w := get(s, "/api/repo/uv/file?project=sviatlana&name=docs/a.txt", "boss@example.org"); w.Code != 404 {
		t.Fatal(w.Code, w.Body)
	}
}

// A vault is not taken where anyone could fetch it.
func TestVaultOnlyPrivate(t *testing.T) {
	s := setup(t)
	repo, err := s.repoFile("sviatlana")
	if err != nil {
		t.Fatal(err)
	}
	body := `{"project":"sviatlana","name":"vault.kdbx","data":"AAAA"}`
	for caps, want := range map[string]int{"": 200, "o": 403} {
		fossil(t, "user", "capabilities", "nobody", caps, "-R", repo)
		fossil(t, "user", "capabilities", "anonymous", "", "-R", repo)
		s := New(s.cfg)
		if w := post(s, "/api/repo/uv/add", "boss@example.org", body, true); w.Code != want {
			t.Errorf("nobody %q: %d %s", caps, w.Code, w.Body)
		}
	}
}

// A project's vault is its administrators' alone to change.
func TestVaultAdministratorsOnly(t *testing.T) {
	s := setup(t)
	repo, err := s.repoFile("sviatlana")
	if err != nil {
		t.Fatal(err)
	}
	fossil(t, "user", "new", "new@example.org", "x", "pw3", "-R", repo)
	fossil(t, "user", "capabilities", "new@example.org", "ghoy", "-R", repo)
	fossil(t, "user", "capabilities", "nobody", "", "-R", repo)
	fossil(t, "user", "capabilities", "anonymous", "", "-R", repo)
	s = New(s.cfg)
	add := func(name string) int {
		w := post(s, "/api/repo/uv/add", "new@example.org", `{"project":"sviatlana","name":"`+name+`","data":"AAAA"}`, true)
		return w.Code
	}
	if a, v := add("notes.bin"), add("Vault.kdbx"); a != 200 || v != 403 {
		t.Errorf("a developer: another file %d, the vault %d", a, v)
	}
	if w := post(s, "/api/vault/lock", "new@example.org", `{"project":"sviatlana"}`, true); w.Code != 403 {
		t.Errorf("a developer took the lock: %d", w.Code)
	}
}
