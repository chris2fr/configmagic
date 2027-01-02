package server

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/auth"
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
	ln, err := listenOn(a.listen)
	if err != nil {
		return err
	}
	handler := s.Handler()
	if isSocketAddr(a.listen) {
		handler = fromSocket(handler)
		fmt.Fprintln(a.out, "configmagic admin on "+a.listen)
	} else {
		fmt.Fprintln(a.out, "configmagic admin on http://"+a.listen)
	}
	a.Started <- ln.Addr().String()
	return serveHTTP(ctx, ln, handler)
}

// serveHTTP serves h on ln until ctx is cancelled, then finishes the requests in progress
// (up to five seconds).
func serveHTTP(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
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

// Version is the program's version, said in the discovery document (Main sets it).
var Version = "dev"

// AdminFlags reads the flags of the administration site: the same ones, with the same
// meaning, `configmagic serve-admin` has always had, plus --config and --trusted-proxy.
// A flag given on the command line wins over the configuration file, which wins over the
// default. prog names the command in messages.
func AdminFlags(prog string, args []string, errOut io.Writer) (adminsrv.Config, string, error) {
	return adminFlags(prog, args, errOut, nil)
}

// adminFlags is AdminFlags with room for the extra flags of a subcommand.
func adminFlags(prog string, args []string, errOut io.Writer, extra func(*flag.FlagSet), standard ...string) (adminsrv.Config, string, error) {
	fs := flag.NewFlagSet(prog, flag.ContinueOnError)
	fs.SetOutput(errOut)
	cfgPath := fs.String("config", "", "JSON configuration file (every flag below may also be set there; a flag wins over the file)")
	repos := fs.String("repos", "", "folder holding the .fossil files, subfolders included up to three levels (required)")
	emails := fs.String("emails-dir", "", "folder holding <project>.txt, the allowed e-mails")
	admins := fs.String("admins", "", "file with global administrators' e-mails, one per line")
	hostList := fs.String("host-list", "", "file for a sign-in gate that reads one list: the union of the lists of projects in subfolders and the administrators (rewritten on every change and at start)")
	projectTemplates := fs.Bool("project-templates", false, "offer a starting template on the page that asks for a new project")
	requests := fs.String("requests-dir", "", "folder of access requests (JSON files left by the request page) that project administrators accept or refuse")
	audit := fs.String("audit", "", "file where every change is logged")
	logout := fs.String("skin-sso-logout", "", "sign-out address of the projects' sign-in proxy, used by applied skins")
	listen := fs.String("listen", "127.0.0.1:8099", "address, on 127.0.0.1, or unix:/path of a socket that the proxy alone may use")
	header := fs.String("user-header", "X-Forwarded-Email", "header the proxy sets with the signed-in e-mail")
	subHeader := fs.String("subject-header", "", "header the proxy sets with the person's \"sub\"; only if the proxy sets or removes it on every request")
	var proxies multiFlag
	fs.Var(&proxies, "trusted-proxy", "address or range (10.0.0.0/8) allowed to set the user header, repeatable; default: this machine only. Required when listening on a non-loopback address")
	var urlRules multiFlag
	fs.Var(&urlRules, "project-url", "PATTERN=URL, repeatable: a project's public address, shown as links on the administration page (e.g. 'fossil/*=https://fossil.example.org/*'); the first matching rule wins")
	var consoleRules multiFlag
	fs.Var(&consoleRules, "console-url", "PATTERN=URL, repeatable: a project's page in the console, shown next to it to those who may write (e.g. '*=https://console.example.org/*')")
	accEvery := fs.Duration("accounts-every", 0, "create the Fossil accounts of the people on the lists, at start and then this often (for example 5m); 0 = never")
	accRevoke := fs.Bool("accounts-revoke", false, "the accounts service also removes the rights of e-mail accounts that are on no list (administrators are only reported)")
	reqListen := fs.String("request-page-listen", "", "serve the public \"ask for access\" page on this address (needs --requests-dir); keep it on 127.0.0.1 behind your front door")
	hostEvery := fs.Duration("host-list-every", 0, "also rewrite the --host-list file at this period (at least a minute), for lists edited outside the server; 0 = only at start and after a change")
	frontListen := fs.String("front-listen", "", "serve the front door on this address: it signs people in, checks each project's list and lets Fossil answer as them (needs --state-dir)")
	frontHTTPS := fs.Bool("front-https", false, "the front door is reached over https (so Fossil writes https links)")
	frontProcs := fs.Int("front-max-procs", 0, "most Fossil processes at once (default 16)")
	stateDir := fs.String("state-dir", "", "a folder the front door may write: the scripts it gives Fossil and Fossil's home")
	if extra != nil {
		extra(fs)
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return adminsrv.Config{}, "", ErrHelp // the usage is already printed
		}
		return adminsrv.Config{}, "", ErrUsage // so is the complaint
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })

	// without --config, the program's standard file is read when there is one
	fromStandard := false
	if *cfgPath == "" && len(standard) > 0 && standard[0] != "" {
		if _, err := os.Stat(standard[0]); err == nil {
			*cfgPath, fromStandard = standard[0], true
			fmt.Fprintf(errOut, "%s: reading %s\n", prog, standard[0])
		} else if !errors.Is(err, os.ErrNotExist) {
			return adminsrv.Config{}, "", fmt.Errorf("%s: %w", prog, err)
		}
	}

	// The file fills what the command line left alone.
	var authList []AuthConfig
	var disc adminsrv.Discovery
	var notify adminsrv.Notify
	var chatHook adminsrv.ChatHook
	if *cfgPath != "" {
		fc, err := LoadConfig(*cfgPath)
		if err != nil {
			return adminsrv.Config{}, "", fmt.Errorf("%s: %w", prog, err)
		}
		pick := func(name string, dst *string, v string) {
			if !set[name] && v != "" {
				*dst = v
			}
		}
		if fc.Hub != nil {
			for name, v := range fc.Hub.flags() {
				// only the hub has these flags
				if v != "" && !set[name] && fs.Lookup(name) != nil {
					if err := fs.Set(name, v); err != nil {
						return adminsrv.Config{}, "", fmt.Errorf("%s: %s: hub.%s: %w", prog, *cfgPath, strings.ReplaceAll(name, "-", "_"), err)
					}
				}
			}
		}
		if fc.Hub != nil && fc.Hub.ChatHook != nil {
			h := fc.Hub.ChatHook
			chatHook = adminsrv.ChatHook{URL: h.URL, TokenFile: h.TokenFile, Headers: h.Headers, From: h.From, PerHour: h.PerHour, PerDay: h.PerDay}
			if h.PerHour < 0 || h.PerDay < 0 {
				return adminsrv.Config{}, "", fmt.Errorf("%s: hub.chat_hook: per_person_hour and per_day cannot be negative", prog)
			}
			if err := auth.CheckProviderURL(h.URL); err != nil {
				return adminsrv.Config{}, "", fmt.Errorf("%s: hub.chat_hook.url: %w", prog, err)
			}
			for k := range h.Headers {
				if strings.EqualFold(k, "Authorization") {
					return adminsrv.Config{}, "", fmt.Errorf("%s: hub.chat_hook: the token goes in token_file, not in the headers", prog)
				}
			}
			if h.Every != "" {
				d, err := time.ParseDuration(h.Every)
				if err != nil || d < time.Minute {
					return adminsrv.Config{}, "", fmt.Errorf("%s: hub.chat_hook.every is a duration of a minute or more, such as 10m", prog)
				}
				chatHook.Every = d
			}
		}
		pick("repos", repos, fc.Repos)
		pick("emails-dir", emails, fc.EmailsDir)
		pick("admins", admins, fc.Admins)
		pick("host-list", hostList, fc.HostList)
		pick("requests-dir", requests, fc.RequestsDir)
		pick("audit", audit, fc.Audit)
		pick("skin-sso-logout", logout, fc.SkinSSOLogout)
		pick("listen", listen, fc.Listen)
		if !set["console-url"] {
			consoleRules = append(multiFlag(nil), fc.ConsoleURLs...)
		}
		if !set["project-url"] {
			urlRules = append(multiFlag(nil), fc.ProjectURLs...)
		}
		authList = fc.Auth
		if n := fc.Notify; n != nil {
			notify = adminsrv.Notify{SMTP: n.SMTP, From: n.From, User: n.User, PasswordFile: n.PasswordFile}
			if _, _, err := net.SplitHostPort(n.SMTP); err != nil || !plainAddress(n.From) {
				return adminsrv.Config{}, "", fmt.Errorf("%s: notify needs smtp (host:port) and from (an e-mail address)", prog)
			}
			if (n.User == "") != (n.PasswordFile == "") {
				return adminsrv.Config{}, "", fmt.Errorf("%s: notify.user and notify.password_file go together", prog)
			}
		}
		disc = adminsrv.Discovery{Name: fc.Discovery.Name, AdminURL: fc.Discovery.AdminURL, RequestURL: fc.Discovery.RequestURL, ClientID: fc.Discovery.ClientID}
		for _, u := range []string{disc.AdminURL, disc.RequestURL} {
			if u != "" {
				if err := auth.CheckProviderURL(u); err != nil {
					return adminsrv.Config{}, "", fmt.Errorf("%s: discovery address %q: %w", prog, u, err)
				}
			}
		}
		if len(disc.Name) > 100 || len(disc.ClientID) > 200 {
			return adminsrv.Config{}, "", fmt.Errorf("%s: discovery name or client_id too long", prog)
		}
		for _, a := range fc.Auth { // what the apps are told about signing in
			if a.Type == "oidc" || (a.Type == "bearer" && disc.SignInType != "oidc") {
				disc.SignInType, disc.Issuer = a.Type, a.Issuer
			}
			if a.Type == "password" && disc.SignInType == "" {
				disc.SignInType = "password"
			}
		}
		if len(authList) > 0 && (set["user-header"] || set["trusted-proxy"]) {
			return adminsrv.Config{}, "", fmt.Errorf("%s: the sign-in backends come from the configuration file: do not also give --user-header or --trusted-proxy", prog)
		}
		if a := fc.Services.Accounts; a != nil && a.Enabled {
			if !set["accounts-every"] {
				d := 5 * time.Minute
				if a.Every != "" {
					var err error
					if d, err = time.ParseDuration(a.Every); err != nil || d < time.Minute {
						return adminsrv.Config{}, "", fmt.Errorf("%s: services.accounts.every must be a duration of at least a minute, like 5m", prog)
					}
				}
				*accEvery = d
			}
			if !set["accounts-revoke"] {
				*accRevoke = a.RevokeStrays
			}
		}
		pick("state-dir", stateDir, fc.StateDir)
		if a := fc.Services.Front; a != nil && a.Enabled {
			if !set["front-listen"] {
				if a.Listen == "" {
					return adminsrv.Config{}, "", fmt.Errorf("%s: services.front.listen is required", prog)
				}
				*frontListen = a.Listen
			}
			if !set["front-https"] {
				*frontHTTPS = a.HTTPS
			}
			if !set["front-max-procs"] {
				*frontProcs = a.MaxProcs
			}
		}
		if a := fc.Services.Requests; a != nil && a.Enabled && !set["request-page-listen"] {
			if a.Listen == "" {
				return adminsrv.Config{}, "", fmt.Errorf("%s: services.requests.listen is required", prog)
			}
			*reqListen = a.Listen
		}
		if a := fc.Services.HostList; a != nil && a.Enabled && !set["host-list-every"] {
			d := 5 * time.Minute
			if a.Every != "" {
				var err error
				if d, err = time.ParseDuration(a.Every); err != nil {
					return adminsrv.Config{}, "", fmt.Errorf("%s: services.hostlist.every must be a duration like 5m", prog)
				}
			}
			*hostEvery = d
		}
		if a := fc.Services.Admin; a != nil && !a.Enabled {
			return adminsrv.Config{}, "", fmt.Errorf("%s: the admin service is disabled in %s and there is no other service to run", prog, *cfgPath)
		}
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
	if _, err := adminsrv.ParseProjectURLRules(consoleRules); err != nil {
		return adminsrv.Config{}, "", fmt.Errorf("%s: %w", prog, err)
	}
	if *accEvery < 0 || (*accEvery > 0 && *accEvery < time.Minute) {
		return adminsrv.Config{}, "", fmt.Errorf("%s: --accounts-every must be at least a minute", prog)
	}
	if (*accEvery > 0 || *accRevoke) && *emails == "" {
		return adminsrv.Config{}, "", fmt.Errorf("%s: the accounts service needs --emails-dir (the lists it follows)", prog)
	}
	if *hostEvery < 0 || (*hostEvery > 0 && *hostEvery < time.Minute) {
		return adminsrv.Config{}, "", fmt.Errorf("%s: --host-list-every must be at least a minute", prog)
	}
	if *hostEvery > 0 && *hostList == "" {
		return adminsrv.Config{}, "", fmt.Errorf("%s: --host-list-every needs --host-list (the file to rewrite)", prog)
	}
	if *frontListen != "" {
		if *stateDir == "" {
			return adminsrv.Config{}, "", fmt.Errorf("%s: the front door needs --state-dir", prog)
		}
		if _, _, err := net.SplitHostPort(*frontListen); err != nil {
			return adminsrv.Config{}, "", fmt.Errorf("%s: --front-listen %q is not host:port", prog, *frontListen)
		}
		if *frontProcs < 0 || *frontProcs > 256 {
			return adminsrv.Config{}, "", fmt.Errorf("%s: --front-max-procs must be between 1 and 256", prog)
		}
	}
	if *reqListen != "" {
		if *requests == "" {
			return adminsrv.Config{}, "", fmt.Errorf("%s: the request page needs --requests-dir (where the requests are kept)", prog)
		}
		if _, _, err := net.SplitHostPort(*reqListen); err != nil {
			return adminsrv.Config{}, "", fmt.Errorf("%s: --request-page-listen %q is not host:port", prog, *reqListen)
		}
	}
	if len(authList) == 0 {
		if *cfgPath != "" && !fromStandard {
			return adminsrv.Config{}, "", fmt.Errorf("%s: %w", prog, errNoBackend)
		}
		// The command line has always meant "the header, from the proxy in front".
		authList = []AuthConfig{{Type: "header", Header: *header, SubjectHeader: *subHeader, TrustedProxies: proxies}}
	}
	chain, explicit, err := BuildAuth(authList)
	if err != nil {
		return adminsrv.Config{}, "", fmt.Errorf("%s: %w", prog, err)
	}
	if !isLoopbackAddr(*listen) && !isSocketAddr(*listen) && !explicit {
		return adminsrv.Config{}, "", fmt.Errorf("%s: listening on %s, which is not this machine, needs --trusted-proxy (the addresses allowed to say who is signed in)", prog, *listen)
	}
	return adminsrv.Config{ProjectTemplates: *projectTemplates, ProjectURLs: urlRules, ConsoleURLs: consoleRules, ReposDir: *repos, EmailsDir: *emails, AdminsFile: *admins, HostList: *hostList, RequestsDir: *requests, AuditFile: *audit, SkinSSOLogout: *logout, Auth: chain, Version: Version, Discovery: disc, AccountsEvery: *accEvery, AccountsRevoke: *accRevoke, RequestPageListen: *reqListen, FrontListen: *frontListen, FrontHTTPS: *frontHTTPS, FrontMaxProcs: *frontProcs, StateDir: *stateDir, HostListEvery: *hostEvery, Notify: notify, ChatHook: chatHook}, *listen, nil
}

// BuildAuth turns the configured backends into a chain. explicit says every header backend
// named its trusted proxies (rather than relying on the "this machine" default).
func BuildAuth(list []AuthConfig) (auth.Chain, bool, error) {
	var chain auth.Chain
	explicit := true
	oidcSeen, pageSeen := false, false // oidc and password both own /auth/login
	for i, a := range list {
		switch a.Type {
		case "header":
			name := a.Header
			if name == "" {
				name = "X-Forwarded-Email"
			}
			if !validHeaderName(name) {
				return nil, false, fmt.Errorf("auth %d: %q is not a header name", i+1, name)
			}
			trusted := auth.Loopback
			if len(a.TrustedProxies) == 0 {
				explicit = false
			} else {
				var err error
				if trusted, err = auth.ParsePrefixes(a.TrustedProxies); err != nil {
					return nil, false, fmt.Errorf("auth %d: trusted proxies: %w", i+1, err)
				}
			}
			if a.SubjectHeader != "" && (!validHeaderName(a.SubjectHeader) || strings.EqualFold(a.SubjectHeader, name)) {
				return nil, false, fmt.Errorf("auth %d: %q is not a header name for the subject", i+1, a.SubjectHeader)
			}
			chain = append(chain, &auth.Header{Header: name, SubjectHeader: a.SubjectHeader, Trusted: trusted})
		case "bearer":
			if err := auth.CheckProviderURL(a.Issuer); err != nil {
				return nil, false, fmt.Errorf("auth %d: issuer: %w", i+1, err)
			}
			if a.Audience == "" {
				return nil, false, fmt.Errorf("auth %d: bearer needs an audience (what the tokens are issued for)", i+1)
			}
			if a.JWKSURL != "" {
				if err := auth.CheckProviderURL(a.JWKSURL); err != nil {
					return nil, false, fmt.Errorf("auth %d: jwks_url: %w", i+1, err)
				}
			}
			chain = append(chain, &auth.Bearer{Issuer: a.Issuer, Audience: a.Audience, JWKSURL: a.JWKSURL, RequireVerified: a.RequireEmailVerified, Leeway: 30 * time.Second})
		case "oidc":
			if oidcSeen {
				return nil, false, fmt.Errorf("auth %d: only one oidc backend is supported", i+1)
			}
			if pageSeen {
				return nil, false, fmt.Errorf("auth %d: oidc and password both own the sign-in page: use one of them", i+1)
			}
			oidcSeen, pageSeen = true, true
			secret, err := readSecret("client_secret", a.ClientSecretFile, a.ClientSecretEnv, false)
			if err != nil {
				return nil, false, fmt.Errorf("auth %d: %w", i+1, err)
			}
			key, err := readSecret("session_key", a.SessionKeyFile, a.SessionKeyEnv, true)
			if err != nil {
				return nil, false, fmt.Errorf("auth %d: %w", i+1, err)
			}
			o, err := auth.NewOIDC(&auth.OIDC{Issuer: a.Issuer, ClientID: a.ClientID, ClientSecret: secret, RedirectURL: a.RedirectURL,
				SessionKey: []byte(key), SessionTTL: time.Duration(a.SessionHours) * time.Hour, RequireVerified: a.RequireEmailVerified})
			if err != nil {
				return nil, false, fmt.Errorf("auth %d: %w", i+1, err)
			}
			chain = append(chain, o)
		case "password":
			if pageSeen {
				return nil, false, fmt.Errorf("auth %d: only one of oidc and password can own the sign-in page", i+1)
			}
			pageSeen = true
			if a.UsersFile == "" {
				return nil, false, fmt.Errorf("auth %d: password needs users_file", i+1)
			}
			key, err := readSecret("session_key", a.SessionKeyFile, a.SessionKeyEnv, true)
			if err != nil {
				return nil, false, fmt.Errorf("auth %d: %w", i+1, err)
			}
			pw, err := auth.NewPassword(&auth.Password{Users: &auth.Users{Path: a.UsersFile}, SessionKey: []byte(key),
				SessionTTL: time.Duration(a.SessionHours) * time.Hour, Secure: a.HTTPS})
			if err != nil {
				return nil, false, fmt.Errorf("auth %d: %w", i+1, err)
			}
			chain = append(chain, pw)
		case "token":
			if a.TokensFile == "" {
				return nil, false, fmt.Errorf("auth %d: token needs tokens_file", i+1)
			}
			chain = append(chain, &auth.Tokens{Store: &auth.TokenStore{Path: a.TokensFile}})
		case "":
			return nil, false, fmt.Errorf("auth %d: no type", i+1)
		default:
			return nil, false, fmt.Errorf("auth %d: backend %q is not available yet (only \"header\", \"bearer\", \"oidc\", \"password\" and \"token\" are)", i+1, a.Type)
		}
	}
	if len(chain) == 0 {
		return nil, false, errNoBackend
	}
	return chain, explicit, nil
}

func validHeaderName(s string) bool {
	if s == "" || len(s) > 100 {
		return false
	}
	for _, c := range s {
		if !(c == '-' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
			return false
		}
	}
	return true
}

// isLoopbackAddr says whether a listen address is only reachable from this machine.
func isLoopbackAddr(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.IsLoopback()
}

// RunAdmin parses the flags and runs the administration site until ctx is cancelled.
// It is what `configmagic serve-admin` and `configmagic-server run` both call.
func RunAdmin(ctx context.Context, prog string, args []string, out, errOut io.Writer) error {
	cfg, listen, err := AdminFlags(prog, args, errOut)
	if err != nil {
		return err
	}
	services := []Service{NewAdminService(cfg, listen, out, errOut)}
	if cfg.AccountsEvery > 0 {
		services = append(services, NewAccountsService(cfg, out, errOut))
	}
	if cfg.HostListEvery > 0 {
		services = append(services, NewHostListService(cfg, out, errOut))
	}
	if cfg.FrontListen != "" {
		services = append(services, NewFrontService(cfg, out, errOut))
	}
	if cfg.RequestPageListen != "" {
		services = append(services, NewRequestService(cfg, out, errOut))
	}
	return RunServices(ctx, services...)
}

// multiFlag is a flag that may be given several times.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, " ") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// plainAddress says whether s is just an e-mail address, fit for a mail header.
func plainAddress(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s
}
