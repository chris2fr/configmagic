# Backlog

Things noticed and not done yet. Newest first. Delete a line when it is done.

## Seen as a user (added 2026-12-22)

From [the report](design/user-review-2026-12.md); the larger items are on the roadmap.

- **Secret check** (`internal/core/secrets.go`): misses `mot de passe`, `mdp`, `пароль`, `pwd`, `pass`, `passphrase`, `user:password@host`, AWS and GitHub keys, Bearer tokens.
- **Administration page**, person with no project: "You do not administer any project" is wiped by the `load()` that follows it (`web/admin.html`), leaving an empty form.
- **Administration page**: a project administrator cannot make an accidentally public project private (`/api/visibility/set` asks for a global administrator).
- **Administration page**: `anonymous`, `developer`, `nobody` and `reader` are listed as people, with a Delete button.
- **Command line**: `sync` without an address shows Fossil's usage and a program path; `remote` says "off"; `undo` and `revert` are silent; `help <command>` prints the general help; some errors are said twice.
- **Default rights** (`ghijkmnoprwc`) lack `f`: a contributor cannot create a wiki page. To decide.
- **Request page**: the person is not told when a request is accepted or refused.
- **New projects** show "Unnamed Fossil Project" when made with plain Fossil.
- **App**: "Go to version" has to be typed; let it be chosen in the history.
- **Website**: code colouring is loaded from cdnjs; the menu takes three lines at about 1100 pixels.
- **VS Code extension**: clone, sync, branches, the French and Russian texts, and desktop VS Code are untried.
- **Console**: not deployed; untried on a phone.
- **Android**: wiki writing and opening or saving a file are untried on a real phone.

## Templates (added 2026-12-22)

- **Templates**: take a first one from a project that is already kept well.

## v0.2.0 (added 2026-12-22)

- **Try the iOS app**, pull to refresh included: `mobile/ios/TESTING.md` (needs a person with a Mac).
- **Russian text**: a native reader has not checked it. `scripts/make-ru-review.py` makes the review document.
- **Still in English** in French and Russian: the Fossil install hint and some success messages.
- **Windows**: the installer is tried by the build (amd64 and arm64), but no person has used it, and the arm64 command line program has never been run. Builds are not code-signed (SmartScreen warns).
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
