package server

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHubConfigFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "hub.json")
	write := func(s string) {
		if err := os.WriteFile(file, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var name, public string
	var fresh bool
	extra := func(fs *flag.FlagSet) {
		fs.StringVar(&name, "host-name", "", "")
		fs.StringVar(&public, "public-url", "", "")
		fs.BoolVar(&fresh, "new-projects", false, "")
	}
	write(`{"repos": ` + quote(dir) + `, "hub": {"public_url": "https://file.example", "new_projects": true, "host": {"name": "Voisins"}}}`)
	// found by itself, without a sign-in section: the command line's way of signing in stays
	var out bytes.Buffer
	cfg, _, err := adminFlags("t", []string{"--public-url", "https://flag.example"}, &out, extra, file)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ReposDir != dir || name != "Voisins" || !fresh || public != "https://flag.example" {
		t.Error("read", cfg.ReposDir, name, fresh, public)
	}
	if !strings.Contains(out.String(), "reading "+file) {
		t.Error("says nothing:", out.String())
	}
	// named, it must say how people sign in, as before
	if _, _, err := adminFlags("t", []string{"--config", file}, &out, extra); err == nil {
		t.Error("a named file without auth was accepted")
	}
	// a program without the hub's flags ignores its part
	if _, _, err := adminFlags("t", nil, &out, nil, file); err != nil {
		t.Error(err)
	}
	write(`{"repos": ` + quote(dir) + `, "hub": {"publik_url": "x"}}`)
	if _, _, err := adminFlags("t", nil, &out, extra, file); err == nil {
		t.Error("a misspelt key was accepted")
	}
	if _, _, err := adminFlags("t", []string{"--repos", dir}, &out, extra, filepath.Join(dir, "none.json")); err != nil {
		t.Error(err)
	}
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

func TestConsoleConfigFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "console.json")
	if err := os.WriteFile(file, []byte(`{"repos": "/r", "listen": "127.0.0.1:1", "project_urls": ["a=https://a.example", "b=https://b.example"], "max_file_mb": 9}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := flag.NewFlagSet("t", flag.ContinueOnError)
	repos, listen, size := f.String("repos", "", ""), f.String("listen", "", ""), f.Int64("max-file-mb", 5, "")
	var urls multiFlag
	f.Var(&urls, "project-url", "")
	if err := f.Parse([]string{"--listen", "127.0.0.1:2"}); err != nil {
		t.Fatal(err)
	}
	if err := consoleFile(f, file, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if *repos != "/r" || *listen != "127.0.0.1:2" || *size != 9 || len(urls) != 2 {
		t.Error("read", *repos, *listen, *size, urls)
	}
}
