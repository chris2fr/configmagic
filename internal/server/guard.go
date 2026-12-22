package server

import (
	"context"
	"flag"
	"fmt"
	"io"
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
	upstream := fs.String("upstream", "", "the Fossil server, such as http://127.0.0.1:8080")
	if err := fs.Parse(args); err != nil {
		return 2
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
