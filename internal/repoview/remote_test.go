package repoview

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/sso"
)

type bearer struct{}

func (bearer) Name() string { return "test" }
func (bearer) Identity(r *http.Request) (*auth.Identity, error) {
	if r.Header.Get("Authorization") != "Bearer good-token" {
		return nil, nil
	}
	return &auth.Identity{Email: "boss@example.org"}, nil
}

// A real administration site on this machine, asked the way the desktop app asks.
func TestRemote(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	d := t.TempDir()
	repo := filepath.Join(d, "demo.fossil")
	for _, args := range [][]string{
		{"new", "--admin-user", "boss@example.org", repo},
		{"user", "capabilities", "nobody", "", "-R", repo},
		{"user", "capabilities", "anonymous", "", "-R", repo},
	} {
		if _, err := core.RunFossil(d, args...); err != nil {
			t.Fatal(err)
		}
	}
	emails := filepath.Join(d, "emails")
	os.Mkdir(emails, 0o755)
	os.WriteFile(filepath.Join(emails, "demo.txt"), []byte("boss@example.org\n"), 0o600)
	var site http.Handler
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { site.ServeHTTP(w, r) }))
	defer srv.Close()
	site = adminsrv.New(adminsrv.Config{ReposDir: d, EmailsDir: emails, Auth: bearer{}, ProjectURLs: []string{"*=" + srv.URL + "/*"},
		Discovery: adminsrv.Discovery{Name: "test", AdminURL: srv.URL}}).Handler()

	dir, err := core.InitGroup("copy", t.TempDir()+"/copy")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.SetRemote(dir, srv.URL+"/demo"); err != nil {
		t.Fatal(err)
	}
	if Info(Target{Dir: dir})["remote"] != srv.URL+"/demo" {
		t.Fatal(Info(Target{Dir: dir}))
	}
	ask := func(c Call) map[string]any {
		t.Helper()
		c.Where = "remote"
		data, err := Do(Target{Dir: dir}, c)
		if err != nil {
			t.Fatal(c.What, ": ", err)
		}
		out := map[string]any{}
		_ = json.Unmarshal(data, &out)
		return out
	}
	// no sign-in yet: the answer says where to sign in, and nothing is sent
	if out := ask(Call{What: "home"}); !strings.HasPrefix(out["signin"].(string), srv.URL) {
		t.Fatal(out)
	}
	host, _ := url.Parse(srv.URL)
	if err := core.SSOStore().Put(host.Host, sso.Entry{AccessToken: "good-token", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if out := ask(Call{What: "home"}); out["can"].(map[string]any)["chat"] != true {
		t.Fatal(out)
	}
	// one unversioned file at a time, to the server and back, under its own name or another
	do := func(where, what string, body map[string]any) string {
		t.Helper()
		data, err := Do(Target{Dir: dir}, Call{Where: where, What: what, Body: body})
		if err != nil {
			t.Fatal(where, " ", what, ": ", err)
		}
		return string(data)
	}
	do("local", "uv/add", map[string]any{"name": "a.txt", "data": "aGVsbG8="})
	if got := do("remote", "uv", nil); strings.Contains(got, "a.txt") {
		t.Fatal("sent without being asked: ", got)
	}
	do("remote", "uv/copy", map[string]any{"name": "a.txt"})
	do("local", "uv/copy", map[string]any{"name": "a.txt", "as": "a-server.txt"})
	for _, where := range []string{"local", "remote"} {
		if got := do(where, "uv", nil); !strings.Contains(got, `"a.txt"`) || !strings.Contains(got, `"hash":"`) {
			t.Fatal(where, ": ", got)
		}
	}
	if got := do("local", "uv", nil); !strings.Contains(got, `"a-server.txt"`) {
		t.Fatal(got)
	}
	ask(Call{What: "chat/send", Body: map[string]any{"text": "hello from the desktop"}})
	got, _ := json.Marshal(ask(Call{What: "chat"}))
	if !strings.Contains(string(got), "hello from the desktop") {
		t.Fatal(string(got))
	}
	ask(Call{What: "wiki/save", Body: map[string]any{"name": "Note", "text": "remote text", "base": ""}})
	if ask(Call{What: "page", Params: map[string]string{"name": "Note"}})["text"] != "remote text" {
		t.Fatal("page")
	}
	// the server's refusal is passed on in its own words
	if _, err := Do(Target{Dir: dir}, Call{Where: "remote", What: "wiki/save", Body: map[string]any{"name": "Note", "text": "x", "base": ""}}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatal(err)
	}
}
