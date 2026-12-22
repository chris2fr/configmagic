package server

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

// Template fills a repository that was just made with pages, files and ticket types
// (design/templates.md). With no template it lists them.
func Template(args []string, stdout, stderr io.Writer) int {
	f := flag.NewFlagSet("template", flag.ContinueOnError)
	f.SetOutput(stderr)
	repo := f.String("repo", "", "the new .fossil file")
	user := f.String("user", "", "the person it is made for, as named in the repository")
	name := f.String("name", "", "name of the project (default: the file's name)")
	about := f.String("description", "", "description of the project")
	lang := f.String("lang", "en", "language of the pages: en, fr or ru")
	id := f.String("template", "", "which template")
	if err := f.Parse(args); err != nil {
		return 2
	}
	if *id == "" {
		for _, t := range core.Templates(*lang) {
			fmt.Fprintf(stdout, "%s\t%s\t%s\n", t.ID, t.Name, t.About)
		}
		return 0
	}
	if *repo == "" || *user == "" {
		fmt.Fprintln(stderr, "configmagic-server template: --repo and --user are required")
		return 2
	}
	if *name == "" {
		*name = strings.TrimSuffix(filepath.Base(*repo), ".fossil")
	}
	if err := core.FillRepository(*repo, *user, core.Project{Name: *name, Description: *about}, *id, *lang); err != nil {
		fmt.Fprintln(stderr, "configmagic-server template:", err)
		return 1
	}
	return 0
}
