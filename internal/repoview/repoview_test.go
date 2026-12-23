package repoview

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/core"
)

func TestLocal(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	dir, err := core.InitGroup("base", t.TempDir()+"/base")
	if err != nil {
		t.Fatal(err)
	}
	call := func(what string, params map[string]string, body map[string]any) map[string]any {
		t.Helper()
		data, err := Do(Target{Dir: dir}, Call{Where: "local", What: what, Params: params, Body: body})
		if err != nil {
			t.Fatal(what, ": ", err)
		}
		out := map[string]any{}
		if err := json.Unmarshal(data, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if can := call("home", nil, nil)["can"].(map[string]any); can["tickets"] != true || can["wiki_edit"] != true {
		t.Fatal(can)
	}
	id := call("ticket/save", nil, map[string]any{"title": "disk full", "comment": "on web1"})["id"].(string)
	call("ticket/save", nil, map[string]any{"id": id, "status": "Closed", "comment": "done"})
	one, _ := json.Marshal(call("ticket", map[string]string{"id": id}, nil))
	if !strings.Contains(string(one), "Closed") || !strings.Contains(string(one), "done") {
		t.Error(string(one))
	}
	call("wiki/save", nil, map[string]any{"name": "Servers/web1", "text": "# web1\n", "base": ""})
	if page := call("page", map[string]string{"name": "Servers/web1"}, nil); page["text"] != "# web1\n" {
		t.Error(page)
	}
	call("forum/save", nil, map[string]any{"title": "Hello", "text": "first post", "reply": ""})
	// the person's file is left as it was
	if out, err := core.RunFossil(dir, "sql", "SELECT count(*) FROM repository.config WHERE name='remote_user_ok'"); err != nil || strings.TrimSpace(out) != "0" {
		t.Errorf("remote_user_ok was left set: %q %v", out, err)
	}
	threads := call("forum", nil, nil)["threads"].([]any)
	if len(threads) != 1 {
		t.Fatal(threads)
	}
	call("thread", map[string]string{"id": threads[0].(map[string]any)["id"].(string)}, nil)
	for _, what := range []string{"history", "files", "branches", "tags"} {
		call(what, nil, nil)
	}
	history := call("history", nil, nil)["entries"].([]any)
	for _, e := range history {
		if m := e.(map[string]any); m["type"] == "ci" {
			call("checkin", map[string]string{"id": m["id"].(string)}, nil)
			break
		}
	}
	files := call("files", nil, nil)["files"].([]any)
	if len(files) > 0 {
		name := files[0].(string)
		call("file", map[string]string{"name": name}, nil)
		if _, base, err := File(Target{Dir: dir}, "local", "trunk", name); err != nil || base == "" {
			t.Error(err)
		}
	}
	// only the listed requests, and a change needs its body
	for _, c := range []Call{{Where: "local", What: "users"}, {Where: "local", What: "wiki/save"}, {Where: "local", What: "chat"}, {Where: "elsewhere", What: "home"}} {
		if _, err := Do(Target{Dir: dir}, c); err == nil {
			t.Error("accepted", c.Where, c.What)
		}
	}
}
