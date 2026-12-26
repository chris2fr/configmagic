# The ConfigMagic sites

ConfigMagic runs one website and one server under `configmagic.com`. This page says what is where.

The server, `hub.configmagic.com`, is one program, `configmagic-hub` ([the server program](admin/server.md)), with one sign-in for everything on it.

| Address | What it is | Who uses it |
|---|---|---|
| [www.configmagic.com](https://www.configmagic.com/) | This documentation, built with MkDocs (the hub serves it too, at `/www/`, or [a website made from the Hub’s own project](admin/server.md#site-project)) | Everyone |
| [hub.configmagic.com](https://hub.configmagic.com/hub/) | The list of your projects; each one is at `/f/<name>/` | People with access to a project |
| [hub.configmagic.com/public/](https://hub.configmagic.com/public/) | The projects anyone may read, without signing in | Everyone |
| `hub.configmagic.com/admin` | [Administration](admin/site.md): accounts, allowed e-mails, permission requests and skins, for each project | Project administrators |
| `hub.configmagic.com/admin/permissions` | Ask for access to a project, or for a new one | Anyone signed in |
| `hub.configmagic.com/console/` | Change a project's files in a browser, on a working copy its writers share; it takes in other people’s commits every 15 minutes when nothing in it is uncommitted | People who may write to a project |

All of them start with the same bar: the links between these places, with the one you are on in bold.

## Projects and permissions

- A project is at `hub.configmagic.com/f/<name>/`. That is also the address to clone it from.
- A person needs to be on the project's allowed list, which gives them a Fossil account in it. Its administrators manage both at `hub.configmagic.com/admin/p/<name>`.
- Someone who is refused is offered to **ask for access**: the request shows up for the project's administrators, who accept or refuse it ([Access requests](admin/site.md)). Accepting sends no e-mail: tell the person.

## The earlier addresses

Before v0.4.0 these were separate sites: `fossil.`, `admin.`, `acces.`, `public.` and `console.configmagic.com`. When a server moves to the hub it can answer those names, so that existing clones, links and applications keep working ([Moving from the separate sites](admin/server.md)).

## Where the pieces are set up

The hosting of these sites (services, folders, secrets) is kept outside this repository. This documentation describes what ConfigMagic does and what it expects from the host: see [Deploying](admin/deploy.md) and [Operations](admin/operations.md).

## Signed in on the website

The website shows **Sign in** in its top bar, or your name with the list of your projects. It is the same sign-in as the Hub’s. Your browser asks the Hub directly: the website itself keeps nothing.

For your own deployment, start the hub with `--website-origin https://www.example.org` (several separated by commas). The website must be under the same registered domain as the hub. Any script running on that website can read the signed-in person’s project names, so load no script from elsewhere.

## Addresses on the hub

| Address | What it is |
|---|---|
| `/` | Signed in: `/hub/`. Otherwise the website, if the hub serves it |
| `/hub/` | Your projects |
| `/f/<name>` | The project (also the address Fossil clones and syncs) |
| `/app/<name>` | The app’s interface for it |
| `/app/<name>/admin/` | Its accounts and rights |
| `/admin/` | What you administer: the way in to each administration |
| `/hub/admin/` | Administration of ConfigMagic |
| `/console/`, `/www/` | The console, the website |

The earlier addresses still work. `?lang=fr` (en, es, ru, ar) chooses a language, which is remembered.
