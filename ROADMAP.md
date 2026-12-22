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

## Editing and moving files in the web interface

People who only have a browser or a phone will need to change files, and to rename, move, add or delete them, not only read them. The likely place is `configmagic-server`, whose front door already runs Fossil on behalf of the signed-in person.

**What Fossil gives already** (help of Fossil 2.28)

- Wiki pages, tickets and the forum are edited in its web pages.
- `/fileedit` edits and commits a text file, for people allowed to commit, on repositories whose `fileedit-glob` setting lists it (off by default; the setting does not sync). It does not edit binary files.

**What configmagic-server would add**

- Done in v0.2.3: the secret check on `/fileedit` saves (`configmagic-server guard`, and the front door), and the setting on new projects (`ACCES_FILEEDIT_GLOB`).
- Turn `/fileedit` on per project, from the administration page: which files, and for whom.
- Check for secrets before anything is committed. ConfigMagic's check runs in its own programs, so a commit made with `/fileedit` passes it by: the front door would have to check the request, or the server would offer its own editor.
- Add, rename, move and delete: as far as `/fileedit` does not cover them (to confirm), the server would do them in a temporary checkout, under the person's own name.

**To decide first:** our own editor, or Fossil's behind a check; and what happens when two people change the same file.

## Writing from the Android app

Tickets (done in v0.2.3) and wiki pages (done in v0.2.4); then forum replies and file editing.

## Fossil's chat

Fossil has a live chat per project (`/chat`, right `C`). Before turning it on: its messages are not versioned or synced and expire, the secret check does not cover it, and each open chat holds a waiting request on the server.

## console.configmagic.com: working copies on the server

ConfigMagic's own interface, in a browser, on copies kept on the server: sign in, open a project, edit, add, rename and delete files, commit and sync, with nothing installed. It would cover the web editing above, and commits would go through ConfigMagic's secret check.

- **One copy per person per project**, so that nobody sees or commits another's unfinished work.
- **What exists is for one person on one computer.** `configmagic gui` listens on the local machine only and trusts whoever holds its address. The console needs the team's sign-in, each person's rights on each project, and commits under their own name.
- **Turn off what would act on the server:** opening folders or programs, any folder path typed by a person, importing from the server's disk, and project hooks or settings that run commands.
- **Upkeep:** limit the disk used, remove copies left idle (never one with uncommitted changes without warning), and say what happens when two copies conflict.
- Deployment (the name, the sign-in client, the disk) is for the operations side.
- Draft design: [design/console.md](design/console.md).

**To decide first:** part of `configmagic-server`, or a separate program beside it.

## Templates, and Fossil as a configuration register (CMDB)

- One home for each kind of information: files for the inventory (one per item), the wiki for how and why, tickets for changes and incidents, the forum for discussion.
- **Project templates**, chosen at "New project": folders, first wiki pages, ticket types and reports. A template could itself be a Fossil project, copied at creation only to begin with.
- **Item templates** inside a project: server, service, domain, contract, person with access, with a few required fields (owner, where the secret is kept, review date).
- A generated inventory page, and checks before saving: missing owner, date passed, link to nothing.

## Other open items

- Single sign-on: `configmagic login` and the app's *Sign in* exist; try them end to end against the real Keycloak and oauth2-proxy setup.
- Credentials for remote servers: sync tokens cover servers behind single sign-on. A plain HTTP or SSH password prompt still has nowhere to appear, since Fossil runs without a terminal.
- Code-sign and notarize the macOS and Windows desktop builds.
- Distribute the mobile apps (stores or signed downloads).
