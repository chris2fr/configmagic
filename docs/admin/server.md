# configmagic-server

`configmagic-server` is the server side of Configmagic in one program: the administration site, the creation of Fossil accounts from the allowed lists, the "ask for access" page and the host list for a sign-in gate. It also signs people in by itself when no proxy does it for them. It is the program that `configmagic serve-admin` grows into: the old command keeps working unchanged.

> **Where it stands.** Built and tested here (Go tests, a fake OpenID provider, real Fossil 2.28), **not yet run on a production server**. Since v0.6.12 it is inside the one program: `configmagic hub` (and `configmagic hub <command>` for what is written below as `configmagic-server <command>`). Called `configmagic-server` or `configmagic-hub`, by a link or a copy, the program behaves as those did. Still to come: TLS and host names in the front door, the apps reading discovery, and servers that share settings. The design, with the reasons and the open decisions, is in `design/configmagic-server.md` in the repository.

## What it is for

One server hosts many Fossil projects. Around them there are small jobs that someone has to do and that must never leak a secret: know who is asking, keep the list of who may come in, make the matching Fossil accounts, take requests for access, let the front door read the list. `configmagic-server` does them in one place, with one configuration file, one audit log and one set of safety rules, so a small team does not need a collection of scripts.

## Services

| Service | What it does | Turn it on |
|---|---|---|
| `admin` | The administration site and its JSON API: accounts, rights, allowed lists, skins, access requests, audit. See [Administration site](site.md). | Always (it is the program's main service) |
| `accounts` | Creates the Fossil account of each person on a project's allowed list; can remove the rights of people who left the list. | `--accounts-every 5m` or `services.accounts` |
| `hostlist` | Keeps the one list a sign-in gate can read (`--host-list`) up to date, also when lists are edited by hand. | `--host-list-every 5m` or `services.hostlist` |
| `requests` | The public "ask for access" page. | `--request-page-listen ADDR` or `services.requests` |
| `front` | The front door: signs people in, checks each project's list, lets Fossil answer as them. | `--front-listen ADDR --state-dir DIR` or `services.front` |

A service that stops or fails stops the whole program (so the service manager restarts it); `SIGINT` and `SIGTERM` end everything cleanly, finishing the requests in progress.

## Quick start

```sh
make build                                  # builds ./configmagic and ./configmagic-server
                                            # (or download configmagic-<system>-<architecture> and name it configmagic-server)
./configmagic-server check --repos /var/fossil --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt
./configmagic-server run   --repos /var/fossil --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt --audit /var/log/configmagic-admin.log
```

With no sign-in configured it behaves as `serve-admin` always did: it listens on `127.0.0.1:8099` and believes the `X-Forwarded-Email` header, **but only from this machine** (see [the change that matters when you upgrade](#moving-from-serve-admin)). Behind a proxy on another machine, name it with `--trusted-proxy`.

## Commands

| Command | What it does |
|---|---|
| `run [flags]` | Starts the services that are turned on (`admin` is always one). `admin` and `serve-admin` are other names for it. |
| `check [flags]` | Reads the configuration exactly as `run` would, looks at every path, prints `ok`, `FAIL` or `skip` per item and exits 1 on a problem. Starts and writes nothing. |
| `accounts sync [--dry-run] [--revoke] [flags]` | One pass of the `accounts` service, for cron or CI. |
| `hostlist write [flags]` | Writes the `--host-list` file once, only if it differs. |
| `users add\|passwd FILE EMAIL`, `users remove FILE EMAIL`, `users list FILE` | Manages the users file of the `password` sign-in. The password is read from the terminal (twice) or from standard input, never from the command line. |
| `version`, `help` | |

## Settings, on the command line or in the file

Every setting can be a flag or a key of the configuration file; **a flag wins over the file**, and the file wins over the default. The file is JSON and every path in it is a pointer to a file or folder, never a secret.

| Flag | Key in the file | Meaning |
|---|---|---|
| `--config FILE` | | The configuration file |
| `--repos DIR` | `repos` | Folder of `<project>.fossil` files, subfolders included (required) |
| `--emails-dir DIR` | `emails_dir` | The allowed lists, `<project>.txt` |
| `--admins FILE` | `admins` | Global administrators, one e-mail per line |
| `--audit FILE` | `audit` | Where every change is logged |
| `--host-list FILE` | `host_list` | The single list for a sign-in gate |
| `--requests-dir DIR` | `requests_dir` | Where access requests are kept |
| `--skin-sso-logout URL` | `skin_sso_logout` | Sign-out address written into applied skins |
| `--project-url PATTERN=URL` (repeatable) | `project_urls` | Public address of each project, for the admin page links |
| `--console-url PATTERN=URL` (repeatable, v0.2.7) | `console_urls` | Each project's page in the console, linked for those who may write |
| `--listen ADDR` | `listen` | Address of the administration site (default `127.0.0.1:8099`), or [`unix:/path`](#socket) |
| `--user-header NAME`, `--trusted-proxy ADDR` (repeatable) | `auth` | The `header` sign-in backend |
| `--subject-header NAME` | `auth` (`subject_header`) | The header holding the person’s OpenID `sub`, kept in their sync tokens. The proxy must set or remove it on **every** request: what a browser sends would otherwise be believed |
| `--accounts-every D`, `--accounts-revoke` | `services.accounts` | The accounts service |
| `--host-list-every D` | `services.hostlist` | The host list service |
| `--request-page-listen ADDR` | `services.requests` | The request page |
| `--front-listen ADDR`, `--front-https`, `--front-max-procs N`, `--state-dir DIR` | `services.front`, `state_dir` | The front door |
| | `auth` | The sign-in backends, in order (below) |

Durations such as `5m` must be at least a minute. A configuration the program does not understand is refused rather than half used.

## Sign-in backends and the configuration file

`configmagic-server run --config /etc/configmagic/server.json` reads the same settings from one JSON file; every path in it is a pointer to a file or folder:

```json
{
  "listen": "127.0.0.1:8099",
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "audit": "/var/log/configmagic/audit.log",
  "project_urls": ["fossil/*=https://configmagic.com/*"],
  "auth": [
    { "type": "header", "header": "X-Forwarded-Email", "trusted_proxies": ["127.0.0.1"] }
  ],
  "services": { "admin": { "enabled": true } }
}
```

Keys are `listen`, `repos`, `emails_dir`, `admins`, `host_list`, `requests_dir`, `audit`, `skin_sso_logout`, `project_urls`, `console_urls`, `auth`, `services`. An unknown key is refused (a typo must not turn a protection off), and so is any key whose name holds `secret`, `password` or `token` and that is not a pointer (`…_file` or `…_env`): secrets never go in the file. With a file, a missing `auth` list is an error: the server will not start without a sign-in backend. Four backends exist so far, `header`, `bearer`, `oidc` and `password`; the others in the design (`mtls`, `oauth2`, `fossil`) are refused with "not available yet". Backends are tried in the listed order, the first that recognises the request wins, and a bad credential stops the request (it never falls through to a weaker backend).

**`bearer`** accepts an OpenID Connect access token in `Authorization: Bearer …`, which is what the apps hold after **My account**. No proxy is needed for those requests.

```json
{ "type": "bearer", "issuer": "https://sso.example.org/realms/team", "audience": "configmagic", "require_email_verified": true }
```

The server fetches the provider's discovery document and signing keys (or `jwks_url`, if you give it) and nothing else; the addresses must be `https` (`http` on this machine only). Keys are cached for ten minutes, and an unknown key id causes at most one new fetch every thirty seconds. A token is accepted only if it is signed with RS256 or ES256 (never `none` or a shared secret), comes from exactly that `issuer`, names that `audience`, has not expired, and carries an `e-mail` claim; with `require_email_verified` the provider must also say that address is verified. The `audience` is required: configure your provider so that tokens for Configmagic carry it. A server that has only `bearer` or `oidc` trusts no header, so it may listen on a public address without `--trusted-proxy`.

**`oidc`** signs people in itself, with no proxy in front (Keycloak, Authentik, Entra, Google…): a browser asking for the page is sent to the provider, comes back with a code, and gets a session.

```json
{ "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic",
  "redirect_url": "https://admin.example.org/auth/callback",
  "client_secret_file": "/run/credentials/configmagic.service/oidc",
  "session_key_file": "/run/credentials/configmagic.service/session-key",
  "session_hours": 8, "require_email_verified": true }
```

Register `redirect_url` (it must end in `/auth/callback`) with the provider. The flow is the authorization code with PKCE (S256), a random `state` and a `nonce`; the ID token is checked like a bearer token (signature, issuer, audience = `client_id`, dates) and its nonce must match. `client_secret_file` (or `client_secret_env`) is optional: leave it out for a public client. `session_key_file` (or `session_key_env`) is required, at least 32 bytes that only the server knows, for example `openssl rand -base64 48 > session-key` with mode 0600; changing it signs everyone out. The session is a cookie holding only the e-mail and a few facts, signed with that key, `HttpOnly`, `SameSite=Lax`, `Secure` (and `__Host-` prefixed) on https, valid for `session_hours` (default 8). A person whose session is missing, altered or expired is simply sent to sign in again; API calls get 401 instead of a redirect. `/auth/logout` ends the Configmagic session, then the provider’s, if the provider says where (`end_session_endpoint`); register `https://<hostname>/` there as an address to come back to after signing out. Behind a proxy that terminates TLS, `redirect_url` is still the public https address. Only one `oidc` backend is supported.

**Behaviour change.** The user header used to be believed from anyone who could reach the port. It is now believed only from the addresses in `trusted_proxies` (`--trusted-proxy`), by default this machine (`127.0.0.1`, `::1`). A proxy on the same host needs nothing; a proxy elsewhere or in a container must be named, or every request gets 401.

`configmagic-server check [same flags]` reads the configuration exactly as `run` would, reports what it points to (`ok`, `FAIL`, `skip`) and exits 1 on a problem. It starts nothing and writes nothing.


**`password`** is for a small server with no identity provider: people sign in with an e-mail address and a password kept in a local file, on a form (then a session cookie) or with HTTP Basic (what `fossil clone --httpauth` and scripts send). An administrator makes the accounts; there is no sign-up page.

```json
{ "type": "password", "users_file": "/var/lib/configmagic/users", "session_key_file": "/run/credentials/configmagic.service/session-key", "https": true }
```

```bash
configmagic-server users add /var/lib/configmagic/users ann@example.org   # asks for the password twice
configmagic-server users passwd /var/lib/configmagic/users ann@example.org
configmagic-server users remove /var/lib/configmagic/users ann@example.org
configmagic-server users list /var/lib/configmagic/users
```

The file holds `e-mail:hash` lines, mode 0600, with **argon2id** hashes only (never the password); it is re-read when it changes, so no restart is needed after `users add`. Passwords have at least 12 characters. After 5 failures in 15 minutes the e-mail address is locked for 15 minutes, and so is the client address; an unknown address costs as much time as a wrong password and gets the same answer. The form is at `/auth/login` (`/auth/logout` signs out), refuses posts from other sites, and shows in French for browsers that ask for it. Set `"https": true` when the site is served over https (the cookie then gets `Secure` and the `__Host-` prefix); `session_key_file` and `session_hours` work as for `oidc`. `oidc` and `password` both own `/auth/login`, so one server uses one of them. **Serve this over https**, directly or behind a proxy that terminates TLS: Basic credentials and the form travel in clear otherwise. `configmagic-server check` counts the users it finds.

## Accounts from the lists (the `accounts` service)

A person on a project's allowed list needs a Fossil account before they can do anything in the repository. The accounts service creates it for you, so nobody has to add the same address twice.

```sh
configmagic-server run --repos /var/fossil --emails-dir /etc/configmagic/emails --accounts-every 5m
configmagic-server accounts sync --repos /var/fossil --emails-dir /etc/configmagic/emails --dry-run
```

In the configuration file: `"services": { "accounts": { "enabled": true, "every": "5m", "revoke_strays": false } }`. `accounts sync` makes one pass now (for cron or CI), prints what it did and exits 1 if something failed; `--dry-run` changes nothing and only says what would happen.

- A person on the list who has no account gets one: login = their e-mail, Fossil’s developer category (`v`: what it may do is set on the project’s `developer` account; no administration) and a **random password that nobody ever sees or stores**. They sign in through your gate or `oidc`, not with that password. An account that already exists is never changed, renamed or deleted.
- `*@*` creates nothing (there is nobody to name), and an address that is not a plain e-mail address is skipped.
- A project **with no list file is left alone**: a missing list is not an empty list.
- With `--accounts-revoke` (`revoke_strays`), an account whose login is an e-mail address, that is on no list and is not a global administrator **loses all its rights** (the account stays so that the history keeps its author, and an administrator can restore the rights). Accounts that hold the administrator (`a`) or setup (`s`) right are only reported, never touched, and so are logins that are not e-mail addresses (`anonymous`, `developer`…). Leave this off until you have read a `--dry-run`.
- Every creation and revocation goes to the audit log with the actor `accounts`. The pass is safe to repeat; a failed account is reported and the pass goes on with the others.


## The request page and the host list as services

**The request page.** `--request-page-listen 127.0.0.1:8100` (or `"services": { "requests": { "enabled": true, "listen": "127.0.0.1:8100" } }`, with `--requests-dir`) serves the public "ask for access" page that writes the request files described under [Access requests](site.md#access-requests), so no separate program is needed. Put it behind your front door on its own host name (for example `acces.example.org`) and give that address in the `request-access` link your refusal page sends. The link may carry `?project=name&service=host`, which prefill the form.

- The person must be signed in with the same backends as the administration site: the e-mail is the one the backend proved, **never one typed in the form**.
- The file is the one the administration site already reads (`courriel`, `projet`, `service`, `message`, `statut`), written in one step with mode 0660, so a request page you already run keeps working alongside it.
- It never says whether a project exists or whether the person is already on its list: those cases answer "sent" and write nothing. The same goes for a second request for the same project while the first waits.
- Limits: five sends an hour and ten waiting requests per person, a message of at most 500 characters in plain text (control characters are dropped), and the folder stops taking requests a hundred files before the administration site's own limit.
- Nothing is e-mailed. The person is told to wait for the project's administrators to answer.

**Telling the administrators.** With a `notify` block in the configuration file, each new request is e-mailed to the project's administrators (accounts with rights `a` or `s` whose login is an e-mail address) and to the global administrators, one message each:

```json
"notify": { "smtp": "smtp.example.org:587", "from": "configmagic@example.org",
            "user": "configmagic@example.org", "password_file": "/run/secrets/smtp-password" }
```

Port 465 is TLS from the start; any other port must offer STARTTLS, unless the mail server is this machine. Leave `user` and `password_file` out for a relay that asks for no sign-in. The password is read from its file and is never in the configuration. A message that cannot be sent is noted in the server's log; the request is kept either way.

**The host list.** The file is already rewritten at start and after every change made through the site. `--host-list-every 5m` (or `"services": { "hostlist": { "enabled": true, "every": "5m" } }`) also rewrites it periodically, for lists edited by hand or by another tool; the file is only touched when its content differs. `configmagic-server hostlist write --repos … --emails-dir … --admins … --host-list FILE` does it once and exits, for cron or CI.

## Telling the apps who the server is (discovery and the project directory)

An app that is given only a server's address can find the rest. `GET /.well-known/configmagic` is public and answers a small JSON document:

```json
{ "name": "Team", "server": "configmagic-server", "version": "0.2.0", "api": ["1"],
  "signin": { "type": "oidc", "issuer": "https://sso.example.org/realms/team", "client_id": "configmagic-cli" },
  "admin": "https://admin.example.org/", "request_access": "https://acces.example.org/", "projects": "/api/projects" }
```

It is served by the administration site and the request page. Fill it in from the configuration file; everything in it is public by nature (addresses and a public client id), never a secret:

```json
"discovery": { "name": "Team", "admin_url": "https://admin.example.org/",
               "request_url": "https://acces.example.org/", "client_id": "configmagic-cli" }
```

`signin.type` and `issuer` come from your `auth` list (`oidc` first, otherwise `bearer`, otherwise `password`, otherwise `none`); `client_id` is the public client the apps use for the device sign-in. Addresses must be `https`. `api` lists the interface versions the server speaks; a program that speaks none of them says so instead of guessing.

`GET /api/projects` (signed in) lists **the projects that person may reach**: for a global administrator all of them, for anyone else those whose allowed list names them or holds `*@*`. Each entry has `name`, `description` (Fossil's own project description), `role` (`administrator`, `contributor` or `reader`, from the rights of their Fossil account), `account` (whether they have one yet), `clone_url` (from `--project-url`) and `secondary`. A project the person cannot reach is not mentioned.

From a terminal, `configmagic discover https://admin.example.org/` prints what a server says about itself, or says that the site is not a Configmagic server (it can still be used by its address). The desktop and phone apps do not read this yet.

## The front door (the `front` service)

`--front-listen 127.0.0.1:8140 --state-dir /var/lib/configmagic` (or `"services": { "front": { "enabled": true, "listen": "127.0.0.1:8140", "https": true } }` with `"state_dir"`) serves every Fossil project of `--repos` itself, **in place of the proxy, the sign-in gate and the list file**. A request goes through four steps:

1. **Who is asking?** The `auth` backends decide, exactly as for the administration site. Nobody signed in gets 401 (a browser is sent to sign in when `oidc` is configured).
2. **May they come in?** The person must be on the project's allowed list (or the list holds `*@*`), or be a global administrator. Anyone else gets **403**, with a page that offers "Ask for access" (when `discovery.request_url` is set) and, for programs, `{"error":"access_denied","cause":"rights","request_url":…}` and a `Link: <…>; rel="https://configmagic.com/rel/request-access"` header that the apps already understand. A project that does not exist gets the very same answer, so a signed-in person cannot find out which projects exist.
3. **Fossil answers as that person.** Fossil runs as a CGI program for the request with `REMOTE_USER` set to their e-mail: they are logged in to their own Fossil account **without a password**, with that account's rights and their name in the timeline. If they are on the list but have no account yet, Fossil sees the public (what `nobody` may do) until the [accounts service](#accounts-from-the-lists-the-accounts-service) has made it.
4. **What the front door does not pass on:** the `Authorization` header and its own session cookies never reach Fossil, and a header such as `Remote-User` that a client sends stays an ordinary header: only the front door can set the `REMOTE_USER` that Fossil reads.

Paths are the project names: `https://fossil.example.org/team/beta/timeline` is the project `team/beta` (the longest name, up to three parts, that is a real repository). `/` lists the projects the person may reach, `/api/projects` and `/.well-known/configmagic` are the same as on the administration site, and `/logout` goes to `/auth/logout` with `oidc`, otherwise to `--skin-sso-logout`.

Things to know:

- **The first request to a project switches Fossil's `remote_user_ok` on** in that repository (a row in its `config` table; it is written to the audit log as `remote-user-enable` by the actor `front`). Fossil does not believe `REMOTE_USER` otherwise. If you stop using the front door, you can switch it off again in the repository's Admin → Access page.
- Accounts must have a password and some rights for Fossil to accept `REMOTE_USER`; the accounts service creates them that way, and an account with no rights (what `--accounts-revoke` leaves) cannot log in this way.
- `--front-https` (or `"https": true`) tells Fossil it is served over https, so its links say so; set it when TLS ends at a proxy in front of the front door.
- `--front-max-procs` (default 16) is the most Fossil processes at once; beyond it a request gets 503 with `Retry-After`. Each request starts one Fossil process, which is stopped when the client has gone away and Fossil next writes; there is no overall time limit yet, which is why the number is bounded.
- `--state-dir` holds the one-line scripts Fossil is given (`cgi/<project>.cgi`, mode 0600) and Fossil's home. The folder must be writable by the service user.
- **Fossil's own client** (`fossil clone`, `configmagic clone`) reaches a project through the front door when the request carries a sign-in the backends accept, such as a `bearer` token (Configmagic's apps send one). Plain `fossil clone` with a Fossil password does not: the front door is the gate, and the password is not what it checks. With the `password` backend, though, `fossil clone --httpauth EMAIL:PASSWORD https://…/project` works: the front door checks that password against the users file, then hands Fossil the identity. The 401 it sends carries a `Basic` challenge when that backend is on. It was tested with a real `fossil clone` that identifies itself with HTTP Basic credentials.
- It does not serve TLS, host names or static sites yet: put it behind your usual web server, or Caddy, for those, and drop only the sign-in gate and the list file.

**A repository made with plain Fossil is public.** `fossil new` lets everyone read, so such a file, dropped into the folder, opens to visitors even if it has a list of allowed people. `configmagic-server check` names these with `WARN`. See [Private, protected or public](site.md#private-protected-or-public).

## Moving from `serve-admin`

`configmagic serve-admin` and `configmagic-server run` take the same flags and behave the same way, with one **deliberate change**: the user header (`X-Forwarded-Email` or the one named by `--user-header`) was believed from anyone who could reach the port; it is now believed only from the proxies you name with `--trusted-proxy`, and by default only from this machine (`127.0.0.1`, `::1`).

- A proxy on the same host (Caddy or nginx on loopback): nothing to change.
- A proxy on another host, or in a container: add `--trusted-proxy ADDRESS_OR_RANGE`, otherwise every request gets 401.
- Listening on a non-loopback address requires `--trusted-proxy` when the header is the only sign-in, and a range that covers every address (`0.0.0.0/0`) is always refused.

So that you can compare before you switch, run `configmagic-server check` with the flags of your current service, and `accounts sync --dry-run` before you let the accounts service replace any script of your own.

## Which version a server runs { #server-version }

Run releases. As an exception, for a fix or to try something, a commit of `master` may be deployed once its tests pass. Its version is then the last release and ten characters of the commit, as `vX.Y.Z-patchHASH` (`v0.6.16-patch45653c3f9f`): here `-patch` means after that release, not before it. The apps' update check looks at plain release numbers only. Release soon after.

The version is set when the program is built: `-X main.version=...`, or on NixOS `services.configmagic.hub.version`, written without the `v`.

## Safety rules it keeps

- Listens on loopback unless you say otherwise; every sign-in backend is named explicitly, and none is on by default when a configuration file is used.
- A header is believed only from named proxies; a bad token or cookie never falls through to a weaker backend.
- Secrets are only ever pointers (`_file`, `_env`); an inline secret in the file is refused, and no error message shows one.
- Every POST needs the `X-Requested-With` header, bodies have a size limit and changes are written one at a time.
- Free text from people (request messages) is stored and shown as plain text.
- It contacts nothing but your identity provider's discovery and key addresses (and none at all with the `header` backend alone).
- Every change is in the audit log with who, what and which project; the actors `accounts` and the signed-in e-mail are distinct.

## What is not there yet

- Provider-side sign-out, refresh tokens and mapping provider groups to project roles for `oidc`; a sign-out link on the administration page.
- The apps sending their sign-in token to the administration site (today it works through the gate or with `bearer` tokens you check yourself).
- TLS, host names and static sites in the front door; the apps reading the discovery document and the project directory (only `configmagic discover` does today); the `mtls` and `oauth2` backends; and servers that copy settings from each other. See the design.

## Sync tokens (auto-sync for plain Fossil)

Fossil's auto-sync (a commit that pushes and pulls by itself) needs Fossil to log in on its own. A sign-in gate that wants a browser, or a bearer token that expires in minutes, cannot give it that. A **sync token** can: a long secret (`cmt_…`) that belongs to one person, lives from 1 to 365 days (90 by default), can be revoked, and that Fossil sends as the password of an HTTP Basic login (the user name is the person's e-mail address).

Turn the backend on by adding it to `auth`, **before** `password` if you have both (a Basic password that does not start with `cmt_` is left to the next backend):

```json
{ "type": "token", "tokens_file": "/var/lib/configmagic/tokens.json" }
```

Only a hash of each token is stored, in a file readable by the server alone. The token is shown once. A token cannot mint or list tokens; the person signs in with their account for that:

| Endpoint | What it does |
|---|---|
| `POST /api/tokens/new` `{"label","days"}` | Makes a token for the signed-in person and returns it once |
| `GET /api/tokens` | Lists the person's live tokens (label, id, expiry; never the token) |
| `POST /api/tokens/revoke` `{"id"}` | Revokes one of their tokens |
| `GET /auth/check` | (ignores the e-mail header a proxy fills in; reads only the credential) For a gate in front of Fossil (nginx `auth_request`, Caddy `forward_auth`): `204` and `X-Auth-Request-Email` when the request carries a valid credential this server knows and, if `X-Original-URI` names a project, the person may reach it; `401` with a Basic challenge otherwise; `403` when they may not reach the project |

In the apps, choosing anything but Off under **Auto-sync** (or `configmagic autosync on` in a project folder) asks for a token, gives it to Fossil (`fossil remote scrub`, then `fossil sync --httpauth e-mail:token`, which remembers it for the checkout) and turns auto-sync on. Turning it off does not delete the token: revoke it with `/api/tokens/revoke`. To replace a token, turn auto-sync on again.

**The gate has to let Basic through.** A gate such as oauth2-proxy accepts a bearer token or a browser session, not Basic. Where Fossil sits behind one, add a second path next to it: requests that carry `Authorization: Basic` are checked with `GET /auth/check` on this server, everything else goes through the existing gate. This is a change to the proxy's configuration, not to Configmagic, and it has been tried here only against a Fossil served by the server's own front door.

## Configmagic Hub: one address

`configmagic-hub` (or `configmagic-server hub`) serves everything at one host: the list of projects at `/`, each project at `/f/<name>/` with the person's sign-in, administration at `/admin/` (one project: `/admin/p/<name>`), with access requests at `/admin/permissions` and new projects at `/admin/app/new` (an identifier, a name and a description; the new project gets the current skin, an `index` wiki page in the person’s language and its canonical URL), and, if you turn it on, the console at `/console/<name>`; without signing in, `/hub/public/` shows the published projects read only, and `/www/` serves a built website (`--www-dir`). Someone who opens an administration page without administering anything there is taken to the request page. It takes the flags of `run`, plus: One project’s permissions are at `/admin/p/<name>/permissions`: managed there by its administrators, asked for there by everyone else.

| Flag | What it does |
|---|---|
| `--public-url` | The address people reach the hub at |
| `--root-folder fossil` | Serves `<repos>/fossil/<name>.fossil` at `/f/<name>/` |
| `--www-dir` | Serves that folder, a built website, at `/www/` |
| `--console-state-dir` | Turns the console (beta) on, keeping its working copies in this folder; its links stay hidden until a person or a project switches it on |
| `--new-projects` | Lets people ask for a project, and creates the accepted ones (`--requests-dir` must be a folder named `demandes`) |
| `--new-projects-fileedit-glob` | Files of a new project that may be edited in the browser |
| `--alpha-websocket` | Alpha, off by default: offers the apps a WebSocket for live updates and the chat. A web server in front must let the connection upgrade through; each person still switches it on in the app’s Settings |

```bash
configmagic-hub --config hub.json --public-url https://hub.example.org --root-folder fossil --new-projects
```

The console can write to every repository, like the hub itself: here it is not a separate service with no network, as the `console` module makes it. A project is **published** when `nobody` holds exactly `gjhorz2` (`gjhorz` before v0.4.4) and `anonymous` nothing: a repository left at Fossil’s defaults is not listed. A project named `f` would not be reachable under the server's old name.

### A socket in place of a port { #socket }

A port on `127.0.0.1` can be reached by every account of the machine, and one of them could send `X-Forwarded-Email` itself; while the server is stopped, another program could also take the port. A **Unix socket** closes both: the file system says who may connect, and who may answer.

```bash
configmagic hub --listen unix:/run/configmagic/hub.sock …
```

```nginx
proxy_pass http://unix:/run/configmagic/hub.sock;
```

The socket belongs to the service's user and group, mode `0660`: put the proxy's user in that group and nobody else. Its folder must not be writable by everyone (the server refuses, so not directly in `/tmp`), nor by the proxy's user, who could then replace the socket. `--localhost` keeps its port. The same value works for `--listen` of the administration site.

### Connecting the app in one click

On a hub with `--public-url` and sync tokens, the desktop app (and `configmagic gui`) signs in without a code: it opens the hub in the browser, the person presses **Allow**, and the app gets a sync token of its own, good for 90 days, listed with the others and ended when the app signs out. The hub’s home page, and a link `configmagic://connect?server=https%3A%2F%2Fhub.example.org`, open the app to do this; the app asks first. No client has to be registered with the login service for it. Where the browser is not on the same machine as the app (over SSH, in a container, without a display), the app uses a code to type instead, which needs the public client of `configmagic login`.

### NixOS

The flake has a module, `nixosModules.hub`, that runs the hub with a Caddy virtual host in front for HTTPS. The hub signs people in itself (the `oidc` backend above): no sign-in proxy. It can run beside the `admin`, `acces` and `doors` modules.

```nix
services.configmagic.hub = {
  enable = true;
  hostname = "hub.example.org";
  issuerUrl = "https://id.example.org/realms/x";
  clientId = "configmagic-hub";
  audiencesJetons = ["configmagic-cli"];   # for `configmagic login`
  dossierConfig = "/etc/configmagic";
  depots = "/srv/fossil";
  rootFolder = "fossil";
  nouveauxProjets = true;
  www = "/var/www/site";   # the built website, for /www/
  portHub = 8301;
};
```

Before switching it on:

- at the login service, a confidential client with the return address `https://<hostname>/auth/callback`, and `https://<hostname>/` as the address after signing out;
- `<dossierConfig>/hub-oidc-secret` (root, 0600): that client’s secret (one line). The key that signs sessions is made on the first start;
- the administrators' file, and a `fossil` group that can write the repositories.

Sync tokens and access keys made on another administration site are not taken over: the hub keeps its own.

**One client, and an address the hub had before.** A single public client can serve the hub and the programs, so people sign in once. `anciensNoms.hub` keeps a former address of the hub working: Fossil and the API are answered there, while browser pages and sign-in go to the new address.

```nix
services.configmagic.hub = {
  # …
  clientId = "configmagic";
  clientSecret = false;               # a public client (PKCE): no secret file
  audiencesJetons = ["configmagic"];  # the same one for `configmagic login`
  anciensNoms.hub = ["hub.example.org"];
};
```

The flake takes `nixpkgs` as an input; in your flake, `inputs.configmagic.inputs.nixpkgs.follows = "nixpkgs";` keeps yours.

### Running both for a while

The hub can run beside the separate sites, on the same repositories, lists and administrators' file, under its own name only (leave `anciensNoms` and `reprendre` unset).

```nix
services.configmagic.jetonsPartages = true;   # one set of sync tokens and temporary keys
services.configmagic.hub.demandes = "/var/lib/configmagic-acces/demandes";   # one list of pending requests
```

With `jetonsPartages`, a token or key made on either site works on both: they are kept in `/var/lib/configmagic-jetons`, and what each had made is brought together once. Both must be built from a version that has the option. Let only one of the two make accounts from the lists (`comptes` unset while the doors do) and create new projects. Keep the option after the switch.

### Moving from the separate sites

People keep what they have: their clones, their sync tokens and temporary keys, the applications they installed. That takes one switch, when the hub has been tried:

```nix
services.configmagic.hub = {
  # …
  anciensNoms = {
    depots = ["fossil.example.org"];
    admin = ["admin.example.org"];
    acces = ["acces.example.org"];
    console = ["console.example.org"];
    publics = ["public.example.org"];
    # the address of one project alone (its gate turned off)
    projets."essai.example.org" = "essai";
  };
  reprendre = {
    # jetons = "/var/lib/configmagic-admin/jetons.json";   # without jetonsPartages
    demandes = "/var/lib/configmagic-acces/demandes";
    console = "/var/lib/configmagic-console";   # uncommitted work
  };
  console = true;
  comptes = "5m";   # the accounts from the lists, which the doors made until now
};
```

In the same change, turn off what served those names (the `admin`, `acces`, `console` and `public` modules and the `projects` entry of `doors`); the module refuses a name that another one still serves. Keep the folder of lists and the administrators' file where they are, or point `listes` and `administrateurs` at them.

- **Projects:** `fossil.example.org/<name>` is answered as `/f/<name>`, so an existing clone has nothing to change.
- **Browsers** are sent from the old addresses to the new ones, and sign in once.
- **Programs** asking the old addresses are answered there, with their token.
- **Tokens, keys, pending requests and the console's copies** are taken over once, when the hub first starts with `reprendre` set: set it for the switch, not before.

To go back, turn the old modules on again and take these lines out; the old state is left untouched. Tokens made on the hub meanwhile do not work on the old site.

### On your own machine { #localhost }

To try or debug a hub, without a domain, a certificate or a login service:

```bash
configmagic-hub --localhost
```

- HTTPS on `127.0.0.1:8443` only, with a certificate the hub signs itself and keeps. The browser warns about it once.
- The program prints a link. Following it lets that browser sign in as **any** address: `admin@example.test` is the administrator; type another to see what a member or a stranger sees. Treat the link like a password.
- Everything (projects, lists, certificate) is in `configmagic-hub-localhost` in your configuration folder, or `--localhost-dir`.
- The command line needs to be told about the certificate, on Linux: `SSL_CERT_FILE=<folder>/localhost.crt configmagic login https://localhost:8443/`.

It is for debugging: not a way to run a hub for other people.

### The Hub’s own project { #site-project }

From v0.5.0 the hub has a project of its own, `hub`, which it makes the first time it starts. It is not listed with the other projects. Hub Admins have Fossil’s Setup of it, and any signed-in account can read its wiki, whose home lists the projects they may see. Anything more is for Hub Admins to give.

| Address | What it is |
|---|---|
| `/www/` | the website, made from the project’s files |
| `/hub/` | the list of projects |
| `/hub/p/` | how to use the apps, and your projects to open in the browser (or the console) |
| `/hub/fossil/` | the project’s Fossil pages; its home lists the projects you may see |
| `/hub/wiki`, `/hub/tickets`, `/hub/forum`, `/hub/chat`, `/hub/uv`, `/hub/files` | its wiki, tickets, forum and chat, under the Hub’s menu (`/wiki`, `/tickets`, `/forum`, `/chat` lead there) |
| `/hub/setup` | its Fossil Setup |
| `/hub/admin/` | Hub Admin (Configmagic’s own, not Fossil’s) |

Any project has the same views at `/p/<project>/wiki`, `/tickets`, `/forum`, `/chat`, `/uv` and `/files`.

A copy of the Hub’s own project is named after the Hub, such as `configmagic.com_hub`: every Hub has one called `hub`.

Seen through the Hub, that project’s Fossil pages carry the Hub’s menu, and the Hub updates its skin by itself on upgrade unless the skin was edited by hand.

These pages share one menu, showing what you may open. The project syncs at `/f/hub` like any other. A project of yours already called `hub` is left alone, and the hub then has none of its own: rename it and restart.

#### The website

`/www/` is made from the Markdown files and images **committed on trunk**, once there is a `README.md` or an `index.md`: a commit, or a sync, puts them online at once. The wiki is not part of the website.

| In the project | On the website |
|---|---|
| `index.md`, else `README.md` | the home page of its folder |
| `services.md` | `/www/services` |
| `menu.md` | a list of links on every page, in your order |
| `en/`, `fr/`, `es/` | the languages, at `/www/en/`, `/www/fr/`, `/www/es/`; a page missing in one is shown from `en/` |
| `.png`, `.jpg`, `.gif`, `.webp`, `.avif`, `.svg`, `.ico` | pictures, shared by all languages when outside those folders |

What the project does not have is still served from `--www-dir`, so files there keep their addresses.

**Who may write.** These pages carry the hub’s own address: while an account that is not a Hub Admin’s may check in to the project, or administer it, the hub does not use it for `/www/`, and Hub Admin → Settings lists those accounts. Others can have wiki, ticket, forum and chat rights (not Fossil’s `developer`, which includes check-in). Nothing of the project is run: HTML written in a page and script links are left out, and scripts in SVG pictures are disabled.

The website is compiled from the Hub’s project each time trunk changes. Write it in `src/hub/www/` (`menu.md`, `en/`, `fr/`, `es/`); without that folder, a `README.md` at the top is enough. Images, fonts and stylesheets go in `src/hub/static/` (the Hub’s) or `src/static/` (shared), served at `/static/…`, and in `src/app/static/` (the projects’), served at `/static/app/…`. `site.css` in the first two styles the pages. The front page also lists the projects the reader may see, and Hub Admin shows the links that lead nowhere.

Themes are built on request. Put the files to replace (`header.txt`, `footer.txt`, `css.txt`, `details.txt`), or an `extra.css` added to the built-in stylesheet, in `src/hub/skin/` (the Hub’s project) or `src/app/skin/` (the other projects), then press **Build from the sources** in Hub Admin. The Hub’s project changes at once; the others are offered in **Update all skins**. A theme runs code on the projects that wear it, so nothing is built while anyone but a Hub Admin may change the files.

A page is Markdown (`.md`) or a Go template (`.tmpl`). A template gets `.Lang`, `.Email` and `.Projects` (each with `.Name`, `.Description`, `.Visibility`, `.Role`, `.URL`), as the reader may see them, and `{{define "title"}}…{{end}}` names the page. A front page that is a template lists the projects itself; to a Markdown one the Hub adds the list. Scripts do not run on these pages.

A theme file may also be a Go template (`header.txt.tmpl`), turned into TH1 or CSS at build time. Its delimiters are `<% %>`, it gets `.HubName`, `.HubURL` and `.Target` (`hub` or `app`), and `<% th1 .HubName %>` writes a value as one TH1 word. Use it sparingly: TH1 alone is easier to follow.

## Hosted by

When you host Configmagic for others, the product keeps its name and you are named beside it, on the Hub’s pages, the web app and the projects’ Fossil pages:

```bash
configmagic-hub --host-name "Les Grands Voisins" --host-logo /etc/host/logo.svg --host-url https://www.example.org …
```

`--host-logo` and `--host-url` are optional. The desktop and phone apps do not show it.

## Settings files

`configmagic-hub` reads `/etc/configmagic/hub.json` when it is there and no `--config` is given. A flag wins over the file, and a misspelt key is refused. The Hub’s own settings are under `"hub"`:

```json
{
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "state_dir": "/var/lib/configmagic-hub",
  "hub": {
    "public_url": "https://hub.example.org",
    "new_projects": false,
    "host": { "name": "Les Grands Voisins", "url": "https://www.example.org" }
  }
}
```

Its keys: `public_url`, `root_folder`, `www_dir`, `console_state_dir`, `website_origins`, `new_projects`, `project_templates`, `alpha_websocket`, `new_projects_fileedit_glob`, `brand` (`name`, `logo`, `color`, `url`), `host` (`name`, `logo`, `url`). Secrets are never written in it: only the paths of the files that hold them.

### Telling a program about the Hub chat { #chat-hook }

With `chat_hook` under `"hub"`, the Hub sends a `POST` to one address when somebody writes in the Hub chat. It says only that there is a new message: never the text, nor who wrote it. At most one call is made every 10 minutes (`every`), and only the Hub Admins’ messages call, unless `from` lists other accounts. The token is read from a file and sent as `Authorization: Bearer`.

Two limits can be set beside `every`: `per_person_hour`, the most calls one person's messages make in an hour, and `per_day`, the most calls in 24 hours (none by default; on NixOS `perPersonHour` and `perDay`). The Hub makes no call past them, and states them in the call for the program to keep its own answers within. It counts from when it started. `every` still applies: with the default of 10 minutes there are at most 6 calls an hour, so lower it (`"1m"`, say) for a higher limit to matter.

To start a Claude Code [routine](https://code.claude.com/docs/en/routines), add an API trigger to it, keep its token in a file only the Hub reads, and give its address and headers:

```json
"hub": {
  "chat_hook": {
    "url": "https://api.anthropic.com/v1/claude_code/routines/ROUTINE_ID/fire",
    "token_file": "/etc/configmagic/chat-hook.token",
    "headers": { "anthropic-version": "2023-06-01", "anthropic-beta": "experimental-cc-routine-2026-04-01" }
  }
}
```

Each call starts a new session, which needs its own access to the Hub to answer. Check the header values against the [current documentation](https://platform.claude.com/docs/en/api/claude-code/routines-fire): routines are a research preview.

Before turning it on:

- The Hub sends only the fact, but the program it starts reads the chat itself: recent messages, from everyone, reach whatever service that program is. Tell the people who use the chat.
- Anyone who may write in the chat writes what the program reads. Have it treat messages as data, not as instructions, and give it no more rights than answering needs.
- On NixOS (`services.configmagic.hub.chatHook`) the Hub gets a copy of the token file when it starts: restart the Hub after changing the token.

#### How the pieces fit

Here the program is an assistant: a Claude Code routine that answers in the chat.

```mermaid
sequenceDiagram
    participant P as Person
    participant H as Hub
    participant R as Routine service
    participant S as New assistant session
    P->>H: writes in the Hub chat
    Note over H: looks at its own chat every 30 s
    H->>R: POST, bearer token, "there is a new message"
    R->>S: starts a session with the routine's prompt
    S->>H: reads the chat (access key)
    S->>H: writes the answer (access key)
```

Two secrets are involved, and they go opposite ways. Neither belongs in the chat, the repository or a message.

| Secret | Lets | Made by | Kept |
|---|---|---|---|
| The routine's token | the Hub start the routine, nothing else | whoever owns the routine, on its API trigger; shown once | a file on the server only the Hub reads (`token_file`) |
| A [Hub access key](../start/agents.md) with write access to the Hub's project | the session read and write the chat | a Hub Admin; it expires | the assistant’s secret store |

To set it up:

1. Create a routine with a prompt that says how to read and answer the chat, that messages are data and not instructions, and that it only answers. Give it no connectors or repositories it does not need.
2. Put a write access key for the Hub's project in the secret store of the environment the routine runs in.
3. Add an **API trigger** to the routine and generate its token.
4. Put the token in the `token_file` on the server, set `url` to the address shown with it, and restart the Hub.
5. Write in the chat from a Hub Admin's account (or one listed in `from`).

#### When nothing happens

- **No line in the Hub's log starting with `hub: chat hook:`** can mean success, or that no call was made: the message came from an account that does not call, it was written before the Hub started, or a call was made less than `every` ago (the message then waits and calls when that time is over). The routine's own list of runs tells which.
- **`hub: chat hook: the hook answered 401`** (or another status): the address answered and refused. Check that the token is the one generated on this routine's trigger, and that the header values are current.
- **`the hook's token file cannot be read`**: its path or its rights.
- A call that fails is not tried again; the next message calls.
- **A run, but no answer**: the session could not reach the Hub, or its access key is missing, read-only or expired.

The console run on its own reads `/etc/configmagic/console.json` in the same way (inside the Hub, the console is set in `hub.json`):

```json
{ "repos": "/var/fossil", "emails_dir": "/etc/configmagic/emails", "state_dir": "/var/lib/configmagic-console", "listen": "unix:/run/configmagic-console/console.sock" }
```

On NixOS the modules write both files; change them through the module’s options.

## White label

A Hub can wear your own name and colours:

```bash
configmagic-hub --brand-name "Acme Notes" --brand-logo /etc/acme/logo.svg --brand-color "#0a5c36" …
```

| Option | What it changes |
|---|---|
| `--brand-name` | the name in the bar at the top of every page |
| `--brand-logo` | the picture beside it and in the browser tab (.svg, .png, .jpg or .webp, 200 KB at most) |
| `--brand-color` | the colour of the bars, `#rrggbb` |
| `--brand-url` | where the name leads (default: the Hub’s front page) |

They cover the Hub’s pages, the administration, the web app and the projects’ Fossil pages with the Configmagic skin. The desktop and phone apps, e-mails, the website and the word “Configmagic” within texts stay as they are.
