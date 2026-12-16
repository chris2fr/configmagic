package adminsrv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func fossil(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("fossil", args...).CombinedOutput(); err != nil {
		t.Fatalf("fossil %v: %v %s", args, err, out)
	}
}

func setup(t *testing.T) *Server {
	t.Helper()
	d := t.TempDir()
	repo := filepath.Join(d, "sviatlana.fossil")
	fossil(t, "new", "--admin-user", "t", repo)
	fossil(t, "user", "new", "boss@example.org", "x", "pw1", "-R", repo)
	fossil(t, "user", "capabilities", "boss@example.org", "as", "-R", repo)
	fossil(t, "user", "new", "reader@example.org", "x", "pw2", "-R", repo)
	fossil(t, "user", "capabilities", "reader@example.org", "o", "-R", repo)
	fossil(t, "new", "--admin-user", "t", filepath.Join(d, "other.fossil")+"x")
	os.Rename(filepath.Join(d, "other.fossil")+"x", filepath.Join(d, "other.fossil"))
	em := filepath.Join(d, "emails")
	os.Mkdir(em, 0o755)
	os.WriteFile(filepath.Join(em, "sviatlana.txt"), []byte("# c\nBoss@Example.org\nnew@example.org\n"), 0o600)
	os.WriteFile(filepath.Join(d, "admins.txt"), []byte("root@example.org\n"), 0o600)
	return New(Config{ReposDir: d, EmailsDir: em, AdminsFile: filepath.Join(d, "admins.txt")})
}

func get(s *Server, path, email string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if email != "" {
		r.Header.Set("X-Forwarded-Email", email)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func TestAuthorization(t *testing.T) {
	s := setup(t)
	cases := []struct {
		email, path string
		want        int
	}{
		{"", "/api/whoami", 401},
		{"root@example.org", "/api/users?project=sviatlana", 200},
		{"root@example.org", "/api/users?project=other", 200},
		{"BOSS@example.org", "/api/users?project=sviatlana", 200},
		{"boss@example.org", "/api/users?project=other", 403},
		{"reader@example.org", "/api/users?project=sviatlana", 403},
		{"stranger@example.org", "/api/emails?project=sviatlana", 403},
		{"root@example.org", "/api/users?project=../etc", 404},
		{"root@example.org", "/api/users?project=nope", 404},
	}
	for _, c := range cases {
		if w := get(s, c.path, c.email); w.Code != c.want {
			t.Errorf("%s %s: %d want %d", c.email, c.path, w.Code, c.want)
		}
	}
}

func TestListsAndNoSecrets(t *testing.T) {
	s := setup(t)
	w := get(s, "/api/whoami", "boss@example.org")
	var who struct {
		Global   bool
		Projects []string
	}
	json.Unmarshal(w.Body.Bytes(), &who)
	if who.Global || len(who.Projects) != 1 || who.Projects[0] != "sviatlana" {
		t.Fatalf("whoami %s", w.Body)
	}
	w = get(s, "/api/users?project=sviatlana", "boss@example.org")
	if strings.Contains(w.Body.String(), "pw1") || strings.Contains(strings.ToLower(w.Body.String()), "\"pw\"") {
		t.Fatalf("leak: %s", w.Body)
	}
	if !strings.Contains(w.Body.String(), "reader@example.org") {
		t.Fatalf("missing user: %s", w.Body)
	}
	w = get(s, "/api/emails?project=sviatlana", "boss@example.org")
	var e struct {
		Emails []struct {
			Email      string
			HasAccount bool `json:"has_account"`
		}
	}
	json.Unmarshal(w.Body.Bytes(), &e)
	if len(e.Emails) != 2 || !e.Emails[0].HasAccount || e.Emails[1].HasAccount {
		t.Fatalf("emails %s", w.Body)
	}
	if get(s, "/", "boss@example.org").Code != http.StatusOK {
		t.Fatal("page")
	}
}
