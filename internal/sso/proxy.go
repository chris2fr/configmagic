package sso

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"sync"
)

// Proxy is a local reverse proxy that adds the SSO bearer token to requests to
// one fixed host, so that Fossil can talk to a host behind an SSO gate.
type Proxy struct {
	// BaseURL is what to give Fossil in place of the real URL path (no credentials).
	BaseURL string
	srv     *http.Server
}

// StartProxy listens on 127.0.0.1 on a random port. Every request must carry a
// random path prefix, so other local programs cannot borrow the token. token is
// called for each request and may refresh.
func StartProxy(target *url.URL, token func() (string, error)) (*Proxy, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	rb := make([]byte, 12)
	_, _ = rand.Read(rb)
	prefix := "/p-" + hex.EncodeToString(rb)
	local := "http://" + ln.Addr().String() + prefix
	targetBase := target.Scheme + "://" + target.Host

	rp := &httputil.ReverseProxy{
		Director: func(r *http.Request) {
			r.URL.Scheme = target.Scheme
			r.URL.Host = target.Host
			r.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
			if r.URL.RawPath != "" {
				r.URL.RawPath = strings.TrimPrefix(r.URL.RawPath, prefix)
			}
			r.Host = target.Host
			r.Header.Del("Authorization")
			r.Header.Del("X-Forwarded-For")
			if t, err := token(); err == nil {
				r.Header.Set("Authorization", "Bearer "+t)
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			if loc := resp.Header.Get("Location"); loc != "" {
				switch {
				case strings.HasPrefix(loc, targetBase):
					resp.Header.Set("Location", local+strings.TrimPrefix(loc, targetBase))
				case strings.HasPrefix(loc, "/"):
					resp.Header.Set("Location", prefix+loc)
				}
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			// Fossil shows only "502 Bad Gateway", so say the real reason on the terminal too.
			msg := unreachable(target.Host, err)
			reportOnce(msg)
			http.Error(w, "sso proxy: "+msg, http.StatusBadGateway)
		},
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, prefix+"/") && r.URL.Path != prefix {
			http.NotFound(w, r)
			return
		}
		if _, err := token(); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		rp.ServeHTTP(w, r)
	})
	p := &Proxy{BaseURL: local, srv: &http.Server{Handler: h}}
	go func() { _ = p.srv.Serve(ln) }()
	return p, nil
}

// Close stops the proxy.
func (p *Proxy) Close() { _ = p.srv.Close() }

// ErrorLog is where the relay says why it could not reach the server.
var ErrorLog io.Writer = os.Stderr

var (
	lastMu  sync.Mutex
	lastMsg string
)

// reportOnce prints a problem, but not the same one twice in a row (Fossil retries).
func reportOnce(msg string) {
	lastMu.Lock()
	defer lastMu.Unlock()
	if msg == lastMsg {
		return
	}
	lastMsg = msg
	fmt.Fprintln(ErrorLog, "configmagic: "+msg)
}

// unreachable words a connection failure with a hint when the cause is common.
func unreachable(host string, err error) string {
	e := err.Error()
	msg := fmt.Sprintf("could not reach %s: %v", host, err)
	switch {
	case strings.Contains(e, "tls:") || strings.Contains(e, "x509:"):
		msg += " (the server answered the secure handshake badly: it may have no site or certificate for this name, so check the address)"
	case strings.Contains(e, "no such host"):
		msg += " (the name does not resolve: check the address)"
	case strings.Contains(e, "connection refused"):
		msg += " (nothing is listening there: is the server running?)"
	case strings.Contains(e, "deadline exceeded") || strings.Contains(e, "timeout"):
		msg += " (no answer in time: check the network and the server)"
	}
	return msg
}
