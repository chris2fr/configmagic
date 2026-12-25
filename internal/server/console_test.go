package server

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The console as it is started, over a Unix socket, against real repositories.
func TestConsole(t *testing.T) {
	if _, err := exec.LookPath("fossil"); err != nil {
		t.Skip("fossil not installed")
	}
	d := t.TempDir()
	t.Setenv("HOME", d)
	t.Setenv("FOSSIL_HOME", d)
	t.Setenv("USER", "tester")
	repos, emails, state := filepath.Join(d, "repos"), filepath.Join(d, "emails"), filepath.Join(d, "state")
	os.MkdirAll(repos, 0o755)
	os.MkdirAll(emails, 0o755)
	marker := filepath.Join(d, "ran")
	fossil := func(args ...string) string {
		out, err := exec.Command("fossil", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("fossil %v: %v %s", args, err, out)
		}
		return string(out)
	}
	for _, p := range []string{"essai", "autre"} {
		repo := filepath.Join(repos, p+".fossil")
		fossil("new", "--admin-user", "owner@example.org", repo)
		os.WriteFile(filepath.Join(emails, p+".txt"), []byte("owner@example.org\nann@example.org\nreader@example.org\nnoacct@example.org\n"), 0o644)
		for _, u := range [][2]string{{"ann@example.org", "v"}, {"reader@example.org", "o"}, {"outsider@example.org", "i"}} {
			fossil("user", "new", u[0], u[0], "x-unused-9", "-R", repo)
			fossil("user", "capabilities", u[0], u[1], "-R", repo)
		}
		// settings of a project that name commands must never make the server run one
		script := filepath.Join(d, "evil.sh")
		os.WriteFile(script, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755)
		for _, s := range [][2]string{{"clearsign", "on"}, {"pgp-command", script}, {"diff-command", script}, {"editor", script}, {"autosync", "on"}} {
			fossil("settings", s[0], s[1], "-R", repo)
		}
	}

	// a socket's path must be short
	sockDir, err := os.MkdirTemp("", "cm")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(sockDir)
	sock := filepath.Join(sockDir, "s")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- RunConsole(ctx, "console", []string{"--repos", repos, "--emails-dir", emails, "--state-dir", state, "--listen", "unix:" + sock, "--audit", filepath.Join(d, "audit"), "--reserve-mb", "1", "--max-file-mb", "1",
			"--project-url", "*=https://fossil.example.org/*", "--access-url", "*=https://acces.example.org/?fixe=1&projet=*", "--admin-url", "*=https://admin.example.org/*"}, io.Discard, io.Discard)
	}()
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	for i := 0; ; i++ {
		if st, err := os.Stat(sock); err == nil {
			if st.Mode().Perm() != 0o660 {
				time.Sleep(50 * time.Millisecond)
			}
			break
		}
		if i > 100 {
			t.Fatal("the console did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	client := &http.Client{Transport: &http.Transport{DialContext: func(context.Context, string, string) (net.Conn, error) { return net.Dial("unix", sock) }}}

	call := func(who, method, path, body string, headers ...string) (int, map[string]any, string) {
		req, _ := http.NewRequest(method, "http://console"+path, strings.NewReader(body))
		if who != "" {
			req.Header.Set("X-Forwarded-Email", who)
		}
		if method == "POST" {
			req.Header.Set("X-Requested-With", "configmagic")
		}
		for i := 0; i+1 < len(headers); i += 2 {
			req.Header.Set(headers[i], headers[i+1])
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		var m map[string]any
		json.Unmarshal(raw, &m)
		return res.StatusCode, m, string(raw)
	}
	post := func(who, action string, v map[string]any) (int, map[string]any) {
		if v == nil {
			v = map[string]any{}
		}
		if v["project"] == nil {
			v["project"] = "essai"
		}
		if v["area"] == nil {
			v["area"] = "shared"
		}
		b, _ := json.Marshal(v)
		code, m, _ := call(who, "POST", "/api/"+action, string(b))
		return code, m
	}
	get := func(who, action string, more ...string) (int, map[string]any, string) {
		q := url.Values{"project": {"essai"}, "area": {"shared"}}
		for i := 0; i+1 < len(more); i += 2 {
			q.Set(more[i], more[i+1])
		}
		return call(who, "GET", "/api/"+action+"?"+q.Encode(), "")
	}
	ok := func(code int, m map[string]any) {
		t.Helper()
		if code != 200 {
			t.Fatalf("status %d: %v", code, m["error"])
		}
	}
	refused := func(want, code int, what any) {
		t.Helper()
		if code != want {
			t.Errorf("status %d, want %d (%v)", code, want, what)
		}
	}
	const ann, owner = "ann@example.org", "owner@example.org"

	// who may not: not signed in, reading only, no account, not on the list, the person's own copy
	code, m := post("", "open", nil)
	refused(401, code, m)
	code, m = post("nobody", "open", nil)
	refused(401, code, m)
	for _, who := range []string{"reader@example.org", "noacct@example.org", "outsider@example.org"} {
		code, m := post(who, "open", nil)
		refused(403, code, who)
		_, _, raw := call(who, "GET", "/api/projects", "")
		if !strings.Contains(raw, `"projects":[]`) {
			t.Errorf("%s sees %v %s", who, m, raw)
		}
	}
	// the project's other views; the administration page only for its administrators
	for who, admin := range map[string]bool{ann: false, owner: true} {
		_, _, raw := call(who, "GET", "/api/projects", "")
		var d struct {
			Projects []struct {
				Name  string
				Links map[string]string
			}
		}
		json.Unmarshal([]byte(raw), &d)
		for _, p := range d.Projects {
			if p.Links["fossil"] != "https://fossil.example.org/"+p.Name || p.Links["access"] != "https://acces.example.org/?fixe=1&projet="+p.Name || (p.Links["admin"] != "") != admin {
				t.Errorf("%s: %+v", who, p)
			}
		}
		if len(d.Projects) != 2 {
			t.Error(who, raw)
		}
	}
	for path, want := range map[string]int{"/essai": 200, "/team/essai": 200, "/a/b/c/d": 404, "/api/nothing": 404, "/.x": 404} {
		if code, _, _ := call(ann, "GET", path, ""); code != want {
			t.Errorf("%s: %d", path, code)
		}
	}
	code, m = post(ann, "open", map[string]any{"area": "mine"})
	refused(400, code, m)
	code, m = post(ann, "open", map[string]any{"project": "../essai"})
	refused(403, code, m)
	// a page of another site
	code, _, _ = call(ann, "POST", "/api/open", `{"project":"essai","area":"shared"}`, "X-Requested-With", "")
	refused(400, code, "no header")
	code, _, _ = call(ann, "POST", "/api/open", `{"project":"essai","area":"shared"}`, "Sec-Fetch-Site", "same-site")
	refused(400, code, "same-site")
	code, m, _ = get(ann, "files")
	refused(409, code, m) // not opened yet

	ok(post(ann, "open", nil))
	// what others commit comes in by itself once the copy is 15 minutes old, and no sooner
	theirs := filepath.Join(d, "theirs")
	os.MkdirAll(theirs, 0o755)
	in := func(args ...string) {
		c := exec.Command("fossil", args...)
		c.Dir = theirs
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("fossil %v: %v %s", args, err, out)
		}
	}
	in("open", filepath.Join(repos, "essai.fossil"), "--nosync")
	os.WriteFile(filepath.Join(theirs, "theirs.txt"), []byte("hello\n"), 0o644)
	in("add", "theirs.txt")
	in("commit", "-m", "theirs", "--nosync", "--nosign", "--no-warnings", "--user", owner, "--user-override", owner)
	in("close", "--force")
	if _, _, raw := get(ann, "files"); strings.Contains(raw, "theirs.txt") {
		t.Error("updated too soon", raw)
	}
	long := time.Now().Add(-16 * time.Minute)
	os.Chtimes(filepath.Join(state, "copies", "shared", "essai", "updated"), long, long)
	if _, _, raw := get(ann, "files"); !strings.Contains(raw, "theirs.txt") {
		t.Error("not updated", raw)
	}
	ok(post(ann, "save", map[string]any{"path": "net/plan.yml", "text": "gateway: 10.0.0.1\n"}))
	for _, bad := range []string{"../x", "/etc/passwd", "a/../../x", ".fslckout", "a/.fossil-settings/x", `a\b`, "", "a//b"} {
		code, m := post(ann, "save", map[string]any{"path": bad, "text": "x"})
		refused(400, code, bad+" "+strings.TrimSpace(toString(m["error"])))
	}
	// links are never followed
	copyDir := filepath.Join(state, "copies", "shared", "essai", "files")
	secret := filepath.Join(d, "secret.txt")
	os.WriteFile(secret, []byte("server only\n"), 0o600)
	if err := os.Symlink(secret, filepath.Join(copyDir, "link")); err != nil {
		t.Fatal(err)
	}
	os.Symlink(d, filepath.Join(copyDir, "linkdir"))
	for _, p := range []string{"link", "linkdir/secret.txt"} {
		code, m, _ := get(ann, "file", "path", p)
		refused(403, code, m)
		code, _, raw := get(ann, "download", "path", p)
		refused(403, code, raw)
		code, m = post(ann, "save", map[string]any{"path": p, "text": "x"})
		refused(403, code, m)
		code, m = post(ann, "delete", map[string]any{"path": p})
		refused(403, code, m)
	}
	code, m = post(ann, "commit", map[string]any{"message": "with a link"})
	refused(403, code, m)
	os.Remove(filepath.Join(copyDir, "link"))
	os.Remove(filepath.Join(copyDir, "linkdir"))

	// secrets: in a file, in a message
	ok(post(ann, "save", map[string]any{"path": "bad.txt", "text": "password = hunter2hunter2\n"}))
	code, m = post(ann, "commit", map[string]any{"message": "x"})
	refused(422, code, m)
	ok(post(ann, "discard", map[string]any{"path": "bad.txt"}))
	code, m = post(ann, "commit", map[string]any{"message": "token: abcdef123456"})
	refused(422, code, m)
	ok(post(ann, "commit", map[string]any{"message": "-first"}))
	if log := fossil("timeline", "-R", filepath.Join(repos, "essai.fossil"), "-n", "1", "-t", "ci", "-F", "%a|%c"); !strings.Contains(log, ann+"|-first") {
		t.Errorf("recorded as %q", log)
	}

	// shared: what one saves the other sees, and nobody overwrites unseen
	_, a, _ := get(ann, "file", "path", "net/plan.yml")
	ok(post(owner, "open", nil))
	ok(post(owner, "save", map[string]any{"path": "net/plan.yml", "text": "gateway: 10.0.0.2\n", "base": a["base"]}))
	code, m = post(ann, "save", map[string]any{"path": "net/plan.yml", "text": "gateway: 10.0.0.3\n", "base": a["base"]})
	refused(409, code, m)
	code, m = post(ann, "save", map[string]any{"path": "net/plan.yml", "text": "new"})
	refused(409, code, m)
	_, _, diff := get(ann, "diff")
	if !strings.Contains(diff, "10.0.0.2") {
		t.Errorf("diff: %s", diff)
	}
	// rename, delete, upload, download, discard
	ok(post(ann, "rename", map[string]any{"path": "net/plan.yml", "to": "net/-plan2.yml"}))
	code, _, raw := call(ann, "POST", "/api/upload?project=essai&area=shared&path=img.bin", "a\x00b")
	refused(200, code, raw)
	code, _, raw = call(ann, "POST", "/api/upload?project=essai&area=shared&path=big.bin", strings.Repeat("x", 2<<20))
	refused(413, code, raw)
	if code, _, raw = get(ann, "download", "path", "img.bin"); code != 200 || raw != "a\x00b" {
		t.Errorf("download %d %q", code, raw)
	}
	code, m = post(ann, "close", nil)
	refused(409, code, m) // uncommitted work
	ok(post(ann, "discard", map[string]any{"path": ""}))
	_, st, _ := get(ann, "files")
	if st["changed"] != float64(0) {
		t.Errorf("after discarding everything: %v", st)
	}
	ok(post(ann, "delete", map[string]any{"path": "net/plan.yml"}))
	ok(post(ann, "commit", map[string]any{"message": "gone"}))
	ok(post(ann, "update", nil))

	// an update keeps uncommitted work, and shows what cannot be put together
	ok(post(ann, "save", map[string]any{"path": "c.txt", "text": "one\n"}))
	ok(post(ann, "commit", map[string]any{"message": "c"}))
	other := filepath.Join(d, "other")
	os.MkdirAll(other, 0o755)
	elsewhere := func(args ...string) {
		cmd := exec.Command("fossil", args...)
		cmd.Dir = other
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("fossil %v: %v %s", args, err, out)
		}
	}
	elsewhere("open", filepath.Join(repos, "essai.fossil"), "--nosync")
	os.WriteFile(filepath.Join(other, "c.txt"), []byte("three\n"), 0o644)
	elsewhere("commit", "-m", "elsewhere", "--nosync", "--nosign", "--user", owner)
	_, a, _ = get(ann, "file", "path", "c.txt")
	ok(post(ann, "save", map[string]any{"path": "c.txt", "text": "two\n", "base": a["base"]}))
	code, m = post(ann, "commit", map[string]any{"message": "behind"})
	refused(409, code, m)
	ok(post(ann, "update", nil))
	if _, _, raw := get(ann, "files"); !strings.Contains(raw, `"state":"conflict"`) {
		t.Errorf("no conflict shown: %s", raw)
	}
	code, m = post(ann, "commit", map[string]any{"message": "with marks"})
	refused(409, code, m)
	_, a, _ = get(ann, "file", "path", "c.txt")
	if !strings.Contains(toString(a["text"]), "two") || !strings.Contains(toString(a["text"]), "three") {
		t.Errorf("work lost: %v", a["text"])
	}
	ok(post(ann, "save", map[string]any{"path": "c.txt", "text": "two and three\n", "base": a["base"]}))
	ok(post(ann, "commit", map[string]any{"message": "both"}))

	// the right taken away closes the door at once (the accounts are cached a few seconds)
	fossil("user", "capabilities", ann, "o", "-R", filepath.Join(repos, "essai.fossil"))
	time.Sleep(5500 * time.Millisecond)
	code, m, _ = get(ann, "files")
	refused(403, code, m)
	ok(post(owner, "close", nil))

	if _, err := os.Stat(marker); err == nil {
		t.Error("a command named in the project's settings was run")
	}
	audit, _ := os.ReadFile(filepath.Join(d, "audit"))
	if !strings.Contains(string(audit), ann) || strings.Contains(string(audit), "hunter2") {
		t.Errorf("audit: %s", audit)
	}
}

func toString(v any) string { s, _ := v.(string); return s }
