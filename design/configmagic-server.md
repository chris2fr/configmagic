# `configmagic-server` — design

Status: **proposal**; step 1 of section 8 is built (`cmd/configmagic-server`, `internal/server`: `configmagic-server run` is the administration site, `configmagic serve-admin` calls the same code); the rest is not. English only. Written to be argued with: section 9 lists what needs a decision.

## 1. What it is for

Today the server side of ConfigMagic is three loose parts:

| Part | Who owns it | What it does |
|---|---|---|
| `configmagic serve-admin` | this repository | Admin site and JSON API: Fossil accounts, allowed-e-mail lists, access requests, skins, `--host-list`, audit |
| The sign-in gate (oauth2-proxy + nginx/Caddy, Keycloak) | flakeops (NixOS) | Who may reach a host at all; sets `X-Forwarded-Email` |
| Small services (accounts from lists, request page, host list sync, site build) | flakeops | Create Fossil accounts from the lists; take access requests; glue |

It works, but it asks every installation to be a NixOS deployment with Keycloak, oauth2-proxy and several scripts. `configmagic-server` is **one executable that does the ConfigMagic server work on any server**, with the way people prove who they are chosen by configuration, not baked in.

It must keep the rule of the project: **pointers, never secrets** (no secret in a config file, a log, a message or the repository; files, environment variables or the service manager's credentials hold them).

### Non-goals

- It does not replace Fossil: Fossil stays the store, the web UI and the sync protocol.
- It is not an identity provider. It *uses* one (or a small local user file), it does not become Keycloak.
- It does not deploy itself, rotate TLS certificates or manage the host. Packaging for NixOS, systemd, containers stays outside.
- No new Go dependency unless a section below says why.

## 2. One binary, optional services

```
configmagic-server run --config /etc/configmagic/server.json
```

One process, one configuration, **services that are switched on one by one**. A service that is off costs nothing and opens no port.

| Service | What it does | Comes from |
|---|---|---|
| `admin` | The administration site and API (accounts, lists, requests, skins, audit) | `internal/adminsrv`, unchanged behaviour |
| `accounts` | Reconciles the lists to Fossil accounts: a person on a project's list gets an account, and nobody else does; never e-mails a password | flakeops' accounts script, rewritten |
| `hostlist` | Writes the single list a gate can read (`--host-list`), including `*@*` | `adminsrv.SyncHostList` |
| `requests` | The public "ask for access" page, writes request files the admin site already reads | flakeops' request page |
| `front` | Optional: serves the repositories itself (supervises `fossil server`/`fossil http`, checks who may reach which repository, hands Fossil the identity) | new |
| `skins` | Applies or updates the skin on projects on demand or on a schedule | `core.ApplySkin` |
| `federation` | Lets servers exchange projects and their settings, primary to secondary, the way BIND servers exchange zones (section 11) | new |

The commands people already know stay: `configmagic serve-admin …` keeps working as a thin alias of `configmagic-server run` with only `admin` on. `configmagic` (the desktop/CLI program) and `configmagic-server` share `internal/core`; only the server pulls in the HTTP services.

Subcommands: `run`, `check` (read the configuration, test every path and the sign-in backends, change nothing), `accounts sync` and `hostlist write` (one-shot, for cron or CI), `version`.

## 3. Who is asking: authentication backends

Authentication answers **"who is this?"** and nothing else. Every backend produces the same thing:

```go
type Identity struct {
    Email         string   // lower-cased; the key everywhere (lists, Fossil logins, audit)
    Subject       string   // the backend's stable id, kept in the audit log
    EmailVerified bool     // a backend that cannot tell says false; policy may require true
    Groups        []string // optional, from the backend
    Source        string   // which backend said so
}

type Authenticator interface {
    Name() string
    // Identity returns (nil, nil) when the request carries nothing this backend understands,
    // and an error when it carries something wrong (bad signature, expired token).
    Identity(r *http.Request) (*Identity, error)
    // Challenge asks the person to sign in (redirect, 401 with WWW-Authenticate...), for
    // backends that can.
    Challenge(w http.ResponseWriter, r *http.Request)
}
```

Backends are tried **in the configured order**; the first that returns an identity wins; an error stops the request (no falling through to a weaker backend).

| Backend | Use it when | Notes |
|---|---|---|
| `header` | A proxy already signs people in (oauth2-proxy, Authelia, Cloudflare Access, a Caddy/nginx forward-auth). **Today's behaviour.** | Trusted only from listed addresses (`trusted_proxies`, or a unix socket); refuses the header from anyone else. Optional shared-secret header so a mis-routed port cannot be abused |
| `oidc` | No proxy: the server signs people in itself with Keycloak, Authentik, Entra, Google… | Authorization code + PKCE, signed session cookie, discovery URL, `email` claim required. Secrets from a file or environment |
| `bearer` | The CLI, the desktop app and the phone apps (they already do the OIDC *device* flow) | Verifies the access token's signature against the provider's keys (JWKS), audience and expiry; reads the `email` claim. Same IdP as `oidc` |
| `password` | A small server with no identity provider | Local users file (argon2id hashes, never plain text), login form, rate limit, lockout. Account creation by an administrator only |
| `mtls` | Machine-to-machine, or a locked-down site | E-mail from the client certificate's subject alternative name |
| `oauth2` (generic) | GitHub, GitLab and similar that are not OIDC | Authorization code + a userinfo URL; only verified e-mails count |
| `fossil` | The person already has a Fossil account and password, and nothing else is available | Last resort: the server never stores that password, it asks Fossil to check it |

A backend a deployment does not list is not compiled in as an open door: the default configuration lists **none**, and `run` refuses to start with an enabled service and no backend.

## 4. What are they allowed to do: authorization

Authorization stays as it is, and stays independent of the backend:

1. **Global administrators**: the `admins` file (one e-mail per line). May do everything.
2. **Project administrators**: the Fossil accounts whose login is their e-mail and who hold Fossil's `a` or `s` right in that repository. May manage that project.
3. **Allowed list** per project (`team~beta.txt`): who may reach and be given an account in that project. The wildcard `*@*` means "anyone the backend admits", global administrators only.
4. **Policy knobs** (new, small): `require_email_verified`, an optional `allowed_domains`, and mapping a backend *group* to a project role (`group:fossil-team` → list of `fossil/essai`) for sites whose identity provider already knows the teams. Groups never remove what the lists grant; they only add.

Every decision and every change goes to the audit log (who, which backend, what, which project), as `serve-admin` does now.

## 5. Getting Fossil to trust the identity (the part that makes `front` worth it)

The current chain is: gate (oauth2-proxy) → Fossil. Fossil only learns who is calling through a second mechanism and accounts must exist with known passwords or a bridge. Fossil already has a setting for this: with `remote-user-ok`, it accepts the `REMOTE_USER` that the web server passes to it when it runs as CGI (`fossil http`), logging the person in as the account of that name — **no password at all**.

So `front` can: authenticate (section 3), check the list for that repository (section 4), and run `fossil http <repo>` with `REMOTE_USER=<e-mail>`. The accounts service still has to create the account (so rights exist), but no one ever holds a Fossil password, which removes the "password shown once" step for people who sign in this way. Passwords stay for the Fossil-native clients (`fossil clone` from a terminal), which the `bearer` backend can also cover by minting a short-lived token.

**This needs a proof before anything depends on it** (section 8, phase 3): that `remote-user-ok` plus `REMOTE_USER` gives the same rights and the same timeline attribution as a normal login, and how Fossil's own sync protocol behaves through `front`.

`front` is optional on purpose. A site that likes its nginx + oauth2-proxy keeps them and runs only `admin`, `accounts`, `hostlist` and `requests`.

### 5.1 Spike result: `REMOTE_USER` with Fossil 2.28 (checked here, not on production)

- The switch is **not** in `fossil settings`: it is the repository's `config` row `remote_user_ok` (set with `fossil sql "INSERT OR REPLACE INTO config(name,value,mtime) VALUES('remote_user_ok','1',now())"`; the web page Admin → Access shows it as "Allow REMOTE_USER authentication").
- It works only when Fossil runs as **CGI** (`fossil cgi script`, with `REMOTE_USER` in the environment). With the setting off, the variable is ignored (the visitor stays `anonymous`). With it on, `REMOTE_USER=a@b.c` logs in as the account `a@b.c` with **no password**, and shows "logged in as a@b.c" and Logout.
- A name with **no account** gets nothing: the visitor stays `anonymous` (so `front` must not create accounts on the fly; the `accounts` service does). An account with **empty rights** is also refused (Fossil requires some right and a non-empty password hash, which is why accounts are always created with a random password and why revoking rights locks a person out of the bridge).
- An account holding `s` logs in with full setup rights, so only `front` may ever set `REMOTE_USER`: it must clear the variable from anything a client sends.
- `fossil http` from a command line behaved as a local, already-logged-in session, so it is not a fair test; `front` should use `fossil cgi` per request (or a long-running `fossil server` is **not** enough: the variable is read from the CGI environment).

## 6. Configuration

One JSON file (comments are not JSON: keep the explanation in the docs and in `check` output), every path a **pointer**:

```json
{
  "listen": "127.0.0.1:8099",
  "repos": "/var/fossil",
  "emails_dir": "/etc/configmagic/emails",
  "admins": "/etc/configmagic/admins.txt",
  "audit": "/var/log/configmagic/audit.log",
  "auth": [
    { "type": "header", "header": "X-Forwarded-Email", "trusted_proxies": ["127.0.0.1"] },
    { "type": "bearer", "issuer": "https://sso.example.org/realms/team", "audience": "configmagic" }
  ],
  "services": {
    "admin":    { "enabled": true },
    "accounts": { "enabled": true, "every": "5m" },
    "hostlist": { "enabled": true, "file": "/etc/configmagic/hotes/fossil.txt" },
    "requests": { "enabled": true, "dir": "/var/lib/configmagic-acces/demandes", "listen": "127.0.0.1:8100" }
  }
}
```

- Secrets are never values here: `"client_secret_file": "/run/credentials/configmagic.service/oidc"` or `"client_secret_env": "CONFIGMAGIC_OIDC_SECRET"`. The loader refuses a secret written inline and says so.
- Flags and environment variables cover the same keys, so the existing `serve-admin` flags keep working and a container can run without a file.
- JSON is the stdlib's; a TOML or YAML file would be nicer to write but costs a dependency (decision in section 9).

## 7. Safety properties to keep (and to test)

- Listens on loopback by default; a non-loopback address needs an explicit flag and a configured backend that does not trust a header.
- The `header` backend ignores the header unless the peer address is in `trusted_proxies` (or the socket is a unix socket). Until step 2 `--user-header` had no such check; step 2 closed that gap (unix sockets are not recognised yet: use loopback).
- Every POST keeps the `X-Requested-With` guard, the body size limit and the single writer lock. Sessions (for `oidc`, `password`) are signed, `HttpOnly`, `SameSite=Lax`, short-lived, and bound to the backend that issued them.
- Free text from a person (request messages, names) is shown as text, never as markup (already true for requests).
- The audit log is append-only from the server's point of view and records the backend and subject.
- Rate limiting on every endpoint that can create something or guess something.
- No outbound connection except to the configured identity provider's discovery and key URLs, and nothing at all when only `header` is in use.
- `check` and the tests prove that a request without a valid identity changes nothing and reveals no repository names.

## 8. Plan, in steps that each ship alone

1. **Extract.** `cmd`/package layout for `configmagic-server`; `admin` becomes the first service; `serve-admin` is an alias; flags unchanged; tests unchanged. No behaviour change.
2. **Backends interface + `header`** *(done: `internal/auth`, `--trusted-proxy`, `--config`, `check`; `--user-header` is now believed only from trusted proxies, by default this machine).* Introduce `Authenticator`; move today's header logic in; add `trusted_proxies`. The configuration file and `check`.
3. **`bearer` and `oidc`** *(both done: `bearer` checks JWTs against discovery/JWKS; `oidc` is the browser sign-in with code + PKCE, nonce and a signed session cookie; a fake provider in the tests. Not yet: provider-side logout (`end_session_endpoint`), refresh tokens, groups → roles, a sign-out link on the admin page)*. A fake OIDC provider in the tests (`httptest`), discovery, JWKS, PKCE, sessions. Reuses what `internal/sso` already knows about the device flow on the client side.
4. **`accounts`** *(done: `internal/adminsrv/accounts.go`, the `accounts` service and `accounts sync`; the spike is in section 5.1)*. The lists → Fossil accounts reconcile in Go (idempotent, dry-run, audit), replacing flakeops' script. **Spike here**: `remote-user-ok` and `REMOTE_USER` with real Fossil 2.28.
5. **`requests` and `hostlist` as services** *(done: the request page is `RequestHandler` in `internal/adminsrv/requestpage.go`, `--request-page-listen`; `--host-list-every` and `hostlist write`. The page takes the e-mail from the sign-in, never from the form, and gives the same answer whether or not the project or the list entry exists. Not done: forwarding to a primary, any e-mail to the person)*. The request page moves in; the file contract stays exactly as shipped (`courriel`, `projet`, `statut`…), so nothing already deployed breaks.
6. **`front`** *(done in two parts: 5b, `/.well-known/configmagic` + `/api/projects` + `configmagic discover`; then the front door in `internal/adminsrv/front.go`: per-project list check, Fossil as CGI with `REMOTE_USER`, the 403/404 answers, `/logout`; tested with a real `fossil clone`. Not done: TLS and hosts, static, the apps reading discovery, Basic-with-token for plain Fossil clients)*, now in scope (section 12): per-repository access check, identity hand-off, supervision of the Fossil process, the 403/404 pages and `/logout`. Preceded by a small step **5b: discovery and the project directory** (`/.well-known/configmagic`, `/api/projects`, the apps reading them), which needs no new authentication. TLS and host routing follow once `front` works behind a proxy.
7. **`password`** *(done: `internal/auth/password.go`, `configmagic-server users add|passwd|remove|list`; argon2id hashes in a 0600 file re-read on change, a form at `/auth/login` with a signed session cookie, HTTP Basic for programs and `fossil clone --httpauth`, lockout per e-mail and per client address, a `Basic` challenge in the front door's 401; tested with a real `fossil clone`. Not done: sign-up or password reset by e-mail, lockout kept across restarts, a password hash migration tool)*. Then **`mtls`, `oauth2`, `fossil`** as asked for; each is small once the interface exists.
8. **`federation`** (section 11), in three cuts: (a) the journal and serial in the primary, `/.well-known/configmagic` and `zone status`; (b) signed `zones`/IXFR/AXFR and a secondary that pulls settings; (c) NOTIFY, Fossil content pull, expiry, forwarding and promotion.

Release shape: `configmagic-server-linux-amd64/arm64` (and macOS, Windows if wanted) as release assets next to the existing ones, same Fossil binary bundling question as the desktop (decision in section 9).

## 11. Servers talking to each other (inspired by BIND)

I read "stuff between them" as: **servers keep each other's projects up to date**, as BIND servers do with zones. DNS solved this well and the vocabulary maps closely, so the design borrows it on purpose.

### 11.1 The mapping

| BIND | ConfigMagic |
|---|---|
| Zone | A **project**: the Fossil repository plus its ConfigMagic settings (allowed list, skin stamp, request-access address, project description) |
| Primary (master) / secondary (slave) | A server is **primary** for the projects it owns and **secondary** for copies it holds. One server can be both, per project. One writer per project: no multi-master, so no merge conflicts |
| SOA serial | A **serial** per project: a counter that goes up on every change to its settings, and Fossil's own state for the repository content |
| NOTIFY | The primary tells its secondaries "this project changed"; the secondary then pulls. Polling is only the fallback |
| AXFR / IXFR | **Full copy** / **incremental copy since serial N** of the settings; the repository content moves by Fossil's own sync, which is already incremental |
| SOA refresh / retry / expire | Same three timers per secondary: how often to check, how soon to retry after a failure, and how long to keep serving a stale copy before going read-only and saying so |
| TSIG keys, `allow-transfer`, `allow-notify` | Shared **signing keys** (pointers to files) and per-project lists of which peer may notify and which may fetch |
| Delegation (NS records) | A project name or prefix (`fossil/*`) **delegated** to another server: the parent answers with a redirect to it and lists it in the admin site as "hosted elsewhere" |
| Views (split horizon) | Different **listings** for different audiences: what a peer or an anonymous visitor may learn about a project is a choice per audience |
| Stub / forwarder | A server that only knows **where** a project lives and sends the person there; and "update forwarding": a request or edit made on a secondary is forwarded to the primary |

### 11.2 What moves, and what never does

| Moves | Why | How |
|---|---|---|
| Repository content (check-ins, wiki, tickets, forum) | The point of a secondary: a read copy that survives the primary | Fossil's own `sync`/`clone`, pull-only on the secondary, triggered by NOTIFY. Nothing new to invent |
| The project's allowed list (including `*@*`), administrators' list | So a secondary admits the same people | Settings transfer (IXFR/AXFR below) |
| Skin stamp and skin | Same look everywhere | Settings transfer; the secondary applies it to its copy |
| Where to ask for access (`request-access` address) | A refused person on the secondary is sent to the right page | Settings transfer |
| The list of projects a peer offers, and their serials | Discovery | `GET /.well-known/configmagic` and the zone list |
| **Never:** passwords or password hashes, tokens, signing keys, the audit log, access requests in progress, anything in a secret file | Pointers, never secrets; each server's history is its own | Not in the wire format at all |

**Accounts are derived, not copied.** A secondary computes its Fossil accounts from the transferred allowed list (the `accounts` service), exactly as the primary does. With the `REMOTE_USER` bridge of section 5 nobody needs a Fossil password, so there is nothing secret to keep in step. Passwords (for people who use `fossil clone` with one) are per server by design.

**Access requests** are written where the person asked (the secondary's request page) but are *forwarded to the primary*, which owns the list; the secondary shows the person that the request was sent.

**Audit logs** stay local. Each change records its server and, for a forwarded one, the origin; an optional log-shipping service can send them to one place, but that is a separate feature.

### 11.3 The wire protocol

HTTPS and JSON, no new transport. All of it under one prefix so a gate or firewall can treat it as one thing.

| Endpoint | Purpose |
|---|---|
| `GET /.well-known/configmagic` | Public, small: server name, version, the request-access address, the peer API prefix, which projects it lists publicly. Also what a client reads to find where to ask for access |
| `GET /xfer/zones` (signed) | The projects this peer may see, each with its serial, role and a digest of its settings |
| `GET /xfer/zone/<project>?since=<serial>` (signed) | **IXFR**: the changes after that serial, as an ordered list of operations (`list-add`, `list-remove`, `skin-set`, `option-set`), each with its serial; the **AXFR** fallback (the whole settings document) when the serial is older than the primary's journal or unknown |
| `POST /xfer/notify` (signed) | `{project, serial}`: "I changed". The receiver checks the sender is its configured primary for that project, then pulls. Answered with 202; a repeated NOTIFY is harmless |
| Fossil's own sync URL | Repository content; secondary pulls with a service identity |

**Signing** is a TSIG-style HMAC-SHA256 over method, path, body hash, a timestamp and a nonce, with a short replay window; keys are named pairs shared by two servers and held as **files**, rotated by adding a second key before removing the first. A peer can instead present a `bearer` token from the identity provider (service account) where there is one; the key remains the default because it needs nothing but the two servers. Every endpoint also checks the peer is on the project's `allow_transfer` / `allow_notify` list.

**Journal and serial.** The primary keeps, per project, an append-only journal of settings changes (one line per operation with its serial) next to the data, trimmed when it grows past a limit. The serial is a counter, not a date, so it is the same however the clocks disagree. The `admin` and `requests` services write changes through one function that appends to the journal; a change made by editing a list file by hand is noticed at the next check (digest differs) and recorded as one `replace` operation.

### 11.4 Roles, failure and promotion

- **One primary per project.** Writes (admin site, accept/refuse, skin) are accepted only by the primary; a secondary refuses with a clear message and, if `update_forwarding` is on, forwards the request.
- **Secondary expiry.** If the secondary cannot reach the primary for the `expire` time, it keeps serving reads but marks the project **stale** (banner in the admin site and the app, a header on the pages, `check` and `zone status` say so) and stops granting *new* admissions from its old list after a second, shorter limit. Pick the second limit knowing a revoked person stays admitted on a secondary until the next transfer: that is the real price of a copy, and the docs say so.
- **Promotion is a human act**: `configmagic-server zone promote <project>` on the secondary (bumps the serial past the old primary's), and `zone demote` on the old primary when it returns. There is no automatic election, so no split brain by surprise.
- A secondary that is behind catches up by IXFR, falls back to AXFR, and the Fossil content by a normal pull; none of it needs the primary's disk.

### 11.5 Configuration

```json
"federation": {
  "name": "paris.configmagic.com",
  "keys":  { "paris-lyon": { "algorithm": "hmac-sha256", "secret_file": "/run/credentials/configmagic.service/paris-lyon" } },
  "peers": { "lyon": { "url": "https://lyon.configmagic.example/", "key": "paris-lyon" } },
  "zones": [
    { "match": "fossil/*", "role": "primary",   "notify": ["lyon"], "allow_transfer": ["lyon"] },
    { "match": "team/*",   "role": "secondary", "primary": "lyon",  "refresh": "5m", "retry": "1m", "expire": "7d", "stale_admit": "1d", "update_forwarding": true },
    { "match": "clients/*", "role": "delegated", "to": "lyon" }
  ]
}
```

Commands: `configmagic-server zone list`, `zone status [project]` (role, serial, last transfer, stale or not), `zone transfer <project>` (pull now), `zone notify <project>`, `zone promote|demote <project>`, and `check` also tries every peer.

### 11.6 Limits worth stating

- This is **replication of a project's content and settings between servers you run**, not a global namespace. Names are local; the delegation entry is what ties a name to another server.
- Eventual consistency, one writer: a person removed on the primary is removed on a secondary after the next transfer, and the NOTIFY makes that seconds, not the `refresh` interval.
- Federation of *people* (one sign-in across servers) is the identity provider's job, not this feature's: two servers that trust the same OIDC issuer already accept the same person.
- Fossil already replicates repositories and nothing here changes that; what is new is the settings, the discovery, the permissions and the roles.

## 12. The point of it: any app links to a server, and the server replaces the proxy config

Chris's framing (added after the first draft): **any ConfigMagic desktop app or phone app can link to a configmagic server. The default is `https://fossil.configmagic.com/`, but it can be anywhere. The configuration that lives today in Caddy and its neighbours moves into `configmagic-server`.** That settles two questions of section 9 in the same direction: `front` is **in scope**, and the server is something clients know about, not only something administrators run.

### 12.1 What today's proxy configuration does, and where it goes

| Today (Caddy, nginx, oauth2-proxy, scripts) | In `configmagic-server` |
|---|---|
| TLS certificates and renewal | `tls` setting, three ways, chosen per server: **behind a proxy** (as today, the server speaks plain HTTP on loopback), **certificate files** (paths; reload on change), or **built-in ACME** (automatic certificates). The third needs `golang.org/x/crypto/acme/autocert`, a new dependency: a decision, not an assumption |
| Host names and routing (`fossil.…`, `admin.…`, `acces.…`, `www.…`) | `hosts`: each name maps to a service (`front`, `admin`, `requests`, `static`); one server can answer several names, so the separate admin and request ports disappear behind one front door |
| Redirect http → https | Built in when TLS is on |
| `reverse_proxy` to the Fossil servers | `front` supervises Fossil and passes requests to it |
| `auth_request` to oauth2-proxy and the `authenticated-emails-file` | The authentication backends (section 3) plus the project's allowed list (section 4); the host list file is no longer needed when `front` is the gate (it stays for sites that keep a proxy) |
| The `/logout` chain (proxy sign-out, then the identity provider) | `GET /logout` clears the session and redirects to the provider's end-session address from the discovery document |
| The 403 page with "Request access" and the 404 page | Served by the server, with the request-access address from its own settings |
| Static site (`file_server`, the documentation) | A small `static` service for a folder, with the 404 page, or leave it to the web server: optional |
| Security headers, compression, access log | A short fixed set of headers (CSP, `Referrer-Policy` that keeps the `Origin` the request page needs, `X-Content-Type-Options`), gzip for text, one access log line per request without query strings or tokens |
| Services started in the right order, restarted, given credentials | Still the service manager's job (systemd, NixOS, a container); the server only reads its credentials from files or environment |

It is **not** a general web server. Anything beyond that table stays in whatever web server a site already runs, and `configmagic-server` can sit behind it unchanged.

### 12.2 What the apps get

A person adds a server once; the app asks it who it is.

1. **A default server, and a list.** The desktop app, the browser GUI and the phone apps keep a list of servers; the first run proposes `https://fossil.configmagic.com/` (and the phone chooser keeps its suggestions). Any address works; none is required to use ConfigMagic locally.
2. **Discovery.** The app fetches `GET /.well-known/configmagic` (section 11.3) and learns, in one small document: the server's name and version, the **API versions** it speaks, how to **sign in** (the issuer and client id for the device flow, or "password", or "none"), the **request-access** address, the **administration** address, and the **project directory** endpoint. A plain Fossil server or a Caddy site with no such document keeps working exactly as today, by the typed URL.
3. **Sign-in.** The existing device flow (`configmagic login`, **Sign in…**) is pointed at the issuer the server declared, so the person does not have to know the Keycloak address. The token is stored in the operating system's keychain as now, keyed by the server.
4. **A project directory.** `GET /api/projects` (authenticated) returns the projects *this person* may reach, each with its name, description, role (reader, contributor, administrator), clone address and whether it is a secondary copy. The app shows them as a list to clone, so people stop being sent addresses by e-mail.
5. **The right addresses everywhere.** The **Administration site** setting stops being a separate thing to type: the discovery document says where it is (a path on the same server, `/admin/`, once the services share a front door). The **Sites** menu and the **Ask for access…** button read the same document instead of a list built into the app; the built-in list stays only as the default for `fossil.configmagic.com` while the server does not yet publish the document.
6. **Refusals explain themselves** the same way, with the server naming the cause (rights, gate or sign-in) in a small JSON body the app already knows how to read, plus the request-access address.

### 12.3 Consequences for the plan

- `front` moves up: it is the point of the exercise, not an option. The spike on `REMOTE_USER` (section 5) is the first thing in step 4, and step 6 follows directly.
- A new small step before it: **discovery and the project directory** (`/.well-known/configmagic`, `/api/projects`) with the apps reading them. It needs no new authentication, works behind today's Caddy, and is useful the day it ships.
- TLS and host routing come after `front` works behind a proxy: first prove it replaces the gate, then take over the certificates.
- Versioning: the discovery document carries an `api` list (`["1"]`); clients refuse a server that offers no version they speak and say so, instead of guessing.

### 12.4 What this does not change

- Fossil stays Fossil: `fossil clone https://fossil.configmagic.com/<project>` keeps working for people with a password and no ConfigMagic.
- Nothing is mandatory for the apps: a server without `configmagic-server` is a server the person types by URL.
- Secrets are still pointers: the discovery document publishes the **client id** of the device flow (public by nature), never a client secret.

## 9. Decisions needed (and what I would pick)

| # | Question | Recommendation |
|---|---|---|
| 1 | One binary with services, or several small ones? | One binary: one config, one audit log, one thing to package; services stay separable in code |
| 2 | Keep `serve-admin` as an alias? | Yes, for at least two releases; flakeops' module and the docs keep working |
| 3 | Configuration format | JSON file + flags/env now (no dependency); revisit TOML only if people complain |
| 4 | Is `front` in scope, or only the helper services? | **In scope** (Chris, section 12): the server replaces the Caddy/gate configuration; the `REMOTE_USER` spike comes first |
| 5 | Which backends first? | `header` (exists), then `oidc` + `bearer` (Keycloak today); `password` next for sites without an IdP |
| 6 | Does the server bundle Fossil like the desktop does? (now that it supervises Fossil: reconsider) | No: it needs Fossil on the server anyway; accept a `--fossil` path and check the version in `check` |
| 7 | Multi-host (one server, several hostnames, different IdPs) | Not in the first versions; one configuration per instance, run several instances |
| 8 | Name | `configmagic-server`, as asked |
| 9 | Federation: BIND-style primary/secondary per project, signed with shared keys? | Yes, after steps 1–5; one writer per project, promotion by hand, no election |
| 10 | Which things may a secondary do without the primary (reads only, or also new admissions from a stale list)? | Reads always; no new admissions after the `stale_admit` limit |
| 11 | Is `/.well-known/configmagic` the right place to publish the request-access address too (so clients stop depending on a `Link` header alone)? | Yes, keep the `Link` header as well |
| 12 | TLS: leave to a proxy only, or also certificate files and built-in ACME (new dependency `x/crypto/acme/autocert`)? | Proxy and certificate files first; ACME after `front` has proved itself |
| 13 | Should the apps ship with `https://fossil.configmagic.com/` as the default server? | Yes, as a suggestion on first run that can be changed or removed |

## 10. What this does not settle

- Whether flakeops' NixOS module should run this one service or keep its separate units: its call; the design only promises the alias and the unchanged file contracts.
- Backup, restore and upgrade of repositories (a `maintenance` service is the natural place, later).
- Mobile apps talking to a server that uses `password` or `mtls`: they use the OIDC device flow today; other backends would need a client-side story first.


## 13. ConfigMagic Hub: one address

The server is reached at one host (`configmagic-hub`, or `configmagic-server hub`):

| path | what |
|------|------|
| `/` | the projects a person may reach |
| `/<project>/` | the project, served by Fossil with their identity (the front door, §5) |
| `/admin/`, `/admin/p/<project>` | administration (global, or one project's) |
| `/access/` | ask for access to a project |
| `/access/new` | ask for a new project (`--new-projects`) |

`admin`, `access`, `api`, `auth` and `logout` are therefore not usable as project names. One
sign-in covers everything. `--root-folder fossil` serves `repos/fossil/<name>.fossil` at
`/<name>/`, which keeps the existing names of projects and of their lists (`fossil~<name>.txt`).

The split between the programs: `configmagic` is the client (the command line over Fossil, the
graphical interface, and the console on working copies, `serve-console`); the hub is the server.
The console is not part of the hub.

    configmagic-hub --config hub.json --public-url https://hub.example.org \
        --root-folder fossil --new-projects

The programs, pages, skin and documentation point to `hub.configmagic.com`. `console.` and
`public.configmagic.com` keep their own hosts. `/admin/<project>` goes to `/admin/p/<project>`
and `/access/nouveau` to `/access/new`, so programs may keep appending to these addresses.

On the server, before a release that points at the hub:

- run the hub at `hub.configmagic.com`, with a sign-in that lets the programs' Bearer and
  sync tokens through, and add its return address to the login service;
- keep `fossil.configmagic.com` answering (the hub can serve it as it is): existing clones have
  it as their remote; `admin.` and `acces.` may redirect to `/admin` and `/access`.

Not done yet: the public copies of public projects (`services/fossil-public.py`) and TLS in the
program.
