package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// projectKeyRe is what a new project's name may be. That one name is the key everywhere: the list,
// the repository file, the server's address, its administration and access pages. Titles
// are free text. Projects named before this rule keep their names.
var projectKeyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,99}$`)

var errKey = errors.New("a project name has only lowercase letters, digits, _ - and ., and begins with a letter or a digit")

// homeDir returns the Configmagic data directory.
func HomeDir() string {
	if h := os.Getenv("CONFIGMAGIC_HOME"); h != "" {
		return h
	}
	u, err := os.UserHomeDir()
	if err != nil {
		u = "."
	}
	return filepath.Join(u, ".configmagic")
}

// FossilPath is the Fossil program this one uses (bundled, CONFIGMAGIC_FOSSIL or on the path).
func FossilPath() (string, error) {
	bin, _ := fossilBinary()
	if bin == "" {
		return "", errors.New(fossilMissing())
	}
	return bin, nil
}

// RunFossil runs the fossil binary in dir and returns combined output.
func RunFossil(dir string, args ...string) (string, error) {
	out, err := runFossil(dir, args...)
	// the app's screens ask several things of one checkout at once: a command that finds it
	// locked by another has done nothing, and is simply run again a moment later
	for wait := 1; err != nil && wait <= 8 && strings.Contains(out, "database is locked"); wait++ {
		time.Sleep(time.Duration(wait) * 60 * time.Millisecond)
		out, err = runFossil(dir, args...)
	}
	return out, err
}

func runFossil(dir string, args ...string) (string, error) {
	bin, env, err := fossilCommand(dir, args)
	if err != nil {
		return "", err
	}
	input := ""
	if len(args) > 0 && args[0] == "sql" {
		args, input = longSQL(args)
	}
	cmd := exec.Command(bin, args...)
	hideWindow(cmd)
	cmd.Dir = dir
	cmd.Env = append(withFossilUser(os.Environ()), env...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err = cmd.Run()
	s := strings.TrimRight(out.String(), "\r\n")
	if err == nil && len(args) > 0 && args[0] == "sql" {
		// `fossil sql` prints "Error: attempt to write a readonly database" and
		// still exits 0, so a failed write would look like a success.
		for _, l := range strings.Split(s, "\n") {
			if m := sqlErrorRe.FindString(l); m != "" {
				return s, fmt.Errorf("fossil sql: %s", strings.TrimSpace(strings.TrimPrefix(l, m)))
			}
		}
	}
	if err != nil {
		return s, fmt.Errorf("fossil %s: %s", strings.Join(args, " "), firstNonEmpty(s, err.Error()))
	}
	return s, nil
}

// sqlErrorRe is how `fossil sql` begins an error, for a query in its arguments or in its input.
var sqlErrorRe = regexp.MustCompile(`^((Parse |Runtime )?[Ee]rror near line \d+|Error):`)

// longSQL moves a long query from the arguments to the input: Windows refuses a command line over
// 32 kB and Linux an argument over 128 kB, and a skin with its backup is longer than that.
func longSQL(args []string) ([]string, string) {
	for i, a := range args {
		if len(a) > 16000 {
			rest := append(append([]string{}, args[:i]...), args[i+1:]...)
			return rest, ".bail on\n" + strings.TrimRight(a, "; \n") + ";\n"
		}
	}
	return args, ""
}

// withFossilUser makes sure Fossil can tell who is committing. Fossil looks at
// FOSSIL_USER, USER, LOGNAME and USERNAME and gives up ("cannot determine
// user") when none is set, which is common for apps started from a launcher,
// a service or a minimal container. We fill in the account name, or "configmagic".
func withFossilUser(env []string) []string {
	for _, k := range []string{"FOSSIL_USER", "USER", "LOGNAME", "USERNAME"} {
		if os.Getenv(k) != "" {
			return env
		}
	}
	name := "configmagic"
	if u, err := user.Current(); err == nil && u.Username != "" {
		name = u.Username
	}
	return append(env, "FOSSIL_USER="+name)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ---- registry: group name -> checkout directory ----

var regMu sync.Mutex

func regPath() string { return filepath.Join(HomeDir(), "groups.json") }

func LoadRegistry() map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(regPath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func saveRegistry(m map[string]string) error {
	b, _ := json.MarshalIndent(m, "", "  ")
	return os.WriteFile(regPath(), b, 0o644)
}

func GroupDir(name string) (string, error) {
	regMu.Lock()
	defer regMu.Unlock()
	d, ok := LoadRegistry()[name]
	if !ok {
		return "", fmt.Errorf("unknown project %q", name)
	}
	return d, nil
}

// ---- operations ----

// InitGroup starts an empty project.
func InitGroup(name, dir string) (string, error) { return InitFrom(name, dir, "", "") }

// InitFrom starts a project from a template (its id, "" for an empty project) in a language.
func InitFrom(name, dir, template, lang string) (string, error) {
	return InitProject(name, dir, template, lang, "", "")
}

// InitProject is InitFrom with the project's name (title) and description. The new project
// gets Configmagic's current skin.
func InitProject(name, dir, template, lang, title, description string) (string, error) {
	if !projectKeyRe.MatchString(name) {
		return "", errKey
	}
	// "@folder": the folder's own files become the project's; nothing in it is written over
	keep := template == "@folder"
	if keep {
		template = ""
		if st, err := os.Stat(dir); dir == "" || err != nil || !st.IsDir() {
			return "", fmt.Errorf("choose the folder that holds your files")
		}
		for _, mark := range []string{".fslckout", "_FOSSIL_"} {
			if _, err := os.Stat(filepath.Join(dir, mark)); err == nil {
				return "", fmt.Errorf("%s already holds a project: open it instead", dir)
			}
		}
	}
	var tpl *projectTemplate
	if template != "" {
		t, err := loadTemplate(template, lang, name)
		if err != nil {
			return "", err
		}
		tpl = &t
	}
	if dir == "" {
		dir = "./" + name
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	if _, ok := reg[name]; ok {
		return "", fmt.Errorf("project %q already exists", name)
	}
	for _, r := range []string{name + ".fossil", name + sealedSuffix} {
		if r = filepath.Join(HomeDir(), "repos", r); fileExists(r) {
			return "", fmt.Errorf("repository %s already exists", r)
		}
	}
	repo := newRepository(name)
	if strings.HasSuffix(repo, sealedSuffix) {
		sealedDirs.Store(dir, true)
	}
	if err := os.MkdirAll(filepath.Dir(repo), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "init", repo); err != nil {
		return "", err
	}
	_, _ = RunFossil(dir, "settings", "-R", repo, "autosync", "off")
	open := []string{"open", repo}
	if keep {
		open = []string{"open", repo, "--force"} // a folder with files in it; an empty repository overwrites none
	}
	if _, err := RunFossil(dir, open...); err != nil {
		_ = os.Remove(repo)
		return "", err
	}
	_ = SetProject(dir, Project{Name: name}) // otherwise Fossil's pages say "Unnamed Fossil Project"
	_ = EnableSearch(dir, repo)
	if tpl == nil {
		if _, err := setUpTickets(projectRunner("", repo)); err != nil {
			return "", err
		}
	}
	readme := fmt.Sprintf("# %s\n\nConfiguration project managed with [Configmagic](https://www.configmagic.com).\n\nDocument architecture and *where* credentials live (vault path, owner), never the credentials themselves.\n", name)
	names := []string{"README.md"}
	if keep {
		names = nil // added at the end, not committed: the commit is where secrets are looked for
	} else if tpl != nil {
		if names, err = tpl.writeFiles(dir); err != nil {
			return "", err
		}
	} else if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644); err != nil {
		return "", err
	}
	if len(names) > 0 {
		if _, err := RunFossil(dir, append([]string{"add"}, names...)...); err != nil {
			return "", err
		}
	}
	if !keep {
		if _, err := RunFossil(dir, "commit", "-m", "Initialize "+name); err != nil {
			return "", err
		}
	}
	if tpl != nil {
		if err := tpl.writeRepo(dir, repo, ""); err != nil {
			return "", err
		}
	}
	// best effort: the project is made either way, and the skin can be applied again
	if strings.TrimSpace(title) == "" {
		title = name
	}
	_ = DressProject(dir, "", NewProject{Title: title, Description: description, Lang: lang, URL: strings.TrimRight(CloneBase(), "/") + "/" + Slug(name), Skin: SkinOptions{Lang: SkinLang(lang)}})
	_ = FillCategories(repo) // the reader and developer rights, so they travel with the file
	if keep {
		if _, err := RunFossil(dir, "add", "."); err != nil {
			return "", err
		}
	}
	reg[name] = dir
	if err := saveRegistry(reg); err != nil {
		return "", err
	}
	return dir, nil
}

// snapshot adds new files, removes deleted ones, scans for secrets and commits.
func Snapshot(dir, msg string) (string, error) {
	if _, err := RunFossil(dir, "addremove"); err != nil {
		return "", err
	}
	return commitPending(dir, msg)
}

// commitPending commits what Fossil has as changed, after looking for secrets in it.
func commitPending(dir, msg string) (string, error) {
	changed, mergePending, err := pendingChanges(dir)
	if err != nil {
		return "", err
	}
	if len(changed) == 0 && !mergePending {
		return "Nothing to commit.", nil
	}
	if err := tooLarge(dir, changed); err != nil {
		return "", err
	}
	if os.Getenv("CONFIGMAGIC_ALLOW_SECRETS") == "" {
		if hits := scanSecrets(dir, changed); len(hits) > 0 {
			return "", fmt.Errorf("possible secrets detected (store a pointer to the secret, not the secret; for a false positive, write configmagic:allow on that line, or set CONFIGMAGIC_ALLOW_SECRETS=1):\n%s", strings.Join(hits, "\n"))
		}
	}
	if msg == "" {
		msg = "snapshot " + time.Now().UTC().Format("2006-01-02T15:04:05Z")
	}
	args := []string{"commit", "--hash", "-m", msg, "--no-warnings"}
	out, err := RunFossil(dir, args...)
	if err != nil && autosyncFailed(out+"\n"+err.Error()) {
		return commitAfterOwnSync(dir, args, err)
	}
	return out, plainCommitError(err)
}

// autosyncFailed says whether Fossil gave up on a commit because its own sync before it failed.
// It then asks whether to go on, gets no answer, and records nothing.
func autosyncFailed(out string) bool {
	return strings.Contains(out, "Autosync failed") || strings.Contains(out, "continue in spite of sync failure")
}

// commitAfterOwnSync commits when Fossil could not sync by itself. Behind a sign-in gate its
// auto-sync uses the sync token it was given when auto-sync was turned on, which signing in
// again does not renew. So the sync is made with the sign-in we have, then the commit, then
// the sync that sends it.
func commitAfterOwnSync(dir string, args []string, refused error) (string, error) {
	out, err := SyncGroup(dir)
	if err != nil || strings.Contains(strings.ToLower(out), "error: not authorized") {
		why := "sign in to the server again"
		if err != nil {
			why = err.Error()
		}
		return "", fmt.Errorf("nothing was committed: syncing with the server first failed (%s). Your changes are still here: sign in, or turn auto-sync off, then commit again", maskURL(why))
	}
	out, err = RunFossil(dir, append(args, "--nosync")...)
	if err != nil {
		return out, plainCommitError(err)
	}
	if o, err := SyncGroup(dir); err != nil || strings.Contains(strings.ToLower(o), "error: not authorized") {
		return out + "\nCommitted on this computer, but not sent to the server yet: press Sync.", nil
	}
	// a new token for Fossil's auto-sync, so that the next commit needs none of this
	if remote, err := RunFossil(dir, "remote"); err == nil {
		if _, viaSSO := sharedRoute(strings.TrimSpace(remote)); viaSSO {
			_ = giveFossilAToken(dir, strings.TrimSpace(remote)) // if it fails, the way above still works
		}
	}
	return out, nil
}

var conflictFileRe = regexp.MustCompile(`possible unresolved merge conflict in (?:\./)?(.+)`)

// plainCommitError says in ordinary words the two refusals that people meet when they work
// on the same project, and what to do about them.
func plainCommitError(err error) error {
	if err == nil {
		return nil
	}
	switch s := err.Error(); {
	case strings.Contains(s, "Would fork"):
		return errors.New("someone else has committed since your last update, so nothing was committed. Your changes are still here: update, check the result, then commit again")
	case strings.Contains(s, "unresolved merge conflict"):
		names := []string{}
		for _, m := range conflictFileRe.FindAllStringSubmatch(s, -1) {
			names = append(names, strings.TrimSpace(m[1]))
		}
		return fmt.Errorf("you and someone else changed the same lines (%s), so nothing was committed. Open the file, keep the right lines, remove the lines beginning with <<<<<<<, #######, |||||||, ======= and >>>>>>>, then commit again", strings.Join(names, ", "))
	}
	return err
}

var hashLineRe = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// pendingChanges lists changed files and reports whether a merge is waiting to be
// committed. After a merge, fossil prints the merged-in check-in's hash as an extra
// line; it is not a file, but it does mean there is something to commit.
func pendingChanges(dir string) (files []string, mergePending bool, err error) {
	out, err := RunFossil(dir, "changes", "--no-classify", "--hash")
	if err != nil {
		return nil, false, err
	}
	files = []string{}
	for _, l := range splitLines(out) {
		if hashLineRe.MatchString(l) {
			mergePending = true
			continue
		}
		files = append(files, l)
	}
	return files, mergePending, nil
}

func ChangedFiles(dir string) ([]string, error) {
	files, _, err := pendingChanges(dir)
	return files, err
}

func ExtraFiles(dir string) []string {
	out, _ := RunFossil(dir, "extras")
	return splitLines(out)
}

func splitLines(s string) []string {
	r := []string{} // non-nil so JSON encodes [] rather than null
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			r = append(r, l)
		}
	}
	return r
}

// safeVersion rejects values that fossil would parse as options.
func safeVersion(v string) error {
	if v == "" || strings.HasPrefix(v, "-") {
		return errors.New("invalid version")
	}
	return nil
}

func Rollback(dir, ver string) (string, error) {
	if err := safeVersion(ver); err != nil {
		return "", err
	}
	if err := requireClean(dir, "rolling back"); err != nil {
		return "", err
	}
	return RunFossil(dir, "update", ver)
}

// ---- clone, remote, sync, settings ----

var urlRe = regexp.MustCompile(`^(https?|ssh|file)://[^\s]+$`)

func checkURL(u string) error {
	if !urlRe.MatchString(u) {
		return errors.New("url must start with http://, https://, ssh:// or file://")
	}
	return nil
}

// maskURL hides a password embedded in a URL before it is shown anywhere.
func maskURL(s string) string {
	return regexp.MustCompile(`(://[^/:@\s]+):[^@\s]+@`).ReplaceAllString(s, "$1:****@")
}

// cloneGroup clones a remote Fossil repository into a new group and opens a checkout.
func CloneGroup(name, url, dir string) (string, error) {
	if !projectKeyRe.MatchString(name) {
		return "", errKey
	}
	return cloneProject(name, url, dir)
}

// cloneProject is CloneGroup for a name already checked, or already in use.
func cloneProject(name, url, dir string) (string, error) {
	if err := checkURL(url); err != nil {
		return "", err
	}
	if dir == "" {
		dir = "./" + name
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	regMu.Lock()
	defer regMu.Unlock()
	reg := LoadRegistry()
	if _, ok := reg[name]; ok {
		return "", fmt.Errorf("project %q already exists", name)
	}
	repo := filepath.Join(HomeDir(), "repos", name+".fossil")
	if _, err := os.Stat(repo); err == nil {
		return "", fmt.Errorf("repository %s already exists", repo)
	}
	if err := os.MkdirAll(filepath.Dir(repo), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	route, viaSSO := sharedRoute(url)
	if viaSSO {
		// Clone through the SSO proxy, then remember the real address (no password)
		// and keep autosync off: plain fossil cannot pass the SSO gate by itself.
		if out, err := route.withProxy(func(eff string) (string, error) { return RunFossil(dir, "clone", eff, repo) }); err != nil {
			text := firstNonEmpty(out, err.Error())
			if a := explainDenied(url, text); a != nil {
				return "", a
			}
			return "", errors.New(maskURL(text))
		}
		if _, err := RunFossil(dir, "remote", route.realURL(), "-R", repo); err != nil {
			return "", errors.New(maskURL(err.Error()))
		}
		_, _ = RunFossil(dir, "settings", "-R", repo, "autosync", "off")
		if route.user != "" {
			_, _ = RunFossil(dir, "user", "default", route.user, "-R", repo)
		}
	} else if out, err := RunFossil(dir, "clone", url, repo); err != nil {
		text := firstNonEmpty(out, err.Error())
		if a := explainDenied(url, text); a != nil {
			return "", a
		}
		return "", errors.New(maskURL(text))
	}
	if _, err := RunFossil(dir, "open", repo); err != nil {
		return "", err
	}
	reg[name] = dir
	if err := saveRegistry(reg); err != nil {
		return "", err
	}
	return dir, nil
}

func GetRemote(dir string) (string, error) {
	out, err := RunFossil(dir, "remote")
	return maskURL(out), err
}

func SetRemote(dir, url string) (string, error) {
	if err := checkURL(url); err != nil {
		return "", err
	}
	if _, err := RunFossil(dir, "remote", url); err != nil {
		return "", errors.New(maskURL(err.Error()))
	}
	return GetRemote(dir)
}

// ErrWrongProject: the address belongs to a project with another history than this one.
var ErrWrongProject = errors.New("wrong project: the server's project at this address is another one")

// SyncGroup synchronises the project with its server and records how it went.
func SyncGroup(dir string) (string, error) { return Transfer(dir, "sync") }

// Transfer exchanges with the server: "push" sends, "pull" receives, "sync" does both.
func Transfer(dir, verb string) (string, error) {
	if verb != "push" && verb != "pull" && verb != "sync" {
		return "", errors.New("unknown request")
	}
	out, err := syncGroup(dir, verb)
	if err == nil && verb != "push" && !strings.Contains(strings.ToLower(out), "error:") {
		pullAbout(dir)
	}
	// Fossil says so and still ends well: nothing was exchanged
	if err == nil && strings.Contains(strings.ToLower(out), "error: wrong project") {
		err = ErrWrongProject
	}
	if err == nil && verb != "sync" && !strings.Contains(strings.ToLower(out), "error: not authorized") {
		return out, nil // only a full exchange counts as the last successful sync
	}
	if err == nil && strings.Contains(strings.ToLower(out), "error: not authorized") {
		recordSync(dir, errors.New(out), time.Now())
	} else {
		recordSync(dir, err, time.Now())
	}
	return out, err
}

// pullAbout takes the project's name and description from the server: Fossil's sync leaves
// them behind. The newer of the two wins, so what was changed here stays. It is a courtesy:
// a server that will not give them changes nothing.
func pullAbout(dir string) {
	remote, _ := RunFossil(dir, "remote")
	if route, ok := routeFor(remote); ok {
		_, _ = route.withProxy(func(eff string) (string, error) {
			return RunFossil(dir, "configuration", "pull", "project", eff)
		})
		return
	}
	_, _ = RunFossil(dir, "configuration", "pull", "project")
}

// SyncDownloads also exchanges the unversioned files, which a plain sync leaves where they are.
// For each name the newer side wins, a deletion included. A project's vault is looked at first:
// this only receives it (VaultSend sends it), and nothing is exchanged when a copy would be lost.
func SyncDownloads(dir string) (_ string, err error) {
	defer kept(dir, &err)
	plan, err := vaultBeforeSync(dir)
	if err != nil {
		return "", err
	}
	out, err := syncGroup(dir, "sync", "--unversioned")
	// without the right y, Fossil receives, warns that it did not send, and ends as if all was well
	if low := strings.ToLower(out); err == nil && (strings.Contains(low, "error: not authorized") || strings.Contains(low, "unable to push unversioned content")) {
		return out, errors.New("the server did not allow it: exchanging downloads needs Fossil's right y to send")
	}
	if err == nil {
		err = vaultAfterSync(dir, plan)
	}
	if err == nil && plan.unsent {
		out += "\nThe vault's changes were not sent: send them from the vault's own button."
	}
	return out, err
}

func syncGroup(dir, verb string, extra ...string) (string, error) {
	remote, _ := RunFossil(dir, "remote")
	if route, ok := routeFor(remote); ok {
		out, err := route.withProxy(func(eff string) (string, error) {
			return RunFossil(dir, append([]string{verb, eff, "--once"}, extra...)...)
		})
		if err != nil || strings.Contains(strings.ToLower(out), "error: not authorized") {
			text := out
			if err != nil {
				text = err.Error() + "\n" + out
			}
			if a := explainDenied(route.realURL(), text); a != nil {
				return out, a
			}
		}
		return out, err
	}
	out, err := RunFossil(dir, append([]string{verb}, extra...)...)
	// Refused as things are, but signed in to a sibling site: try with that sign-in.
	if err != nil || strings.Contains(strings.ToLower(out), "error: not authorized") {
		if route, ok := sharedRoute(remote); ok {
			o, e := route.withProxy(func(eff string) (string, error) {
				return RunFossil(dir, append([]string{verb, eff, "--once"}, extra...)...)
			})
			if e == nil && !strings.Contains(strings.ToLower(o), "error: not authorized") {
				return maskURL(o), nil
			}
		}
	}
	if err != nil {
		if a := explainDenied(remote, err.Error()+"\n"+out); a != nil {
			return "", a
		}
		return "", errors.New(maskURL(err.Error()))
	}
	if strings.Contains(strings.ToLower(out), "error: not authorized") {
		if a := explainDenied(remote, out); a != nil {
			return "", a
		}
	}
	return maskURL(out), nil
}

// Settings editable from the GUI; the CLI's `settings` passes anything through.
var guiSettings = map[string]bool{"autosync": true, "ignore-glob": true, "binary-glob": true, "clean-glob": true}

func GetSetting(dir, name string) (string, error) {
	if !guiSettings[name] {
		return "", fmt.Errorf("setting %q is not editable here", name)
	}
	out, err := RunFossil(dir, "settings", name)
	if err != nil {
		return "", err
	}
	// fossil matches by prefix (autosync also prints autosync-tries); keep the exact name.
	for _, l := range splitLines(out) {
		if f := strings.Fields(l); len(f) > 0 && f[0] == name {
			return strings.Join(f[1:], " "), nil // e.g. "(local) on"
		}
	}
	return "", nil
}

func SetSetting(dir, name, value string) (string, error) {
	if !guiSettings[name] {
		return "", fmt.Errorf("setting %q is not editable here", name)
	}
	if _, err := RunFossil(dir, "settings", name, "--", value); err != nil {
		return "", err
	}
	return GetSetting(dir, name)
}

// ---- helpers shared by the CLI, the browser GUI and the desktop app ----

// Group describes a configuration grouping for display.
type Group struct {
	Name    string `json:"name"`
	Dir     string `json:"dir"`
	Changed int    `json:"changed"`
	Missing bool   `json:"missing,omitempty"` // the folder is gone or no longer a checkout
	Remote  string `json:"remote,omitempty"`  // the server it syncs with, password masked; "" for none
	Color   string `json:"color,omitempty"`   // of its icon, when its file chose one
	Logo    string `json:"logo,omitempty"`    // a data: address
	Size    int64  `json:"size,omitempty"`    // of its repository file here, in bytes
}

// Groups lists registered groups with their number of pending changes.
func Groups() []Group {
	regMu.Lock()
	reg := LoadRegistry()
	regMu.Unlock()
	out := []Group{}
	for n, d := range reg {
		if GroupMissing(d) {
			out = append(out, Group{Name: n, Dir: d, Missing: true})
			continue
		}
		ch, _ := ChangedFiles(d)
		g := Group{Name: n, Dir: d, Changed: len(ch) + len(ExtraFiles(d))}
		if repo, err := RepositoryFile(d); err == nil {
			if st, err := os.Stat(repo); err == nil {
				g.Size = st.Size()
			}
		}
		if r, err := RunFossil(d, "remote"); err == nil {
			if r = strings.TrimSpace(r); r != "off" {
				g.Remote = maskURL(r)
			}
		}
		if repo, err := RepositoryFile(d); err == nil {
			look := ReadLook(repo)
			g.Color, g.Logo = look.Color, look.Logo
		}
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// DefaultDir is where a new group's checkout goes when none is given: ~/ConfigMagic/<name>.
func DefaultDir(name string) string {
	if r := LoadPrefs().WorkRoot; r != "" {
		return filepath.Join(r, name)
	}
	if u, err := os.UserHomeDir(); err == nil {
		return filepath.Join(u, "ConfigMagic", name)
	}
	return ""
}
