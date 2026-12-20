package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// runSkin: configmagic skin list | apply | status | restore [project]
func runSkin(args []string) {
	if len(args) == 0 || args[0] == "list" {
		fmt.Println("Built-in skins:\n  " + strings.Join(core.ListSkins(), "\n  "))
		fmt.Println("\nApply one: configmagic skin apply [project] [--skin NAME] [--lang fr|en|ar] [--sso-logout URL] [--wiki] [--index-page PATH] [--dry-run]\n  configmagic skin status [project]   what is applied, and whether it is current\n  configmagic skin restore [project]  put back the skin that was there before")
		return
	}
	if args[0] != "apply" && args[0] != "status" && args[0] != "restore" {
		die(fmt.Errorf("skin: unknown subcommand %q (use list, apply, status or restore)", args[0]))
	}
	fs := flag.NewFlagSet("skin "+args[0], flag.ExitOnError)
	index := fs.String("index-page", "", "also set what / shows, a path on the project such as /wiki?name=en/Index")
	dry := fs.Bool("dry-run", false, "apply: only say what would change")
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
	opts := core.SkinOptions{Name: *name, Dir: *dir, Lang: *lang, SSOLogout: *out, Wiki: *wiki, DryRun: *dry, IndexPage: *index}
	switch args[0] {
	case "restore":
		msg, err := core.SkinRestore(wd, *repo)
		if err != nil {
			die(err)
		}
		fmt.Println(msg)
		return
	case "status":
		st, err := core.SkinStatus(wd, *repo, opts)
		if err != nil {
			die(err)
		}
		switch {
		case !st.Applied:
			fmt.Println("No skin applied with ConfigMagic (Fossil's own skin, or one set by hand).")
		case st.UpToDate:
			fmt.Printf("%s v%s (%s), applied %s: up to date.\n", st.Skin, st.Version, st.Lang, st.At)
		case st.Newer:
			fmt.Printf("%s v%s (%s), applied %s: newer than this program's v%s. Update ConfigMagic; do not run skin apply with this version, it would go back to v%s.\n", st.Skin, st.Version, st.Lang, st.At, st.Latest, st.Latest)
		default:
			fmt.Printf("%s v%s (%s), applied %s: the program has v%s or changed files; run skin apply to update.\n", st.Skin, st.Version, st.Lang, st.At, st.Latest)
		}
		if st.IndexPage != "" {
			fmt.Println("The project's / shows " + st.IndexPage + " (set by skin apply).")
		}
		if st.Edited {
			fmt.Println("Someone edited the skin since it was applied; applying again replaces those edits (they go to the backup).")
		}
		if st.HasBackup {
			fmt.Println("A backup of the previous skin exists (skin restore), from " + st.BackupAt + ".")
		}
		return
	}
	msg, err := core.ApplySkin(wd, *repo, opts)
	if err != nil {
		die(err)
	}
	fmt.Println(msg)
}
