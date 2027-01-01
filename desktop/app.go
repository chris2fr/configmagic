package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	goruntime "runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/chris2fr/configmagic/internal/core"
	"github.com/chris2fr/configmagic/internal/guiserver"
	"github.com/chris2fr/configmagic/internal/release"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is bound to the JavaScript side; each exported method is callable as
// window.go.main.App.<Method>. Paths are never taken from the page: groups are
// resolved through the registry, exactly like the browser GUI.
type App struct {
	ctx    context.Context
	window *ProjectWindow // the one project this window shows; nil in the main window
	// closing is set once the person has answered; asked is when they were last asked
	closing bool
	asked   time.Time
	mu      sync.Mutex
	web     *guiserver.Running
}

// StartLink gives the configmagic:// link the app was opened with, once (nil when none).
func (a *App) StartLink() *core.AppLink { return core.TakeStartLink() }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	core.UpgradeHub()
	go core.SyncLoop(ctx.Done())
}

// SyncStatus says when the project was last synchronised.
func (a *App) SyncStatus(group string) (core.SyncState, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.SyncState{}, err
	}
	return core.SyncStatus(d), nil
}

// ServerFossil compares the server's Fossil with the one used here.
func (a *App) ServerFossil(group, path string) (core.Versions, error) {
	return core.ProjectFossil(group, path)
}

// CheckVersion asks now, at the person's request.
func (a *App) CheckVersion() (map[string]any, error) {
	v, err := core.LatestRelease(appVersion())
	return map[string]any{"version": v}, err
}

// SelfUpdate brings the app to the latest release. The installer, or the new app, is started
// and this one closes.
func (a *App) SelfUpdate() (core.Updated, error) {
	u, err := core.SelfUpdate(appVersion(), true)
	if err != nil || u.Manual != "" {
		return u, err
	}
	next := u.Installer
	if next == "" {
		if next, err = os.Executable(); err != nil {
			return u, err
		}
		// Linux says so of a program that was replaced while running
		next = strings.TrimSuffix(next, " (deleted)")
	}
	if err := core.RunAfterQuit(next); err != nil {
		return u, err
	}
	a.closing = true // an update was asked for: nothing more to ask
	go func() {
		time.Sleep(500 * time.Millisecond) // the answer reaches the window first
		runtime.Quit(a.ctx)
	}()
	return u, nil
}

// NewVersion names a release newer than this program, or nothing.
func (a *App) NewVersion() map[string]any {
	return map[string]any{"version": core.NewerVersion(appVersion())}
}

type text = map[string]any

func (a *App) Groups() []core.Group { return core.Groups() }

// Templates lists what a project can start from.
func (a *App) Templates(lang string) []core.TemplateInfo { return core.Templates(lang) }

func (a *App) Init(group, dir, template, lang, title, description string) (text, error) {
	if dir == "" {
		dir = core.DefaultDir(group)
	}
	d, err := core.InitProject(group, dir, template, lang, title, description)
	return text{"dir": d}, err
}

func (a *App) Clone(group, url, dir string) (text, error) {
	if dir == "" {
		dir = core.DefaultDir(group)
	}
	d, err := core.CloneGroup(group, url, dir)
	return text{"dir": d}, accessFail(err)
}

func (a *App) Status(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	ch, err := core.ChangedFiles(d)
	added, missing := core.AddedAndMissing(d)
	return text{"changes": ch, "extras": core.ExtraFiles(d), "added": added, "missing": missing}, err
}

func (a *App) run(group string, f func(dir string) (string, error)) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	out, err := f(d)
	return text{"text": out}, err
}

func (a *App) Diff(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.RunFossil(d, "diff") })
}

func (a *App) Log(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.RunFossil(d, "timeline", "-n", "50") })
}

// LargeFiles are those of the next commit the person is to confirm.
func (a *App) LargeFiles(group string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	big, err := core.LargeFiles(d)
	return map[string]any{"files": big}, err
}

func (a *App) Commit(group, message string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.CommitTracked(d, message) })
}

// Track adds untracked files to the next commit; Untrack takes one out again.
func (a *App) Track(group string, files []string) (text, error) {
	return a.run(group, func(d string) (string, error) { return "", core.TrackFiles(d, files) })
}

func (a *App) Untrack(group, file string) (text, error) {
	return a.run(group, func(d string) (string, error) { return "", core.UntrackFile(d, file) })
}

// AddFields are the questions of "Add…"; AddEntry writes the answers in the project.
func (a *App) AddFields(kind, lang string) []string { return core.AddFields(kind, lang) }

func (a *App) AddEntry(group, kind, lang, name string, values []string) (map[string]string, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	p, err := core.AddEntry(d, kind, lang, name, values)
	return map[string]string{"path": p}, err
}

// Inventory lists what the project has, with what is due first.
func (a *App) Inventory(group string) ([]core.Item, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return core.Inventory(d, time.Now())
}

// EditEntry changes the answers of one record of the inventory.
func (a *App) EditEntry(group, path string, values []string) error {
	d, err := core.GroupDir(group)
	if err != nil {
		return err
	}
	return core.EditEntry(d, path, values)
}

func (a *App) Rollback(group, version string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.Rollback(d, version) })
}

func (a *App) Update(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.RunFossil(d, "update") })
}

func (a *App) Sync(group string) (text, error) {
	t, err := a.run(group, core.SyncGroup)
	return t, accessFail(err)
}

// Transfer sends ("push") or receives ("pull") only.
func (a *App) Transfer(group, verb string) (text, error) {
	t, err := a.run(group, func(d string) (string, error) { return core.Transfer(d, verb) })
	return t, accessFail(err)
}

// accessFail passes a refusal to the page with its data, so the page can word it in
// the person's language: the error text is "ACCESS:" and the JSON of AccessError.Info.
func accessFail(err error) error {
	var ae *core.AccessError
	if errors.As(err, &ae) {
		core.RememberRequestPage(ae.RequestURL)
		b, _ := json.Marshal(map[string]any{"error": ae.Error(), "access": ae.Info()})
		return errors.New("ACCESS:" + string(b))
	}
	return err
}

func (a *App) Remote(group string) (text, error) {
	return a.run(group, core.GetRemote)
}

func (a *App) SetRemote(group, url string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SetRemote(d, url) })
}

func (a *App) Setting(group, name string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.GetSetting(d, name) })
}

func (a *App) SetSetting(group, name, value string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SetSetting(d, name, value) })
}

func (a *App) Branches(group string) ([]core.Branch, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return core.ListBranches(d)
}

func (a *App) NewBranch(group, name string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.NewBranch(d, name) })
}

func (a *App) SwitchBranch(group, name string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SwitchBranch(d, name) })
}

func (a *App) Merge(group, name string, integrate bool) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.Merge(d, name, integrate) })
}

func (a *App) Undo(group string) (text, error) {
	return a.run(group, core.Undo)
}

// PickFolder opens the operating system's folder chooser.
func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Choose a folder for the checkout"})
}

// ServerProjects lists the projects of the hub server that can be cloned.
func (a *App) ServerProjects() core.ServerProjects { return core.ListServerProjects() }

// SetCloneServer makes address the hub server.
func (a *App) SetCloneServer(address string) (map[string]any, error) {
	if err := core.SetCloneServer(address); err != nil {
		return nil, err
	}
	return map[string]any{"server": core.CloneBase()}, nil
}

// AskCreate points a new project at its address on the hub server and opens, in the default
// browser, the page where it is asked for. The address comes from the program, not the page.
func (a *App) AskCreate(group, name string) (map[string]any, error) {
	if name == "" {
		name = group
	}
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	page, err := core.AskOnServer(d, name)
	if err != nil {
		return nil, err
	}
	runtime.BrowserOpenURL(a.ctx, page)
	return map[string]any{"url": page}, nil
}

// Opener gives the program that opens this project's folder, and the default one.
func (a *App) Opener(group string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return map[string]any{"command": core.FolderOpener(d), "default": core.GetOpener()}, nil
}

// SetOpener chooses the program for this project's folder ("" = the default).
func (a *App) SetOpener(group, command string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	if err := core.SetFolderOpener(d, command); err != nil {
		return nil, err
	}
	return a.Opener(group)
}

// OpenFolder opens the group's working folder in the file manager.
func (a *App) OpenFolder(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return "Opened " + d, core.OpenFolder(d) })
}

// SocketOffered says whether the server offers the alpha WebSocket.
func (a *App) SocketOffered() map[string]bool {
	return map[string]bool{"offered": core.SocketOffered()}
}

// Prefs returns the settings window's data (see guiserver.PrefsView).
func (a *App) Prefs() (map[string]any, error) {
	guiserver.Version = appVersion()
	return guiserver.PrefsView(), nil
}

// SetPrefs stores the settings: file manager, working-folder root, Fossil program and
// the address of the administration site.
func (a *App) SetPrefs(opener, workRoot, fossilPath, hubDomain string, syncMinutes int, noUpdateCheck, inventory, orders, webSocket, console bool, codeWarnMB, codeMaxMB int) (map[string]any, error) {
	err := core.SetPrefs(core.Prefs{SyncMinutes: syncMinutes, NoUpdateCheck: noUpdateCheck, Inventory: inventory, Orders: orders, WebSocket: webSocket, Console: console, Opener: opener, WorkRoot: workRoot, FossilPath: fossilPath, HubDomain: hubDomain, CodeWarnMB: codeWarnMB, CodeMaxMB: codeMaxMB})
	return guiserver.PrefsView(), err
}

// OpenURL opens a link in the default browser. Only Configmagic's own sites, its
// repository and the administration site set in Settings are allowed; the page cannot open arbitrary addresses.
func (a *App) OpenURL(u string) error {
	admin, err := core.AdminSite()
	if err != nil {
		admin = ""
	}
	if !mayOpen(u, admin) {
		return errors.New("address not allowed")
	}
	// a project's own pages open already signed in
	if p, err := url.Parse(u); err == nil && (strings.HasPrefix(p.Path, "/f/") || strings.HasPrefix(p.Path, "/p/")) {
		u = core.BrowserLink(u)
	}
	runtime.BrowserOpenURL(a.ctx, u)
	return nil
}

// mayOpen is whether the page may send u to the person's browser: Configmagic's own sites, and
// those of the Hub set in Settings (admin is its administration site).
// OpenLink opens a link somebody wrote in a page, a post, a ticket or the chat and the person
// touched: the system's browser, or whatever program answers to that kind of address. The page
// asks first about anything but web and mail.
func (a *App) OpenLink(u string) error {
	if strings.HasPrefix(strings.ToLower(u), "file:") {
		return openLinkedFolder(u)
	}
	address := writtenLink(u)
	if address == "" {
		return errors.New("address not allowed")
	}
	runtime.BrowserOpenURL(a.ctx, address)
	return nil
}

// Wails drops, without a word, an address that holds one of these; written as %XX it passes.
var wailsRefuses = strings.NewReplacer(";", "%3B", "|", "%7C", "`", "%60", "$", "%24", "\\", "%5C", "<", "%3C", ">", "%3E",
	"*", "%2A", "{", "%7B", "}", "%7D", "[", "%5B", "]", "%5D", "(", "%28", ")", "%29", "~", "%7E", "!", "%21")

// writtenLink is the address as it can be opened, or "" for one that cannot: a script, a file of
// this computer, or FTP (Wails refuses the last two, as browsers do for a page's links).
func writtenLink(u string) string {
	if len(u) > 2000 || strings.ContainsFunc(u, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return ""
	}
	p, err := url.Parse(u)
	if err != nil {
		return ""
	}
	switch strings.ToLower(p.Scheme) {
	case "", "javascript", "vbscript", "data", "file", "ftp":
		return ""
	case "http", "https":
		if p.Host == "" {
			return ""
		}
	case "mailto":
		// nothing that would have the mail program attach a file of this computer
		q := p.Query()
		if q.Has("attach") || q.Has("attachment") {
			return ""
		}
	}
	return wailsRefuses.Replace(u)
}

func mayOpen(u, admin string) bool {
	allowed := []string{"https://www.configmagic.com/", "https://resdigita.com/", "https://github.com/chris2fr/configmagic",
		"https://configmagic.com/", "https://admin.configmagic.com/", "https://fossil.configmagic.com/", "https://acces.configmagic.com/", "https://console.configmagic.com/", "https://configmagic.configmagic.com/",
		// a new message in the person's own mail program, with nobody in it yet
		"mailto:?subject="}
	// the Hub the person set (plain https only): its administration, a project's beside it, and
	// its own wiki, tickets, forum and chat
	if strings.HasPrefix(admin, "https://") {
		hub := strings.TrimSuffix(strings.TrimSuffix(admin, "/"), "/admin")
		allowed = append(allowed, admin, hub+"/p/", hub+"/app/", hub+"/hub/", hub+"/www/", hub+"/admin/", hub+"/console/", hub+"/public/")
	}
	for _, ok := range allowed {
		if strings.HasPrefix(u, ok) {
			return true
		}
	}
	return false
}

// OpenRequestPage opens, in the default browser, the page the last refusal said to ask
// for access on. It takes no address from the page: only the one the server named.
func (a *App) OpenRequestPage() error {
	u := core.RequestPage()
	if u == "" || !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://127.0.0.1") && !strings.HasPrefix(u, "http://localhost") {
		return errors.New("no page to ask for access was named")
	}
	runtime.BrowserOpenURL(a.ctx, u)
	return nil
}

// Language is the one last chosen, "" when none was.
func (a *App) Language() string { return core.SavedLanguage() }

// SetLanguage re-labels the native menu ("en", "fr", "ru", "ar" or "es").
func (a *App) SetLanguage(lang string) {
	if !supportedLang(lang) {
		lang = "en"
	}
	core.SaveLanguage(lang)
	if a.ctx == nil {
		return
	}
	if a.NativeMenu() {
		runtime.MenuSetApplicationMenu(a.ctx, a.menu(lang))
		runtime.MenuUpdateApplicationMenu(a.ctx)
	}
}

// NativeMenu says whether the system's menu bar is used (macOS, whose apps have theirs at the
// top of the screen). Elsewhere the page draws its own: it greys entries, lists what was opened
// lately and follows the sign-in, which a menu fixed once the window is shown cannot (Linux).
func (a *App) NativeMenu() bool { return goruntime.GOOS == "darwin" }

func (a *App) systemMenu(lang string) *menu.Menu {
	if !a.NativeMenu() {
		return nil
	}
	return a.menu(lang)
}

// version is set by the release build (-ldflags "-X main.version=v1.2.3").
var version string

func appVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return release.Dev
}

// SyncMode says how the project synchronises: "off", "commit" or minutes.
func (a *App) SyncMode(group string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return map[string]any{"mode": core.SyncMode(d)}, nil
}

// SetSyncMode chooses how the project synchronises.
func (a *App) SetSyncMode(group, mode string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	if _, err := core.SetSyncMode(d, mode); err != nil {
		return nil, err
	}
	return a.SyncMode(group)
}

// SetAutosync turns auto-sync on or off for the project. Behind a sign-in gate, turning it on
// asks the server for a sync token and gives it to Fossil.
func (a *App) SetAutosync(group string, on bool) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	out, err := core.SetAutosync(d, on)
	return text{"text": out}, err
}

// AutosyncCheck says which of the things auto-sync needs works, step by step.
func (a *App) AutosyncCheck(group string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	return map[string]any{"steps": core.AutosyncCheck(d)}, nil
}

// OpenRemoteUI opens, in the default browser, the Fossil of the project's server. The address
// is the checkout's own remote (without credentials), not something the page sends.
func (a *App) OpenRemoteUI(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	u, err := core.RemoteUIURL(d)
	if err != nil {
		return nil, err
	}
	runtime.BrowserOpenURL(a.ctx, core.BrowserLink(u))
	return text{"url": u}, nil
}

// Activity lists what happened lately in the project; where "server" keeps what the server has.
func (a *App) Activity(group, where string) (map[string]any, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	list := core.Activity
	if where == "server" {
		list = core.ServerActivity
	}
	entries, err := list(d)
	if err != nil {
		return nil, err
	}
	return map[string]any{"entries": entries}, nil
}

// OpenAdminUI opens the project's page on the administration site.
func (a *App) OpenAdminUI(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	u, err := core.AdminUIURL(d)
	if err != nil {
		return nil, err
	}
	runtime.BrowserOpenURL(a.ctx, u)
	return text{"url": u}, nil
}

// Print opens the system's print window for what the app shows.
func (a *App) Print() { runtime.WindowPrint(a.ctx) }

// CopyText puts text on the clipboard: the app's window cannot always do it itself.
func (a *App) CopyText(text string) error { return runtime.ClipboardSetText(a.ctx, text) }

// OpenEntry opens the page of one entry in the default browser.
func (a *App) OpenEntry(group, id, where string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	u, err := core.EntryURL(d, id, where == "server")
	if err != nil {
		return nil, err
	}
	runtime.BrowserOpenURL(a.ctx, u)
	return text{"url": u}, nil
}

// Account says who is signed in to the project's server.
func (a *App) Account(group string) (core.ServerAccount, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.ServerAccount{}, err
	}
	return core.AccountFor(d), nil
}

// SetFossilAccount keeps the project's own Fossil user and password.
func (a *App) SetFossilAccount(group, user, password string) (core.ServerAccount, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.ServerAccount{}, err
	}
	if err := core.SetFossilAccount(core.AccountFor(d).Host, user, password); err != nil {
		return core.ServerAccount{}, err
	}
	return core.AccountFor(d), nil
}

// OpenFossilUI starts Fossil's own web interface for the group (127.0.0.1 only)
// and opens it in the default browser.
func (a *App) OpenFossilUI(group string) (text, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return nil, err
	}
	u, err := core.StartFossilUI(d)
	if err != nil {
		return nil, err
	}
	runtime.BrowserOpenURL(a.ctx, u)
	return text{"url": u}, nil
}

// Project returns the repository's project name and description.
func (a *App) Project(group string) (core.Project, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.Project{}, err
	}
	return core.GetProject(d)
}

// Look and SetLook are the colour and logo of a project's icon, kept in its file.
func (a *App) Look(group string) (core.Look, error) { return core.GroupLook(group) }

func (a *App) SetLook(group, color string, logo *string) (core.Look, error) {
	return core.SetGroupLook(group, color, logo)
}

// RemoteLook changes one of the two on the server too: "look-color" or "look-logo".
func (a *App) RemoteLook(op, project, value string) (any, error) {
	if op != "look-color" && op != "look-logo" {
		return nil, errors.New("unknown administration operation")
	}
	out, err := core.AdminOp(op, map[string]string{"project": project, "color": value, "logo": value})
	return out, accessFail(err)
}

// SkinStatus says which skin the project has and whether it is current.
func (a *App) SkinStatus(group string) (core.SkinState, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.SkinState{}, err
	}
	return core.SkinStatus(d, "", core.SkinOptions{})
}

// SkinApply applies the multilingual skin to the project, or only reports what would change.
func (a *App) SkinApply(group, lang string, wiki bool, indexPage string, dryRun bool) (text, error) {
	return a.run(group, func(d string) (string, error) {
		return core.ApplySkin(d, "", core.SkinOptions{Lang: lang, Wiki: wiki, IndexPage: indexPage, DryRun: dryRun})
	})
}

// SkinRestore puts back the skin that was in place before the last apply.
func (a *App) SkinRestore(group string) (text, error) {
	return a.run(group, func(d string) (string, error) { return core.SkinRestore(d, "") })
}

// AdminOp calls the administration site (accounts panel): whoami, users, create, caps,
// password or delete. It uses the SSO login stored for that site.
func (a *App) AdminOp(op, project, email, caps string) (any, error) {
	args := map[string]string{"project": project, "email": email, "caps": caps}
	if strings.HasPrefix(op, "request-") {
		args["id"] = email // the page's fourth slot carries the request's id for these operations
	}
	out, err := core.AdminOp(op, args)
	if err != nil {
		return nil, accessFail(err)
	}
	var v any
	_ = json.Unmarshal(out, &v)
	return v, nil
}

// MySetting reads ("me") or changes ("me-set") what the person signed in chose for themselves,
// which the Hub keeps.
func (a *App) MySetting(op, name, value string) (any, error) {
	if op != "me" && op != "me-set" {
		return nil, errors.New("unknown request")
	}
	out, err := core.AdminOp(op, map[string]string{"name": name, "value": value})
	if err != nil {
		return nil, accessFail(err)
	}
	var v any
	_ = json.Unmarshal(out, &v)
	return v, nil
}

// RemoteDetails changes the name and description of a project on the server.
func (a *App) RemoteDetails(project, name, description string) (any, error) {
	out, err := core.AdminOp("details-set", map[string]string{"project": project, "name": name, "description": description})
	if err != nil {
		return nil, accessFail(err)
	}
	var v any
	_ = json.Unmarshal(out, &v)
	return v, nil
}

// RemoteSkin reads ("skin"), applies ("skin-apply") or restores ("skin-restore") the skin of a
// project on the server, through the administration site.
func (a *App) RemoteSkin(op, project, lang, wiki, dryRun, indexPage string) (any, error) {
	if !strings.HasPrefix(op, "skin") {
		return nil, errors.New("unknown administration operation")
	}
	out, err := core.AdminOp(op, map[string]string{"project": project, "lang": lang, "wiki": wiki, "dry_run": dryRun, "index_page": indexPage})
	if err != nil {
		return nil, accessFail(err)
	}
	var v any
	_ = json.Unmarshal(out, &v)
	return v, nil
}

// SSOHosts lists the signed-in hosts (no secrets); SSOLogin starts a sign-in and
// returns the code to show; SSOProgress is polled until it is done; SSOCancel and
// SSOLogout end a waiting sign-in and forget a host.
func (a *App) SSOHosts() []core.SSOHost { return core.SSOHosts() }

func (a *App) SSOLogin(address, issuer, clientID, fossilUser, fossilPassword string) (core.LoginView, error) {
	return core.StartLogin(address, issuer, clientID, fossilUser, fossilPassword)
}

func (a *App) SSOProgress() core.LoginView { return core.LoginProgress() }

func (a *App) SSOOpen() { core.ReopenLoginPage() }

func (a *App) SSOCancel() core.LoginView { return core.CancelLogin() }

func (a *App) SSOLogout(host string) error { return core.SSOLogout(host) }

// SetProject stores the project name and description.
func (a *App) SetProject(group, name, description string) (core.Project, error) {
	d, err := core.GroupDir(group)
	if err != nil {
		return core.Project{}, err
	}
	if err := core.SetProject(d, core.Project{Name: name, Description: description}); err != nil {
		return core.Project{}, err
	}
	return core.GetProject(d)
}

// Adopt adds an existing checkout folder, or imports a Fossil repository file, as a group.
func (a *App) Adopt(group, path string) (text, error) {
	d, kind, err := core.OpenExisting(group, path)
	return text{"dir": d, "kind": kind, "group": core.GroupNameFor(group, path)}, err
}

// RenameGroup, MoveGroup and ForgetGroup manage the list of projects (groups.json);
// none of them touches a project's files.
func (a *App) RenameGroup(group, name string) (text, error) {
	return text{"ok": true}, core.RenameGroup(group, name)
}
func (a *App) MoveGroup(group, dir string) (text, error) {
	return text{"ok": true}, core.MoveGroup(group, dir)
}
func (a *App) ForgetGroup(group string) (text, error) {
	return text{"ok": true}, core.ForgetGroup(group)
}

// PickFile opens the operating system's file chooser for a Fossil repository file.
func (a *App) PickFile() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choose a Fossil repository file",
		Filters: []runtime.FileFilter{{DisplayName: "Fossil repository (*.fossil, *.fsl)", Pattern: "*.fossil;*.fsl"}, {DisplayName: "All files", Pattern: "*"}},
	})
}

// OpenInBrowser starts the local web interface (127.0.0.1 only, one-time
// token) and opens it in a browser tab. It prefers a fixed port and falls back
// to any free one. When the tab is closed the server stops by itself; the next
// click starts a fresh one.
func (a *App) OpenInBrowser() (text, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.web != nil {
		select {
		case <-a.web.Done():
			a.web = nil
		default:
		}
	}
	if a.web == nil {
		r, err := guiserver.StartWith(guiserver.Options{Port: webPort, FallbackToFree: true, AutoStop: true})
		if err != nil {
			return nil, err
		}
		a.web = r
	}
	runtime.BrowserOpenURL(a.ctx, a.web.URL)
	return text{"text": "Opened in browser", "port": a.web.Port}, nil
}

// webPort is tried first so the address is predictable; any free port is used if it is taken.
const webPort = 47831

func (a *App) shutdown(ctx context.Context) {
	core.StopFossilUIs()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.web != nil {
		a.web.Stop()
	}
}
