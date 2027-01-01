package server

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/console"
	"github.com/chris2fr/configmagic/internal/pagestyle"
)

// HubService is Configmagic Hub: the projects, the administration site and "access" behind one
// address.
type HubService struct {
	local        *localSignIn // the localhost mode: its sign-in and certificate
	cert         *tls.Certificate
	certFile     string
	cfg          adminsrv.Config
	consoleState string // "" for no console
	listen       string
	out          io.Writer
	errOut       io.Writer
	// Started receives the address the hub is listening on once it is (tests use it).
	Started chan string
}

// Name says which service it is.
func (h *HubService) Name() string { return "hub" }

// Run serves until ctx is cancelled.
func (h *HubService) Run(ctx context.Context) error {
	s := adminsrv.New(h.cfg)
	var work *console.Console
	var pages http.Handler
	if h.consoleState != "" {
		var err error
		if work, err = newHubConsole(h.consoleState, h.cfg, s); err != nil {
			return err
		}
		pages = work.Handler(s.Identity)
		go tidy(ctx, work)
	}
	handler, err := s.HubHandler(pages)
	if err != nil {
		return err
	}
	if err := s.SyncHostList(); err != nil {
		fmt.Fprintln(h.errOut, "hub: could not write the host list:", err)
	}
	if names := s.Shadowed(); len(names) > 0 {
		fmt.Fprintln(h.errOut, "hub: these projects cannot be reached, the hub uses their names:", strings.Join(names, ", "))
	}
	ln, err := listenOn(h.listen)
	if err != nil {
		return err
	}
	if h.local != nil {
		_, port, _ := net.SplitHostPort(h.listen)
		handler = localOnly(port, handler)
		ln = tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{*h.cert}, MinVersion: tls.VersionTLS12})
		fmt.Fprintf(h.out, "configmagic hub, localhost mode: for trying it on this machine only\n  sign in:     %s\n  certificate: %s (self-signed, SHA-256 %x)\n", h.local.Link(), h.certFile, sha256.Sum256(h.cert.Certificate[0]))
	} else {
		if isSocketAddr(h.listen) {
			handler = fromSocket(handler)
			fmt.Fprintln(h.out, "configmagic hub on "+h.listen)
		} else {
			fmt.Fprintln(h.out, "configmagic hub on http://"+h.listen)
		}
	}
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
	var public, root, fileedit, consoleState, www, websites, localDir string
	var newProjects, alphaSocket, local bool
	var brandName, brandLogo, brandColor, brandURL string
	var hostName, hostLogo, hostURL string
	for _, a := range args {
		local = local || a == "--localhost" || a == "-localhost"
	}
	if local {
		dir, all, err := localhostArgs(prog, args)
		if err != nil {
			return nil, err
		}
		localDir, args = dir, all
	}
	standard := HubConfigFile
	if local {
		standard = "" // the trial mode reads nothing of this machine's
	}
	cfg, listen, err := adminFlags(prog, args, errOut, func(fs *flag.FlagSet) {
		fs.BoolVar(&local, "localhost", local, "debugging on this machine only: HTTPS with a self-signed certificate, sign-in by a printed link, everything in one folder")
		fs.String("localhost-dir", "", "the folder of --localhost (default: in your configuration folder)")
		fs.StringVar(&www, "www-dir", "", "a built static site to serve at /www/, without signing in")
		fs.StringVar(&consoleState, "console-state-dir", "", "turns the console on (beta), at /p/<project>/console: the folder it keeps its working copies in")
		fs.StringVar(&websites, "website-origin", "", "websites that show the signed-in person and their projects, such as https://www.example.org (comma-separated; same registered domain as the hub)")
		fs.StringVar(&public, "public-url", "", "the address people reach the hub at, such as https://hub.example.org (told to the apps and used in refusals)")
		fs.StringVar(&root, "root-folder", "", "a folder of --repos whose projects are served at /f/<name> (new projects are made there)")
		fs.BoolVar(&newProjects, "new-projects", false, "let people ask for new projects at /hub/p/new/ and make the accepted ones (needs --requests-dir, a folder named demandes)")
		fs.BoolVar(&alphaSocket, "alpha-websocket", false, "alpha: offer the apps a WebSocket for live updates and the chat (a web server in front must let the upgrade through)")
		fs.StringVar(&brandName, "brand-name", "", "white label: the name shown at the top of every page, in place of Configmagic")
		fs.StringVar(&brandLogo, "brand-logo", "", "white label: a picture (.svg, .png, .jpg, .webp) shown beside the name and in the browser tab")
		fs.StringVar(&brandColor, "brand-color", "", "white label: the colour of the bars, such as #0a5c36")
		fs.StringVar(&brandURL, "brand-url", "", "white label: where the name leads (default: the Hub's own front page)")
		fs.StringVar(&hostName, "host-name", "", "who hosts the Hub: shown as \"hosted by …\" beside the name")
		fs.StringVar(&hostLogo, "host-logo", "", "the host's picture (.svg, .png, .jpg, .webp)")
		fs.StringVar(&hostURL, "host-url", "", "the host's website, an https:// address")
		fs.StringVar(&fileedit, "new-projects-fileedit-glob", "", "files of a new project that may be edited in the browser, such as *.md,*.txt")
	}, standard)
	if err != nil {
		return nil, err
	}
	var signIn *localSignIn
	var cert *tls.Certificate
	var certFile string
	if local {
		if localDir == "" {
			return nil, fmt.Errorf("%s: write the flag as --localhost", prog)
		}
		host, port, err := net.SplitHostPort(listen)
		if err != nil || (host != "127.0.0.1" && host != "localhost") || port == "0" {
			return nil, fmt.Errorf("%s: --localhost listens on 127.0.0.1 only, with a port, not on %s", prog, listen)
		}
		public = "https://localhost:" + port
		if signIn, err = newLocalSignIn(localDir, public); err != nil {
			return nil, fmt.Errorf("%s: %w", prog, err)
		}
		c, file, err := selfSigned(localDir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", prog, err)
		}
		cert, certFile = &c, file
		// its own sign-in only, and the tokens the apps get from it
		cfg.Auth = auth.Chain{signIn, &auth.Tokens{Store: &auth.TokenStore{Path: filepath.Join(localDir, "tokens.json")}}}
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
	if www != "" {
		if st, err := os.Stat(www); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%s: --www-dir %q is not a folder", prog, www)
		}
	}
	for _, o := range strings.Split(websites, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o == "" {
			continue
		}
		u, err := url.Parse(o)
		if err != nil || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.User != nil || auth.CheckProviderURL(o) != nil {
			return nil, fmt.Errorf("%s: --website-origin %q is not the address of a website, such as https://www.example.org", prog, o)
		}
		cfg.WebsiteOrigins = append(cfg.WebsiteOrigins, u.Scheme+"://"+u.Host)
	}
	cfg.AlphaSocket = alphaSocket
	pagestyle.OnHub = true
	if cfg.Brand, err = adminsrv.NewBrand(brandName, brandLogo, brandColor, brandURL); err != nil {
		return nil, fmt.Errorf("%s: %w", prog, err)
	}
	if cfg.Brand, err = cfg.Brand.WithHost(hostName, hostLogo, hostURL); err != nil {
		return nil, fmt.Errorf("%s: %w", prog, err)
	}
	cfg.RootFolder, cfg.NewProjects, cfg.FileeditGlob, cfg.WWWDir = root, newProjects, fileedit, www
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
			cfg.Discovery.RequestURL = public + "/hub/p/access" // no slash: apps add to it
		}
		cfg.FrontHTTPS = cfg.FrontHTTPS || strings.HasPrefix(public, "https://")
		if consoleState != "" && len(cfg.ConsoleURLs) == 0 {
			cfg.ConsoleURLs = []string{"*=" + public + "/p/*/console"}
		}
	}
	return &HubService{cfg: cfg, consoleState: consoleState, listen: listen, out: out, errOut: errOut, local: signIn, cert: cert, certFile: certFile}, nil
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
	if h.cfg.ChatHook.URL != "" {
		services = append(services, &chatHookService{cfg: h.cfg, out: out})
	}
	return RunServices(ctx, services...)
}

// chatHookService tells the configured address of new messages in the Hub chat.
type chatHookService struct {
	cfg adminsrv.Config
	out io.Writer
}

// Name implements Service.
func (c *chatHookService) Name() string { return "chat hook" }

// Run implements Service.
func (c *chatHookService) Run(ctx context.Context) error {
	fmt.Fprintln(c.out, "configmagic chat hook on")
	adminsrv.New(c.cfg).WatchChat(ctx, 30*time.Second)
	return nil
}

// newHubConsole is the console as part of the hub: it asks s who may write, and links to the
// project's other views there.
func newHubConsole(state string, cfg adminsrv.Config, s *adminsrv.Server) (*console.Console, error) {
	c := console.Config{StateDir: state, Version: cfg.Version}
	c.Defaults()
	if cfg.AuditFile != "" {
		c.Audit = cfg.AuditFile
	}
	c.Links = func(email, project string) console.Links {
		name := strings.TrimPrefix(project, cfg.RootFolder+"/")
		l := console.Links{Fossil: s.ProjectURL(project), Visibility: s.Visibility(project)}
		l.Title, l.About = s.About(project)
		if cfg.PublicURL != "" {
			l.Access = cfg.PublicURL + "/hub/p/access/?project=" + url.QueryEscape(name)
			if s.MayAdminister(email, project) {
				l.Admin = cfg.PublicURL + "/p/" + (&url.URL{Path: name}).EscapedPath() + "/admin/"
			}
		}
		return l
	}
	return console.New(c, s)
}

// tidy removes working copies left unused, once a day.
func tidy(ctx context.Context, c *console.Console) {
	for {
		c.Tidy()
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}

// HubConfigFile is read by configmagic-hub when it is given no --config.
var HubConfigFile = "/etc/configmagic/hub.json"

// HubMain is the command line of configmagic-hub: it runs the hub, and knows the other
// commands of configmagic-server (users, accounts, hostlist, check, template...). Its console is
// not a command: it is served at /console/ (--console-state-dir).
func HubMain(version string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "console" {
		fmt.Fprintln(stderr, "configmagic-hub serves the console itself: give it --console-state-dir")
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
