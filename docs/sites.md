# The ConfigMagic sites

ConfigMagic runs a few sites under `configmagic.com`. This page says what each one is for and how they fit together.

`hub.configmagic.com` is one program, `configmagic-hub` ([the server program](admin/server.md)): the projects at `/<name>/`, administration at `/admin/` and access requests at `/access/`, with one sign-in.

| Site | What it is | Who uses it |
|---|---|---|
| [www.configmagic.com](https://www.configmagic.com/) | This documentation, built with MkDocs | Everyone |
| `configmagic.configmagic.com` | ConfigMagic's own configuration project: a Fossil project that holds how ConfigMagic itself is run (runbooks, where things are, no secrets). Its seed content is in `projects/configmagic/` in the source | The people who run ConfigMagic |
| [public.configmagic.com](https://public.configmagic.com/) | The projects anyone may read, without signing in | Everyone |
| `hub.configmagic.com/admin` | The [administration site](admin/site.md): accounts, allowed e-mails, access requests and skins, for each project | Project administrators |
| `hub.configmagic.com` | A Fossil server for a whole folder of repositories: every repository placed in `/var/fossil/fossil` is served here | People with access to one of those repositories |
| `hub.configmagic.com/access` | The request page: someone the gate refused asks for access (`configmagic-server` can serve it: see [the server program](admin/server.md)) | Anyone refused |
| `console.configmagic.com` | Change a project's files in a browser, on a working copy its writers share (`configmagic-server console`) | People who may write to a project |
| `terrafrik.configmagic.com` | A hosted project of its own, with its own allowed list | The TerrAfrik team |

All of them start with the same bar: the links between the sites, with the one you are on in bold.

## How a project is reached

- A project on its own host, like `terrafrik.configmagic.com`, is a **flat project**: its name on the administration site is the plain name (`terrafrik`) and its allowed list is `terrafrik.txt`.
- A repository in the shared folder served by `hub.configmagic.com` is a **project in a subfolder**: the administration site names it `fossil/<name>` and its allowed list is `fossil~<name>.txt` (the `/` is written `~`). See [Projects in subfolders](admin/site.md).
- One administration site, `hub.configmagic.com/admin`, serves both kinds. A global administrator sees every project; a project administrator sees only their own.

## Signing in and being refused

Each host is behind the same single sign-on gate ([Single sign-on](sso.md)). The gate lets through the people on the host's list; for `hub.configmagic.com` that list is the file kept by `serve-admin --host-list`: the administrators plus the lists of the `fossil/<name>` projects. Being let through the gate does **not** give access to every repository: a person also needs a Fossil account in that repository, which an administrator creates under **Users**.

When the gate refuses someone, the 403 page can show **Request access**. It leads to `hub.configmagic.com/access`, which writes a request file; the project administrators then see it under **Access requests** on the administration site and accept or refuse it ([Access requests](admin/site.md)). Accepting adds the e-mail to the list and sends no e-mail: tell the person. From v0.2.6 accepting also creates the Fossil account; before, create it under **Users**.

## Where the pieces are set up

The hosting of these sites (services, gate, folders, secrets) is kept outside this repository. This documentation describes what ConfigMagic does and what it expects from the host: see [Deploying](admin/deploy.md) and [Operations](admin/operations.md).
