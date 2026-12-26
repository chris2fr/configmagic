package core

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestSelfUpdate(t *testing.T) {
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{"./ConfigMagic": "new app", "./configmagic": "new cli", "./../evil": "no"} {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	files := map[string][]byte{"ConfigMagic-linux-amd64.tar.gz": archive.Bytes(), "configmagic-darwin-arm64": []byte("new mac"),
		"ConfigMagic-windows-amd64-setup.exe": []byte("setup")}
	sums := ""
	for name, b := range files {
		sums += fmt.Sprintf("%x  %s\n", sha256.Sum256(b), name)
	}
	sums += fmt.Sprintf("%064d  configmagic-linux-arm64\n", 0)
	files["SHA256SUMS.txt"], files["configmagic-linux-arm64"] = []byte(sums), []byte("tampered")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/latest" {
			_, _ = w.Write([]byte(`{"tag_name":"v9.0.0"}`))
			return
		}
		b, ok := files[filepath.Base(r.URL.Path)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}))
	defer srv.Close()
	oldLatest, oldFiles := latestReleaseURL, releaseFilesURL
	latestReleaseURL, releaseFilesURL = srv.URL+"/latest", srv.URL+"/"
	defer func() { latestReleaseURL, releaseFilesURL = oldLatest, oldFiles }()
	t.Setenv("CONFIGMAGIC_HOME", t.TempDir())

	program := func(name string) string {
		p := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(p, []byte("old"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	read := func(p string) string { b, _ := os.ReadFile(p); return string(b) }
	only := func(dir string, n int) {
		if l, _ := os.ReadDir(dir); len(l) != n {
			t.Errorf("%s holds %d files, wanted %d", dir, len(l), n)
		}
	}

	app := program("ConfigMagic")
	cli := filepath.Join(filepath.Dir(app), "configmagic")
	_ = os.WriteFile(cli, []byte("old"), 0o755)
	if u, err := selfUpdate("v0.4.7", true, app, "linux", "amd64"); err != nil || !u.Restart || read(app) != "new app" || read(cli) != "new cli" {
		t.Fatalf("linux app: %+v %v %q %q", u, err, read(app), read(cli))
	}
	only(filepath.Dir(app), 2)

	mac := program("configmagic")
	if u, err := selfUpdate("v0.4.7", false, mac, "darwin", "arm64"); err != nil || !u.Restart || read(mac) != "new mac" {
		t.Fatalf("command line: %+v %v", u, err)
	}
	bad := program("configmagic")
	if _, err := selfUpdate("v0.4.7", false, bad, "linux", "arm64"); err == nil || read(bad) != "old" {
		t.Fatalf("a download that does not match was installed: %v %q", err, read(bad))
	}
	only(filepath.Dir(bad), 1)

	win := program("ConfigMagic.exe")
	if u, err := selfUpdate("v0.4.7", true, win, "windows", "amd64"); err != nil || u.Manual == "" || u.Installer != "" {
		t.Fatalf("portable: %+v %v", u, err)
	}
	_ = os.WriteFile(filepath.Join(filepath.Dir(win), "uninstall.exe"), nil, 0o755)
	if u, err := selfUpdate("v0.4.7", true, win, "windows", "amd64"); err != nil || read(u.Installer) != "setup" {
		t.Fatalf("installed: %+v %v", u, err)
	}
	if _, err := selfUpdate("v9.0.0", true, app, "linux", "amd64"); err == nil {
		t.Fatal("updated to the same version")
	}
}
