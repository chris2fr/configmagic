package adminsrv

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chris2fr/configmagic/internal/core"
)

// A project seen through a Hub has the Hub's menu over Fossil's; the Hub's own project has the
// Hub's menu alone on top; a plain Fossil has neither.
func TestSkinMenus(t *testing.T) {
	bin, err := core.FossilPath()
	if err != nil {
		t.Skip("no fossil")
	}
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	repo := filepath.Join(dir, "p.fossil")
	if _, err := core.RunFossil(dir, "new", "--admin-user", "u", repo); err != nil {
		t.Fatal(err)
	}
	// or Fossil may stay behind after a request, still writing when the folder is removed
	if _, err := core.RunFossil(dir, "set", "backoffice-disable", "1", "-R", repo); err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("../../skins/configmagic-multilingual/header.txt")
	if err != nil {
		t.Fatal(err)
	}
	sql := "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('header','" + strings.ReplaceAll(string(header), "'", "''") + "',now())"
	if _, err := core.RunFossil(dir, "sql", "-R", repo, sql); err != nil {
		t.Fatal(err)
	}
	if _, err := core.RunFossil(dir, "sql", "-R", repo, "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('project-description','What <it> is for',now())"); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "p.cgi")
	if err := os.WriteFile(script, []byte("repository: "+repo+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	page := func(at string, extra ...string) string {
		cmd := exec.Command(bin, "cgi", script)
		cmd.Env = append([]string{"HOME=" + dir, "SCRIPT_NAME=" + at, "PATH_INFO=/wiki", "QUERY_STRING=name=fr/Index", "REQUEST_METHOD=GET", "HTTP_COOKIE=lang=fr",
			"GATEWAY_INTERFACE=CGI/1.1", "SERVER_PROTOCOL=HTTP/1.1", "HTTP_HOST=hub.example", "REMOTE_ADDR=127.0.0.1"}, extra...)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	on := page("/f/p")
	// the beta console's link comes as a cookie from the Hub, and leaves the trail alone
	if with := page("/f/p", "HTTP_COOKIE=lang=fr; cm_shows_console=1"); !strings.Contains(with, "<a href='/p/p'>Projet p</a>") || !strings.Contains(with, "class='cm-hubrow'") || !strings.Contains(with, "cm-console") {
		t.Error("with the console switched on, the project's bar is lost")
	}
	for _, want := range []string{"class='cm-hubrow'", "href='configmagic://hub.example/f/p/'", "href='/p/p/wiki?name=fr%2FIndex'"} {
		if !strings.Contains(on, want) {
			t.Errorf("on a Hub: lacks %q", want)
		}
	}
	if strings.Contains(on, "cm-hubmark' hidden") || strings.Contains(on, "thmainError") {
		t.Error("on a Hub: a project's page is taken for the Hub's own, or TH1 failed")
	}
	// the trail: the Hub, the project in the app, these pages; and what the project is for
	for _, want := range []string{"<a class='cm-brand' href='/hub/'>", "<a href='/p/p'>Projet p</a>", "<a href='/f/p/' aria-current='location'>Fossil UI</a>", "<details class='cm-about'>", "What &lt;it&gt; is for"} {
		if !strings.Contains(on, want) {
			t.Errorf("on a Hub: lacks %q", want)
		}
	}
	if p := page("/p"); strings.Contains(p, "class='cm-trail'") || !strings.Contains(p, "<a class='cm-brand' href='https://www.configmagic.com/'>") {
		t.Error("a plain Fossil has the Hub's trail")
	}
	if p := page("/hub/fossil", "CM_HUB=1", "CM_PROJECTS=public alpha"); !strings.Contains(p, "cm-hubmark' hidden") || strings.Contains(p, "class='cm-hubrow'") {
		t.Error("the Hub's own project")
	}
	// the Hub's own project has Fossil's menu alone; the Hub's links are at the foot of the page
	own := page("/hub/fossil", "CM_HUB=1", "CM_PROJECTS=public alpha")
	if !strings.Contains(own, "cm-fossilmenu") || strings.Contains(own, "cm-hubsub' aria-label=") || strings.Contains(own, "href='/hub/'>Hub</a><a href='/p/'>") {
		t.Error("the Hub's own pages: a Hub menu on top, or no Fossil menu")
	}
	if p := page("/p"); strings.Contains(p, "cm-hubmark' hidden") || strings.Contains(p, "class='cm-hubrow'") {
		t.Error("a plain Fossil shows the Hub's menu")
	}
}
