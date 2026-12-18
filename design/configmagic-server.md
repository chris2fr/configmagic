# `configmagic-server` — design

Status: **proposal**, nothing built. English only. Written to be argued with: section 9 lists what needs a decision.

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
- The `header` backend ignores the header unless the peer address is in `trusted_proxies` (or the socket is a unix socket). Today `--user-header` has no such check; that gap is closed first.
- Every POST keeps the `X-Requested-With` guard, the body size limit and the single writer lock. Sessions (for `oidc`, `password`) are signed, `HttpOnly`, `SameSite=Lax`, short-lived, and bound to the backend that issued them.
- Free text from a person (request messages, names) is shown as text, never as markup (already true for requests).
- The audit log is append-only from the server's point of view and records the backend and subject.
- Rate limiting on every endpoint that can create something or guess something.
- No outbound connection except to the configured identity provider's discovery and key URLs, and nothing at all when only `header` is in use.
- `check` and the tests prove that a request without a valid identity changes nothing and reveals no repository names.

## 8. Plan, in steps that each ship alone

1. **Extract.** `cmd`/package layout for `configmagic-server`; `admin` becomes the first service; `serve-admin` is an alias; flags unchanged; tests unchanged. No behaviour change.
2. **Backends interface + `header`.** Introduce `Authenticator`; move today's header logic in; add `trusted_proxies`. The configuration file and `check`.
3. **`bearer` and `oidc`.** A fake OIDC provider in the tests (`httptest`), discovery, JWKS, PKCE, sessions. Reuses what `internal/sso` already knows about the device flow on the client side.
4. **`accounts`.** The lists → Fossil accounts reconcile in Go (idempotent, dry-run, audit), replacing flakeops' script. **Spike here**: `remote-user-ok` and `REMOTE_USER` with real Fossil 2.28.
5. **`requests` and `hostlist` as services.** The request page moves in; the file contract stays exactly as shipped (`courriel`, `projet`, `statut`…), so nothing already deployed breaks.
6. **`front`** if the spike in step 4 holds. Per-repository access check, identity hand-off, supervision of the Fossil process.
7. **`password`, `mtls`, `oauth2`, `fossil`** as asked for; each is small once the interface exists.

Release shape: `configmagic-server-linux-amd64/arm64` (and macOS, Windows if wanted) as release assets next to the existing ones, same Fossil binary bundling question as the desktop (decision in section 9).

## 9. Decisions needed (and what I would pick)

| # | Question | Recommendation |
|---|---|---|
| 1 | One binary with services, or several small ones? | One binary: one config, one audit log, one thing to package; services stay separable in code |
| 2 | Keep `serve-admin` as an alias? | Yes, for at least two releases; flakeops' module and the docs keep working |
| 3 | Configuration format | JSON file + flags/env now (no dependency); revisit TOML only if people complain |
| 4 | Is `front` in scope, or only the helper services? | Do steps 1–5 first; decide on `front` after the `REMOTE_USER` spike |
| 5 | Which backends first? | `header` (exists), then `oidc` + `bearer` (Keycloak today); `password` next for sites without an IdP |
| 6 | Does the server bundle Fossil like the desktop does? | No: it needs Fossil on the server anyway; accept a `--fossil` path and check the version in `check` |
| 7 | Multi-host (one server, several hostnames, different IdPs) | Not in the first versions; one configuration per instance, run several instances |
| 8 | Name | `configmagic-server`, as asked |

## 10. What this does not settle

- Whether flakeops' NixOS module should run this one service or keep its separate units: its call; the design only promises the alias and the unchanged file contracts.
- Backup, restore and upgrade of repositories (a `maintenance` service is the natural place, later).
- Mobile apps talking to a server that uses `password` or `mtls`: they use the OIDC device flow today; other backends would need a client-side story first.
