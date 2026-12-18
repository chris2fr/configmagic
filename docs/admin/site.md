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
- Creates an account: the login is the e-mail, the default rights are `ghijkmnoprwc` (read, check in files, wiki, tickets, change own password; no administration), the password is random and shown **once**.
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
2026-12-16T13:20:27Z	boss@example.org	sviatlana	user-create	a@example.org ghijkmnoprwc
```

Creating an account is all or nothing. Fossil gives a new account only its default rights, so the site then sets the rights, trying twice. If that still fails, it removes the account again and logs `user-create-failed` (the real reason is in the service log), so you can simply try again. In the rare case where the account cannot be removed either, it logs `user-create-incomplete`: the account exists with minimal rights, and you delete it or set its rights from the list.

## Scenarios

**A new colleague joins.** Choose the project, add their e-mail to the allowed list, then either create the account now (the generated password is shown once: pass it on, or let them use single sign-on) or let it be made at their first sign-in. Check the rights: the default lets them read, edit and commit, but not administer.

**Someone forgot their password.** Open their account and give a new password. It is shown once on the page. If people sign in through single sign-on, they may not need a Fossil password at all.

**Someone needs more (or fewer) rights.** Change the rights on their account. You cannot remove the last administrator of a project, and only global administrators touch setup accounts.

**Someone leaves.** Remove their e-mail from the allowed list (so they cannot sign in) and delete the account. Their past changes stay in the history, still under their name.

**Who did that?** The audit log records who changed which account or skin, and when. Rights are logged, passwords never.


**Creating an account failed half way.** The site retries the rights step once and, if that still fails, removes the account again and says so, so you can simply retry; in the rare case where removal fails too, the audit log says `user-create-incomplete` and the account needs deleting or fixing from the list.

**I want to do this from the app, not the website.** Set the address of the administration site once in **Settings**, sign in with the **Sign in…** button (or `configmagic login`), open the project and use its **Accounts** section: list, create, rights, new password, delete, the same as the site and recorded in the same audit log ([details](#from-the-desktop-app-and-the-browser-gui)). If it says the site "did not accept the sign-in token", the gate in front of the site is not set to take tokens yet: use the website and tell whoever runs the server.

## Telling refused people where to ask

When the sign-in gate refuses someone, ConfigMagic can offer an **Ask for access…** button (and print the address on the command line) if the refusal says where to ask. It reads this only when the server provides it, and only keeps a plain `https` address with no user name or password in it:

- a `Link` header: `Link: <https://example.org/ask?service=host&project=name>; rel="https://configmagic.com/rel/request-access"` (the short `rel="request-access"` is accepted too), or
- for programs, a JSON body on the 403: `{"error":"access_denied","cause":"gate","request_url":"https://example.org/ask?…"}`.

Put only the service host and the project name in the address, never a token or the person's e-mail address. A refusal that says nothing keeps today's behaviour: the person gets a request text to send to whoever runs the server. The address is not used for sign-in problems, only for "not allowed".

## A repository open to everyone

A list may hold one wildcard, `*@*`, meaning "whoever the sign-in lets through". It is for a common repository that anyone with an account at your identity provider may use. Only a **global administrator** can add it, with **Allow everyone who signs in** on the administration page (a project administrator gets a refusal); other patterns such as `*@example.org` are not accepted. It is written to the project's list like any address and, for a project in a subfolder, to the `--host-list` file.

Two things to know. First, the wildcard is only the list's wish: a gate that reads exact addresses (such as oauth2-proxy's authenticated-e-mails file) does not understand it. Where the host list holds `*@*`, set the gate to let every signed-in person through (for oauth2-proxy, `--email-domain='*'`) and drop the file for that host. Second, the host list is one list for the whole host: opening the gate lets everyone reach **every** repository's front door, so keep the repositories that must stay private protected by their own Fossil accounts (an account is created only for people on that repository's own list).

## Access requests

Someone refused by the gate can ask for access on a request page. That page writes one JSON file per request into the folder given to `--requests-dir` (the folder must be writable by the group that runs `serve-admin`, mode 0660 on the files):

```json
{"id":"2026-12-01-ab12","date":"2026-12-01T09:30:00Z","courriel":"alex@example.org","projet":"team/beta","service":"fossil.example.org","message":"free text, 500 characters at most","statut":"attente"}
```

The administrators of the project see the requests with `statut` `attente` under **Access requests**, in the app (Accounts) and in the browser administration page. **Accept** adds the e-mail to the project's allowed list (and to the `--host-list` file) and sets `acceptee`; **Refuse** sets `refusee`. Both are audited, rewrite the file in one step, and refuse a request already answered. The message is shown as plain text, never as markup. Nothing is e-mailed: tell the person yourself, or let your request page do it. Accepting does not create a Fossil account; do that under Users.


## Opening a project from the administration page

Tell the site where each project is served and the page shows two links next to the project list:

```sh
configmagic-server admin --repos /var/fossil \
  --project-url 'fossil/*=https://fossil.configmagic.com/*' \
  --project-url 'terrafrik=https://terrafrik.configmagic.com/'
```

`--project-url PATTERN=URL` may be repeated; the first rule that matches wins. A `*` in the pattern stands for the rest of the name; in the address it stands for what it matched (in a host name it takes one label, in a path it may take slashes). Only `https` addresses are accepted (`http` on `localhost`), without a user name or password. `/api/whoami` gives the resulting `urls` for the projects the person administers.

- **Open Fossil UI** opens the project's address in a new tab.
- **Open in the ConfigMagic app** follows `configmagic://clone?url=<address>&name=<name>`. The desktop app opens (or comes to the front) with the Clone form filled in; it never clones by itself, the person checks the address and presses **Clone**. The Linux package registers the `configmagic://` scheme. On Windows and macOS the scheme is not registered yet by the installers, and a second launch opens a second window. `configmagic gui configmagic://…` does the same in the browser GUI.


## Configuration file and `check` (configmagic-server)

`configmagic-server run --config /etc/configmagic/server.json` reads the same settings from one JSON file; every path in it is a pointer to a file or folder:

```json
{
  "listen": "127.0.0.1:8099",
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "audit": "/var/log/configmagic/audit.log",
  "project_urls": ["fossil/*=https://fossil.configmagic.com/*"],
  "auth": [
    { "type": "header", "header": "X-Forwarded-Email", "trusted_proxies": ["127.0.0.1"] }
  ],
  "services": { "admin": { "enabled": true } }
}
```

Keys are `listen`, `repos`, `emails_dir`, `admins`, `host_list`, `requests_dir`, `audit`, `skin_sso_logout`, `project_urls`, `auth`, `services`. An unknown key is refused (a typo must not turn a protection off), and so is any key whose name holds `secret`, `password` or `token` and that is not a pointer (`…_file` or `…_env`): secrets never go in the file. With a file, a missing `auth` list is an error: the server will not start without a sign-in backend. Three backends exist so far, `header`, `bearer` and `oidc`; the others in the design (`password`, `mtls`…) are refused with "not available yet". Backends are tried in the listed order, the first that recognises the request wins, and a bad credential stops the request (it never falls through to a weaker backend).

**`bearer`** accepts an OpenID Connect access token in `Authorization: Bearer …`, which is what the apps hold after **Sign in…**. No proxy is needed for those requests.

```json
{ "type": "bearer", "issuer": "https://sso.example.org/realms/team", "audience": "configmagic", "require_email_verified": true }
```

The server fetches the provider's discovery document and signing keys (or `jwks_url`, if you give it) and nothing else; the addresses must be `https` (`http` on this machine only). Keys are cached for ten minutes, and an unknown key id causes at most one new fetch every thirty seconds. A token is accepted only if it is signed with RS256 or ES256 (never `none` or a shared secret), comes from exactly that `issuer`, names that `audience`, has not expired, and carries an `e-mail` claim; with `require_email_verified` the provider must also say that address is verified. The `audience` is required: configure your provider so that tokens for ConfigMagic carry it. A server that has only `bearer` or `oidc` trusts no header, so it may listen on a public address without `--trusted-proxy`.

**`oidc`** signs people in itself, with no proxy in front (Keycloak, Authentik, Entra, Google…): a browser asking for the page is sent to the provider, comes back with a code, and gets a session.

```json
{ "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic",
  "redirect_url": "https://admin.example.org/auth/callback",
  "client_secret_file": "/run/credentials/configmagic.service/oidc",
  "session_key_file": "/run/credentials/configmagic.service/session-key",
  "session_hours": 8, "require_email_verified": true }
```

Register `redirect_url` (it must end in `/auth/callback`) with the provider. The flow is the authorization code with PKCE (S256), a random `state` and a `nonce`; the ID token is checked like a bearer token (signature, issuer, audience = `client_id`, dates) and its nonce must match. `client_secret_file` (or `client_secret_env`) is optional: leave it out for a public client. `session_key_file` (or `session_key_env`) is required, at least 32 bytes that only the server knows, for example `openssl rand -base64 48 > session-key` with mode 0600; changing it signs everyone out. The session is a cookie holding only the e-mail and a few facts, signed with that key, `HttpOnly`, `SameSite=Lax`, `Secure` (and `__Host-` prefixed) on https, valid for `session_hours` (default 8). A person whose session is missing, altered or expired is simply sent to sign in again; API calls get 401 instead of a redirect. `/auth/logout` ends the ConfigMagic session only: the provider's own session stays, so signing in again is silent until it ends. Behind a proxy that terminates TLS, `redirect_url` is still the public https address. Only one `oidc` backend is supported.

**Behaviour change.** The user header used to be believed from anyone who could reach the port. It is now believed only from the addresses in `trusted_proxies` (`--trusted-proxy`), by default this machine (`127.0.0.1`, `::1`). A proxy on the same host needs nothing; a proxy elsewhere or in a container must be named, or every request gets 401.

`configmagic-server check [same flags]` reads the configuration exactly as `run` would, reports what it points to (`ok`, `FAIL`, `skip`) and exits 1 on a problem. It starts nothing and writes nothing.


## Accounts from the lists (the `accounts` service)

A person on a project's allowed list needs a Fossil account before they can do anything in the repository. The accounts service creates it for you, so nobody has to add the same address twice.

```sh
configmagic-server run --repos /var/fossil --emails-dir /etc/configmagic/emails --accounts-every 5m
configmagic-server accounts sync --repos /var/fossil --emails-dir /etc/configmagic/emails --dry-run
```

In the configuration file: `"services": { "accounts": { "enabled": true, "every": "5m", "revoke_strays": false } }`. `accounts sync` makes one pass now (for cron or CI), prints what it did and exits 1 if something failed; `--dry-run` changes nothing and only says what would happen.

- A person on the list who has no account gets one: login = their e-mail, the default rights (`ghijkmnoprwc`: clone, check in, wiki, tickets, own password; no administration) and a **random password that nobody ever sees or stores**. They sign in through your gate or `oidc`, not with that password. An account that already exists is never changed, renamed or deleted.
- `*@*` creates nothing (there is nobody to name), and an address that is not a plain e-mail address is skipped.
- A project **with no list file is left alone**: a missing list is not an empty list.
- With `--accounts-revoke` (`revoke_strays`), an account whose login is an e-mail address, that is on no list and is not a global administrator **loses all its rights** (the account stays so that the history keeps its author, and an administrator can restore the rights). Accounts that hold the administrator (`a`) or setup (`s`) right are only reported, never touched, and so are logins that are not e-mail addresses (`anonymous`, `developer`…). Leave this off until you have read a `--dry-run`.
- Every creation and revocation goes to the audit log with the actor `accounts`. The pass is safe to repeat; a failed account is reported and the pass goes on with the others.


## The request page and the host list as services

**The request page.** `--request-page-listen 127.0.0.1:8100` (or `"services": { "requests": { "enabled": true, "listen": "127.0.0.1:8100" } }`, with `--requests-dir`) serves the public "ask for access" page that writes the request files described above, so no separate program is needed. Put it behind your front door on its own host name (for example `acces.example.org`) and give that address in the `request-access` link your refusal page sends. The link may carry `?project=name&service=host`, which prefill the form.

- The person must be signed in with the same backends as the administration site: the e-mail is the one the backend proved, **never one typed in the form**.
- The file is the one the administration site already reads (`courriel`, `projet`, `service`, `message`, `statut`), written in one step with mode 0660, so a request page you already run keeps working alongside it.
- It never says whether a project exists or whether the person is already on its list: those cases answer "sent" and write nothing. The same goes for a second request for the same project while the first waits.
- Limits: five sends an hour and ten waiting requests per person, a message of at most 500 characters in plain text (control characters are dropped), and the folder stops taking requests a hundred files before the administration site's own limit.
- Nothing is e-mailed. The person is told to wait for the project's administrators to answer.

**The host list.** The file is already rewritten at start and after every change made through the site. `--host-list-every 5m` (or `"services": { "hostlist": { "enabled": true, "every": "5m" } }`) also rewrites it periodically, for lists edited by hand or by another tool; the file is only touched when its content differs. `configmagic-server hostlist write --repos … --emails-dir … --admins … --host-list FILE` does it once and exits, for cron or CI.
