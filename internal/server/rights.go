package server

import (
	"flag"
	"fmt"
	"io"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// RightsCommand checks, and with --fix updates, the categories of every project.
func RightsCommand(args []string, out, errOut io.Writer) int {
	var fix, categories *bool
	cfg, _, err := adminFlags("rights", args, errOut, func(fs *flag.FlagSet) {
		fix = fs.Bool("fix", false, "fill the categories still as made (without it, only say)")
		categories = fs.Bool("categories", false, "replace every project's ticket categories with the default list")
	}, HubConfigFile)
	if err != nil {
		return ExitCode(err, errOut)
	}
	done, err := ownFossilHome()
	if err != nil {
		return ExitCode(err, errOut)
	}
	defer done()
	lines, ok := adminsrv.New(cfg).Rights(*fix, *categories)
	for _, l := range lines {
		fmt.Fprintln(out, l)
	}
	if !ok {
		return 1
	}
	return 0
}
