# Backlog

Things noticed and not done yet. Newest first. Delete a line when it is done.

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

French pages are marked `lang="fr"` and the theme's own words (search, previous, next, edit) are translated by `mkdocs/hooks.py`. What is still shared: one navigation menu that lists English then French, and one search index.

- Try `mkdocs-static-i18n` for a real per-language site: language switcher, a French menu, French search. It needs the English pages moved (`docs/en/` or `page.en.md`), a new build dependency, and a check of what it offers on the plain MkDocs theme (its switcher is made for Material).
- Keep the URLs: English at `/`, French at `/fr/`.
