# Backlog

Things noticed and not done yet. Newest first. Delete a line when it is done.

## Personal settings (Chris, 2026-12-30)

- **Between Hubs**: not built. A person’s settings are in `fx_configmagic_hub_users` and `fx_configmagic_hub_usersettings` of `hub.fossil`, which Fossil’s sync does not carry; copying them to another Hub needs its own exchange, with a rule per setting (`userSettings` in `internal/adminsrv/usersettings.go`).
- **Keycloak**: the `zoneinfo` claim (from an LDAP attribute, by a mapper) could give the first time zone.
- **Fossil’s own pages** still show UTC.

## Hub addresses (Chris, 2026-12-31: thinking it over, nothing moved yet)

- **Decided:** `/me/` is one’s own account (time zone, sync tokens, access keys, requests). Addresses of one or two letters: `/p/`, `/f/`, `/u/`, `/g/`, `/me/`, `/r/`, perhaps `/a/` for `/admin/` (old ones keep working).
- **Suggested:** `/hub/` the dashboard, `/p/` the projects (`/p/<name>`, console included), `/f/<name>` Fossil as today (clones point there), `/admin/` to run the Hub, `/g/` only once groups hold members and rights (not also `/o/`), one website only (no `/hub/www/`), and one Hub Admin setting for what `/` shows.
- **Open:** whether groups or organisations become real things.

## Names of the parts (Chris, 2026-12-31)

`cm-fossil` (the carried Fossil), `cm-cli`, `cm-desktop`, `cm-webapp` (the same screens in a browser on localhost), `cm-hub`, `cm-app` (phone), `cm-vscode`, `cm-extension` (browser).

- **Discussed, not decided:** two programs only (`configmagic`, `configmagic-hub`), retiring `configmagic-server` once flakeops has moved off it; in one project’s screens, a “Configmagic | Fossil” switch with Fossil’s interface framed below the app’s bar.

## Accessibility

- The website’s own `site.css` (a file of the Hub’s project, not of this repository) puts the accent colour on the numbered `strong` of the story, too faint in some themes.

## Fossil 2.28 everywhere (Chris, 2026-12-30)

Configmagic should only ever run the Fossil it carries. Still without one: **Linux on ARM** (no pinned official build: add one or build it from source in the release) and the **Nix package and modules** (`pkgs.fossil`, whatever version nixpkgs has; `nix/*.nix` also call it directly).
- **`fx_configmagic_project_*` tables should mostly synchronise** (Chris, 2026-12-30): Fossil never syncs `fx_` tables, so it needs our own exchange, either an unversioned file per table (the newest whole file wins; offline) or a row by row exchange through the Hub (merges; needs a Hub), with a rule per table for what stays.
  - Chris: a backup is also wanted, as an unversioned file, or a versioned file on a `configmagic` (or `configmagic_project`) branch, or both, configurable. The branch keeps history; the unversioned file keeps only the newest.

## Legacy addresses: remove at v0.7 or v1.0, whichever comes first (Chris, 2026-12-27)

- To remove: `/public/`, `/console/`, `/app/` (the list, now `/hub/app/`), `/site/`, `/access`, `/permissions`, `/hub-admin/`, `/wiki`, `/tickets`, `/forum`, `/chat`, `/install`, `/admin/permissions`, `/admin/connect`, `/admin/api/`, `/api/site`.
- **At least one release before**: move what still calls them to the new ones: the desktop and Android apps and the command line (`/admin/api/`, `/admin/permissions/new`), the plugins, the hub's own pages (`/admin/api/`), `docs/js/account.js` and the skin (`/api/site`, `/site/login`).
- Installed apps older than that release stop working with a hub that has removed them: say so in its release notes.

## Asked for after v0.5.5 (2026-12-26)

- **Trash on the Hub** (built in v0.5.6): no deleting for good from the page, nothing tells the project’s people, and the older creation services do not know a trashed name.
- **Trash a project on one’s computer.** The desktop app has “Delete the local copy…” (working files and `.fossil` together) and “Remove from the list”. To add: choosing the working copy and the `.fossil` file separately, and a system trash rather than deleting.
- **Bring `/hub/fossil/` and the app’s views (`/hub/…`, `/app/<project>/…`) closer:** menu, names and looks.

## v0.5.0: the Hub's own project, one menu (decided 2026-12-26; built, not released)

The hub makes a project of its own, `hub` (not listed; Setup for Hub Admins). `/www/` is made
from its files (README.md or index.md; `menu.md`; `en/` `fr/` `es/`), `/hub/fossil/` shows its
Fossil pages, whose home lists the projects in TH1; `/wiki` `/tickets` `/forum` `/chat`
`/hub/setup` lead there. `/app/` has the instructions and the projects. One menu on these pages.

Open points:
- Any signed-in account reads the Hub project's wiki; posting (tickets, forum, chat) is given in
  its Setup, account by account. Visitors not signed in use `/hub/`.
- The menu is not on the pages of other projects (their gear has Home, Hub, App, Fossil UI) nor
  inside `/app/<project>`.
- No search on `/www/`.

## One sign-in, and the hub at configmagic.com (Chris, 2026-12-26; in v0.5.0)

Built: `configmagic login` uses the hub's one-click sign-in like the apps; how one public
Keycloak client serves the web and the code sign-in is in `docs/sso.md`. `configmagic.com`
replaces `hub.configmagic.com`; `www.configmagic.com` stays the website. On the server
(flakeops): `configmagic.com` as the hub (public address, Keycloak return address,
certificate), and the one public client (the Nix module still asks for a secret file).

## v0.4.8: fixed addresses on the hub (decided 2026-12-26)

Also in v0.4.8: the new-project form asks a description (required) right after the name; starting templates only with `--project-templates`; a glossary of Project ID, Hash, Name, Description.

Released as v0.4.8. `/static/` is reserved only: nothing is served there.

A project's name never appears at the top level of the hub.

- `/www/` the website; `/hub/` the hub's front page and the person's projects; `/` goes to `/www/` signed out, `/hub/` signed in.
- `/f/<name>` the Fossil project (unchanged: sync addresses depend on it); `/app/<name>` the app interface for it; `/app/<name>/admin/` its administration (`/admin/` is the way in).
- `/hub/admin/` administration of Configmagic itself; `/console/`; `/api/`; `/static/`. `/auth/` and `/.well-known/` stay.
- Keep forwarding the earlier addresses (`/admin/…`, `/<name>`), including those the apps use.
- Refuse the reserved words as names of new projects, and list existing ones that clash (`Server.Shadowed`).
- Also: `/llms.txt`.
- Language in the address for the website only (`/www/en/`, `/www/fr/`, `/www/es/`). Elsewhere: the person's remembered choice (shared by these pages, switched with `?lang=`), then the browser's, then English. Old `/<name>` forwarding leaves language codes alone.
- Separate, later: the languages differ (website en/fr/es; hub en/fr/ru/es; Fossil skin fr/en/ar; app en/fr/ru/ar/es).

## v0.4.4 (added 2026-12-25)

- **Untried on real devices:** the Fossil pages with skin v19 on a phone, the new Android screens, the sync question in the desktop window and in VS Code.
- **Projects created as Group before v0.4.4** keep `*@*` on their list (Protected, then called Group), so anyone signed in still opens them: remove the line where that is not wanted.
- **Sign-in service** stays on `key.resdigita.org` (site links moved to resdigita.com).

## Browser extension (added 2026-12-23)

- **Untried** in the real Chrome and Firefox, on the real sites; the app link from the popup above all.
- **Not in the stores** (Chrome Web Store, addons.mozilla.org): Firefox signing is in the release, untried until the keys are saved; then point the download button at the `.xpi`.

## Server, after v0.3.2 (added 2026-12-23)

- **Project creation failed** ("fossil new", code 1) for two requests of 2026-12-20; cause unknown, to be read in the creation service’s log. Both were cleared from the administration page.
- **Downloads and "Try again"** for a failed project request: tried on a test server only.
- **Windows code signing**: the build is ready (RELEASE.md), no certificate yet; choose a provider.

## Arabic on the desktop (added 2026-12-23)

- A native reader has not checked it. The **Add…** forms and the Inventory’s field names stay in English, French or Russian; no Arabic on Android or on the server pages.

## Android update (added 2026-12-23)

- **Older tablet**: installing the APK was refused; Configmagic needs Android 7.0 or later. The tablet’s version is not known yet.
- **Untried** on a phone: the download and Android’s installer.

## Desktop Local and Base (added 2026-12-23)

- **Skin on the server** (Remote → Skin): tried against stand-in replies only.
- **Untried**: the Base and Local screens in the real desktop window on Windows and macOS.
- **History in Base** lacks what the old panes had: marks for "not sent yet" and links to open an entry in the browser.
- **Files opened from Base** leave a temporary copy behind.
- **Projects named before the name rule** (capitals, or the server folder as in `fossil-name`) keep their names; renaming in Manage projects changes the list, not the repository file.

## Forum (added 2026-12-22)

- **Fossil itself** (2.28, checked): anyone who may post can rewrite another person’s post with a hand-made request to its web pages; the earlier version stays in history. The app refuses it. Consider blocking it at the door.
- **Android forum editing and the new roles** (v0.2.9): untried on a phone.

## Later

- **Second factor to appoint an administrator** of Configmagic (asked 2026-12-22): adding one on the administration site should require a fresh two-factor check, for example by asking the sign-in service (Keycloak) to re-authenticate with its second factor.

## Markdown editor (asked 2026-12-22)

- An optional richer editor for Markdown, **off by default**, turned on by each person: toolbar and preview, over the plain text (it must not rewrite a file's lines: the Inventory reads them). Console and web pages first, then Android (wiki, forum, tickets). The library is shipped with Configmagic, not loaded from another site.

## Skin translations (added 2026-12-22)

- Forum, ticket and wiki pages are translated in French and Arabic by the skin: a native reader has not checked the Arabic; no Russian (the skin has no Russian at all); the wiki editor and some messages keep English words.

## Orders (added 2026-12-22)

- Orders are to move **outside** the project tool: an order kept there, with its prices and the client's approval, pointing to Fossil items (change records, tickets, check-ins, wiki pages). Which tool is not chosen. The order records inside a project are a first look, not the target: do not build invoicing or online approval on them.

## Seen as a user (added 2026-12-22)

From [people](design/user-review-2026-12.md) and [situations](design/user-review-2026-12-situations.md); the larger items are on the roadmap.

- **Search**: projects made before v0.2.6 have it off; turn it on for each (administration page), or for all at once.
- **Allowed list**: a person added there by hand still waits for the accounts service before they can work; only an accepted request makes the account at once.
- **Answer e-mails** (v0.2.7) have only been tested as text: check one arrives from the real mail server.
- **Android wiki**: renaming and deleting are untried on a real phone.
- **Command line**: in English only.
- **Contributors made before v0.2.7** lack `f` (creating wiki pages): choose "Contributor" again for them, or add a bulk update.
- **New projects** show "Unnamed Fossil Project" when made with plain Fossil.
- **App**: "Go to version" (Local, Branches & tags) has to be typed; let it be chosen in the history.
- **Website**: code colouring is loaded from cdnjs; the menu takes three lines at about 1100 pixels.
- **VS Code extension**: clone, sync, branches, the French and Russian texts, and desktop VS Code are untried.
- **Console**: untried on a phone.
- **Android**: wiki writing and opening or saving a file are untried on a real phone.

## Templates (added 2026-12-22)

- The three templates are our guess: compare them with a project that is already kept well.
- The Russian text needs the Russian reader; publishing a local project does not send its ticket types.

## v0.2.0 (added 2026-12-22)

- **Try the iOS app**, pull to refresh included: `mobile/ios/TESTING.md` (needs a person with a Mac).
- **Russian text**: a native reader has not checked it. `scripts/make-ru-review.py` makes the review document.
- **Still in English** in French and Russian: the Fossil install hint and some success messages.
- **Windows**: the installer is tried by the build (amd64 and arm64), but no person has used it, and the arm64 command line program has never been run.
- **Android**: pull to refresh has not been tried on a phone.
- **Administrator e-mails** have only been sent to a test mail server: set `notify` on the real one and try it (deployment side).
- **Interval sync** and the update notice: not yet seen in the built desktop app.
- **Access page** lists every project name, private ones included, to anyone signed in (asked for on 2026-12-22). Hide private names if that proves unwanted.
- **`configmagic autosync check`** has only been run against a fake server: run it against the real one.
- **Sign-in gate**: no limit on the rate of HTTP Basic attempts (deployment side).
- **Russian documentation** for the website: not started.

## Keychain (added after v0.1.10)

- **Try the keychain on macOS and on Windows.** The code compiles for both (amd64 and arm64) but has only been run on Linux, against a real GNOME Keyring. Nobody has run `configmagic login` there yet.
  - macOS (`internal/sso/keys_darwin.go`, the `security` tool): log in, then `configmagic sso` should say "kept in the operating system's keychain" and the item "configmagic-sso" should appear in Keychain Access; `logout` should remove it. Check that `security -i` really reports a failure on stderr (the code assumes it does, because it exits 0), and what happens when the keychain is locked.
  - Windows (`internal/sso/keys_windows.go`, advapi32 called directly): the same checks in Credential Manager (entries named `configmagic-sso/<host>/0`, `/1`, ...). Check a long login that needs more than one entry, and that `logout` removes every entry. The struct layout of `CREDENTIALW` is written by hand and is the likeliest thing to be wrong.
  - Also check an old `sso.json` is moved over and that `CONFIGMAGIC_KEYRING=require` refuses cleanly when there is no keychain.
- Linux: logins over about 8 KB do not fit in `secret-tool` and stay in the file. Look at chunking them if real Keycloak tokens turn out to be that large (measure one first).
- Logins stored in `sso.json` before this change are read by v0.1.10 only; once a newer version moves them to the keychain, going back to v0.1.10 shows "not logged in" (log in again).

## Login (device authorization)

- **"You are already authenticated as different user '…' in this session. Please sign out first."** seen on 2026-12-17 when approving `configmagic login` against Keycloak (`configmagic-cli`, realm `master`) in a browser already signed in as another user. Investigated 2026-12-17; not reproduced (the login service is not reachable from the build sandbox).
  - **Is it us? No.** The only request we send is the device request, with `client_id` and `scope` and nothing else (no `login_hint`, `prompt` or user name; now guarded by `TestDeviceRequestSteersNoUser`). The address we print is the one the login service gave us. Everything after that happens in the browser, between the person and Keycloak.
  - **What the message means.** It is Keycloak's, raised when one login session already holds one user (here `chris`) and a later step identifies a different one. Likely ways in, none confirmed: the address opened in a second tab or reused after a first attempt; typing a different username (or choosing a different identity provider) while the browser still has a session for `chris`; a login started from another client in the same browser.
  - **What would settle it.** Ask Chris: which username was typed, whether the page was opened twice, and whether the realm offers an upstream identity provider. A repeat in a private window with only the printed address would show whether it is the browser's old session.
  - **Still open:** whether the `master` realm is the right one for this client (a realm for people may be better). (The hint is now printed with the first address too.)

## Multilingual site (added after v0.1.10)

Done in v0.1.12: two sites, `/en/` and `/fr/`, each with its own menu, search and theme words, and a landing page at `/` that picks the language from the browser (`?choose` shows the choice). Left: a French page that has no English twin (or the reverse) gets no language link; keep `docs/` and `docs-fr/` in step by hand.
- **One look on every site** (2026-12-22): the bar and title band are one line of CSS, `Bar` in `internal/pagestyle/pagestyle.go`, copied word for word in each site; `TestOneLook` names a copy that differs. Left: the website keeps its own typeface (IBM Plex) while the others use the device's; the website's menu takes two lines on a small laptop.
