# Backlog

Things noticed and not done yet. Newest first. Delete a line when it is done.

## Login (device authorization)

- **Investigate "You are already authenticated as different user '…' in this session. Please sign out first."** seen on 2026-12-17 when approving `configmagic login` against Keycloak (`configmagic-cli`, realm `master`) in a browser already signed in as another user. The command-line side only requests a device code and polls, so the cause is probably in the browser step (a different username typed in, a pre-selected user, or an old login session), but it has not been reproduced.
  - Find out which of those it was, and whether the address we print (`verification_uri_complete`) can trigger it.
  - Check whether the `master` realm is the right one for this client, or whether a realm for people should be used.
  - If it is common, say so earlier: print a hint with the first address, not only in the repeated reminder. For now it is in `docs/sso.md` and the one-minute reminder.
