# Backlog

Things noticed and not done yet. Newest first. Delete a line when it is done.

## Login (device authorization)

- **"You are already authenticated as different user '…' in this session. Please sign out first."** seen on 2026-12-17 when approving `configmagic login` against Keycloak (`configmagic-cli`, realm `master`) in a browser already signed in as another user. Investigated 2026-12-17; not reproduced (the login service is not reachable from the build sandbox).
  - **Is it us? No.** The only request we send is the device request, with `client_id` and `scope` and nothing else (no `login_hint`, `prompt` or user name; now guarded by `TestDeviceRequestSteersNoUser`). The address we print is the one the login service gave us. Everything after that happens in the browser, between the person and Keycloak.
  - **What the message means.** It is Keycloak's, raised when one login session already holds one user (here `chris`) and a later step identifies a different one. Likely ways in, none confirmed: the address opened in a second tab or reused after a first attempt; typing a different username (or choosing a different identity provider) while the browser still has a session for `chris`; a login started from another client in the same browser.
  - **What would settle it.** Ask Chris: which username was typed, whether the page was opened twice, and whether the realm offers an upstream identity provider. A repeat in a private window with only the printed address would show whether it is the browser's old session.
  - **Still open:** whether the `master` realm is the right one for this client (a realm for people may be better), and whether to print the "sign out or use a private window" hint with the first address, not only in the one-minute reminder. Neither is changed yet.
