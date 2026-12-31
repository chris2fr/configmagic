// configmagic: configuration management on top of Fossil SCM.
package main

import (
	"errors"
	"fmt"
	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/release"
	"github.com/chris2fr/configmagic/internal/server"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var version = release.Dev // releases set it with -ldflags "-X main.version=..."

const usage = `configmagic %s: configuration management on Fossil SCM

  cli <command>               the same commands, never opening a window ("cmcli" for short)
  webapp [--no-open] [--port N]  open the graphical interface in your browser (also: gui)
  deskapp                     open the desktop app, where it is installed (also: desktop)
  hub [flags]                 run the server for many projects and people ("hub -h" lists the flags)
  discover <https://host/>    ask a Configmagic server who it is (sign-in, administration, request access)
  login [flags] <https://host/>  log in to a host behind SSO (Keycloak/OIDC)
  logout <host>               forget the SSO login for a host
  sso                         show SSO logins
  clone <url> [project] [dir] clone a remote Fossil repository into a new project
  init <project> [dir]        create a repository and checkout for a project; --template servers|estate|operations|client|office
                              starts it with pages and files, --lang en|fr|ru says in which language
  list                        list projects on this machine
  example [project] [dir]     a project filled with an invented example of configuration management (--lang en|fr)
  fossipher <args...>         run fossipher, Fossil with encrypted repositories, with the key
  my-key                      the key of an encrypted "me", to keep a copy of
  inventory [--csv]           computers, servers, changes, incidents… of this project, what is due first
  add <files...>              track files
  status                      show changed and new files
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
  push | pull                 only send, or only receive
  autosync on|off|check       sync by itself on each commit, or check that it can
  skin                        see or change the look of a project's Fossil pages
  settings [name [value]]     show or change Fossil settings
  fossil <args>               run any raw fossil command

Commits are refused if files look like they contain credentials.
`

func die(err error) {
	msg := err.Error()
	if strings.Contains(msg, "not within an open check-out") { // Fossil's words
		msg = "this folder is not a project. Go into a project's folder (\"configmagic list\" shows them), or start one with \"configmagic init <project>\""
	}
	fmt.Fprintln(os.Stderr, "configmagic:", msg)
	os.Exit(1)
}

// show prints what a command answered, or stops with its error, which already holds that answer.
func show(out string, err error) {
	if err != nil {
		die(err)
	}
	if out != "" {
		fmt.Println(out)
	}
}

// passthrough runs fossil in the current directory with output to the terminal.
func passthrough(args ...string) { show(core.RunFossil(".", args...)) }

const noRemote = "no server address is set for this project. Set it with: configmagic remote <https://host/project>"

// status says what is changed and what is new, in that order.
func status() {
	changed, err := core.RunFossil(".", "changes")
	if err != nil {
		die(err)
	}
	extra, err := core.RunFossil(".", "extras")
	if err != nil {
		die(err)
	}
	if changed == "" && extra == "" {
		fmt.Println("Nothing to commit.")
	}
	if changed != "" {
		fmt.Println(changed)
	}
	for _, f := range strings.Split(extra, "\n") {
		if f != "" {
			fmt.Printf("%-10s %s\n", "NEW", f)
		}
	}
}

// helpFor is the lines of the usage about one command ("" when there is none).
func helpFor(cmd string) string {
	var out []string
	for _, l := range strings.Split(usage, "\n") {
		if f := strings.Fields(l); strings.HasPrefix(l, "  ") && len(f) > 0 && f[0] == cmd {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func main() {
	args := os.Args[1:]
	if code, was := asNamed(os.Args[0], args); was {
		os.Exit(code)
	}
	args, cli := cliArgs(os.Args[0], args)
	if len(args) == 0 {
		if cli {
			fmt.Printf(usage, version)
			return
		}
		noArguments(func() { fmt.Printf(usage, version); fmt.Print(startHint) })
		return
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "gui", "webapp", "sync", "push", "pull", "clone", "autosync":
		core.UpgradeHub()
	}
	switch cmd {
	case "webapp", "gui":
		runGUI(rest)
	case "deskapp", "desktop": // "desktop" was its name in v0.6.12
		if err := openDesktop(rest); err != nil {
			die(err)
		}
	case "hub":
		os.Exit(server.HubMain(version, rest, os.Stdout, os.Stderr))
	case "skin":
		runSkin(rest)
	case "serve-admin":
		runServeAdmin(rest)
	case "serve-console":
		runServeConsole(rest)
	case "init":
		template, lang := "", "en"
		if len(rest) > 0 && rest[len(rest)-1] == "--plain" { // "me" not encrypted
			core.KeepMePlain()
			rest = rest[:len(rest)-1]
		}
		for len(rest) > 1 && (rest[len(rest)-2] == "--template" || rest[len(rest)-2] == "--lang") {
			if rest[len(rest)-2] == "--template" {
				template = rest[len(rest)-1]
			} else {
				lang = rest[len(rest)-1]
			}
			rest = rest[:len(rest)-2]
		}
		if len(rest) < 1 || len(rest) > 2 || strings.HasPrefix(rest[0], "-") {
			for _, t := range core.Templates("en") {
				fmt.Fprintf(os.Stderr, "  %-9s %s: %s\n", t.ID, t.Name, t.About)
			}
			die(fmt.Errorf("usage: configmagic init <project> [dir] [--template <one of those above>] [--lang en|fr|ru]"))
		}
		dir := ""
		if len(rest) > 1 {
			dir = rest[1]
		}
		d, err := core.InitFrom(rest[0], dir, template, lang)
		if err != nil {
			die(err)
		}
		fmt.Printf("Created project %q\n  checkout: %s\n", rest[0], d)
	case "example":
		lang := "en"
		if len(rest) > 1 && rest[len(rest)-2] == "--lang" {
			lang, rest = rest[len(rest)-1], rest[:len(rest)-2]
		}
		if len(rest) > 2 || (len(rest) > 0 && strings.HasPrefix(rest[0], "-")) {
			die(fmt.Errorf("usage: configmagic example [project] [dir] [--lang en|fr]"))
		}
		name, dir := "example", ""
		if len(rest) > 0 {
			name = rest[0]
		}
		if len(rest) > 1 {
			dir = rest[1]
		}
		d, err := core.Example(name, dir, lang, time.Now())
		if err != nil {
			die(err)
		}
		fmt.Printf("Created project %q, an invented example of configuration management\n  checkout: %s\n  repository: %s\n", name, d, filepath.Join(core.HomeDir(), "repos", name+".fossil"))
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
		name := core.CloneName(rest[0])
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
		if err == nil && len(rest) == 0 && strings.TrimSpace(out) == "off" {
			out = noRemote
		}
		show(out, err)
	case "push", "pull":
		if r, err := core.GetRemote("."); err == nil && strings.TrimSpace(r) == "off" {
			die(errors.New(noRemote))
		}
		show(core.Transfer(".", cmd))
	case "sync":
		if r, err := core.GetRemote("."); err == nil && strings.TrimSpace(r) == "off" {
			die(errors.New(noRemote))
		}
		show(core.SyncGroup("."))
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
		show(out, err)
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
	case "inventory":
		csv := len(rest) == 1 && rest[0] == "--csv"
		if len(rest) > 0 && !csv {
			die(fmt.Errorf("usage: configmagic inventory [--csv]"))
		}
		items, err := core.Inventory(".", time.Now())
		if err != nil {
			die(err)
		}
		if csv {
			fmt.Print(core.InventoryCSV(items))
			break
		}
		for _, it := range items {
			due := "          "
			if it.Due != "" {
				due = it.Due
			}
			note := strings.TrimSpace(it.Status + " " + it.Responsible)
			switch {
			case it.BadDate != "":
				note = "date not understood: " + it.BadDate
			case it.Due != "" && it.Days < 0:
				note = strings.TrimSpace("PASSED " + note)
			}
			fmt.Printf("%s  %-12s  %-30s  %s\n", due, it.Kind, it.Name, note)
		}
	case "status", "st":
		status()
	case "commit", "ci":
		msg := ""
		if len(rest) == 2 && rest[0] == "-m" {
			msg = rest[1]
		} else {
			die(fmt.Errorf("usage: configmagic commit -m <message>"))
		}
		out, err := core.Snapshot(".", msg)
		show(out, err)
	case "snapshot":
		out, err := core.Snapshot(".", strings.Join(rest, " "))
		show(out, err)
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
			show(out, err)
		} else {
			die(fmt.Errorf("usage: configmagic branch [new <name>]"))
		}
	case "switch":
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic switch <branch>"))
		}
		out, err := core.SwitchBranch(".", rest[0])
		show(out, err)
	case "merge":
		integrate := false
		if len(rest) == 2 && rest[0] == "--integrate" {
			integrate, rest = true, rest[1:]
		}
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic merge [--integrate] <branch>"))
		}
		out, err := core.Merge(".", rest[0], integrate)
		show(out, err)
	case "undo":
		out, err := core.Undo(".")
		if err == nil && out == "" {
			out = "Nothing to undo."
		}
		show(out, err)
	case "rollback":
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic rollback <version>"))
		}
		out, err := core.Rollback(".", rest[0])
		show(out, err)
	case "revert":
		out, err := core.RunFossil(".", append([]string{"revert"}, rest...)...)
		if err == nil && out == "" {
			out = "Nothing to revert: no file has changed."
		}
		show(out, err)
	case "add", "diff":
		passthrough(append([]string{cmd}, rest...)...)
	case "log", "timeline":
		passthrough(append([]string{"timeline"}, rest...)...)
	case "update", "up":
		passthrough(append([]string{"update"}, rest...)...)
	case "ui":
		passthrough("ui")
	case "fossil":
		passthrough(rest...)
	case "fossipher":
		show(core.RunFossipher(".", rest...))
	case "my-key":
		// to keep a copy of, away from this computer: without it an encrypted "me" is lost
		key, err := core.MyKey()
		if err != nil {
			die(err)
		}
		fmt.Println(key)
	case "version", "--version":
		fmt.Println(version)
	case "help", "-h", "--help":
		if len(rest) > 0 {
			if h := helpFor(rest[0]); h != "" {
				fmt.Println(h)
				return
			}
			die(fmt.Errorf("no command is called %q. \"configmagic help\" lists them", rest[0]))
		}
		fmt.Printf(usage, version)
	default:
		fmt.Fprintf(os.Stderr, usage, version)
		os.Exit(2)
	}
}
