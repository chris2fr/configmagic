// Package server is the shell of configmagic-server: one process that runs the server
// side of Configmagic as a set of services. Step 1 of design/configmagic-server.md: the
// administration site is the first (and for now only) service, behaving exactly as
// `configmagic serve-admin` always did.
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"sync"
	"syscall"

	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// ErrHelp and ErrUsage mean the flag package has already printed what there was to say
// (the usage for -h, the complaint and the usage for a bad flag): callers only choose
// the exit code (0 and 2, as `flag.ExitOnError` always did).
var (
	ErrHelp  = errors.New("help shown")
	ErrUsage = errors.New("bad usage")
)

// A Service is one part of the server: it runs until its context is cancelled (a clean
// stop returns nil) or it fails.
type Service interface {
	Name() string
	Run(ctx context.Context) error
}

// RunServices runs every service and stops them all when one of them stops, fails, or
// ctx is cancelled. It returns the first real error.
func RunServices(ctx context.Context, services ...Service) error {
	if len(services) == 0 {
		return errors.New("no service is enabled")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		first error
	)
	for _, s := range services {
		wg.Add(1)
		go func(s Service) {
			defer wg.Done()
			err := s.Run(ctx)
			if err != nil {
				mu.Lock()
				if first == nil {
					first = fmt.Errorf("%s: %w", s.Name(), err)
				}
				mu.Unlock()
			}
			cancel()
		}(s)
	}
	wg.Wait()
	return first
}

// ExitCode turns what RunAdmin returned into an exit code, printing real errors.
func ExitCode(err error, stderr io.Writer) int {
	switch {
	case err == nil, errors.Is(err, ErrHelp):
		return 0
	case errors.Is(err, ErrUsage):
		return 2
	}
	fmt.Fprintln(stderr, err)
	return 1
}

// Main is the command line of configmagic-server. It returns the exit code.
func Main(version string, args []string, stdout, stderr io.Writer) int {
	if version == "dev" {
		// built without the release flag: say what Go knows of the source
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			version = bi.Main.Version
		}
	}
	Version = version
	setPageVersion(version)
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run", "admin", "serve-admin":
		// Step 1: `run` starts the administration site, the one service there is, with
		// the flags `configmagic serve-admin` has always had. Later steps add services
		// and a configuration file.
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return ExitCode(RunAdmin(ctx, args[0], args[1:], stdout, stderr), stderr)
	case "hub":
		return HubMain(version, args[1:], stdout, stderr)
	case "console":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return ExitCode(RunConsole(ctx, "console", args[1:], stdout, stderr), stderr)
	case "template":
		return Template(args[1:], stdout, stderr)
	case "guard":
		return Guard(args[1:], stderr)
	case "hostlist":
		if len(args) < 2 || args[1] != "write" {
			fmt.Fprint(stderr, "usage: configmagic-server hostlist write [flags of run]\n")
			return 2
		}
		return HostListWrite(args[2:], stdout, stderr)
	case "accounts":
		if len(args) < 2 || args[1] != "sync" {
			fmt.Fprint(stderr, "usage: configmagic-server accounts sync [--dry-run] [--revoke] [flags of run]\n")
			return 2
		}
		return AccountsSync(args[2:], stdout, stderr)
	case "rights":
		return RightsCommand(args[1:], stdout, stderr)
	case "users":
		return UsersCommand(args[1:], os.Stdin, stdout, stderr)
	case "check":
		ok, err := Check(args[1:], stdout, stderr)
		if err != nil {
			return ExitCode(err, stderr)
		}
		if !ok {
			return 1
		}
		return 0
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "configmagic-server", version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "configmagic-server: unknown command %q\n\n%s", args[0], usage)
	return 2
}

const usage = `configmagic-server: the server side of Configmagic, one program (design/configmagic-server.md)

  run [flags]      start the server (today: the administration site)
  admin [flags]    the same, named after the service
  serve-admin      the same, for people used to "configmagic serve-admin"
  hub [flags]      Configmagic Hub: projects, /admin and /access at one address
                   (the flags of run, plus --public-url, --root-folder, --new-projects,
                   --new-projects-fileedit-glob)
  console [flags]  working copies on the server, in a browser (design/console.md)
  template [flags] fill a new repository with starting pages and files (--repo, --user, --template, --lang); alone, lists them
  accounts sync    one pass of the accounts service now (--dry-run, --revoke), for cron or CI
  hostlist write   write the --host-list file now (only when it differs), for cron or CI
  rights [--fix]   check the reader and developer rights of every project; --fix updates them, --categories resets ticket categories
  users add|passwd|remove|list FILE [EMAIL]   manage the users file of the password sign-in
  check [flags]    read the configuration as run would, look at what it points to, start nothing
  guard            check web edits (/fileedit) for secrets in front of a Fossil server
                   (--upstream URL required, --listen, default 127.0.0.1:8096)
  version          print the version

Flags of run (see "configmagic-server run -h"): --config FILE, --repos DIR (required), --emails-dir,
--admins, --host-list, --requests-dir, --audit, --skin-sso-logout, --listen, --user-header,
--trusted-proxy, --project-url, --accounts-every, --accounts-revoke, --request-page-listen, --host-list-every, --front-listen, --front-https, --front-max-procs, --state-dir. The user header is believed only from this machine unless
--trusted-proxy names the proxies; a flag wins over the configuration file.
`

// setPageVersion tells the pages the server writes which version this is.
func setPageVersion(v string) { pagestyle.Version = v }
