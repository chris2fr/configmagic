package adminsrv

// The read side of a project as JSON, for the apps that show it on their own screens:
// history, files, branches, tags, tickets, wiki and forum. Read only. A person gets what
// their Fossil rights (their account's, plus nobody's and anonymous's) let them read;
// private check-ins, posts awaiting moderation and tickets' private contacts are never sent.

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/chris2fr/configmagic/internal/core"
)

const (
	readLimit     = 200       // entries of a list
	fileLimit     = 5000      // names of a tree
	textLimit     = 400 << 10 // bytes of one file shown
	downloadLimit = 50 << 20  // bytes of one file handed over
	forumThread   = 200       // posts of a thread
)

var errNotFound = errors.New("not found")

// errTooBig: a file larger than what is handed over.
var errTooBig = errors.New("too big")

// repoReader runs read-only queries against one repository.
type repoReader struct {
	dir, file string
	hidden    string // SQL: the artifacts nobody may be shown
	modreq    bool   // the repository holds changes waiting for a moderator
	// who is reading, for the forum: what waits is shown to its author and to moderators
	viewer forumViewer
}

// sqlText writes s as an SQL text value that cannot break out, whatever it holds.
func sqlText(s string) string { return "CAST(x'" + hex.EncodeToString([]byte(s)) + "' AS TEXT)" }

// rows runs a SELECT giving one JSON value per row and reads them into out (a slice).
func (r *repoReader) rows(query string, out any) error {
	res, err := core.RunFossil(r.dir, "sql", "--readonly", "-R", r.file,
		"SELECT json_group_array(json(j)) FROM ("+query+")")
	if err != nil {
		return err
	}
	// `fossil sql` prints the value in SQL quote style: '...' with ' doubled.
	res = strings.TrimSpace(res)
	if len(res) >= 2 && res[0] == '\'' && res[len(res)-1] == '\'' {
		res = strings.ReplaceAll(res[1:len(res)-1], "''", "'")
	}
	if err := json.Unmarshal([]byte(res), out); err != nil {
		return errors.New("unexpected answer from Fossil")
	}
	return nil
}

func (s *Server) reader(project string) (*repoReader, error) {
	file, err := s.repoFile(project)
	if err != nil {
		return nil, err
	}
	r := &repoReader{dir: s.cfg.ReposDir, file: file, hidden: "SELECT rid FROM private"}
	var t []string
	if err := r.rows("SELECT json_quote(name) AS j FROM sqlite_master WHERE name='modreq'", &t); err != nil {
		return nil, err
	}
	if len(t) > 0 {
		r.modreq = true
		r.hidden += " UNION SELECT objid FROM modreq"
	}
	return r, nil
}

// rights are the Fossil capability letters that count for reading.
type rights struct {
	Code    bool `json:"files"`   // o: check-ins and files
	Wiki    bool `json:"wiki"`    // j
	Tickets bool `json:"tickets"` // r
	Forum   bool `json:"forum"`   // 2
	// posting, only for someone who may read the forum (3, or 4 without moderation)
	ForumPost bool `json:"forum_post"`
	Chat      bool `json:"chat"` // C: read and write the project's chat
	// unversioned files (the project's downloads): read with o, add and delete with y
	UvWrite bool `json:"uv_write"`
	// writing tickets, each only for someone who may read them
	NewTicket     bool `json:"ticket_new"`     // n
	CommentTicket bool `json:"ticket_comment"` // c
	Attach        bool `json:"ticket_attach"`  // c and b: files added to a ticket
	EditTicket    bool `json:"ticket_edit"`    // w
	// writing wiki pages, each only for someone who may read them
	WikiNew  bool `json:"wiki_new"`  // f
	WikiEdit bool `json:"wiki_edit"` // k
	// who may publish where the project checks changes first
	moderatesTickets bool // q
	moderatesWiki    bool // l
	// the forum: 5 approves what waits; an administrator may change anyone's post
	moderatesForum bool
	// a or s: the project’s administration is offered to them
	Admin bool `json:"admin"`
}

// visitorRights is what someone who has not signed in may read: what the project gives to
// "nobody" (with the reader and developer categories it names), and nothing to write.
func visitorRights(us []User) rights {
	var of []User
	for _, u := range us {
		switch strings.ToLower(u.Login) {
		case "nobody", "reader", "developer":
			of = append(of, u)
		}
	}
	may := rightsOf(of, "nobody", false)
	return rights{Code: may.Code, Wiki: may.Wiki, Tickets: may.Tickets, Forum: may.Forum}
}

func rightsOf(us []User, email string, global bool) rights {
	every := rights{true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true, true}
	if global {
		return every
	}
	caps := map[string]string{}
	for _, u := range us {
		caps[strings.ToLower(u.Login)] = u.Caps
	}
	all := caps["nobody"] + caps["anonymous"]
	if email != "nobody" && email != "anonymous" {
		all += caps[email]
	}
	// developer first: it may itself include the reader
	if strings.Contains(all, "v") {
		all += caps["developer"]
	}
	if strings.Contains(all, "u") {
		all += caps["reader"]
	}
	if strings.ContainsAny(all, "as") {
		return every
	}
	has := func(c string) bool { return strings.Contains(all, c) }
	r := has("r")
	j := has("j")
	// as in Fossil, each forum right includes those before it: 2 read, 3 post, 4 post
	// unmoderated, 5 moderate, 6 administer
	forum := func(least rune) bool {
		for _, c := range all {
			if c >= least && c <= '6' {
				return true
			}
		}
		return false
	}
	return rights{
		Code: has("o"), UvWrite: has("o") && has("y"), Wiki: j, Tickets: r, Forum: forum('2'), ForumPost: forum('3'), Chat: has("C"),
		NewTicket: r && has("n"), CommentTicket: r && has("c"), EditTicket: r && has("w"), Attach: r && has("c") && has("b"),
		WikiNew: j && has("f"), WikiEdit: j && has("k"),
		moderatesTickets: has("q"), moderatesWiki: has("l"), moderatesForum: forum('5'),
	}
}

type entry struct {
	Type    string `json:"type"` // ci, w, t, f, g, e
	ID      string `json:"id"`
	Date    string `json:"date"`
	User    string `json:"user"`
	Comment string `json:"comment"`
}

func (r *repoReader) history(may rights) ([]entry, error) {
	types := []string{"''"}
	if may.Code {
		types = append(types, "'ci'", "'g'")
	}
	if may.Wiki {
		types = append(types, "'w'", "'e'")
	}
	if may.Tickets {
		types = append(types, "'t'")
	}
	if may.Forum {
		types = append(types, "'f'")
	}
	out := []entry{}
	err := r.rows("SELECT json_object('type',e.type,'id',b.uuid,'date',datetime(e.mtime),'user',coalesce(e.euser,e.user),"+
		"'comment',coalesce(e.ecomment,e.comment)) AS j FROM event e JOIN blob b ON b.rid=e.objid "+
		"WHERE e.type IN ("+strings.Join(types, ",")+") AND e.objid NOT IN ("+r.hidden+") ORDER BY e.mtime DESC LIMIT "+strconv.Itoa(readLimit), &out)
	return out, err
}

type fileChange struct {
	Name   string `json:"name"`
	Change string `json:"change"` // added, changed, deleted
}

// checkin is one entry with the files it touched.
func (r *repoReader) checkin(id string) (map[string]any, error) {
	var head []struct {
		entry
		RID int `json:"rid"`
	}
	if err := r.rows("SELECT json_object('rid',b.rid,'type',e.type,'id',b.uuid,'date',datetime(e.mtime),'user',coalesce(e.euser,e.user),"+
		"'comment',coalesce(e.ecomment,e.comment)) AS j FROM event e JOIN blob b ON b.rid=e.objid "+
		"WHERE e.type='ci' AND b.uuid="+sqlText(id)+" AND e.objid NOT IN ("+r.hidden+")", &head); err != nil {
		return nil, err
	}
	if len(head) == 0 {
		return nil, errNotFound
	}
	files := []fileChange{}
	err := r.rows("SELECT json_object('name',f.name,'change',CASE WHEN m.fid=0 THEN 'deleted' WHEN m.pid=0 THEN 'added' ELSE 'changed' END) AS j "+
		"FROM mlink m JOIN filename f ON f.fnid=m.fnid WHERE m.mid="+strconv.Itoa(head[0].RID)+" AND NOT m.isaux ORDER BY f.name LIMIT "+strconv.Itoa(fileLimit), &files)
	return map[string]any{"entry": head[0].entry, "files": files}, err
}

// tip is the newest visible check-in of a branch or tag; "" when there is none.
func (r *repoReader) tip(ref string) (string, error) {
	var ids []string
	err := r.rows("SELECT json_quote(b.uuid) AS j FROM tagxref x JOIN tag t ON t.tagid=x.tagid JOIN blob b ON b.rid=x.rid "+
		"JOIN event e ON e.objid=x.rid AND e.type='ci' WHERE x.tagtype>0 AND x.rid NOT IN ("+r.hidden+") AND "+
		"((t.tagname='branch' AND x.value="+sqlText(ref)+") OR t.tagname="+sqlText("sym-"+ref)+") ORDER BY e.mtime DESC LIMIT 1", &ids)
	if err != nil || len(ids) == 0 {
		return "", err
	}
	return ids[0], nil
}

func (r *repoReader) files(ref string) ([]string, error) {
	out := []string{}
	id, err := r.tip(ref)
	if err != nil || id == "" {
		return out, err
	}
	err = r.rows("SELECT json_quote(filename) AS j FROM files_of_checkin("+sqlText(id)+") ORDER BY filename LIMIT "+strconv.Itoa(fileLimit), &out)
	return out, err
}

// fileID is the artifact of one file as it is on a branch or tag.
func (r *repoReader) fileID(ref, name string) (string, error) {
	id, err := r.tip(ref)
	if err != nil {
		return "", err
	}
	var at []string
	if id != "" {
		if err := r.rows("SELECT json_quote(uuid) AS j FROM files_of_checkin("+sqlText(id)+") WHERE filename="+sqlText(name), &at); err != nil {
			return "", err
		}
	}
	if len(at) == 0 {
		return "", errNotFound
	}
	return at[0], nil
}

// download sends one file as it is kept, whatever it holds. It is always sent as something
// to save, never as a page: a project's file must not run on this site.
func (r *repoReader) download(w http.ResponseWriter, ref, name string) error {
	id, err := r.fileID(ref, name)
	if err != nil {
		return err
	}
	var size []int
	if err := r.rows("SELECT json_quote(length(content("+sqlText(id)+"))) AS j", &size); err != nil || len(size) == 0 {
		return errors.New("unexpected answer from Fossil")
	}
	if size[0] > downloadLimit {
		return errTooBig
	}
	dir, err := os.MkdirTemp("", "configmagic-file-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "file")
	if _, err := core.RunFossil(r.dir, "artifact", id, file, "-R", r.file); err != nil {
		return err
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	kind := mime.TypeByExtension(path.Ext(name))
	if kind == "" {
		kind = "application/octet-stream"
	}
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": path.Base(name)}))
	h.Set("Content-Length", strconv.Itoa(size[0]))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "sandbox")
	h.Set("Cache-Control", "private, no-store")
	_, _ = io.Copy(w, f) // the person may stop the download: there is nobody left to tell
	return nil
}

func (r *repoReader) fileText(ref, name string) (map[string]any, error) {
	id, err := r.fileID(ref, name)
	if err != nil {
		return nil, err
	}
	var info []struct {
		Size   int `json:"size"`
		Binary int `json:"binary"`
	}
	c := "content(" + sqlText(id) + ")"
	if err := r.rows("SELECT json_object('size',length("+c+"),'binary',instr("+c+",x'00')>0) AS j", &info); err != nil || len(info) == 0 {
		return nil, errors.New("unexpected answer from Fossil")
	}
	out := map[string]any{"name": name, "size": info[0].Size, "binary": info[0].Binary != 0, "too_big": info[0].Size > textLimit, "text": ""}
	if info[0].Binary == 0 && info[0].Size <= textLimit {
		var text []string
		if err := r.rows("SELECT json_quote(CAST("+c+" AS TEXT)) AS j", &text); err != nil || len(text) == 0 {
			return nil, errors.New("unexpected answer from Fossil")
		}
		out["text"] = text[0]
	}
	return out, nil
}

func (r *repoReader) branches() ([]map[string]any, error) {
	out := []map[string]any{}
	err := r.rows("SELECT json_object('name',x.value,'date',datetime(max(e.mtime)),'closed',"+
		"(SELECT count(*) FROM tagxref c JOIN tag ct ON ct.tagid=c.tagid AND ct.tagname='closed' WHERE c.rid=x.rid AND c.tagtype>0)>0) AS j "+
		"FROM tagxref x JOIN tag t ON t.tagid=x.tagid AND t.tagname='branch' JOIN event e ON e.objid=x.rid AND e.type='ci' "+
		"WHERE x.tagtype>0 AND x.rid NOT IN ("+r.hidden+") GROUP BY x.value ORDER BY max(e.mtime) DESC LIMIT "+strconv.Itoa(readLimit), &out)
	return out, err
}

func (r *repoReader) tags() ([]string, error) {
	out := []string{}
	err := r.rows("SELECT json_quote(substr(t.tagname,5)) AS j FROM tag t WHERE t.tagname GLOB 'sym-*' AND EXISTS("+
		"SELECT 1 FROM tagxref x JOIN event e ON e.objid=x.rid AND e.type='ci' WHERE x.tagid=t.tagid AND x.tagtype>0 AND x.rid NOT IN ("+r.hidden+")) "+
		"AND substr(t.tagname,5) NOT IN (SELECT value FROM tagxref b JOIN tag bt ON bt.tagid=b.tagid AND bt.tagname='branch' WHERE value IS NOT NULL) "+
		"ORDER BY t.tagname LIMIT "+strconv.Itoa(readLimit), &out)
	return out, err
}

// ticketColumns are the ticket table's columns that may be shown (a repository may add its own).
func (r *repoReader) ticketColumns() ([]string, error) {
	var cols []string
	err := r.rows("SELECT json_quote(name) AS j FROM pragma_table_info('ticket') WHERE name NOT IN ('tkt_id','tkt_uuid','private_contact')", &cols)
	return cols, err
}

func quoteName(n string) string { return `"` + strings.ReplaceAll(n, `"`, `""`) + `"` }

// tickets lists every ticket (id ""), or gives the one with that id.
func (r *repoReader) tickets(id string) ([]map[string]any, error) {
	cols, err := r.ticketColumns()
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, c := range cols {
		have[c] = true
	}
	if id == "" {
		cols = nil
		for _, c := range []string{"title", "status", "type", "subsystem"} {
			if have[c] {
				cols = append(cols, c)
			}
		}
	}
	pairs := []string{"'id',tkt_uuid", "'date',datetime(tkt_mtime)"}
	for _, c := range cols {
		if c != "tkt_ctime" && c != "tkt_mtime" {
			pairs = append(pairs, sqlText(c)+",CAST("+quoteName(c)+" AS TEXT)")
		}
	}
	where := ""
	if id != "" {
		where = " WHERE tkt_uuid=" + sqlText(id)
	}
	out := []map[string]any{}
	err = r.rows("SELECT json_object("+strings.Join(pairs, ",")+") AS j FROM ticket"+where+" ORDER BY tkt_mtime DESC LIMIT "+strconv.Itoa(readLimit), &out)
	return out, err
}

// wholeTicket completes a shortened ticket number, as Fossil's own addresses may carry one.
func (r *repoReader) wholeTicket(id string) string {
	if len(id) < 8 || len(id) >= 40 || strings.Trim(id, "0123456789abcdef") != "" {
		return id
	}
	var all []string
	if r.rows("SELECT json_quote(tkt_uuid) AS j FROM ticket WHERE tkt_uuid LIKE "+sqlText(id+"%")+" LIMIT 2", &all) == nil && len(all) == 1 {
		return all[0]
	}
	return id
}

// find says what a link written with a hash, or the start of one, leads to: a ticket, a forum
// post or a check-in. Only what the reader may see is looked for, and one that could be two
// things is not found.
func (r *repoReader) find(id string, may rights) (map[string]any, error) {
	id = strings.ToLower(id)
	if len(id) < 4 || len(id) > 64 || strings.Trim(id, "0123456789abcdef") != "" {
		return nil, errNotFound
	}
	like := sqlText(id + "%")
	found := []map[string]any{}
	for _, one := range []struct {
		may        bool
		kind, from string
	}{
		{may.Tickets, "ticket", "tkt_uuid AS u FROM ticket WHERE tkt_uuid LIKE " + like},
		{may.Code, "checkin", "b.uuid AS u FROM event e JOIN blob b ON b.rid=e.objid WHERE e.type='ci' AND b.uuid LIKE " + like + " AND e.objid NOT IN (" + r.hidden + ")"},
	} {
		if !one.may {
			continue
		}
		var ids []string
		if err := r.rows("SELECT json_quote(u) AS j FROM (SELECT "+one.from+" LIMIT 2)", &ids); err != nil {
			return nil, err
		}
		for _, u := range ids {
			found = append(found, map[string]any{"kind": one.kind, "id": u})
		}
	}
	if may.Forum {
		posts, err := r.posts() // what the reader may see of the forum
		if err != nil {
			return nil, err
		}
		for _, p := range posts {
			if strings.HasPrefix(p.ID, id) {
				found = append(found, map[string]any{"kind": "thread", "id": p.ID})
			}
		}
	}
	if len(found) != 1 {
		return nil, errNotFound
	}
	return found[0], nil
}

func (r *repoReader) ticket(id string) (map[string]any, error) {
	list, err := r.tickets(id)
	if err != nil {
		return nil, err
	}
	if id == "" || len(list) == 0 {
		return nil, errNotFound
	}
	// the remarks added over time; a repository with an older ticket setup has none to give
	// each remark says how it is written, where the ticket setup keeps that
	remarks := []map[string]any{}
	ask := func(mimetype string) error {
		return r.rows("SELECT json_object('date',datetime(c.tkt_mtime),'user',coalesce(nullif(c.username,''),c.login,''),'mimetype',"+mimetype+",'text',c.icomment) AS j "+
			"FROM ticketchng c JOIN ticket t ON t.tkt_id=c.tkt_id WHERE t.tkt_uuid="+sqlText(id)+" AND coalesce(c.icomment,'')<>'' ORDER BY c.tkt_mtime", &remarks)
	}
	if ask("coalesce(c.mimetype,'')") != nil {
		remarks = []map[string]any{}
		if ask("''") != nil {
			remarks = []map[string]any{}
		}
	}
	files, err := r.attached(id)
	if err != nil {
		return nil, err
	}
	for i := range files {
		files[i].Src = ""
	}
	return map[string]any{"ticket": list[0], "remarks": remarks, "files": files}, nil
}

// artifact reads the cards of a wiki page or forum post: title, mimetype, user and text.
type artifact struct{ Title, Mimetype, User, Text string }

var unescapeCard = strings.NewReplacer(`\s`, " ", `\n`, "\n", `\t`, "\t", `\r`, "\r", `\f`, "\f", `\v`, "\v", `\\`, `\`)

func parseArtifact(raw string) artifact {
	var a artifact
	for raw != "" {
		line, rest, _ := strings.Cut(raw, "\n")
		raw = rest
		card, value, _ := strings.Cut(line, " ")
		switch card {
		case "H":
			a.Title = unescapeCard.Replace(value)
		case "N":
			a.Mimetype = unescapeCard.Replace(value)
		case "U":
			a.User = unescapeCard.Replace(value)
		case "W":
			n, err := strconv.Atoi(value)
			if err != nil || n < 0 || n > len(raw) {
				return a
			}
			a.Text, raw = raw[:n], raw[n:]
		}
	}
	return a
}

func (r *repoReader) artifactOf(rid int) (artifact, error) {
	var raw []string
	if err := r.rows("SELECT json_quote(CAST(content(uuid) AS TEXT)) AS j FROM blob WHERE rid="+strconv.Itoa(rid)+" AND size<="+strconv.Itoa(textLimit), &raw); err != nil {
		return artifact{}, err
	}
	if len(raw) == 0 {
		return artifact{}, nil
	}
	return parseArtifact(raw[0]), nil
}

// wikiPages maps each wiki page to its newest visible version.
func (r *repoReader) wikiPages() (map[string]int, error) {
	var list []struct {
		Name string `json:"name"`
		RID  int    `json:"rid"`
		Size int    `json:"size"`
	}
	// with max(), SQLite takes rid from the newest row; a deleted page has the value 0 (its size)
	err := r.rows("SELECT json_object('name',substr(t.tagname,6),'rid',x.rid,'size',CAST(x.value AS INTEGER),'at',max(x.mtime)) AS j "+
		"FROM tag t JOIN tagxref x ON x.tagid=t.tagid WHERE t.tagname GLOB 'wiki-*' AND x.rid NOT IN ("+r.hidden+") "+
		"GROUP BY t.tagid ORDER BY t.tagname LIMIT "+strconv.Itoa(fileLimit), &list)
	out := map[string]int{}
	for _, p := range list {
		if p.Size > 0 {
			out[p.Name] = p.RID
		}
	}
	return out, err
}

// wikiDates is when each wiki page was last changed (UTC).
func (r *repoReader) wikiDates() (map[string]string, error) {
	var list []struct {
		Name string `json:"name"`
		Date string `json:"date"`
	}
	err := r.rows("SELECT json_object('name',substr(t.tagname,6),'date',datetime(max(x.mtime))) AS j "+
		"FROM tag t JOIN tagxref x ON x.tagid=t.tagid WHERE t.tagname GLOB 'wiki-*' AND x.rid NOT IN ("+r.hidden+") "+
		"GROUP BY t.tagid LIMIT "+strconv.Itoa(fileLimit), &list)
	out := map[string]string{}
	for _, p := range list {
		out[p.Name] = p.Date
	}
	return out, err
}

// wikiVersion is the newest visible version of one page; Size 0 is a page that was emptied,
// an empty ID one that never was.
type wikiVersion struct {
	ID   string `json:"id"`
	Size int    `json:"size"`
}

func (r *repoReader) wikiVersion(name string) (wikiVersion, error) {
	var list []wikiVersion
	err := r.rows("SELECT json_object('id',b.uuid,'size',CAST(x.value AS INTEGER)) AS j FROM tag t JOIN tagxref x ON x.tagid=t.tagid "+
		"JOIN blob b ON b.rid=x.rid WHERE t.tagname="+sqlText("wiki-"+name)+" AND x.rid NOT IN ("+r.hidden+") ORDER BY x.mtime DESC LIMIT 1", &list)
	if err != nil || len(list) == 0 {
		return wikiVersion{}, err
	}
	return list[0], nil
}

// setting tells whether an on/off setting of the repository is on.
func (r *repoReader) setting(name string) (bool, error) {
	var on []string
	err := r.rows("SELECT json_quote(name) AS j FROM config WHERE name="+sqlText(name)+" AND lower(value) IN ('1','on','yes','true')", &on)
	return len(on) > 0, err
}

type forumPost struct {
	RID     int    `json:"rid"`
	Prev    int    `json:"prev"`
	Parent  int    `json:"parent"` // the post answered; 0: it opens the thread
	Root    int    `json:"root"`
	ID      string `json:"id"`
	Date    string `json:"date"`
	Waiting int    `json:"waiting"` // 1: a moderator has not approved it
	Private int    `json:"private"`

	art    artifact
	closed bool
	first  string // when its first version was written
}

// posts are the newest version of each post the viewer may see, oldest first.
func (r *repoReader) posts() ([]forumPost, error) {
	waiting := "0"
	if r.modreq {
		waiting = "p.fpid IN (SELECT objid FROM modreq)"
	}
	var all []forumPost
	err := r.rows("SELECT json_object('rid',p.fpid,'prev',coalesce(p.fprev,0),'parent',coalesce(p.firt,0),'root',p.froot,'id',b.uuid,'date',datetime(p.fmtime),"+
		"'waiting',"+waiting+",'private',p.fpid IN (SELECT rid FROM private)) AS j "+
		"FROM forumpost p JOIN blob b ON b.rid=p.fpid ORDER BY p.fmtime LIMIT "+strconv.Itoa(fileLimit), &all)
	if err != nil {
		if strings.Contains(err.Error(), "no such table") {
			return nil, nil // a repository nobody has posted in
		}
		return nil, err
	}
	var closedList []int
	if err := r.rows("SELECT x.rid AS j FROM tagxref x JOIN tag t ON t.tagid=x.tagid WHERE t.tagname='closed' AND x.tagtype>0 AND x.rid IN (SELECT fpid FROM forumpost)", &closedList); err != nil {
		return nil, err
	}
	closed := map[int]bool{}
	for _, rid := range closedList {
		closed[rid] = true
	}
	byRID := map[int]forumPost{}
	for _, p := range all {
		byRID[p.RID] = p
	}
	// a thread or an answer that was closed takes its later versions and answers with it
	var isClosed func(rid, depth int) bool
	isClosed = func(rid, depth int) bool {
		p, ok := byRID[rid]
		if !ok || depth > 200 {
			return false
		}
		return closed[rid] || isClosed(p.Prev, depth+1) || isClosed(p.Parent, depth+1)
	}
	replaced, shown := map[int]bool{}, []forumPost{}
	for _, p := range all {
		if p.Private != 0 && p.Waiting == 0 {
			continue // private for another reason: nobody's
		}
		if p.art, err = r.artifactOf(p.RID); err != nil {
			return nil, err
		}
		if p.Waiting != 0 && !r.viewer.moderator && !r.viewer.wrote(p) {
			continue
		}
		p.closed = isClosed(p.RID, 0)
		p.first = p.Date
		for old, n := p.Prev, 0; old != 0 && n < 200; n++ {
			v, ok := byRID[old]
			if !ok {
				break
			}
			p.first, old = v.Date, v.Prev
		}
		replaced[p.Prev] = true
		shown = append(shown, p)
	}
	opened := map[int]bool{}
	for _, p := range shown {
		if p.Parent == 0 && !replaced[p.RID] {
			opened[p.Root] = true
		}
	}
	var out []forumPost
	for _, p := range shown {
		// no thread whose opening post the viewer may not see
		if !replaced[p.RID] && (opened[p.Root] || len(opened) == 0) {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *repoReader) forum() ([]map[string]any, error) {
	list, err := r.posts()
	if err != nil {
		return nil, err
	}
	type thread struct {
		root, count, waiting int
		last                 forumPost
	}
	byRoot := map[int]*thread{}
	var order []*thread
	for _, p := range list {
		t := byRoot[p.Root]
		if t == nil {
			t = &thread{root: p.Root}
			byRoot[p.Root] = t
			order = append(order, t)
		}
		t.count++
		t.waiting += p.Waiting
		t.last = p
	}
	sort.Slice(order, func(i, j int) bool { return order[i].last.Date > order[j].last.Date })
	if len(order) > 100 {
		order = order[:100]
	}
	out := []map[string]any{}
	for _, t := range order {
		// the opening post's hash, as Fossil's own addresses have it (/forumpost/<hash>)
		var hash []string
		if err := r.rows("SELECT json_quote(uuid) AS j FROM blob WHERE rid="+strconv.Itoa(t.root), &hash); err != nil {
			return nil, err
		}
		if len(hash) == 0 {
			continue
		}
		// the title is the one of the newest version of the opening post
		title := ""
		for _, p := range list {
			if p.Root == t.root && p.Parent == 0 {
				title = p.art.Title
				break
			}
		}
		out = append(out, map[string]any{"id": hash[0], "title": title, "date": t.last.Date, "posts": t.count, "waiting": t.waiting})
	}
	return out, nil
}

func (r *repoReader) thread(id string) (map[string]any, error) {
	// a post's hash, or the number threads went by up to v0.6.4
	root, err := strconv.Atoi(id)
	if len(id) >= 10 {
		var of []int
		if err := r.rows("SELECT p.froot AS j FROM forumpost p JOIN blob b ON b.rid=p.fpid WHERE b.uuid="+sqlText(id), &of); err != nil || len(of) == 0 {
			return nil, errNotFound
		}
		root = of[0]
	} else if err != nil {
		return nil, errNotFound
	}
	list, err := r.posts()
	if err != nil {
		return nil, err
	}
	title := ""
	posts := []map[string]any{}
	// in the order they were first written: a correction does not move a post down
	sort.SliceStable(list, func(i, j int) bool { return list[i].first < list[j].first })
	for _, p := range list {
		if p.Root != root || len(posts) >= forumThread {
			continue
		}
		if p.Parent == 0 {
			title = p.art.Title
		}
		posts = append(posts, map[string]any{"id": p.ID, "user": p.art.User, "date": p.Date, "text": p.art.Text, "mimetype": p.art.Mimetype,
			"opening": p.Parent == 0, "waiting": p.Waiting != 0, "deleted": p.art.Text == "", "can": r.viewer.may(p)})
	}
	if len(posts) == 0 {
		return nil, errNotFound
	}
	return map[string]any{"title": title, "posts": posts}, nil
}

// readRoutes serves GET /api/repo/<what>?project=<name>[&ref=&name=&id=].
func (s *Server) readRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/repo/", func(w http.ResponseWriter, req *http.Request) {
		email, signed := s.identity(req)
		signIn := func() { writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "not signed in"}) }
		if req.Method != http.MethodGet {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad request"})
			return
		}
		email = strings.ToLower(email)
		q := req.URL.Query()
		project := q.Get("project")
		// the same answer for a project that does not exist and one that is not theirs
		denied := func() { writeJSON(w, http.StatusForbidden, map[string]any{"error": "no access to this project"}) }
		what := strings.TrimPrefix(req.URL.Path, "/api/repo/")
		// without a sign-in: only a project anyone may read, and never what lasts (wait, socket)
		// or the chat
		if !signed && (what == "wait" || what == "socket" || what == "chat") {
			signIn()
			return
		}
		if _, err := s.repoFile(project); err != nil {
			if signed {
				denied()
			} else {
				signIn()
			}
			return
		}
		if !signed && s.visibility(project) != Public {
			signIn()
			return
		}
		if signed && !s.mayView(email, project) && s.visibility(project) != Public {
			denied()
			return
		}
		if signed && project == s.hubProject() {
			s.hubLogin(email)
		}
		// someone signed in but not on the list of a public project has its chat too: their
		// visitor account is made here when the apps are where they come first
		if signed && !s.mayView(email, project) {
			s.visitor(project, email)
		}
		us, err := s.users(project)
		if err != nil {
			denied()
			return
		}
		var may rights
		if signed {
			may = rightsOf(us, email, s.isGlobalAdmin(email))
		} else {
			may = visitorRights(us)
		}
		allowed, known := map[string]bool{
			"home": true, "search": true, "find": true, "wait": true, "socket": s.cfg.AlphaSocket, "history": true, "checkin": may.Code, "files": may.Code, "file": may.Code,
			"download": may.Code, "branches": may.Code, "tags": may.Code, "tickets": may.Tickets, "ticket": may.Tickets, "ticket/file": may.Tickets,
			"uv": may.Code, "uv/file": may.Code, "wiki": may.Wiki, "page": may.Wiki, "forum": may.Forum, "thread": may.Forum, "chat": may.Chat,
		}[what]
		if !known || (what == "socket" && !s.cfg.AlphaSocket) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown request"})
			return
		}
		if !allowed {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "your account on this project may not read this"})
			return
		}
		if what == "wait" {
			s.serveWait(w, req, email, project, q.Get("since"))
			return
		}
		if what == "socket" {
			s.serveSocket(w, req, email, project)
			return
		}
		r, err := s.reader(project)
		if err == nil {
			r.viewer = viewerOf(us, email)
		}
		if err == nil && what == "uv/file" {
			if err = r.sendDownload(w, q.Get("name")); err == nil {
				return
			}
			if errors.Is(err, errTooBig) {
				writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "this file is too big to download here"})
				return
			}
		}
		if err == nil && what == "ticket/file" {
			if err = r.sendAttached(w, q.Get("id"), q.Get("name")); err == nil {
				return
			}
			if errors.Is(err, errTooBig) {
				writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "this file is too big to download here"})
				return
			}
		}
		if err == nil && what == "download" {
			ref := q.Get("ref")
			if ref == "" {
				ref = "trunk"
			}
			switch err = r.download(w, ref, q.Get("name")); {
			case err == nil:
				return
			case errors.Is(err, errTooBig):
				writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "this file is too big to download here"})
				return
			}
		}
		var out any
		if err == nil && what != "download" && what != "uv/file" && what != "ticket/file" {
			ref := q.Get("ref")
			if ref == "" {
				ref = "trunk"
			}
			switch what {
			case "home":
				// Fossil's project name is the long one; the short one is the file's
				var named []struct {
					Value string `json:"Value"`
				}
				title := ""
				if r.rows("SELECT json_object('Value',value) AS j FROM config WHERE name='project-name'", &named) == nil && len(named) > 0 {
					title = named[0].Value
				}
				out = map[string]any{"title": title, "description": s.projectDescription(project), "can": may}
				// where this project's console is, for the desktop's tab; the app decides whether to show it
				if at := s.consoleRules.For(project); at != "" && may.Code {
					out.(map[string]any)["console"], out.(map[string]any)["console_beta"] = at, s.consoleForProject(project)
				}
			case "search":
				var hits []hit
				hits, err = r.search(q.Get("q"), may)
				out = map[string]any{"hits": hits}
			case "find":
				out, err = r.find(q.Get("id"), may)
			case "history":
				var list []entry
				list, err = r.history(may)
				out = map[string]any{"entries": list}
			case "checkin":
				out, err = r.checkin(q.Get("id"))
			case "files":
				var list []string
				list, err = r.files(ref)
				out = map[string]any{"ref": ref, "files": list}
			case "uv":
				var list []uvFile
				list, err = r.downloads()
				out = map[string]any{"files": list, "can": may}
			case "file":
				out, err = r.fileText(ref, q.Get("name"))
			case "branches":
				var list []map[string]any
				list, err = r.branches()
				out = map[string]any{"branches": list}
			case "tags":
				var list []string
				list, err = r.tags()
				out = map[string]any{"tags": list}
			case "tickets":
				var list []map[string]any
				list, err = r.tickets("")
				out = map[string]any{"tickets": list, "can": may, "choices": r.choices()}
			case "ticket":
				var one map[string]any
				if one, err = r.ticket(r.wholeTicket(q.Get("id"))); err == nil {
					one["can"], one["choices"] = may, r.choices()
					out = one
				}
			case "wiki":
				var pages map[string]int
				pages, err = r.wikiPages()
				names := []string{}
				for n := range pages {
					names = append(names, n)
				}
				sort.Strings(names)
				var dates map[string]string
				if err == nil {
					dates, err = r.wikiDates()
				}
				for n := range dates {
					if _, ok := pages[n]; !ok {
						delete(dates, n) // a deleted page
					}
				}
				out = map[string]any{"pages": names, "dates": dates, "can": may}
			case "page":
				var pages map[string]int
				if pages, err = r.wikiPages(); err == nil {
					rid, ok := pages[q.Get("name")]
					if !ok {
						err = errNotFound
						break
					}
					var a artifact
					a, err = r.artifactOf(rid)
					var v wikiVersion
					if v, err = r.wikiVersion(q.Get("name")); err == nil {
						// too big to be shown is also too big to be edited: saving would lose it
						out = map[string]any{"name": q.Get("name"), "text": a.Text, "mimetype": a.Mimetype,
							"id": v.ID, "too_big": v.Size > textLimit, "can": may}
					}
				}
			case "forum":
				var list []map[string]any
				list, err = r.forum()
				out = map[string]any{"threads": list, "can": may}
			case "thread":
				var t map[string]any
				if t, err = r.thread(q.Get("id")); err == nil {
					t["can"] = may
					out = t
				}
			case "chat":
				var list []chatMessage
				list, err = r.chat()
				out = map[string]any{"messages": list, "me": email}
			}
		}
		// the same read, as a Markdown file: the text for the apps, or the file to be saved
		if md := q.Get("md"); err == nil && md != "" && exportable[what] {
			name, text := markdownOf(what, q.Get("id"), q.Get("lang"), shareLink(s.projectURL(project), what, q.Get("id"), out), out)
			if md == "file" {
				sendMarkdown(w, name, text)
				return
			}
			out = map[string]any{"name": name, "markdown": text}
		}
		switch {
		case errors.Is(err, errNotFound):
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
		case err != nil:
			s.failed(project, "read "+what, err, "")
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "could not read the project (details in the server log)"})
		default:
			writeJSON(w, http.StatusOK, out)
		}
	})
}
