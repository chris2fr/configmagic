// configmagic: configuration management on top of Fossil SCM.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

var version = "dev" // set with -ldflags "-X main.version=..."

const usage = `configmagic %s: configuration management on Fossil SCM

  gui [--no-open] [--port N]  open the graphical interface in your browser
  init <group> [dir]          create a repository and checkout for a grouping
  list                        list groups on this machine
  add <files...>              track files
  status                      show changed and untracked files
  diff [args]                 show changes
  commit -m <msg>             add/remove files, scan for secrets, commit
  snapshot [msg]              like commit, with a timestamped default message
  log [args]                  history
  rollback <version>          check out an earlier version (clean tree required)
  update                      return to the latest version
  revert [files]              discard uncommitted changes
  ui                          Fossil's own web UI (history, wiki, tickets)
  sync [url]                  push/pull with a remote Fossil server
  fossil <args>               run any raw fossil command

Commits are refused if files look like they contain credentials.
`

func die(err error) {
	fmt.Fprintln(os.Stderr, "configmagic:", err)
	os.Exit(1)
}

// passthrough runs fossil in the current directory with output to the terminal.
func passthrough(args ...string) {
	out, err := runFossil(".", args...)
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
	case "init":
		if len(rest) < 1 {
			die(fmt.Errorf("usage: configmagic init <group> [dir]"))
		}
		dir := ""
		if len(rest) > 1 {
			dir = rest[1]
		}
		d, err := initGroup(rest[0], dir)
		if err != nil {
			die(err)
		}
		fmt.Printf("Created group %q\n  checkout: %s\n", rest[0], d)
	case "list":
		reg := loadRegistry()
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
		out, err := snapshot(".", msg)
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "snapshot":
		out, err := snapshot(".", strings.Join(rest, " "))
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "rollback":
		if len(rest) != 1 {
			die(fmt.Errorf("usage: configmagic rollback <version>"))
		}
		out, err := rollback(".", rest[0])
		fmt.Println(out)
		if err != nil {
			die(err)
		}
	case "add", "diff", "revert", "sync":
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
