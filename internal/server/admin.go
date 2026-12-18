package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// AdminService is the administration site as a Service.
type AdminService struct {
	cfg    adminsrv.Config
	listen string
	out    io.Writer
	errOut io.Writer
	// Started receives the address the site is listening on once it is (tests use it).
	Started chan string
}

// NewAdminService builds the service for cfg, listening on listen.
func NewAdminService(cfg adminsrv.Config, listen string, out, errOut io.Writer) *AdminService {
	return &AdminService{cfg: cfg, listen: listen, out: out, errOut: errOut, Started: make(chan string, 1)}
}

// Name implements Service.
func (a *AdminService) Name() string { return "admin" }

// Run implements Service: it serves until ctx is cancelled, then finishes the requests
// in progress (up to five seconds).
func (a *AdminService) Run(ctx context.Context) error {
	s := adminsrv.New(a.cfg)
	if err := s.SyncHostList(); err != nil {
		fmt.Fprintln(a.errOut, "serve-admin: could not write the host list:", err)
	}
	ln, err := net.Listen("tcp", a.listen)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out, "configmagic admin on http://"+a.listen)
	a.Started <- ln.Addr().String()
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
		if err := <-done; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

// AdminFlags reads the flags of the administration site: the same ones, with the same
// meaning, `configmagic serve-admin` has always had. prog names the command in messages.
func AdminFlags(prog string, args []string, errOut io.Writer) (adminsrv.Config, string, error) {
	fs := flag.NewFlagSet(prog, flag.ContinueOnError)
	fs.SetOutput(errOut)
	repos := fs.String("repos", "", "folder holding the .fossil files, subfolders included up to three levels (required)")
	emails := fs.String("emails-dir", "", "folder holding <project>.txt, the allowed e-mails")
	admins := fs.String("admins", "", "file with global administrators' e-mails, one per line")
	hostList := fs.String("host-list", "", "file for a sign-in gate that reads one list: the union of the lists of projects in subfolders and the administrators (rewritten on every change and at start)")
	requests := fs.String("requests-dir", "", "folder of access requests (JSON files left by the request page) that project administrators accept or refuse")
	audit := fs.String("audit", "", "file where every change is logged")
	logout := fs.String("skin-sso-logout", "", "sign-out address of the projects' sign-in proxy, used by applied skins")
	listen := fs.String("listen", "127.0.0.1:8099", "address; keep it on 127.0.0.1")
	header := fs.String("user-header", "X-Forwarded-Email", "header the proxy sets with the signed-in e-mail")
	var urlRules multiFlag
	fs.Var(&urlRules, "project-url", "PATTERN=URL, repeatable: a project's public address, shown as links on the administration page (e.g. 'fossil/*=https://fossil.example.org/*'); the first matching rule wins")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return adminsrv.Config{}, "", ErrHelp // the usage is already printed
		}
		return adminsrv.Config{}, "", ErrUsage // so is the complaint
	}
	if *repos == "" {
		return adminsrv.Config{}, "", fmt.Errorf("%s: --repos is required", prog)
	}
	if st, err := os.Stat(*repos); err != nil || !st.IsDir() {
		return adminsrv.Config{}, "", fmt.Errorf("%s: %s is not a folder", prog, *repos)
	}
	if _, err := adminsrv.ParseProjectURLRules(urlRules); err != nil {
		return adminsrv.Config{}, "", fmt.Errorf("%s: %w", prog, err)
	}
	return adminsrv.Config{ProjectURLs: urlRules, ReposDir: *repos, EmailsDir: *emails, AdminsFile: *admins, HostList: *hostList, RequestsDir: *requests, AuditFile: *audit, SkinSSOLogout: *logout, UserHeader: *header}, *listen, nil
}

// RunAdmin parses the flags and runs the administration site until ctx is cancelled.
// It is what `configmagic serve-admin` and `configmagic-server run` both call.
func RunAdmin(ctx context.Context, prog string, args []string, out, errOut io.Writer) error {
	cfg, listen, err := AdminFlags(prog, args, errOut)
	if err != nil {
		return err
	}
	return RunServices(ctx, NewAdminService(cfg, listen, out, errOut))
}

// multiFlag is a flag that may be given several times.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, " ") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }
