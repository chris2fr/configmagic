// configmagic: configuration management on top of Fossil SCM.
package main

import (
	"errors"
	"fmt"
	"github.com/chris2fr/configmagic/internal/core"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var version = "dev" // set with -ldflags "-X main.version=..."

const usage = `configmagic %s: configuration management on Fossil SCM

  gui [--no-open] [--port N]  open the graphical interface in your browser
  discover <https://host/>    ask a ConfigMagic server who it is (sign-in, administration, request access)
  login [flags] <https://host/>  log in to a host behind SSO (Keycloak/OIDC)
  logout <host>               forget the SSO login for a host
  sso                         show SSO logins
  clone <url> [project] [dir] clone a remote Fossil repository into a new project
  init <project> [dir]        create a repository and checkout for a project
  list                        list projects on this machine
  add <files...>              track files
  status                      show changed and untracked files
  diff [args]                 show changes
  commit -m <msg>             add/remove files, scan for secrets, commit
  snapshot [msg]              like commit, with a timestamped default message
  log [args]                  history
  branch [new <name>]         list branches, or create one and switch to it
  switch <branch>             check out another branch
  merge [--integrate] <branch>  merge a branch into the current one (then commit)
  undo                        undo the last merge, update or revert
  rollback <version>          check out an earlier version (clean tree required)
  update                      return to the latest version
  revert [files]              discard uncommitted changes
  ui                          Fossil's own web UI (history, wiki, tickets)
  remote [url]                show or set the remote server
  sync                        push/pull with the remote server
  settings [name [value]]     show or change Fossil settings
  fossil <args>               run any raw fossil command

Commits are refused if files look like they contain credentials.
`

func die(err error) {
	fmt.Fprintln(os.Stderr, "configmagic:", err)
	os.Exit(1)
}

// passthrough runs fossil in the current directory with output to the terminal.
func passthrough(args ...string) {
	out, err := core.RunFossil(".", args...)
	if out != "" {
		fmt.Println(out)
	}
	if err != nil {
		die(err)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Printf(usage, version)
		return
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "gui":
		runGUI(rest)
	case "skin":
		runSkin(rest)
	case "serve-admin":
		runServeAdmin(rest)
	case "serve-console":
		runServeConsole(rest)
	case "init":
		if len(rest) < 1 {
			die(fmt.Errorf("usage: configmagic init <project> [dir]"))
		}
		dir := ""
		if len(rest) > 1 {
			dir = rest[1]
		}
		d, err := core.InitGroup(rest[0], dir)
		if err != nil {
			die(err)
		}
		fmt.Printf("Created project %q\n  checkout: %s\n", rest[0], d)
	case "discover":
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic discover <https://host/>"))
		}
		si, err := core.Discover(rest[0])
		if err != nil {
			die(err)
		}
		fmt.Printf("%s (%s %s)\n  interface versions: %s\n  sign-in: %s", si.Name, si.Server, si.Version, strings.Join(si.API, ", "), si.SignIn.Type)
		if si.SignIn.Issuer != "" {
			fmt.Printf(" at %s (client %s)", si.SignIn.Issuer, si.SignIn.ClientID)
		}
		fmt.Println()
		for _, kv := range [][2]string{{"administration", si.Admin}, {"request access", si.RequestAccess}, {"projects", si.Projects}} {
			if kv[1] != "" {
				fmt.Printf("  %s: %s\n", kv[0], kv[1])
			}
		}
	case "login":
		runLogin(rest)
	case "logout":
		runLogout(rest)
	case "sso":
		runSSOStatus()
	case "clone":
		if len(rest) < 1 {
			die(fmt.Errorf("usage: configmagic clone <url> [project] [dir]"))
		}
		name := strings.TrimSuffix(filepath.Base(strings.TrimRight(rest[0], "/")), ".fossil")
		dir := ""
		if len(rest) > 1 {
			name = rest[1]
		}
		if len(rest) > 2 {
			dir = rest[2]
		}
		d, err := core.CloneGroup(name, rest[0], dir)
		if err != nil {
			die(err)
		}
		fmt.Printf("Cloned into project %q\n  checkout: %s\n", name, d)
	case "remote":
		var out string
		var err error
		if len(rest) == 0 {
			out, err = core.GetRemote(".")
		} else {
			out, err = core.SetRemote(".", rest[0])
		}
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "sync":
		out, err := core.SyncGroup(".")
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "autosync":
		if len(rest) == 1 && rest[0] == "check" {
			failed := false
			for _, s := range core.AutosyncCheck(".") {
				fmt.Printf("%-4s  %s\n", s.Status, s.Name)
				for _, l := range []string{s.Detail, s.Info} {
					if l != "" {
						fmt.Println("      " + l)
					}
				}
				failed = failed || s.Status == "fail"
			}
			if failed {
				os.Exit(1)
			}
			return
		}
		if len(rest) != 1 || (rest[0] != "on" && rest[0] != "off") {
			die(errors.New("usage: configmagic autosync on|off|check"))
		}
		out, err := core.SetAutosync(".", rest[0] == "on")
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "settings":
		passthrough(append([]string{"settings"}, rest...)...)
	case "list":
		reg := core.LoadRegistry()
		names := make([]string, 0, len(reg))
		for n := range reg {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Printf("%s\t%s\n", n, reg[n])
		}
	case "status", "st":
		passthrough("changes")
		passthrough("extras")
	case "commit", "ci":
		msg := ""
		if len(rest) == 2 && rest[0] == "-m" {
			msg = rest[1]
		} else {
			die(fmt.Errorf("usage: configmagic commit -m <message>"))
		}
		out, err := core.Snapshot(".", msg)
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "snapshot":
		out, err := core.Snapshot(".", strings.Join(rest, " "))
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "branch":
		if len(rest) == 0 {
			bs, err := core.ListBranches(".")
			if err != nil {
				die(err)
			}
			for _, b := range bs {
				mark := "  "
				if b.Current {
					mark = "* "
				}
				fmt.Println(mark + b.Name)
			}
		} else if len(rest) == 2 && rest[0] == "new" {
			out, err := core.NewBranch(".", rest[1])
			fmt.Println(out)
			if err != nil {
				die(err)
			}
		} else {
			die(fmt.Errorf("usage: configmagic branch [new <name>]"))
		}
	case "switch":
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic switch <branch>"))
		}
		out, err := core.SwitchBranch(".", rest[0])
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "merge":
		integrate := false
		if len(rest) == 2 && rest[0] == "--integrate" {
			integrate, rest = true, rest[1:]
		}
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic merge [--integrate] <branch>"))
		}
		out, err := core.Merge(".", rest[0], integrate)
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "undo":
		out, err := core.Undo(".")
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "rollback":
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic rollback <version>"))
		}
		out, err := core.Rollback(".", rest[0])
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "add", "diff", "revert":
		passthrough(append([]string{cmd}, rest...)...)
	case "log", "timeline":
		passthrough(append([]string{"timeline"}, rest...)...)
	case "update", "up":
		passthrough(append([]string{"update"}, rest...)...)
	case "ui":
		passthrough("ui")
	case "fossil":
		passthrough(rest...)
	case "version", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		fmt.Printf(usage, version)
	default:
		fmt.Fprintf(os.Stderr, usage, version)
		os.Exit(2)
	}
}
