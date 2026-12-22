package server

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// Guard runs the secret check of web edits in front of a Fossil web server run by
// something else: browser -> sign-in gate -> guard -> Fossil.
func Guard(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("guard", flag.ContinueOnError)
	fs.SetOutput(stderr)
	listen := fs.String("listen", "127.0.0.1:8096", "address to listen on")
	upstream := fs.String("upstream", "", "the Fossil server, such as http://127.0.0.1:8080 (with --scgi: 127.0.0.1:8080)")
	scgi := fs.Bool("scgi", false, "speak SCGI on both sides, for \"fossil server --scgi\" behind a web server's scgi_pass")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *scgi {
		return guardSCGI(*listen, *upstream, stderr)
	}
	u, err := url.Parse(*upstream)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		fmt.Fprintln(stderr, "configmagic-server guard: --upstream must be the address of the Fossil server")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Addr: *listen, Handler: adminsrv.GuardProxy(u), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	fmt.Fprintf(stderr, "checking web edits on %s for %s\n", *listen, u)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return ExitCode(err, stderr)
	}
	return 0
}

func guardSCGI(listen, upstream string, stderr io.Writer) int {
	if _, _, err := net.SplitHostPort(upstream); err != nil {
		fmt.Fprintln(stderr, "configmagic-server guard: with --scgi, --upstream is host:port")
		return 2
	}
	l, err := net.Listen("tcp", listen)
	if err != nil {
		return ExitCode(err, stderr)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		_ = l.Close()
	}()
	fmt.Fprintf(stderr, "checking web edits on %s for %s (SCGI)\n", listen, upstream)
	if err := adminsrv.GuardSCGI(l, upstream); err != nil && ctx.Err() == nil {
		return ExitCode(err, stderr)
	}
	return 0
}
