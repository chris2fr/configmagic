package adminsrv

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/auth"
)

// A project's key opens its MCP server, which only reads; nothing else opens it.
func TestMCP(t *testing.T) {
	s := setup(t)
	store := &auth.TokenStore{Path: filepath.Join(t.TempDir(), "tokens.json")}
	s.cfg.Auth = auth.Chain{auth.TrustEveryone("X-Forwarded-Email"), &auth.Tokens{Store: store}}
	s.hub = true
	w := post(s, "/api/keys/new", "root@example.org", `{"project":"sviatlana","hours":1}`, true)
	var made struct{ Key string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &made) != nil || made.Key == "" {
		t.Fatal(w.Code, w.Body)
	}
	repo, _ := s.repoFile("sviatlana")
	fossil(t, "ticket", "add", "title", "A broken lamp", "comment", "in the hall", "-R", repo, "--user", "boss@example.org")
	call := func(name, key, body string, more ...string) (int, string) {
		r := httptest.NewRequest("POST", "/p/"+name+"/mcp", strings.NewReader(body))
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		if len(more) > 0 {
			r.Header.Set("Origin", more[0])
		}
		w := httptest.NewRecorder()
		s.serveMCP(w, r, name)
		return w.Code, w.Body.String()
	}
	const list = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	if c, out := call("sviatlana", made.Key, list); c != 200 || !strings.Contains(out, "list_tickets") || !strings.Contains(out, `"readOnlyHint":true`) {
		t.Fatal(c, out)
	}
	if c, out := call("sviatlana", made.Key, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_tickets","arguments":{}}}`); c != 200 || !strings.Contains(out, "A broken lamp") {
		t.Fatal(c, out)
	}
	if c, out := call("sviatlana", made.Key, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_wiki_page","arguments":{"name":"nowhere"}}}`); c != 200 || !strings.Contains(out, `"isError":true`) {
		t.Fatal(c, out)
	}
	if c, _ := call("sviatlana", made.Key, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); c != http.StatusAccepted {
		t.Fatal(c)
	}
	routed := httptest.NewRecorder()
	s.appOrAdmin(nil, nil)(routed, httptest.NewRequest("POST", "/p/sviatlana/mcp", strings.NewReader(list)))
	if routed.Code != http.StatusUnauthorized {
		t.Error("the address", routed.Code, routed.Body)
	}
	for why, got := range map[string]func() (int, string){
		"no key":           func() (int, string) { return call("sviatlana", "", list) },
		"an unknown key":   func() (int, string) { return call("sviatlana", auth.KeyPrefix+"nothing", list) },
		"another project":  func() (int, string) { return call("other", made.Key, list) },
		"another web page": func() (int, string) { return call("sviatlana", made.Key, list, "https://elsewhere.example") },
	} {
		if c, out := got(); c != 401 && c != 403 {
			t.Error(why, c, out)
		}
	}
}
