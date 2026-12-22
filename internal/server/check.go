package server

import (
	"fmt"
	"github.com/chris2fr/configmagic/internal/auth"
	"io"
	"os"
	"path/filepath"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// Check reads the configuration exactly as `run` would, then looks at what it points to,
// and prints what the server would do. It starts nothing and changes nothing. The first
// result is false when something would stop the server or leave it unable to work.
func Check(args []string, out, errOut io.Writer) (bool, error) {
	cfg, listen, err := AdminFlags("check", args, errOut)
	if err != nil {
		return false, err
	}
	ok := true
	say := func(good bool, format string, a ...any) {
		mark := "ok   "
		if !good {
			mark, ok = "FAIL ", false
		}
		fmt.Fprintf(out, "%s%s\n", mark, fmt.Sprintf(format, a...))
	}
	fmt.Fprintf(out, "service admin, listening on %s\n", listen)
	n := 0
	_ = filepath.WalkDir(cfg.ReposDir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && filepath.Ext(p) == ".fossil" {
			n++
		}
		return nil
	})
	say(n > 0, "repositories: %s (%d .fossil files)", cfg.ReposDir, n)
	if n > 0 {
		if s := adminsrv.New(cfg); s != nil {
			for _, p := range s.PublicByDefault() {
				fmt.Fprintf(out, "WARN %s: anyone may read it without signing in, because Fossil opens every new repository and nobody has chosen otherwise. Close it, or confirm it is public, under \"Who can see this project\" on the administration site\n", p)
			}
		}
	}
	dirOK := func(label, p string) {
		if p == "" {
			fmt.Fprintf(out, "skip %s: not set\n", label)
			return
		}
		st, err := os.Stat(p)
		say(err == nil && st.IsDir(), "%s: %s", label, p)
	}
	fileOK := func(label, p string) {
		if p == "" {
			fmt.Fprintf(out, "skip %s: not set\n", label)
			return
		}
		st, err := os.Stat(p)
		say(err == nil && !st.IsDir(), "%s: %s", label, p)
	}
	dirOK("allowed e-mail lists", cfg.EmailsDir)
	fileOK("administrators", cfg.AdminsFile)
	dirOK("access requests", cfg.RequestsDir)
	if cfg.FrontListen != "" {
		fmt.Fprintf(out, "service front, listening on %s\n", cfg.FrontListen)
		dirOK("state folder (Fossil scripts and home)", cfg.StateDir)
	}
	for _, f := range []struct{ label, p string }{{"host list", cfg.HostList}, {"audit log", cfg.AuditFile}} {
		if f.p == "" {
			fmt.Fprintf(out, "skip %s: not set\n", f.label)
			continue
		}
		st, err := os.Stat(filepath.Dir(f.p))
		say(err == nil && st.IsDir(), "%s: %s (its folder must exist)", f.label, f.p)
	}
	if cfg.AdminsFile == "" {
		say(false, "no administrators file: nobody can administer a project they have no Fossil admin account in")
	}
	say(cfg.Auth != nil, "sign-in backends: %s", cfg.Auth.Name())
	if c, ok := cfg.Auth.(auth.Chain); ok {
		for _, b := range c {
			if pw, ok := b.(*auth.Password); ok {
				l, err := pw.Users.List()
				say(err == nil && len(l) > 0, "password users: %s (%d user(s); add with \"configmagic-server users add\")", pw.Users.Path, len(l))
				if err != nil {
					fmt.Fprintf(out, "     %v\n", err)
				}
			}
		}
	}
	if rules, err := adminsrv.ParseProjectURLRules(cfg.ProjectURLs); err == nil && len(rules) > 0 {
		fmt.Fprintf(out, "ok   %d project address rule(s)\n", len(rules))
	}
	return ok, nil
}
