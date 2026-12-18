# Technical administration

For the people who run ConfigMagic servers. Nothing here is needed to *use* a project; see [Start here](../start/index.md) for that.

## The pieces

| Piece | What it is | Page |
|---|---|---|
| Fossil repository | One `<project>.fossil` file per project. Users and rights live inside it. | [Hosting a project](../start/hosting.md) |
| Single sign-on | Keycloak and oauth2-proxy in front of Fossil. | [Single sign-on](../sso.md) |
| Administration site | `configmagic serve-admin`: one web page for all projects on a server. | [Administration site](site.md) |
| Server program | `configmagic-server`: the administration site plus accounts from the lists, the request page, the host list and sign-in (`header`, `bearer`, `oidc`) in one program with one configuration file. | [configmagic-server](server.md) |
| Skins | The look of the hosted project pages, in three languages. | [Skins](skins.md) |
| Deployment | Running it behind the proxy, with a service manager. | [Deploying](deploy.md) |
| Operations | Backups, audit log, troubleshooting. | [Operations](operations.md) |

## Who may administer what

| Role | Defined by | May |
|---|---|---|
| **Global administrator** | An e-mail in the `--admins` file | See and edit every project; grant the setup (`s`) right |
| **Project administrator** | A Fossil user in that project, login = their e-mail, with the `a` or `s` right | See and edit that project only |
| **Everyone else** | | Nothing on this site (403) |

One site serves all projects on a server. Each project keeps its own administrators, so a project can be handed to its own team without giving access to the others.

## Principles

- **Pointers, never secrets.** No passwords, tokens or keys in documentation, the allow-lists or the audit log. A generated password is shown once, to the administrator who asked, and nowhere else.
- **The allow-list is the access list.** When accounts are created on first sign-in, the list of allowed e-mails decides who gets in. Keep it short and review it.
- **The proxy is the trust boundary.** With the `header` sign-in the administration site believes the e-mail header it receives, but only from the proxies you name (by default, this machine), so it must only be reachable through the proxy. `bearer` and `oidc` need no proxy; see [configmagic-server](server.md).
