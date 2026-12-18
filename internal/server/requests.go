package server

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// RequestService serves the public "ask for access" page.
type RequestService struct {
	cfg    adminsrv.Config
	out    io.Writer
	errOut io.Writer
	// Started receives the address once it listens (tests use it).
	Started chan string
}

// NewRequestService builds the service for cfg.RequestPageListen.
func NewRequestService(cfg adminsrv.Config, out, errOut io.Writer) *RequestService {
	return &RequestService{cfg: cfg, out: out, errOut: errOut, Started: make(chan string, 1)}
}

// Name implements Service.
func (r *RequestService) Name() string { return "requests" }

// Run implements Service.
func (r *RequestService) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", r.cfg.RequestPageListen)
	if err != nil {
		return err
	}
	fmt.Fprintln(r.out, "configmagic request page on http://"+r.cfg.RequestPageListen)
	r.Started <- ln.Addr().String()
	return serveHTTP(ctx, ln, adminsrv.New(r.cfg).RequestHandler())
}

// HostListService rewrites the host list now and then, for lists edited outside the server.
type HostListService struct {
	cfg    adminsrv.Config
	out    io.Writer
	errOut io.Writer
}

// NewHostListService builds the service; cfg.HostListEvery is its period.
func NewHostListService(cfg adminsrv.Config, out, errOut io.Writer) *HostListService {
	return &HostListService{cfg: cfg, out: out, errOut: errOut}
}

// Name implements Service.
func (h *HostListService) Name() string { return "hostlist" }

// Run implements Service.
func (h *HostListService) Run(ctx context.Context) error {
	s := adminsrv.New(h.cfg)
	fmt.Fprintf(h.out, "configmagic host list %s every %s\n", h.cfg.HostList, h.cfg.HostListEvery)
	t := time.NewTicker(h.cfg.HostListEvery)
	defer t.Stop()
	for {
		if err := s.SyncHostList(); err != nil {
			fmt.Fprintln(h.errOut, "hostlist:", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// HostListWrite is `configmagic-server hostlist write`: write the file once (only when it
// differs) and exit; for cron or CI.
func HostListWrite(args []string, out, errOut io.Writer) int {
	cfg, _, err := AdminFlags("hostlist write", args, errOut)
	if err != nil {
		return ExitCode(err, errOut)
	}
	if cfg.HostList == "" {
		fmt.Fprintln(errOut, "hostlist write: --host-list is required (the file to write)")
		return 2
	}
	if err := adminsrv.New(cfg).SyncHostList(); err != nil {
		fmt.Fprintln(errOut, "hostlist write:", err)
		return 1
	}
	fmt.Fprintln(out, "host list is up to date:", cfg.HostList)
	return 0
}

// FrontService is the front door: sign-in, the project lists, and Fossil as CGI.
type FrontService struct {
	cfg    adminsrv.Config
	out    io.Writer
	errOut io.Writer
	// Started receives the address once it listens (tests use it).
	Started chan string
}

// NewFrontService builds the service for cfg.FrontListen.
func NewFrontService(cfg adminsrv.Config, out, errOut io.Writer) *FrontService {
	return &FrontService{cfg: cfg, out: out, errOut: errOut, Started: make(chan string, 1)}
}

// Name implements Service.
func (f *FrontService) Name() string { return "front" }

// Run implements Service.
func (f *FrontService) Run(ctx context.Context) error {
	h, err := adminsrv.New(f.cfg).FrontHandler()
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", f.cfg.FrontListen)
	if err != nil {
		return err
	}
	fmt.Fprintln(f.out, "configmagic front door on http://"+f.cfg.FrontListen)
	f.Started <- ln.Addr().String()
	return serveHTTP(ctx, ln, h)
}
