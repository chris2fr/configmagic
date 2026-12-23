# Roadmap

Ideas for later. The first section is in the order we suggest; the others are in the order they came up. What is already built is marked.

## First: what users met (December 2026)

From [people](design/user-review-2026-12.md) and [situations](design/user-review-2026-12-situations.md). Done already: the secret check, projects public by accident, search on in new projects, an account as soon as a request is accepted, plain words when two people change the same lines, rights in plain words, the answer to an access request by e-mail, contributors creating wiki pages (all three for v0.2.7).

1. **Templates**: starting from one, and "Add…" a server, a service or an access in the app, are built (2026-12-22, for v0.2.7). Next: supplier, procedure, person; on Android and in the console; a project's own forms. See [the proposal](design/templates.md).
2. **People.** For global administrators: one person, all their projects, their last visit, and "Remove from everything". Answers "what can they still reach?" when someone leaves, and the yearly check.
3. **Search everywhere.** One search over all the projects a person may read, and search in the Android app.
4. **Rename and delete wiki pages**: built for Android on 2026-12-22, for v0.2.6. Later: in the console, and links in tickets and the forum.
5. **What is coming, what is missing.** Renewals by date; no one responsible; nowhere said where the credentials are.
6. **Choosing between two versions** side by side, when two people changed the same lines.
7. **Command line** in French and Russian.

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

**Decided on 2026-12-22:** our own editor, in the console (below). A file changed by someone else meanwhile is not saved over.

## Writing from the Android app

Tickets (done in v0.2.3), wiki pages (v0.2.4) and new forum posts and replies (v0.2.8). Editing, deleting and approving posts (v0.2.9). Next: file editing.

## Desktop app

Base (the project's records, on your copy or on the server) and Local (working folder and repository file) are in v0.2.11. Next: try them in the real window on each system.

## Fossil's chat

Fossil has a live chat per project (`/chat`, right `C`). Before turning it on: its messages are not versioned or synced and expire, the secret check does not cover it, and each open chat holds a waiting request on the server.

## console.configmagic.com: working copies on the server

ConfigMagic in a browser, on a working copy kept on the server. Built on 2026-12-22 (`configmagic-server console`, [design/console.md](design/console.md)), deployed the same day: one copy per project, shared by the people who may write to it. Links to the other views of the project come with v0.2.7.

Next:

- Confirm on the real server: a commit reaches the project, and nothing is shown to someone who is not signed in.
- Try it on a phone.
- Later, if asked: branches and merging, a copy per person (written, switched off).

## Templates, and Fossil as a configuration register (CMDB)

Proposal: [design/templates.md](design/templates.md). Pages ready to copy are on the website since December 2026. Then, each useful alone:

1. A template chosen at "New project" (servers and services, a client, an association or small office): first pages, folders, and ticket types that are not about software.
2. "Add…" inside a project: a server, a supplier, a procedure, from a short form. A project can bring its own forms.
3. Lists made from those files: what is there, what is coming, what is missing. The files stay the only truth.

One home for each kind of information: files for the inventory (one per item), the wiki for how and why, tickets for changes and incidents, the forum for discussion.

## Other open items

- Single sign-on: `configmagic login` and the app's *Sign in* exist; try them end to end against the real Keycloak and oauth2-proxy setup.
- Credentials for remote servers: sync tokens cover servers behind single sign-on. A plain HTTP or SSH password prompt still has nowhere to appear, since Fossil runs without a terminal.
- VS Code extension: built on 2026-12-22, part of the next release. Try it in desktop VS Code on each system, then consider publishing it in the marketplaces.
- Code-sign and notarize the macOS and Windows desktop builds.
- Distribute the mobile apps (stores or signed downloads).
