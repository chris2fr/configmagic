package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/auth"
)

// HubService is ConfigMagic Hub: the projects, the administration site and "access" behind one
// address.
type HubService struct {
	cfg    adminsrv.Config
	listen string
	out    io.Writer
	errOut io.Writer
	// Started receives the address the hub is listening on once it is (tests use it).
	Started chan string
}

// Name says which service it is.
func (h *HubService) Name() string { return "hub" }

// Run serves until ctx is cancelled.
func (h *HubService) Run(ctx context.Context) error {
	s := adminsrv.New(h.cfg)
	handler, err := s.HubHandler()
	if err != nil {
		return err
	}
	if err := s.SyncHostList(); err != nil {
		fmt.Fprintln(h.errOut, "hub: could not write the host list:", err)
	}
	if names := s.Shadowed(); len(names) > 0 {
		fmt.Fprintln(h.errOut, "hub: these projects cannot be reached, the hub uses their names:", strings.Join(names, ", "))
	}
	ln, err := net.Listen("tcp", h.listen)
	if err != nil {
		return err
	}
	fmt.Fprintln(h.out, "configmagic hub on http://"+h.listen)
	if h.Started != nil {
		h.Started <- ln.Addr().String()
	}
	if h.cfg.NewProjects {
		go func() {
			for {
				if n := s.CreateProjects(); n > 0 {
					fmt.Fprintln(h.out, "hub: projects created:", n)
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
				}
			}
		}()
	}
	return serveHTTP(ctx, ln, handler)
}

// NewHubService reads the flags of the hub: those of the administration site, plus
// --public-url.
func NewHubService(prog string, args []string, out, errOut io.Writer) (*HubService, error) {
	var public, root, fileedit string
	var newProjects bool
	cfg, listen, err := adminFlags(prog, args, errOut, func(fs *flag.FlagSet) {
		fs.StringVar(&public, "public-url", "", "the address people reach the hub at, such as https://hub.example.org (told to the apps and used in refusals)")
		fs.StringVar(&root, "root-folder", "", "a folder of --repos whose projects are served at /<name> (new projects are made there)")
		fs.BoolVar(&newProjects, "new-projects", false, "let people ask for new projects at /access/new and make the accepted ones (needs --requests-dir, a folder named demandes)")
		fs.StringVar(&fileedit, "new-projects-fileedit-glob", "", "files of a new project that may be edited in the browser, such as *.md,*.txt")
	})
	if err != nil {
		return nil, err
	}
	if cfg.StateDir == "" {
		return nil, fmt.Errorf("%s: the hub needs --state-dir", prog)
	}
	if cfg.FrontListen != "" || cfg.RequestPageListen != "" {
		return nil, fmt.Errorf("%s: the hub serves everything at --listen: do not give --front-listen or --request-page-listen", prog)
	}
	if root != "" {
		root = strings.Trim(root, "/")
		if st, err := os.Lstat(filepath.Join(cfg.ReposDir, root)); err != nil || !st.IsDir() || strings.Contains(root, "/") || strings.HasPrefix(root, ".") {
			return nil, fmt.Errorf("%s: --root-folder %q is not a folder directly in --repos", prog, root)
		}
	}
	if newProjects {
		if filepath.Base(cfg.RequestsDir) != "demandes" {
			return nil, fmt.Errorf("%s: --new-projects needs --requests-dir, a folder named demandes", prog)
		}
		// the project requests are kept beside the access requests
		if err := os.MkdirAll(filepath.Join(filepath.Dir(cfg.RequestsDir), "projets"), 0o770); err != nil {
			return nil, fmt.Errorf("%s: %w", prog, err)
		}
	}
	cfg.RootFolder, cfg.NewProjects, cfg.FileeditGlob = root, newProjects, fileedit
	if public != "" {
		if err := auth.CheckProviderURL(public); err != nil {
			return nil, fmt.Errorf("%s: --public-url: %w", prog, err)
		}
		public = strings.TrimRight(public, "/")
		cfg.PublicURL = public
		if cfg.Discovery.AdminURL == "" {
			cfg.Discovery.AdminURL = public + "/admin/"
		}
		if cfg.Discovery.RequestURL == "" {
			cfg.Discovery.RequestURL = public + "/access/"
		}
		cfg.FrontHTTPS = cfg.FrontHTTPS || strings.HasPrefix(public, "https://")
	}
	return &HubService{cfg: cfg, listen: listen, out: out, errOut: errOut}, nil
}

// RunHub runs the hub and its background services until ctx is cancelled.
func RunHub(ctx context.Context, prog string, args []string, out, errOut io.Writer) error {
	h, err := NewHubService(prog, args, out, errOut)
	if err != nil {
		return err
	}
	services := []Service{h}
	if h.cfg.AccountsEvery > 0 {
		services = append(services, NewAccountsService(h.cfg, out, errOut))
	}
	if h.cfg.HostListEvery > 0 {
		services = append(services, NewHostListService(h.cfg, out, errOut))
	}
	return RunServices(ctx, services...)
}

// HubMain is the command line of configmagic-hub: it runs the hub, and knows the other
// commands of configmagic-server (users, accounts, hostlist, check, template...), except the
// console, which belongs to the configmagic program (configmagic serve-console).
func HubMain(version string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "console" {
		fmt.Fprintln(stderr, "configmagic-hub has no console: use configmagic serve-console")
		return 2
	}
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") && args[0] != "run" {
		return Main(version, args, stdout, stderr)
	}
	if len(args) > 0 && args[0] == "run" {
		args = args[1:]
	}
	Version = version
	setPageVersion(version)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := RunHub(ctx, "configmagic-hub", args, stdout, stderr)
	if errors.Is(err, context.Canceled) {
		err = nil
	}
	return ExitCode(err, stderr)
}
