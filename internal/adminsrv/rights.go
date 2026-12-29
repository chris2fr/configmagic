package adminsrv

import (
	"fmt"

	"github.com/chris2fr/configmagic/internal/core"
)

// Rights says, for every project, how its reader and developer categories stand and, with
// fix, fills those still as made (core.Categories). With categories, every project's ticket
// categories are replaced by the default list (core.DefaultCategories). One line each; false if one could not be
// read or written.
func (s *Server) Rights(fix, categories bool) ([]string, bool) {
	var out []string
	ok := true
	for _, p := range s.projects() {
		repo, err := s.repoFile(p)
		var list []core.Category
		if err == nil {
			list, err = core.Categories(repo, fix)
		}
		if err == nil && categories {
			if err = core.DefaultCategories(repo); err == nil {
				out = append(out, p+": ticket categories set to the default list")
			}
		}
		if err != nil {
			out, ok = append(out, p+": "+err.Error()), false
			continue
		}
		for _, c := range list {
			switch {
			case c.State == "ok":
				out = append(out, fmt.Sprintf("%s: %s ok", p, c.Login))
			case c.State == "set by hand":
				out = append(out, fmt.Sprintf("%s: %s set by hand (%s), left as it is; ours is %s", p, c.Login, c.Caps, c.Ours))
			case fix:
				out = append(out, fmt.Sprintf("%s: %s updated from %q to %s", p, c.Login, c.Caps, c.Ours))
			default:
				out = append(out, fmt.Sprintf("%s: %s would be updated from %q to %s", p, c.Login, c.Caps, c.Ours))
			}
		}
	}
	return out, ok
}
