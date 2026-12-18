package adminsrv

import (
	"fmt"
	"os"
	"strings"
)

// AccountsReport says what ReconcileAccounts did (or, in a dry run, would do).
type AccountsReport struct {
	Projects int      // projects that have an allowed list
	Created  []string // "project: e-mail"
	Revoked  []string // accounts left with no rights because they left the list
	Kept     []string // not on the list but not touched, with the reason
	Failed   []string // "project: e-mail: what went wrong"
}

// ReconcileAccounts makes each project's Fossil accounts follow its allowed list:
//
//   - a person on the list who has no account gets one, with the default rights and a
//     random password nobody ever sees (they sign in through the proxy, see design §5);
//   - an existing account is never changed, renamed or deleted, and a person on no list
//     gets nothing; the wildcard "*@*" creates nothing (there is no one to name);
//   - with revoke, an account whose login is an e-mail address, that is not on the list
//     and not a global administrator, loses all its rights (the account stays, so the
//     history keeps its author); administrators of the project are only reported.
//
// A project with no list file is left completely alone: a missing list is not an empty
// one. The run is safe to repeat. With dry it changes nothing and only reports.
func (s *Server) ReconcileAccounts(dry, revoke bool) (*AccountsReport, error) {
	if s.cfg.EmailsDir == "" {
		return nil, fmt.Errorf("the allowed-e-mail lists are not configured (--emails-dir)")
	}
	r := &AccountsReport{}
	for _, project := range s.projects() {
		if _, err := os.Stat(s.emailsFile(project)); err != nil {
			continue
		}
		r.Projects++
		writeMu.Lock()
		s.reconcileProject(project, dry, revoke, r)
		writeMu.Unlock()
	}
	return r, nil
}

func (s *Server) reconcileProject(project string, dry, revoke bool, r *AccountsReport) {
	list := s.allowedEmails(project)
	on := map[string]bool{}
	for _, e := range list {
		on[e] = true
	}
	s.invalidate(project)
	us, err := s.users(project)
	if err != nil {
		r.Failed = append(r.Failed, project+": cannot read the accounts: "+err.Error())
		return
	}
	have := map[string]bool{}
	for _, u := range us {
		have[strings.ToLower(u.Login)] = true
	}
	for _, e := range list {
		if e == Everyone || !emailRe.MatchString(e) || len(e) > 254 || have[e] {
			continue
		}
		if !dry {
			if ev, detail, err := s.createAccount(project, e, defaultCaps, randomPassword()); err != nil {
				s.audit("accounts", project, ev, e+detail)
				r.Failed = append(r.Failed, project+": "+e+": "+err.Error())
				continue
			}
			s.audit("accounts", project, "user-create", e+" "+defaultCaps)
		}
		r.Created = append(r.Created, project+": "+e)
	}
	if !revoke {
		return
	}
	f, _ := s.repoFile(project)
	for _, u := range us {
		l := strings.ToLower(u.Login)
		if !strings.Contains(l, "@") || on[l] || u.Caps == "" || s.isGlobalAdmin(l) {
			continue
		}
		if strings.ContainsAny(u.Caps, "as") {
			r.Kept = append(r.Kept, project+": "+l+" (administrator not on the list)")
			continue
		}
		if !dry {
			if _, err := runFossil(s.cfg.ReposDir, "user", "capabilities", u.Login, "", "-R", f); err != nil {
				s.failed(project, "revoke rights", err, "")
				r.Failed = append(r.Failed, project+": "+l+": could not remove the rights")
				continue
			}
			s.audit("accounts", project, "user-revoke", l)
		}
		r.Revoked = append(r.Revoked, project+": "+l)
	}
	if !dry {
		s.invalidate(project)
	}
}
