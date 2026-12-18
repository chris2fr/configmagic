package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/chris2fr/configmagic/internal/server"
)

// runServeAdmin starts the server-side administration site. It must listen on
// localhost behind the single sign-on proxy, which sets the e-mail header. The work is
// done by internal/server, shared with the configmagic-server program.
func runServeAdmin(args []string) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	switch err := server.RunAdmin(ctx, "serve-admin", args, os.Stdout, os.Stderr); {
	case err == nil, errors.Is(err, server.ErrHelp):
	case errors.Is(err, server.ErrUsage):
		os.Exit(2)
	default:
		die(err)
	}
}
