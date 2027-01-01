package server

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// A Unix socket in place of a port, "unix:/path": the file system then says who may connect,
// and who could answer in the server's place. A port says neither, as any account of the
// machine can connect to it, or take it while the server is stopped.

// isSocketAddr says whether a listen address names a Unix socket.
func isSocketAddr(addr string) bool { return strings.HasPrefix(addr, "unix:") }

// listenOn listens on an address, "host:port" or "unix:/path". A socket is reached by its
// owner and its group only, and is made only in a folder not everyone may write in.
func listenOn(addr string) (net.Listener, error) {
	path, unix := strings.CutPrefix(addr, "unix:")
	if !unix {
		return net.Listen("tcp", addr)
	}
	dir := filepath.Dir(path)
	st, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if st.Mode().Perm()&0o002 != 0 {
		return nil, fmt.Errorf("the socket's folder %s may be written by everyone: another account could answer in the server's place", dir)
	}
	if st, err := os.Lstat(path); err == nil && st.Mode()&fs.ModeSocket != 0 {
		_ = os.Remove(path) // left by a stop that did not tidy up
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o660); err != nil {
		return nil, errors.Join(err, ln.Close())
	}
	return ln, nil
}

// fromSocket has a request that came over a Unix socket, whose peer has no address, count as
// one from this machine: the socket's rights have already said who may connect.
func fromSocket(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "127.0.0.1:0"
		next.ServeHTTP(w, r)
	})
}
