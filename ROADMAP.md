# Roadmap

Ideas for later. The first section comes from going through ConfigMagic as each kind of user ([the report](design/user-review-2026-12.md)) and is in the order we suggest; the others are in the order they came up. What is already built is marked.

## First: what users met (December 2026)

1. **A secret check that speaks our languages.** French and Russian words (`mot de passe`, `mdp`, `пароль`), short forms (`pwd`, `pass`, `passphrase`), a password inside an address, and the known shapes of cloud keys and tokens, without crying wolf on "the password is in the vault". The same check serves the app, the command line, the server, the phone, VS Code and the console.
2. **No project public by accident.** Say it in the administration site and in `configmagic-server check` when a repository with a member list is readable by everyone, and let its own administrator make it private.
3. **A first visit that explains itself.** Nothing to administer: say so and hide the form. On the list without an account: say what is missing and who can help. Request answered: tell the person.
4. **Rights in plain words.** Reader, contributor, administrator; Fossil's letters under "details". Fossil's built-in accounts apart from the people.
5. **A friendlier command line.** Clear messages, help for each command, then French and Russian.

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

Tickets (done in v0.2.3) and wiki pages (done in v0.2.4); then forum replies and file editing.

## Fossil's chat

Fossil has a live chat per project (`/chat`, right `C`). Before turning it on: its messages are not versioned or synced and expire, the secret check does not cover it, and each open chat holds a waiting request on the server.

## console.configmagic.com: working copies on the server

ConfigMagic in a browser, on a working copy kept on the server. Built on 2026-12-22 (`configmagic-server console`, [design/console.md](design/console.md)), not yet deployed: one copy per project, shared by the people who may write to it.

Next:

- The deployment module (`nix/console.nix`) and its sign-in client, then a trial on a test project.
- Try it on a phone.
- Later, if asked: branches and merging, a copy per person (written, switched off).

## Templates, and Fossil as a configuration register (CMDB)

- One home for each kind of information: files for the inventory (one per item), the wiki for how and why, tickets for changes and incidents, the forum for discussion.
- **Project templates**, chosen at "New project": folders, first wiki pages, ticket types and reports. A template could itself be a Fossil project, copied at creation only to begin with.
- **Item templates** inside a project: server, service, domain, contract, person with access, with a few required fields (owner, where the secret is kept, review date).
- A generated inventory page, and checks before saving: missing owner, date passed, link to nothing.

## Other open items

- Single sign-on: `configmagic login` and the app's *Sign in* exist; try them end to end against the real Keycloak and oauth2-proxy setup.
- Credentials for remote servers: sync tokens cover servers behind single sign-on. A plain HTTP or SSH password prompt still has nowhere to appear, since Fossil runs without a terminal.
- VS Code extension: built on 2026-12-22, part of the next release. Try it in desktop VS Code on each system, then consider publishing it in the marketplaces.
- Code-sign and notarize the macOS and Windows desktop builds.
- Distribute the mobile apps (stores or signed downloads).
