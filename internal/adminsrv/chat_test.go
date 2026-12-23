package adminsrv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
)

func TestChat(t *testing.T) {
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
	send := func(text string) (int, map[string]any) {
		b, _ := json.Marshal(map[string]string{"project": "sviatlana", "text": text})
		return call("POST", "/api/repo/chat/send", string(b))
	}
	rights("Cjo")
	if code, out := call("GET", "/api/repo/chat?project=sviatlana", ""); code != http.StatusOK || len(out["messages"].([]any)) != 0 {
		t.Fatal("empty chat", code, out)
	}
	for _, text := range []string{"Bonjour & *bienvenue*", "it's “done”\nsecond line"} {
		if code, out := send(text); code != http.StatusOK {
			t.Fatal(code, out)
		}
	}
	_, out := call("GET", "/api/repo/chat?project=sviatlana", "")
	got := out["messages"].([]any)
	if len(got) != 2 || got[0].(map[string]any)["text"] != "Bonjour & *bienvenue*" || got[1].(map[string]any)["text"] != "it's “done”\nsecond line" || got[0].(map[string]any)["user"] != "boss@example.org" {
		t.Fatal(out)
	}
	for _, bad := range []string{"", "password: hunter22secret"} {
		if code, _ := send(bad); code == http.StatusOK {
			t.Error("accepted", bad)
		}
	}
	// an administrator of the project has the chat too
	rights("a")
	if code, out := send("admin here"); code != http.StatusOK {
		t.Error("an administrator", code, out)
	}
	// without the chat right: neither read nor write
	rights("jo")
	if code, _ := call("GET", "/api/repo/chat?project=sviatlana", ""); code != http.StatusForbidden {
		t.Error("read without C", code)
	}
	if code, _ := send("x"); code != http.StatusForbidden {
		t.Error("sent without C", code)
	}
}
