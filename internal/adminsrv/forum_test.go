package adminsrv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
)

func TestForumPost(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = auth.TrustEveryone("X-Forwarded-Email")
	repo, _ := s.repoFile("sviatlana")
	rights := func(caps string) {
		fossil(t, "user", "capabilities", "boss@example.org", caps, "-R", repo)
		s.invalidate("sviatlana")
	}
	h := s.Handler()
	call := func(method, path, body string) (int, map[string]any) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-Forwarded-Email", "boss@example.org")
		r.Header.Set("X-Requested-With", "configmagic")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		out := map[string]any{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	save := func(body string) (int, map[string]any) {
		return call("POST", "/api/repo/forum/save", `{"project":"sviatlana",`+body+`}`)
	}
	rights("234jo")
	if code, out := save(`"title":"Bonjour","text":"Premier *message* & suite"`); code != http.StatusOK || out["pending"] != false {
		t.Fatal(code, out)
	}
	_, out := call("GET", "/api/repo/forum?project=sviatlana", "")
	threads := out["threads"].([]any)
	if len(threads) != 1 || threads[0].(map[string]any)["title"] != "Bonjour" {
		t.Fatal(out)
	}
	read := func() []any {
		_, out := call("GET", "/api/repo/thread?project=sviatlana&id="+threads[0].(map[string]any)["id"].(string), "")
		return out["posts"].([]any)
	}
	first := read()[0].(map[string]any)
	// the thread goes by the opening post's hash, so that /forumpost/<id> opens it in Fossil
	if threads[0].(map[string]any)["id"] != first["id"] {
		t.Error("the thread's id is not its opening post's", threads[0], first["id"])
	}
	if first["text"] != "Premier *message* & suite" || first["user"] != "boss@example.org" {
		t.Fatal(first)
	}
	if code, out := save(`"reply":"` + first["id"].(string) + `","text":"Réponse"`); code != http.StatusOK || len(read()) != 2 {
		t.Fatal(code, out)
	}
	for _, bad := range []string{`"text":"no title"`, `"title":"t","text":""`, `"reply":"abc","text":"x"`, `"title":"t","text":"password: hunter22secret"`} {
		if code, _ := save(bad); code == http.StatusOK {
			t.Error("accepted", bad)
		}
	}
	// without the right to skip moderation, the post waits
	rights("23jo")
	if code, out := save(`"title":"Attente","text":"à voir"`); code != http.StatusOK || out["pending"] != true {
		t.Error("moderation", code, out)
	}
	rights("2jo")
	if code, _ := save(`"title":"Non","text":"x"`); code != http.StatusForbidden {
		t.Error("a reader posted", code)
	}
}

func TestForumAct(t *testing.T) {
	s := setup(t)
	s.cfg.Auth = auth.TrustEveryone("X-Forwarded-Email")
	repo, _ := s.repoFile("sviatlana")
	fossil(t, "user", "capabilities", "reader@example.org", "234jo", "-R", repo)
	os.WriteFile(filepath.Join(s.cfg.EmailsDir, "sviatlana.txt"), []byte("boss@example.org\nreader@example.org\n"), 0o600)
	h := s.Handler()
	call := func(who, method, path, body string) (int, map[string]any) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("X-Forwarded-Email", who+"@example.org")
		r.Header.Set("X-Requested-With", "configmagic")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		out := map[string]any{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	save := func(who, body string) (int, map[string]any) {
		return call(who, "POST", "/api/repo/forum/save", `{"project":"sviatlana",`+body+`}`)
	}
	act := func(who, post, action, more string) (int, map[string]any) {
		return call(who, "POST", "/api/repo/forum/act", `{"project":"sviatlana","post":"`+post+`","action":"`+action+`"`+more+`}`)
	}
	rights := func(who, caps string) {
		fossil(t, "user", "capabilities", who+"@example.org", caps, "-R", repo)
		s.invalidate("sviatlana")
	}
	thread := ""
	posts := func(who string) []map[string]any {
		_, out := call(who, "GET", "/api/repo/thread?project=sviatlana&id="+thread, "")
		var list []map[string]any
		all, _ := out["posts"].([]any)
		for _, p := range all {
			list = append(list, p.(map[string]any))
		}
		return list
	}
	can := func(p map[string]any, what string) bool { return p["can"].(map[string]any)[what] == true }
	id := func(p map[string]any) string { return p["id"].(string) }
	ok := func(code int, out map[string]any) {
		t.Helper()
		if code != http.StatusOK {
			t.Fatal(code, out)
		}
	}
	rights("boss", "234jo")
	rights("reader", "234jo")
	ok(save("boss", `"title":"Sujet","text":"Ouverture"`))
	_, out := call("boss", "GET", "/api/repo/forum?project=sviatlana", "")
	thread = out["threads"].([]any)[0].(map[string]any)["id"].(string)
	// the reply box of the apps is offered from the thread's own answer
	if _, t_ := call("boss", "GET", "/api/repo/thread?project=sviatlana&id="+thread, ""); t_["can"].(map[string]any)["forum_post"] != true {
		t.Error("no right to post said with the thread", t_["can"])
	}
	first := posts("boss")[0]
	if !can(first, "edit") || !can(first, "delete") || can(first, "approve") {
		t.Fatal("own post", first)
	}
	// someone else's post: no buttons, and the server refuses what Fossil's form would take
	other := posts("reader")[0]
	if can(other, "edit") || can(other, "delete") || !can(other, "reply") {
		t.Error("another's post", other)
	}
	for _, a := range []string{"edit", "delete", "approve", "reject"} {
		if code, _ := act("reader", id(other), a, `,"title":"x","text":"y"`); code != http.StatusForbidden {
			t.Error("another person may", a, code)
		}
	}
	ok(act("boss", id(first), "edit", `,"title":"Sujet revu","text":"Ouverture corrigée"`))
	first = posts("boss")[0]
	if len(posts("boss")) != 1 || first["text"] != "Ouverture corrigée" {
		t.Fatal("edit", posts("boss"))
	}
	// a reply that waits: seen by its author and by moderators only
	rights("reader", "23jo")
	ok(save("reader", `"reply":"`+id(first)+`","text":"en attente"`))
	rights("boss", "234jo")
	if n := len(posts("boss")); n != 1 {
		t.Error("a waiting post shown to someone else", n)
	}
	mine := posts("reader")
	if len(mine) != 2 || mine[1]["waiting"] != true || !can(mine[1], "reject") || can(mine[1], "approve") || can(mine[1], "reply") {
		t.Fatal("waiting, for its author", mine)
	}
	rights("boss", "2345jo")
	seen := posts("boss")
	if len(seen) != 2 || !can(seen[1], "approve") {
		t.Fatal("waiting, for a moderator", seen)
	}
	ok(act("boss", id(seen[1]), "approve", ""))
	if p := posts("boss"); len(p) != 2 || p[1]["waiting"] != false {
		t.Fatal("approve", p)
	}
	ok(save("reader", `"reply":"`+id(first)+`","text":"à refuser"`))
	ok(act("boss", id(posts("boss")[2]), "reject", ""))
	if p := posts("reader"); len(p) != 2 {
		t.Fatal("reject", p)
	}
	// delete a reply, then the opening post, by an administrator
	rights("boss", "a")
	ok(act("boss", id(posts("boss")[1]), "delete", ""))
	if p := posts("boss"); len(p) != 2 || p[1]["deleted"] != true {
		t.Fatal("delete reply", p)
	}
	ok(act("boss", id(posts("boss")[0]), "delete", ""))
	if p := posts("boss"); len(p) != 2 || p[0]["deleted"] != true {
		t.Fatal("delete opening", p)
	}
}

// The app offers a project's administration to those the server says administer it.
func TestAdminRightSaid(t *testing.T) {
	us := []User{{Login: "a@x.org", Caps: "a"}, {Login: "s@x.org", Caps: "s"}, {Login: "w@x.org", Caps: "ijok"}}
	for who, want := range map[string]bool{"a@x.org": true, "s@x.org": true, "w@x.org": false, "nobody": false} {
		b, _ := json.Marshal(rightsOf(us, who, false))
		if got := strings.Contains(string(b), `"admin":true`); got != want {
			t.Errorf("%s: %s", who, b)
		}
	}
}
