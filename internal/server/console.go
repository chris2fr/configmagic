package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
	"github.com/chris2fr/configmagic/internal/auth"
	"github.com/chris2fr/configmagic/internal/console"
)

// ConsoleConfigFile is read by the console when it is given no --config.
var ConsoleConfigFile = "/etc/configmagic/console.json"

// consoleFileConfig is that file. The console's own settings only: it signs nobody in.
type consoleFileConfig struct {
	Repos      string   `json:"repos"`
	EmailsDir  string   `json:"emails_dir"`
	Admins     string   `json:"admins"`
	StateDir   string   `json:"state_dir"`
	Listen     string   `json:"listen"`
	UserHeader string   `json:"user_header"`
	Audit      string   `json:"audit"`
	ProjectURL []string `json:"project_urls"`
	AccessURL  []string `json:"access_urls"`
	AdminURL   []string `json:"admin_urls"`
	MaxFileMB  int64    `json:"max_file_mb"`
	MaxCopyMB  int64    `json:"max_copy_mb"`
	MaxTotalMB int64    `json:"max_total_mb"`
	ReserveMB  int64    `json:"reserve_mb"`
}

// consoleFile fills, from the file, the flags the command line left alone.
func consoleFile(f *flag.FlagSet, path string, errOut io.Writer) error {
	if path == "" {
		if _, err := os.Stat(ConsoleConfigFile); errors.Is(err, os.ErrNotExist) {
			return nil
		}
		path = ConsoleConfigFile
		fmt.Fprintf(errOut, "%s: reading %s\n", f.Name(), path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var c consoleFileConfig
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	set := map[string]bool{}
	f.Visit(func(x *flag.Flag) { set[x.Name] = true })
	values := map[string][]string{"repos": {c.Repos}, "emails-dir": {c.EmailsDir}, "admins": {c.Admins}, "state-dir": {c.StateDir},
		"listen": {c.Listen}, "user-header": {c.UserHeader}, "audit": {c.Audit},
		"project-url": c.ProjectURL, "access-url": c.AccessURL, "admin-url": c.AdminURL}
	for name, n := range map[string]int64{"max-file-mb": c.MaxFileMB, "max-copy-mb": c.MaxCopyMB, "max-total-mb": c.MaxTotalMB, "reserve-mb": c.ReserveMB} {
		if n != 0 {
			values[name] = []string{strconv.FormatInt(n, 10)}
		}
	}
	for name, list := range values {
		for _, v := range list {
			if v != "" && !set[name] {
				if err := f.Set(name, v); err != nil {
					return fmt.Errorf("%s: %s: %w", path, name, err)
				}
			}
		}
	}
	return nil
}

// RunConsole runs the console (working copies on the server, design/console.md) until ctx is
// cancelled. It is `configmagic serve-console` and `configmagic-server console`.
func RunConsole(ctx context.Context, prog string, args []string, out, errOut io.Writer) error {
	f := flag.NewFlagSet(prog, flag.ContinueOnError)
	f.SetOutput(errOut)
	cfgPath := f.String("config", "", "JSON configuration file, its keys the flags written with _ (default: "+ConsoleConfigFile+" when it is there; a flag wins)")
	var cfg console.Config
	var admin adminsrv.Config
	f.StringVar(&admin.ReposDir, "repos", "", "folder of the .fossil repositories (required)")
	f.StringVar(&admin.EmailsDir, "emails-dir", "", "folder of <project>.txt allowed-e-mail lists (required)")
	f.StringVar(&admin.AdminsFile, "admins", "", "file of global administrators, one e-mail per line")
	f.StringVar(&cfg.StateDir, "state-dir", "", "folder the console keeps its working copies in (required)")
	listen := f.String("listen", "", "unix:/path/to/socket, or 127.0.0.1:PORT (required)")
	header := f.String("user-header", "X-Forwarded-Email", "header the sign-in proxy fills with the e-mail")
	var fossilURLs, accessURLs, adminURLs multiFlag
	f.Var(&fossilURLs, "project-url", "PATTERN=URL, repeatable: a project's own pages, linked from the console (e.g. '*=https://fossil.example.org/*')")
	f.Var(&accessURLs, "access-url", "PATTERN=URL, repeatable: where to ask for access to a project (e.g. '*=https://access.example.org/?project=*')")
	f.Var(&adminURLs, "admin-url", "PATTERN=URL, repeatable: a project's page on the administration site, linked for its administrators (e.g. '*=https://admin.example.org/*')")
	f.StringVar(&cfg.Audit, "audit", "", "file every change is appended to")
	maxFile := f.Int64("max-file-mb", 5, "largest file written, in MB")
	maxCopy := f.Int64("max-copy-mb", 200, "largest working copy, in MB")
	maxTotal := f.Int64("max-total-mb", 1024, "all working copies together, in MB")
	reserve := f.Int64("reserve-mb", 500, "free disk space to leave, in MB")
	if err := f.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ErrHelp
		}
		return ErrUsage
	}
	if err := consoleFile(f, *cfgPath, errOut); err != nil {
		return fmt.Errorf("%s: %w", prog, err)
	}
	for name, v := range map[string]string{"repos": admin.ReposDir, "emails-dir": admin.EmailsDir, "state-dir": cfg.StateDir, "listen": *listen} {
		if v == "" {
			return fmt.Errorf("%s: --%s is required", prog, name)
		}
	}
	cfg.MaxFile, cfg.MaxCopy, cfg.MaxTotal, cfg.Reserve = *maxFile<<20, *maxCopy<<20, *maxTotal<<20, *reserve<<20

	var rules [3]adminsrv.ProjectURLRules
	for i, list := range []multiFlag{fossilURLs, accessURLs, adminURLs} {
		var err error
		if rules[i], err = adminsrv.ParseProjectURLRules(list); err != nil {
			return fmt.Errorf("%s: %w", prog, err)
		}
	}

	network, address := "tcp", *listen
	if p, unix := strings.CutPrefix(*listen, "unix:"); unix {
		network, address = "unix", p
	} else if !isLoopbackAddr(address) {
		return fmt.Errorf("%s: --listen must be a Unix socket or an address of this machine", prog)
	}
	admin.Auth = &auth.Header{Header: *header, Trusted: auth.Loopback}

	// Fossil keeps its own settings in the home folder: give it one inside the state folder, so
	// that nothing of whoever started the service is read.
	home, err := filepath.Abs(filepath.Join(cfg.StateDir, "home"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return err
	}
	_ = os.Setenv("HOME", home)
	_ = os.Setenv("FOSSIL_HOME", home)

	access := adminsrv.New(admin)
	cfg.Links = func(email, project string) console.Links {
		l := console.Links{Fossil: rules[0].For(project), Access: rules[1].For(project), Visibility: access.Visibility(project)}
		if u := rules[2].For(project); u != "" && access.MayAdminister(email, project) {
			l.Admin = u
		}
		return l
	}
	cfg.Version = Version
	c, err := console.New(cfg, access)
	if err != nil {
		return err
	}
	if network == "unix" {
		if st, err := os.Lstat(address); err == nil && st.Mode()&fs.ModeSocket != 0 {
			_ = os.Remove(address) // left by a stop that did not tidy up
		}
	}
	ln, err := net.Listen(network, address)
	if err != nil {
		return err
	}
	if network == "unix" {
		// the proxy reaches it through the service's group, nobody else
		if err := os.Chmod(address, 0o660); err != nil {
			return err
		}
	}
	go func() {
		for {
			c.Tidy()
			select {
			case <-ctx.Done():
				return
			case <-time.After(24 * time.Hour):
			}
		}
	}()
	// who is asking: the proxy's header, from this machine. Over a Unix socket a peer has no
	// address; the socket's rights have already said who may connect.
	handler := c.Handler(func(r *http.Request) (string, bool) {
		if network == "unix" {
			r.RemoteAddr = "127.0.0.1:0"
		}
		id, err := admin.Auth.Identity(r)
		if err != nil || id == nil || id.Email == "" {
			return "", false
		}
		return id.Email, true
	})
	fmt.Fprintln(out, "configmagic console on "+*listen)
	return serveHTTP(ctx, ln, handler)
}
