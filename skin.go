package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// runSkin: configmagic skin list | apply [project]
func runSkin(args []string) {
	if len(args) == 0 || args[0] == "list" {
		fmt.Println("Built-in skins:\n  " + strings.Join(core.ListSkins(), "\n  "))
		fmt.Println("\nApply one: configmagic skin apply [project] [--skin NAME] [--lang fr|en|ar] [--sso-logout URL] [--wiki]")
		return
	}
	if args[0] != "apply" {
		die(fmt.Errorf("skin: unknown subcommand %q (use list or apply)", args[0]))
	}
	fs := flag.NewFlagSet("skin apply", flag.ExitOnError)
	name := fs.String("skin", "", "built-in skin (default "+core.DefaultSkin+")")
	dir := fs.String("dir", "", "a folder of skin files instead")
	lang := fs.String("lang", "", "default language: fr, en or ar")
	out := fs.String("sso-logout", "", "sign-out address of your single sign-on proxy")
	wiki := fs.Bool("wiki", false, "also create the starter wiki pages that do not exist")
	repo := fs.String("repo", "", "a repository file (on a server) instead of a project")
	rest := args[1:]
	project := ""
	if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		project, rest = rest[0], rest[1:]
	}
	_ = fs.Parse(rest)
	wd := "."
	if *repo == "" {
		if project != "" {
			d, err := core.GroupDir(project)
			if err != nil {
				die(err)
			}
			wd = d
		}
	}
	msg, err := core.ApplySkin(wd, *repo, core.SkinOptions{Name: *name, Dir: *dir, Lang: *lang, SSOLogout: *out, Wiki: *wiki})
	if err != nil {
		die(err)
	}
	fmt.Println(msg)
}
