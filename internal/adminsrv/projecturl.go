package adminsrv

import (
	"fmt"
	"net/url"
	"strings"
)

// A project's public address is configured by rules, `PATTERN=URL`, tried in order; the
// first whose pattern matches the project name wins. Each side may hold one `*`: in the
// pattern it matches the rest of the name (or all of it), in the URL it is replaced by
// what it matched. Examples, for the project `fossil/essai` and for `terrafrik`:
//
//	fossil/*=https://fossil.configmagic.com/*       ->  https://fossil.configmagic.com/essai
//	*=https://*.configmagic.com/                    ->  https://terrafrik.configmagic.com/
//
// The addresses are shown as links on the administration page ("Open Fossil UI", "Open
// in the ConfigMagic app"), so only plain https addresses are kept (http only on loopback).
type projectURLRule struct {
	exact  bool
	prefix string // the whole name when exact, else what comes before the *
	tmpl   string
}

// ParseProjectURLRules checks the rules once, at start, and rejects a bad one by name.
func ParseProjectURLRules(rules []string) (ProjectURLRules, error) {
	var out ProjectURLRules
	for _, r := range rules {
		pat, tmpl, ok := strings.Cut(r, "=")
		if !ok || pat == "" || tmpl == "" {
			return nil, fmt.Errorf("project address rule %q: write PATTERN=URL", r)
		}
		if strings.Count(pat, "*") > 1 || strings.Count(tmpl, "*") > 1 {
			return nil, fmt.Errorf("project address rule %q: at most one * on each side", r)
		}
		if strings.Contains(pat, "*") && !strings.HasSuffix(pat, "*") {
			return nil, fmt.Errorf("project address rule %q: the * in the pattern must be last", r)
		}
		if !strings.Contains(pat, "*") && strings.Contains(tmpl, "*") {
			return nil, fmt.Errorf("project address rule %q: the address has a * but the pattern does not", r)
		}
		if !safeProjectURL(strings.Replace(tmpl, "*", "x", 1)) {
			return nil, fmt.Errorf("project address rule %q: the address must be plain https (no user name or password)", r)
		}
		rule := projectURLRule{exact: !strings.HasSuffix(pat, "*"), prefix: strings.TrimSuffix(pat, "*"), tmpl: tmpl}
		out = append(out, rule)
	}
	return out, nil
}

func safeProjectURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Host == "" || len(raw) > 2000 {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	h := u.Hostname()
	return u.Scheme == "http" && (h == "localhost" || h == "127.0.0.1" || h == "::1")
}

// projectURL is the public address of a project, or "" when no rule matches.
func (s *Server) projectURL(project string) string {
	if u := s.urlRules.For(project); u != "" {
		return u
	}
	if s.hub && s.cfg.PublicURL != "" { // the hub serves the project itself
		return s.cfg.PublicURL + FossilPrefix + "/" + s.urlName(project)
	}
	return ""
}

// ProjectURLRules are checked rules, in order.
type ProjectURLRules []projectURLRule

// For is the address the rules give a project, or "".
func (rules ProjectURLRules) For(project string) string {
	for _, r := range rules {
		rest := ""
		if r.exact {
			if project != r.prefix {
				continue
			}
		} else {
			after, ok := strings.CutPrefix(project, r.prefix)
			if !ok || after == "" {
				continue
			}
			rest = after
		}
		if !strings.Contains(r.tmpl, "*") {
			if safeProjectURL(r.tmpl) {
				return r.tmpl
			}
			continue
		}
		// a * in the host name takes one plain label; in the path it may take slashes
		_, afterScheme, _ := strings.Cut(r.tmpl, "://")
		hostPart, _, _ := strings.Cut(afterScheme, "/")
		if strings.Contains(hostPart, "*") && strings.Contains(rest, "/") {
			continue
		}
		segs := strings.Split(rest, "/")
		for i := range segs {
			segs[i] = url.PathEscape(segs[i])
		}
		if u := strings.Replace(r.tmpl, "*", strings.Join(segs, "/"), 1); safeProjectURL(u) {
			return u
		}
	}
	return ""
}
