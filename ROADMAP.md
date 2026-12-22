# Roadmap

Ideas for later, roughly in the order they came up. Nothing here is built yet.

## Manage SSH keys from a web interface

Let a repository's users add and revoke their own SSH public keys from a web page, with ConfigMagic users **per repository**.

**Design notes**

- Fossil already keeps a user table with capabilities inside each `.fossil` file. Managing those users is probably better than a second account system. Whether ConfigMagic keeps its own registry linked to them is still open.
- Fossil can sync over SSH by running `fossil test-http <repo>` on the server (checked with Fossil 2.23: the client runs `ssh -T -- user@host fossil test-http /path/repo.fossil`). A key would get a locked-down `authorized_keys` entry, for example `command="fossil test-http /var/fossil/<repo>.fossil",restrict ssh-ed25519 AAAA…`, so it can do nothing except sync that one repository.
- The web interface only ever holds **public** keys. Private keys never reach the server.
- A logged-in repository user can add or revoke their own keys. The interface regenerates that repository's `authorized_keys`.

**Security decisions to make first**

- SSH needs an account that can log in. The web service user (`fossil`, no login shell) must stay separate from it, so the web service never gains shell access.
- Something privileged has to write `authorized_keys`. Make it a small helper that writes that one file, not the web server itself.
- Prefer one SSH account per repository, so a key for one repository cannot reach another.
- Decide where users live: in the Fossil user table, in ConfigMagic's registry, or both.

## Other open items

- Single sign-on: `configmagic login` and the app's *Sign in* exist; try them end to end against the real Keycloak and oauth2-proxy setup.
- Credentials for remote servers: sync tokens cover servers behind single sign-on. A plain HTTP or SSH password prompt still has nowhere to appear, since Fossil runs without a terminal.
- Code-sign and notarize the macOS and Windows desktop builds.
- Distribute the mobile apps (stores or signed downloads).
