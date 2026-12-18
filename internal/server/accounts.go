package server

import (
	"context"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/chris2fr/configmagic/internal/adminsrv"
)

// AccountsService keeps the Fossil accounts in step with the allowed-e-mail lists.
type AccountsService struct {
	cfg    adminsrv.Config
	out    io.Writer
	errOut io.Writer
}

// NewAccountsService builds the service; cfg.AccountsEvery is its period.
func NewAccountsService(cfg adminsrv.Config, out, errOut io.Writer) *AccountsService {
	return &AccountsService{cfg: cfg, out: out, errOut: errOut}
}

// Name implements Service.
func (a *AccountsService) Name() string { return "accounts" }

// Run implements Service: one pass at start, then one every period, until ctx is done.
func (a *AccountsService) Run(ctx context.Context) error {
	s := adminsrv.New(a.cfg)
	fmt.Fprintf(a.out, "configmagic accounts every %s\n", a.cfg.AccountsEvery)
	t := time.NewTicker(a.cfg.AccountsEvery)
	defer t.Stop()
	for {
		if r, err := s.ReconcileAccounts(false, a.cfg.AccountsRevoke); err != nil {
			fmt.Fprintln(a.errOut, "accounts:", err)
		} else {
			printReport(a.errOut, r, false, true)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// printReport writes what a pass did; quiet prints nothing when nothing happened.
func printReport(w io.Writer, r *adminsrv.AccountsReport, dry, quiet bool) {
	verb := map[bool]string{false: "", true: "would "}[dry]
	n := len(r.Created) + len(r.Revoked) + len(r.Kept) + len(r.Failed)
	if quiet && n == 0 {
		return
	}
	for _, x := range r.Created {
		fmt.Fprintf(w, "accounts: %screate %s\n", verb, x)
	}
	for _, x := range r.Revoked {
		fmt.Fprintf(w, "accounts: %sremove the rights of %s\n", verb, x)
	}
	for _, x := range r.Kept {
		fmt.Fprintf(w, "accounts: kept %s\n", x)
	}
	for _, x := range r.Failed {
		fmt.Fprintf(w, "accounts: FAILED %s\n", x)
	}
	if !quiet {
		fmt.Fprintf(w, "accounts: %d project(s) with a list; %d to create, %d to revoke, %d kept, %d failed\n", r.Projects, len(r.Created), len(r.Revoked), len(r.Kept), len(r.Failed))
	}
}

// AccountsSync is `configmagic-server accounts sync`: one pass, for cron or CI. It takes
// the flags of run plus --dry-run and --revoke, and returns the exit code.
func AccountsSync(args []string, out, errOut io.Writer) int {
	var dry, revoke *bool
	cfg, _, err := adminFlags("accounts sync", args, errOut, func(fs *flag.FlagSet) {
		dry = fs.Bool("dry-run", false, "only say what would be done")
		revoke = fs.Bool("revoke", false, "also remove the rights of e-mail accounts that are on no list")
	})
	if err != nil {
		return ExitCode(err, errOut)
	}
	r, err := adminsrv.New(cfg).ReconcileAccounts(*dry, *revoke || cfg.AccountsRevoke)
	if err != nil {
		return ExitCode(err, errOut)
	}
	printReport(out, r, *dry, false)
	if len(r.Failed) > 0 {
		return 1
	}
	return 0
}
