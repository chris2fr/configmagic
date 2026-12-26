package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/sso"
	"golang.org/x/term"
)

func hostOf(arg string) (string, error) {
	if strings.Contains(arg, "://") {
		u, err := url.Parse(arg)
		if err != nil || u.Host == "" {
			return "", fmt.Errorf("cannot read a host from %q", arg)
		}
		return u.Host, nil
	}
	if arg == "" {
		return "", fmt.Errorf("a host or URL is required")
	}
	return arg, nil
}

// readFossilPassword gets the Fossil account password from the environment, a
// terminal prompt (no echo) or, for scripts, the first line of standard input.
func readFossilPassword(user, host string) string {
	if p := os.Getenv("CONFIGMAGIC_FOSSIL_PASSWORD"); p != "" {
		return p
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Fprintf(os.Stderr, "Fossil password for %s on %s (empty keeps the stored one): ", user, host)
		b, _ := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		return string(b)
	}
	return ""
}

func runLogin(args []string) {
	fs := flag.NewFlagSet("login", flag.ExitOnError)
	issuer := fs.String("issuer", "", "OIDC issuer URL, e.g. https://keycloak.example/realms/main")
	client := fs.String("client-id", "", "public client with the device authorization grant enabled")
	scopes := fs.String("scopes", "", `scopes (default "openid")`)
	bearer := fs.String("bearer", "", `token to send: "access_token" (default) or "id_token"`)
	fuser := fs.String("fossil-user", "", "your Fossil account name on that host")
	noOpen := fs.Bool("no-browser", false, "do not open a browser")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: configmagic login [flags] [https://host/]   (no address: "+core.DefaultServer+")")
		fs.PrintDefaults()
	}
	_ = fs.Parse(args)
	// With no address, the build's default server (if it has one) is used.
	target := core.DefaultServer
	if fs.NArg() == 1 {
		target = fs.Arg(0)
	} else if fs.NArg() != 0 || target == "" {
		fs.Usage()
		os.Exit(2)
	}
	host, err := hostOf(target)
	if err != nil {
		die(err)
	}
	st := core.SSOStore()
	// Nothing about the login service said: a hub connects this program itself, so that the
	// sign-in in the browser is the only one.
	if *issuer == "" && *client == "" && *scopes == "" && *bearer == "" && *fuser == "" {
		view, offered, err := core.StartAppSignIn(target, func(page string) {
			fmt.Println("Approve this program in the browser:")
			fmt.Println(page)
			if !*noOpen {
				openBrowser(page)
			}
		})
		if err != nil {
			die(err)
		}
		if offered {
			if view.Active {
				view = core.WaitLogin()
			}
			if !view.Done {
				die(fmt.Errorf("%s", view.Error))
			}
			loggedIn(st, host)
			return
		}
	}
	e, _ := st.Get(host)
	set := func(dst *string, v string) {
		if v != "" {
			*dst = v
		}
	}
	// what the server says, before what the build carries
	if (e.Issuer == "" && *issuer == "") || (e.ClientID == "" && *client == "") {
		i, c := core.ServerSignIn(target)
		if e.Issuer == "" {
			e.Issuer = i
		}
		if e.ClientID == "" && i != "" && i == firstNonEmpty(*issuer, e.Issuer) {
			e.ClientID = c
		}
	}
	if e.Issuer == "" && *issuer == "" && host == hostOrEmpty(core.DefaultServer) {
		e.Issuer = core.DefaultIssuer // the build's default server comes with its login service
	}
	if e.ClientID == "" && *client == "" && host == hostOrEmpty(core.DefaultServer) {
		e.ClientID = core.DefaultClientID
	}
	set(&e.Issuer, *issuer)
	set(&e.ClientID, *client)
	set(&e.Scopes, *scopes)
	set(&e.Bearer, *bearer)
	set(&e.FossilUser, *fuser)
	if e.Issuer == "" || e.ClientID == "" {
		die(fmt.Errorf("first login to %s needs --issuer and --client-id", host))
	}
	if e.FossilUser != "" {
		if p := readFossilPassword(e.FossilUser, host); p != "" {
			e.FossilPassword = p
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	err = sso.DeviceLogin(ctx, st, host, e, func(code, uri, full string) {
		fmt.Print(sso.Announcement(code, uri, full))
		if full != "" && !*noOpen {
			openBrowser(full)
		}
	}, func(code, uri, full string, left time.Duration) {
		where := uri
		if full != "" {
			where = full
		}
		fmt.Printf("Still waiting (%s left). Open %s and approve; the code is %s.\n", left.Round(time.Second), where, code)
		fmt.Println(sso.SignOutHint)
	})
	if err != nil {
		die(err)
	}
	loggedIn(st, host)
}

// loggedIn says that it worked, and where what was received is kept.
func loggedIn(st *sso.Store, host string) {
	fmt.Printf("Logged in to %s.\n", host)
	switch st.Where(host) {
	case "keychain":
		fmt.Println("The tokens and the Fossil password are kept in your operating system's keychain.")
	case "file":
		fmt.Printf("No keychain in use: the tokens are kept in %s, readable by you only. (CONFIGMAGIC_KEYRING=require refuses this.)\n", filepath.Join(core.HomeDir(), "sso.json"))
	}
}

func runLogout(args []string) {
	if len(args) != 1 {
		die(fmt.Errorf("usage: configmagic logout <host or URL>"))
	}
	host, err := hostOf(args[0])
	if err != nil {
		die(err)
	}
	if err := core.SSOLogout(host); err != nil {
		die(err)
	}
	fmt.Printf("Removed the SSO login and stored credentials for %s.\n", host)
}

func runSSOStatus() {
	st := core.SSOStore()
	hosts := st.Hosts()
	if len(hosts) == 0 {
		fmt.Println("No SSO logins. Use: configmagic login --issuer URL --client-id ID https://host/")
		return
	}
	names := make([]string, 0, len(hosts))
	for h := range hosts {
		names = append(names, h)
	}
	sort.Strings(names)
	r := bufio.NewWriter(os.Stdout)
	defer r.Flush()
	for _, h := range names {
		e := hosts[h]
		state := "token expires " + e.Expiry.Local().Format("2006-01-02 15:04")
		switch {
		case e.AccessToken == "":
			state = "not logged in"
		case time.Now().After(e.Expiry) && e.RefreshToken != "":
			state = "token expired (will refresh)"
		case time.Now().After(e.Expiry):
			state = "token expired; log in again"
		}
		pw := "no Fossil password stored"
		if e.FossilPassword != "" {
			pw = "Fossil password stored"
		}
		where := ""
		if w := st.Where(h); w == "keychain" {
			where = "\n  secrets kept in the operating system's keychain"
		} else if w == "file" {
			where = "\n  secrets kept in " + filepath.Join(core.HomeDir(), "sso.json") + " (no keychain in use; readable by you only)"
		}
		fmt.Fprintf(r, "%s\n  issuer: %s  client: %s\n  fossil user: %s (%s)\n  %s%s\n", h, e.Issuer, e.ClientID, firstNonEmpty(e.FossilUser, "-"), pw, state, where)
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func hostOrEmpty(u string) string {
	h, err := hostOf(u)
	if err != nil {
		return ""
	}
	return h
}
