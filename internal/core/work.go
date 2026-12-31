package core

// What the app's "Local" tab asks: the working folder (files, tags) and the repository file
// behind it, and what can be done when a project's copy is gone.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Work answers one request about a project in the list. Arguments come from the page.
func Work(group, op string, args map[string]string) (any, error) {
	if op == "restore" {
		dir, err := RestoreCopy(group)
		return map[string]any{"dir": dir}, err
	}
	switch op {
	case "recent":
		if args["clear"] == "1" || args["forget"] == "1" {
			return ForgetRecent(Recent{Name: group, Server: args["server"]}, args["clear"] == "1")
		}
		return RecentProjects(Recent{Name: group, Server: args["server"]})
	case "myrequests":
		return MyRequests()
	case "askaccess":
		return map[string]any{}, AskAccess(args["project"], args["message"])
	case "asknew":
		return map[string]any{}, AskNewProject(args["name"], args["description"], args["visibility"])
	case "publicprojects":
		return PublicProjects()
	case "hubadmin":
		return map[string]any{"admin": HubAdmin()}, nil
	case "delete-check":
		return CheckLocalDelete(group)
	case "delete":
		return DeleteLocal(group, args["discard"] == "1", args["unsent"] == "1")
	}
	dir, err := GroupDir(group)
	if err != nil {
		return nil, err
	}
	switch op {
	case "askhub":
		return AskHub(dir)
	case "unlink": // the address turned out to be another project's
		_, err := RunFossil(dir, "remote", "off")
		return map[string]any{}, err
	case "state":
		return ProjectState(group, dir), nil
	case "onserver":
		return map[string]any{"listed": ListedOnServer(dir)}, nil
	case "tree":
		files, err := Tree(dir)
		return map[string]any{"files": files}, err
	case "tags":
		tags, err := Tags(dir)
		return map[string]any{"tags": tags}, err
	case "tagadd":
		return map[string]any{}, AddTag(dir, args["name"])
	case "repofile":
		return RepoFileInfo(dir)
	case "setuser":
		return map[string]any{}, SetDefaultUser(dir, args["user"])
	case "saveas":
		to, err := SaveRepositoryAs(dir, args["path"])
		return map[string]any{"path": to}, err
	case "move":
		to, err := MoveRepository(dir, args["path"])
		return map[string]any{"path": to}, err
	case "use":
		to, err := UseRepository(dir, args["path"])
		return map[string]any{"path": to}, err
	}
	return nil, errors.New("unknown request")
}

// ---- the working folder ----

// TreeFile is one file of the working folder. State is "" (unchanged), "changed", "added",
// "deleted" or "untracked".
type TreeFile struct {
	Path  string `json:"path"`
	State string `json:"state"`
}

// Tree lists the files of the project and those in its folder that are not part of it.
func Tree(dir string) ([]TreeFile, error) {
	tracked, err := RunFossil(dir, "ls")
	if err != nil {
		return nil, err
	}
	out, err := RunFossil(dir, "changes", "--classify", "--hash")
	if err != nil {
		return nil, err
	}
	states := map[string]string{}
	for _, name := range splitLines(tracked) {
		states[name] = ""
	}
	for _, l := range splitLines(out) {
		kind, name, _ := strings.Cut(l, " ")
		switch name = strings.TrimSpace(name); {
		case name == "" || hashLineRe.MatchString(name) || kind != strings.ToUpper(kind):
		case kind == "ADDED":
			states[name] = "added"
		case kind == "MISSING" || kind == "DELETED":
			states[name] = "deleted"
		default:
			states[name] = "changed"
		}
	}
	for _, name := range ExtraFiles(dir) {
		states[name] = "untracked"
	}
	files := make([]TreeFile, 0, len(states))
	for name, st := range states {
		files = append(files, TreeFile{name, st})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// Tags are the project's tags, without the names of its branches.
func Tags(dir string) ([]string, error) {
	out, err := RunFossil(dir, "tag", "list")
	if err != nil {
		return nil, err
	}
	branches, err := RunFossil(dir, "branch", "list", "-a")
	if err != nil {
		return nil, err
	}
	is := map[string]bool{}
	for _, l := range splitLines(branches) {
		is[strings.TrimSpace(strings.TrimPrefix(l, "*"))] = true
	}
	tags := []string{}
	for _, t := range splitLines(out) {
		if !is[t] {
			tags = append(tags, t)
		}
	}
	return tags, nil
}

var hexRe = regexp.MustCompile(`^[0-9a-f]{10,64}$`)

var tagRe = regexp.MustCompile(`^[^-\s\x00-\x1f][^\s\x00-\x1f]{0,60}$`)

// checkoutVersion is the version the folder is at.
func checkoutVersion(dir string) (string, error) {
	out, err := RunFossil(dir, "info")
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(l, "checkout:"); ok {
			if f := strings.Fields(v); len(f) > 0 {
				return f[0], nil
			}
		}
	}
	return "", errors.New("this folder is not a project")
}

// AddTag names the version the folder is at (the last commit).
func AddTag(dir, name string) error {
	if !tagRe.MatchString(name) {
		return errors.New("a tag is one word of 60 characters at most, and does not begin with a dash")
	}
	at, err := checkoutVersion(dir)
	if err != nil {
		return err
	}
	_, err = RunFossil(dir, "tag", "add", name, at)
	return err
}

// ---- the repository file ----

// repoQuery asks a repository file one column of text.
func repoQuery(dir, file, sql string) ([]string, error) {
	out, err := RunFossil(dir, "sql", "--readonly", "-R", file, sql)
	if err != nil {
		return nil, err
	}
	var rows []string
	for _, l := range splitLines(out) {
		// `fossil sql` prints text in SQL quote style
		if len(l) >= 2 && l[0] == '\'' && l[len(l)-1] == '\'' {
			l = strings.ReplaceAll(l[1:len(l)-1], "''", "'")
		}
		rows = append(rows, l)
	}
	return rows, nil
}

// RepoFile describes the repository file behind a project.
type RepoFile struct {
	Path   string   `json:"path"`
	Size   int64    `json:"size"`
	User   string   `json:"user"`
	Users  []string `json:"users"`
	Ignore string   `json:"ignore"`
}

// RepoFileInfo is what the Fossil File screen shows.
func RepoFileInfo(dir string) (RepoFile, error) {
	var out RepoFile
	path, err := RepositoryFile(dir)
	if err != nil {
		return out, err
	}
	st, err := os.Stat(path)
	if err != nil {
		return out, err
	}
	out.Path, out.Size = path, st.Size()
	if out.Users, err = repoQuery(dir, path, "SELECT login FROM user WHERE login NOT IN ('nobody','anonymous','developer','reader') ORDER BY login"); err != nil {
		return out, err
	}
	if u, err := RunFossil(dir, "user", "default"); err == nil {
		out.User = strings.TrimSpace(u)
	}
	ignore, err := GetSetting(dir, "ignore-glob")
	if err != nil {
		return out, err
	}
	// "(local) *.tmp": the scope is not part of the value
	if strings.HasPrefix(ignore, "(") {
		_, ignore, _ = strings.Cut(ignore, ") ")
	}
	out.Ignore = ignore
	return out, nil
}

// SetDefaultUser chooses, among the repository's users, who commits and writes here.
func SetDefaultUser(dir, user string) error {
	info, err := RepoFileInfo(dir)
	if err != nil {
		return err
	}
	for _, u := range info.Users {
		if u == user {
			_, err := RunFossil(dir, "user", "default", "--", user)
			return err
		}
	}
	return errors.New("this project has no such user")
}

// newRepoPath checks where a repository file may be written: a full path to a new .fossil
// file in a folder that exists.
func newRepoPath(to string) (string, error) {
	to = strings.TrimSpace(to)
	if rest, ok := strings.CutPrefix(to, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			to = filepath.Join(home, rest)
		}
	}
	if !filepath.IsAbs(to) {
		return "", errors.New("give the full path of the file")
	}
	name, ok := strings.CutSuffix(filepath.Base(to), ".fossil")
	if !ok {
		return "", errors.New("the file name must end in .fossil")
	}
	if !projectKeyRe.MatchString(name) {
		return "", errKey
	}
	if _, err := os.Lstat(to); err == nil {
		return "", errors.New("there is already a file there: choose another name")
	}
	if st, err := os.Stat(filepath.Dir(to)); err != nil || !st.IsDir() {
		return "", errors.New("the folder for this file does not exist")
	}
	return filepath.Clean(to), nil
}

// SaveRepositoryAs writes a copy of the repository file; the project keeps using its own.
func SaveRepositoryAs(dir, to string) (string, error) {
	// a copy or a move would go to a *.fossil name, which an encrypted file cannot take
	if sealedFor(dir, nil) {
		return "", errors.New("an encrypted repository cannot be copied or moved yet")
	}
	to, err := newRepoPath(to)
	if err != nil {
		return "", err
	}
	_, err = RunFossil(dir, "backup", to)
	return to, err
}

var moveMu sync.Mutex

// MoveRepository moves the repository file. The old one is removed only once the folder is
// known to work with the new one.
func MoveRepository(dir, to string) (string, error) {
	moveMu.Lock()
	defer moveMu.Unlock()
	from, err := RepositoryFile(dir)
	if err != nil {
		return "", err
	}
	// another folder opened from the same file would be left pointing at nothing
	others, err := repoQuery(dir, from, "SELECT substr(name,7) FROM config WHERE name GLOB 'ckout:*'")
	if err != nil {
		return "", err
	}
	for _, o := range others {
		if isCheckout(o) && !samePath(o, dir) {
			if file, err := RepositoryFile(o); err == nil && samePath(file, from) {
				return "", errors.New("another folder also uses this file (" + o + "): close it first")
			}
		}
	}
	if to, err = SaveRepositoryAs(dir, to); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "test-move-repository", to); err != nil {
		return "", err
	}
	if now, err := RepositoryFile(dir); err != nil || !samePath(now, to) {
		_, _ = RunFossil(dir, "test-move-repository", from)
		return "", errors.New("the folder could not be pointed at the new file: nothing was removed")
	}
	if err := os.Remove(from); err != nil {
		return "", err
	}
	return to, nil
}

func samePath(a, b string) bool {
	x, errX := os.Stat(a)
	y, errY := os.Stat(b)
	return errX == nil && errY == nil && os.SameFile(x, y)
}

// UseRepository points the folder at another file of the same project (a backup, a fresh
// clone). The folder's files are left as they are.
func UseRepository(dir, file string) (string, error) {
	moveMu.Lock()
	defer moveMu.Unlock()
	if rest, ok := strings.CutPrefix(strings.TrimSpace(file), "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			file = filepath.Join(home, rest)
		}
	}
	file = filepath.Clean(strings.TrimSpace(file))
	if st, err := os.Stat(file); err != nil || !st.Mode().IsRegular() || !filepath.IsAbs(file) {
		return "", errors.New("give the full path of the file")
	}
	from, err := RepositoryFile(dir)
	if err != nil {
		return "", err
	}
	if ch, merge, err := pendingChanges(dir); err != nil || len(ch) > 0 || merge {
		return "", errors.New("commit or undo your changes before using another file")
	}
	const code = "SELECT value FROM config WHERE name='project-code'"
	a, errA := repoQuery(dir, from, code)
	b, errB := repoQuery(dir, file, code)
	if errA != nil || errB != nil || len(a) != 1 || len(b) != 1 || a[0] != b[0] {
		return "", errors.New("this file is not a copy of this project")
	}
	at, err := checkoutVersion(dir)
	if err != nil {
		return "", err
	}
	if !hexRe.MatchString(at) {
		return "", errors.New("this folder is not a project")
	}
	// Fossil shows a shortened hash
	has, err := repoQuery(dir, file, "SELECT uuid FROM blob WHERE uuid GLOB '"+at+"*' AND size>=0")
	if err != nil || len(has) != 1 {
		return "", errors.New("this file does not hold the version your folder is at: update it first")
	}
	if _, err := RunFossil(dir, "test-move-repository", file); err != nil {
		return "", err
	}
	// the folder's notes about its files are numbered by the old file: written again
	if _, err := RunFossil(dir, "checkout", at, "--keep", "--force"); err != nil {
		_, _ = RunFossil(dir, "test-move-repository", from)
		_, _ = RunFossil(dir, "checkout", at, "--keep", "--force")
		return "", err
	}
	return file, nil
}

// ---- a copy that is gone, and the server ----

type remembered struct {
	URL  string `json:"url,omitempty"`
	Repo string `json:"repo,omitempty"`
}

var rememberMu sync.Mutex

func rememberPath() string { return filepath.Join(HomeDir(), "remembered.json") }

func loadRemembered() map[string]remembered {
	m := map[string]remembered{}
	if b, err := os.ReadFile(rememberPath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

// Remembered is where a project was last seen: its server address and its repository file.
func Remembered(group string) (url, repo string) {
	rememberMu.Lock()
	defer rememberMu.Unlock()
	r := loadRemembered()[group]
	return r.URL, r.Repo
}

func remember(group string, r remembered) {
	rememberMu.Lock()
	defer rememberMu.Unlock()
	m := loadRemembered()
	if m[group] == r {
		return
	}
	m[group] = r
	b, _ := json.MarshalIndent(m, "", "  ")
	_ = os.WriteFile(rememberPath(), b, 0o600) // no passwords are in these addresses
}

// State says whether a project's copy is all there. Missing is "", "folder" or "file".
type State struct {
	Missing string `json:"missing"`
	Remote  string `json:"remote"` // the server address, the last one known when the copy is gone
	HasFile bool   `json:"has_file"`
}

// ProjectState looks at a project's copy, and remembers where things are while they are there.
func ProjectState(group, dir string) State {
	url, repo := Remembered(group)
	st := State{Missing: "folder", Remote: url}
	if !GroupMissing(dir) {
		file, err := RepositoryFile(dir)
		if _, serr := os.Stat(file); err == nil && serr == nil {
			web, err := RemoteUIURL(dir)
			if err != nil {
				web = ""
			}
			remember(group, remembered{URL: web, Repo: file})
			return State{Remote: web, HasFile: true}
		}
		st.Missing = "file"
	}
	if repo != "" {
		_, err := os.Stat(repo)
		st.HasFile = err == nil
	}
	return st
}

// RestoreCopy brings back a project whose folder or file is gone: the folder is opened again
// from the repository file when that is still there (with everything not yet sent), else the
// project is cloned again from its server.
func RestoreCopy(group string) (string, error) {
	old, err := GroupDir(group)
	if err != nil {
		return "", err
	}
	st := ProjectState(group, old)
	if st.Missing == "" {
		return "", errors.New("this project's copy is all there")
	}
	// the old folder again if nothing is in it, else a new one beside it
	dir := old
	for i := 2; ; i++ {
		if list, err := os.ReadDir(dir); os.IsNotExist(err) || err == nil && len(list) == 0 {
			break
		}
		if i > 20 {
			return "", errors.New("no free folder to put the project in")
		}
		dir = old + "-" + strconv.Itoa(i)
	}
	_, repo := Remembered(group)
	if st.HasFile {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		if _, err := RunFossil(dir, "open", repo); err != nil {
			return "", err
		}
		regMu.Lock()
		defer regMu.Unlock()
		reg := LoadRegistry()
		reg[group] = dir
		return dir, saveRegistry(reg)
	}
	if st.Remote == "" {
		return "", errors.New("the address of its server is not known: forget the project, then clone it again from the server")
	}
	if err := ForgetGroup(group); err != nil {
		return "", err
	}
	d, err := cloneProject(group, st.Remote, dir)
	if err != nil {
		regMu.Lock()
		defer regMu.Unlock()
		reg := LoadRegistry()
		reg[group] = old
		_ = saveRegistry(reg)
	}
	return d, err
}

// ErrNotListed: the server does not have the project, or this account may not see it.
var ErrNotListed = errors.New("the server does not list this project for your account")

// ListedOnServer is "no" only when the server was asked and does not list the project.
func ListedOnServer(dir string) string {
	switch _, err := FindServerRepo(dir); {
	case err == nil:
		return "yes"
	case errors.Is(err, ErrNotListed):
		return "no"
	}
	return ""
}
