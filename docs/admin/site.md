# Administration site

`configmagic serve-admin` is a small web server, a mode of the same program as the app. It lists and edits the Fossil users and the allowed e-mails of every project on a server. The page is in English and French.

![An administrator signs in through the gate to the administration site, which adds e-mails, creates accounts and logs every change](../img/diagram-access.svg)

```bash
configmagic serve-admin --repos /var/fossil \
    --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt \
    --audit /var/log/configmagic-admin.log \
    --listen 127.0.0.1:8099
```

| Flag | Meaning | Default |
|---|---|---|
| `--repos` | Folder holding the `.fossil` files, also in subfolders up to three levels deep (required) | |
| `--emails-dir` | Folder holding `<project>.txt` (`team~beta.txt` for the project `team/beta`): allowed e-mails, one per line, `#` for comments | none (list disabled) |
| `--admins` | File of global administrators, one e-mail per line | none |
| `--host-list` | One file for a sign-in gate that can read only a single list: the union of the lists of the projects in subfolders and the administrators. Rewritten at start and after every change to such a list (and only when it differs) | none |
| `--requests-dir` | Folder where the access-request page drops one JSON file per request. When set, administrators see the waiting requests and accept or refuse them | none |
| `--audit` | File where every change is appended | none |
| `--listen` | Address. **Keep it on 127.0.0.1.** | `127.0.0.1:8099` |
| `--user-header` | Header carrying the signed-in e-mail | `X-Forwarded-Email` |
| `--trusted-proxy` | Address or range (`10.0.0.0/8`) allowed to set that header; repeatable. **From any other address the header is ignored** and the request is refused with 401. Required when `--listen` is not a loopback address; a range covering every address is refused | this machine only |
| `--config` | A JSON configuration file, see below; a flag given on the command line wins over the file | none |

**Projects in subfolders.** A repository at `<repos>/team/beta.fossil` is the project `team/beta` (up to three levels, like a Fossil server run on a folder: it is served at `/team/beta`). Every part of the name must be a plain name: no leading dot, no `..`, no folders reached through a link. Its allowed-e-mail list is `team~beta.txt`, with `/` written `~`. A sign-in gate can read only one file, so for a host that serves a whole folder point the gate at `--host-list`: that file is kept up to date for you as the sorted union of the administrators and the lists of every project in a subfolder (flat projects keep their own gates and lists and are not in it). The per-project lists stay the source of truth: create each person's Fossil account in a repository only if they are on that repository's list, so being let through the gate does not give access to every repository.

## What it does

- Lists the Fossil users of a project (login, rights, contact). Password hashes are never read out.
- Creates an account: the login is the e-mail, the default right is `v`, Fossil’s developer category (see the roles below; no administration), the password is random and shown **once**.
- Changes rights, resets a password (shown once), deletes an account.
- Adds or removes an allowed e-mail. The file is rewritten in one step, so a reader never sees half a list. Whether each e-mail already has an account is shown next to it.

## Safety rules

- The last administrator of a project cannot be demoted or deleted.
- Only global administrators grant the setup (`s`) right or touch an account that has it. Fossil's first account (often `t` or the creator's name) has it.
- `anonymous`, `nobody`, `reader` and `developer` cannot be deleted.
- Every change needs `POST`, a project the caller administers and the header `X-Requested-With: configmagic`; browsers do not add that header on cross-site requests, which blocks forged forms.
- Project names must match `[A-Za-z0-9._-]+` and a `<name>.fossil` file; paths like `../x` give 404.
- One change runs at a time.

## Programming interface

Read: `GET /api/whoami`, `/api/users?project=P`, `/api/emails?project=P`.
Change (`POST`, JSON body `{"project","email","caps"}`): `/api/users/create`, `/api/users/caps`, `/api/users/password`, `/api/users/delete`, `/api/emails/add`, `/api/emails/remove`.

Answers: 401 not signed in, 403 not an administrator of that project, 404 unknown project or account, 409 conflict (existing account, last administrator).

## From the desktop app and the browser GUI

The **Accounts** section of a project in the app does the same as the site's accounts page: list the accounts, create one (the password is shown once), change rights, give a new password and delete. It talks to the administration site, not to your local copy, because the accounts live on the server.

1. In **Settings**, type the address of the administration site (`https://admin.example.org/`).
2. Log in to it once from the command line, with the same login service as for `clone`: `configmagic login --issuer … --client-id configmagic-cli https://admin.example.org/`.

The same rules apply as on the site: you only see projects you administer, and everything is written to the audit log. The sign-in gate in front of the site must accept the command-line login's token (for oauth2-proxy: `--skip-jwt-bearer-tokens` with the right audience, and a 401 instead of a redirect when a token is sent); if it does not, the app says the site "did not accept the sign-in token".

## Audit log

One line per change: UTC time, who, project, action, target (tab separated). Rights are logged, passwords never.

```
2026-12-16T13:20:27Z	boss@example.org	sviatlana	user-create	a@example.org v
```

Creating an account is all or nothing. Fossil gives a new account only its default rights, so the site then sets the rights, trying twice. If that still fails, it removes the account again and logs `user-create-failed` (the real reason is in the service log), so you can simply try again. In the rare case where the account cannot be removed either, it logs `user-create-incomplete`: the account exists with minimal rights, and you delete it or set its rights from the list.

## Scenarios

**A new colleague joins.** Choose the project, add their e-mail to the allowed list, then either create the account now (the generated password is shown once: pass it on, or let them use single sign-on) or let it be made at their first sign-in. Check the rights: the default lets them read, edit and commit, but not administer.

**Someone forgot their password.** Open their account and give a new password. It is shown once on the page. If people sign in through single sign-on, they may not need a Fossil password at all.

**Someone needs more (or fewer) rights.** Change the rights on their account. You cannot remove the last administrator of a project, and only global administrators touch setup accounts.

**Someone leaves.** Remove their e-mail from the allowed list (so they cannot sign in) and delete the account. Their past changes stay in the history, still under their name.

**I want every project to have the new skin.** From v0.2.6: under **Appearance**, press **Update all skins…**. It lists the projects you administer whose skin is older; confirm, and each keeps its language and home page. A skin edited by hand is replaced only if you tick it.

**Nobody finds anything with the search.** Fossil leaves search off in a new repository. Under **Search**, press **Turn search on**. Projects made with Configmagic from v0.2.6 have it on. Each person finds only what they may read.

**Who did that?** The audit log records who changed which account or skin, and when. Rights are logged, passwords never.


**Creating an account failed half way.** The site retries the rights step once and, if that still fails, removes the account again and says so, so you can simply retry; in the rare case where removal fails too, the audit log says `user-create-incomplete` and the account needs deleting or fixing from the list.

**I want to do this from the app, not the website.** Set the address of the administration site once in **Settings**, sign in with the **My account** button (or `configmagic login`), open the project and use its **Accounts** section: list, create, rights, new password, delete, the same as the site and recorded in the same audit log ([details](#from-the-desktop-app-and-the-browser-gui)). If it says the site "did not accept the sign-in token", the gate in front of the site is not set to take tokens yet: use the website and tell whoever runs the server.

## Telling refused people where to ask

When the sign-in gate refuses someone, Configmagic can offer an **Ask for access…** button (and print the address on the command line) if the refusal says where to ask. It reads this only when the server provides it, and only keeps a plain `https` address with no user name or password in it:

- a `Link` header: `Link: <https://example.org/ask?service=host&project=name>; rel="https://configmagic.com/rel/request-access"` (the short `rel="request-access"` is accepted too), or
- for programs, a JSON body on the 403: `{"error":"access_denied","cause":"gate","request_url":"https://example.org/ask?…"}`.

Put only the service host and the project name in the address, never a token or the person's e-mail address. A refusal that says nothing keeps today's behaviour: the person gets a request text to send to whoever runs the server. The address is not used for sign-in problems, only for "not allowed".

The request page also lists the public and protected projects to anyone signed in, with an **Ask** button beside those they are not on. A **private** project is named only to its own people (and to someone who has already asked for it): anyone else asks by typing its name.

## Private, Protected or Public { #private-protected-or-public }

Each project has one of three settings, "Who can see this project" on the administration page (and `POST /api/visibility/set`, `GET /api/visibility`). The hub’s pages, the desktop app and the Android app use the same three words.

| | Public | Protected | Private |
|---|---|---|---|
| Who knows it exists | anyone | anyone | only its people |
| Name and description | anyone | anyone | its people only |
| Read files, wiki, tickets, forum | anyone | its people | its people |
| Open tickets, comment, post in the forum | anyone signed in | its people | its people |
| Write wiki pages | its people | its people | its people |
| Change files | its people, with the right to | the same | the same |

*Its people* are the addresses and domains on the project’s list; what each may do there is decided by the rights of their Fossil account. **Private** is the default.

**Visitors of a public project.** Someone signed in who is not on the list gets, the first time they come, a Fossil account under their own address with only the rights to open a ticket, comment on one, read and post in the forum, and use the chat (an account made before chat was added keeps its old rights until a Project Admin gives it the chat). Their forum posts wait for a moderator until one trusts them. The account does not put them on the list. To shut someone out, remove the rights of their account (deleting the account would let it be made again). Nobody writes without signing in, and who has not signed in has no chat.

The repository itself holds the setting, so it follows the file: *public* is Fossil's own `nobody` user holding the read rights (`gjhorz2`), *protected* is the repository setting `configmagic-listed`, and *private* is neither (with `nobody` and `anonymous` holding no rights). A project made public before v0.4.4 holds `gjhorz`, which leaves the forum unread by the signed-out: set it public again to open it. A project administrator may switch between private and protected; **making a project public, or taking one back from public, needs a global administrator**. The change is written to the audit log.

A repository made with plain Fossil is readable by everyone although nobody chose it. The page then shows a warning: the project's administrator can press **Make it private**, and a global administrator can also press **Keep it public**, which ends the warning.

On the front door, `/` lists what the visitor may see: for someone who is not signed in, the protected and public projects, with a "Sign in" link (when there are none, the visitor is sent to sign in as before). `/api/projects` adds the protected and public projects a person has no place in, with `"role": "visitor"` and a `"visibility"` field.

**Creating a project** with one of the three gives the same thing as setting it later: a protected project starts with its creator alone on the list. (Before v0.4.4 it also got `*@*`, which let every signed-in person open it: remove that line from its list to close it.)

**Where each shows in the apps.** The desktop start screen has the tabs **Public**, **Protected** and **Private** (the last two once signed in), the Android app the same without **Local**, and an open project says which it is under its name. A protected project you are not on appears in **Protected** with a button to ask to join.

**Read without signing in.** `/hub/public/` and `/api/public` list the projects somebody *published*: `nobody` holds exactly those read rights and `anonymous` nothing. A repository that is readable only because plain Fossil made it so is not listed there, though Fossil itself lets anyone read it until it is made private or kept public on the administration page.

## A repository open to everyone

A list may hold one wildcard, `*@*`, meaning "whoever the sign-in lets through". It is for a common repository that anyone with an account at your identity provider may use. Only a **global administrator** can add it, with **Allow everyone who signs in** on the administration page (a project administrator gets a refusal); it is the only wildcard besides the domain patterns below. It is written to the project's list like any address and, for a project in a subfolder, to the `--host-list` file.

Two things to know. First, the wildcard is only the list's wish: a gate that reads exact addresses (such as oauth2-proxy's authenticated-e-mails file) does not understand it. Where the host list holds `*@*`, set the gate to let every signed-in person through (for oauth2-proxy, `--email-domain='*'`) and drop the file for that host. Second, the host list is one list for the whole host: opening the gate lets everyone reach **every** repository's front door, so keep the repositories that must stay private protected by their own Fossil accounts (an account is created only for people on that repository's own list).

### A whole domain, or several

A list may also hold **domain patterns**: `*@resdigita.org` lets in whoever the sign-in admits with an address at exactly that domain (not its subdomains). Put one pattern per line, for as many domains as the same people use: if everyone at resdigita.com also has a gv.je address, list both `*@resdigita.org` and `*@gv.je`. Like `*@*`, only a **global administrator** can add one (type it in the "Allowed e-mails" box, in the form `*@domain`). A pattern makes no Fossil account (the person still needs one, made when they ask or by an administrator), and the front door, the project directory and the access-request page all honour it. It is also written to the `--host-list` file, with the same caveat as `*@*`: a gate that reads exact addresses does not understand patterns.

## Access requests

Someone refused by the gate can ask for access on a request page. That page writes one JSON file per request into the folder given to `--requests-dir` (the folder must be writable by the group that runs `serve-admin`, mode 0660 on the files):

```json
{"id":"2026-12-01-ab12","date":"2026-12-01T09:30:00Z","courriel":"alex@example.org","projet":"team/beta","service":"fossil.example.org","message":"free text, 500 characters at most","statut":"attente"}
```

The administrators of the project see the requests with `statut` `attente` under **Access requests**, in the app (Accounts) and in the browser administration page. **Accept** adds the e-mail to the project's allowed list (and to the `--host-list` file) sets `acceptee`, and makes the person's Fossil account at once with the default rights if there is none; **Refuse** sets `refusee`. Both are audited, rewrite the file in one step, and refuse a request already answered. The message is shown as plain text, never as markup. Nothing is e-mailed: tell the person yourself, or let your request page do it. Accepting does not create a Fossil account by itself; do that under Users, or let the [accounts service](server.md) do it.


## Project requests

From v0.3.1, administrators of Configmagic (not of one project) see **Project requests** at the top of the administration page: what people asked for on the **New project** page and nobody has answered. **Accept** and the project is made within minutes, with the person who asked as its administrator; **Refuse** closes the request. A creation that failed is shown with the reason.

It reads the folder `projets` beside the access requests' `demandes`, both written by the [access services](https://github.com/chris2fr/configmagic/tree/master/services); the site must be able to write there. No e-mail is sent for a new project request yet.

## Opening a project from the administration page

Tell the site where each project is served and the page shows two links next to the project list:

```sh
configmagic-server admin --repos /var/fossil \
  --project-url 'fossil/*=https://configmagic.com/*' \
  --project-url 'terrafrik=https://terrafrik.configmagic.com/'
```

`--project-url PATTERN=URL` may be repeated; the first rule that matches wins. A `*` in the pattern stands for the rest of the name; in the address it stands for what it matched (in a host name it takes one label, in a path it may take slashes). Only `https` addresses are accepted (`http` on `localhost`), without a user name or password. `/api/whoami` gives the resulting `urls` for the projects the person administers.

- **Open Fossil UI** opens the project's address in a new tab.
- **Open in the Configmagic app** follows `configmagic://clone?url=<address>&name=<name>`. The desktop app opens (or comes to the front) with the Clone form filled in; it never clones by itself, the person checks the address and presses **Clone**. The short form `configmagic://host/project` means the same, and opens the project directly when you already have it. The Linux install script and the Windows installer register the `configmagic://` scheme; on macOS, and with the Windows zip, it is not registered. A link opens a new window. `configmagic gui configmagic://…` does the same in the browser GUI.

## More: the server program

The configuration file, the sign-in backends (`header`, `bearer`, `oidc`), the accounts service, the request page and the host list service belong to `configmagic-server`: see [configmagic-server](server.md).

## Administrators of Configmagic

Two levels, kept apart. The **administrators of one project** are accounts of that project (the Administrator role below). The **administrators of Configmagic** administer every project, and manage their own list at the bottom of the site:

- those named in the server’s file (`--admins`) stay: only whoever runs the server can remove them;
- the others are added and removed on the page. Each change is logged and, where e-mail is set up, the other administrators are told.

A new administrator must also be admitted by the site’s sign-in gate. Being one gives no account in the projects themselves.

## Roles

The site gives each account one of Fossil’s own names; Fossil’s letters are under **Details**.

| Role | Letters | In configuration management |
|---|---|---|
| Developer (the default) | `v` | keeps the records and makes changes |
| Reader | `u` | consults them: a client, a manager, an auditor |
| Moderator | `v5lq` | a developer who also approves forum posts, wiki changes and ticket changes that wait |
| Subscriber | `7p` | only signs up for e-mail notices, where the project sends them |
| Anonymous | `p` | no right of its own: only what the project gives anyone signed in |
| Administrator | `a` | also manages the project’s accounts |

What developers and readers may do is set **in each project**, on its `developer` and `reader` accounts, and changes for everyone at once. Where one still has Fossil’s starting value, Configmagic fills it the first time it is used, because a private project lets nobody read otherwise:

- `reader`: `ghjorzpC23`, read and copy the project, change their own password, chat, read the forum and post to it (posts are checked first);
- `developer`: `fghijkmnoprwc234ubCy`, everything a reader may, and also check in files, write wiki pages and tickets, post to the forum without moderation, attach files and chat. Take away `4` to have forum posts checked first. `y` lets developers change unversioned files, which keep no history.

A developer therefore includes the reader, and a moderator is a developer who moderates the forum.

To check every project at once, and to bring those still at an earlier value up to date, run on the Hub, as the user that owns the projects (it reads `/etc/configmagic/hub.json`; otherwise give `--repos`):

```bash
configmagic-server rights
```

```bash
configmagic-server rights --fix
```

New tickets have a category: `app`, `www`, `com`, `admin`, `sysadmin`, `net`, `org`, `info`, `gov`, `misc`. To give every existing project that list, replacing its own, add `--categories` to the second command. A project chooses its own list in Fossil’s ticket settings (`ticket-common`, `subsystem_choices`).

A value you have set yourself is never changed. Accounts that already have their own letters keep them: choose the role again to move them.

When e-mail is set up (`notify`), the person who asked for access is told the answer, accepted or refused.

## Access keys

To let a script or an assistant into **one project** for a short time, without giving it your password or a sync token: choose the project, then under **Access keys** pick **Read only** or **Read and write**, how long (1 hour, 1 day, 7 days), say what it is for, and **Create a key**. It is shown once. The user name that goes with it is `key`:

```sh
fossil clone --httpauth key:cmk_… https://your.server/project project.fossil
```

- A read key can copy and read; Fossil refuses its changes. A write key can change pages, files and tickets, never administer.
- It opens nothing else: not the administration site, not another project.
- **Revoke** stops it at once. It also stops when the person who made it no longer administers the project.
- Changes made with a write key are recorded under the name written in the copy, and reach the server as `cm-key-write`.

Keys appear where the server takes sync tokens, and the door in front of Fossil must ask `/auth/check` (the NixOS module does). The accounts `cm-key-read` and `cm-key-write` are made in the project the first time.

Step by step, for an AI agent: [AI agents and scripts](../start/agents.md).

## Trash

An administrator of Configmagic can put a project in the trash from **Hub Admin → Settings**, typing its name to confirm. It is then no longer listed, opened or synced, and its name stays taken. Nothing in it is lost: **Put back** restores it. Its file is kept in the `.trash` folder of the repositories folder; deleting it for good is done by hand on the server.
