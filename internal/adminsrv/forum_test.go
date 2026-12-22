package adminsrv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
