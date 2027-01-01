package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestListenOnSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("rights of a Unix socket")
	}
	dir, err := os.MkdirTemp("", "s") // a short path: a socket's is limited
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "hub.sock")
	ln, err := listenOn("unix:" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0o660 {
		t.Fatalf("rights: %v %v", st.Mode(), err)
	}
	go http.Serve(ln, fromSocket(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, r.RemoteAddr) })))
	c := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}}}
	res, err := c.Get("http://hub/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if b, _ := io.ReadAll(res.Body); string(b) != "127.0.0.1:0" {
		t.Fatalf("peer: %s", b)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if l, err := listenOn("unix:" + filepath.Join(dir, "other.sock")); err == nil {
		l.Close()
		t.Fatal("a socket in a folder open to all")
	}
}
