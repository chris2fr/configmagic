package adminsrv

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// searchHits is how many of each kind a search gives at most.
const searchHits = 30

type hit struct {
	Kind  string `json:"kind"` // ticket, page, thread, file, download, checkin
	ID    string `json:"id"`   // a ticket, thread or check-in; else the name of the page or file
	Title string `json:"title"`
	About string `json:"about,omitempty"`
}

// what a search reads of the files: text of these kinds, none bigger than this, so many at most
const (
	searchFileSize = 200_000
	searchFileRead = 400
)

var searchFileKinds = []string{"md", "txt", "wiki", "yml", "yaml", "toml", "ini", "conf", "nix", "csv", "json", "sh"}

// filesWith gives the trunk's text files that hold q, each with q as its text. The database
// folds only ASCII letters, so q is also looked for as typed.
func (r *repoReader) filesWith(q string) (map[string]string, error) {
	found := map[string]string{}
	id, err := r.tip("trunk")
	if err != nil || id == "" {
		return found, err
	}
	kinds := []string{}
	for _, k := range searchFileKinds {
		kinds = append(kinds, "lower(filename) LIKE '%."+k+"'")
	}
	var names []string
	err = r.rows("SELECT json_quote(filename) AS j FROM (SELECT filename, uuid FROM files_of_checkin("+sqlText(id)+") WHERE ("+strings.Join(kinds, " OR ")+
		") AND uuid IN (SELECT uuid FROM blob WHERE size<="+strconv.Itoa(searchFileSize)+") ORDER BY filename LIMIT "+strconv.Itoa(searchFileRead)+
		") WHERE instr(lower(CAST(content(uuid) AS TEXT)),"+sqlText(q)+")>0 LIMIT "+strconv.Itoa(searchHits), &names)
	for _, n := range names {
		found[n] = q
	}
	return found, err
}

// search looks for q, whatever the case, in the parts of a project the person may read: the
// tickets, the wiki, the forum, the files (names, and the text of text files), the names of the
// downloads, and the check-in comments.
func (r *repoReader) search(q string, may rights) ([]hit, error) {
	out := []hit{}
	q = strings.ToLower(strings.TrimSpace(q))
	if utf8.RuneCountInString(q) < 2 {
		return out, nil
	}
	found := map[string]int{}
	add := func(h hit, in ...string) {
		if found[h.Kind] < searchHits && strings.Contains(strings.ToLower(strings.Join(in, "\n")), q) {
			found[h.Kind]++
			out = append(out, h)
		}
	}
	str := func(m map[string]any, k string) string {
		s, _ := m[k].(string)
		return s
	}
	if may.Tickets {
		cols, err := r.ticketColumns()
		if err != nil {
			return nil, err
		}
		if len(cols) > 0 {
			list, err := r.tickets("")
			if err != nil {
				return nil, err
			}
			comments := map[string]string{}
			for _, c := range cols {
				if c != "comment" {
					continue
				}
				var all []struct {
					ID      string `json:"id"`
					Comment string `json:"comment"`
				}
				if err := r.rows("SELECT json_object('id',tkt_uuid,'comment',coalesce(CAST(comment AS TEXT),'')) AS j FROM ticket", &all); err != nil {
					return nil, err
				}
				for _, t := range all {
					comments[t.ID] = t.Comment
				}
			}
			for _, t := range list {
				id := str(t, "id")
				about := []string{}
				for _, k := range []string{"status", "type", "subsystem"} {
					if v := str(t, k); v != "" {
						about = append(about, v)
					}
				}
				add(hit{"ticket", id, str(t, "title"), strings.Join(about, " · ")}, str(t, "title"), comments[id], id)
			}
		}
	}
	if may.Wiki {
		pages, err := r.wikiPages()
		if err != nil {
			return nil, err
		}
		names := make([]string, 0, len(pages))
		for n := range pages {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			if found["page"] >= searchHits {
				break
			}
			a, err := r.artifactOf(pages[n])
			if err != nil {
				return nil, err
			}
			add(hit{Kind: "page", ID: n, Title: n}, n, a.Text)
		}
	}
	if may.Forum {
		posts, err := r.posts()
		if err != nil {
			return nil, err
		}
		titles, seen := map[int]string{}, map[int]bool{}
		for _, p := range posts {
			if p.Parent == 0 {
				titles[p.Root] = p.art.Title
			}
		}
		for i := len(posts) - 1; i >= 0; i-- { // the newest first
			p := posts[i]
			if seen[p.Root] || !strings.Contains(strings.ToLower(p.art.Title+"\n"+p.art.Text), q) {
				continue
			}
			var hash []string
			if err := r.rows("SELECT json_quote(uuid) AS j FROM blob WHERE rid="+strconv.Itoa(p.Root), &hash); err != nil {
				return nil, err
			}
			if len(hash) > 0 {
				seen[p.Root] = true
				add(hit{Kind: "thread", ID: hash[0], Title: titles[p.Root]}, p.art.Title, p.art.Text)
			}
		}
	}
	if may.Code {
		files, err := r.files("trunk")
		if err != nil {
			files = nil // a project with nothing committed yet
		}
		text, err := r.filesWith(q)
		if err != nil {
			text = nil
		}
		for _, n := range files {
			add(hit{Kind: "file", ID: n, Title: n}, n, text[n])
		}
		downloads, err := r.downloads()
		if err != nil {
			return nil, err
		}
		for _, f := range downloads {
			add(hit{Kind: "download", ID: f.Name, Title: f.Name}, f.Name)
		}
		history, err := r.history(rights{Code: true})
		if err != nil {
			return nil, err
		}
		for _, e := range history {
			if e.Type == "ci" {
				add(hit{"checkin", e.ID, e.Comment, e.Date}, e.Comment, e.ID)
			}
		}
	}
	return out, nil
}
