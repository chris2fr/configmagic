# Hosting a project

For the person who runs the server. A hosted project is one Fossil repository file served at its own address, for example `https://sviatlana.configmagic.com/`. People open it in a browser and sync with the ConfigMagic app.

![An administrator signs in through the gate to the administration site, which adds e-mails, creates accounts and logs every change](../img/diagram-access.svg)

## What you need

- A server with Fossil installed (the repository is one `.fossil` file). Install it from your system packages; the program also carries its own copy, but a web server should run a Fossil you manage.
- A web front end that terminates HTTPS and passes requests to Fossil (Caddy or nginx).
- A host name and DNS record for each project.
- A sign-in method (below).

## Layout

Put each repository in one folder (for example `/var/fossil/<project>.fossil`), readable and writable by a dedicated group, so that people who push over SSH can write to it too (folder mode `2770`, file `0660`, shell `umask 002`).

Run Fossil on the local address only, one service per project on its own port, with the web front end in front:

```bash
fossil server /var/fossil/<project>.fossil --localhost --port <port>
```

## Sign-in

Two modes are in use:

1. **Single sign-on** (recommended for teams). The web front end sends people to your identity provider (Keycloak with oauth2-proxy, for example) before they reach Fossil. People then need no separate Fossil password. Each person needs a Fossil user inside the repository; the plan is to create it **automatically on first sign-in**, with minimal rights (read, wiki and tickets, no administration). Because that turns the sign-in allow-list into the access list, keep the allow-list tight.
2. **Fossil accounts only.** Fossil's own users and passwords, managed with `fossil user` commands. Simple, but someone must create each account.

For the app to work with an SSO-protected host, the identity provider needs a public client with the *device authorization grant* enabled and tokens the proxy accepts. The exact settings are listed on [Single sign-on](../sso.md).

## Syncing over SSH

Besides HTTPS, people can push and pull over SSH, which Fossil serves with `fossil test-http` behind `ssh`. This needs an SSH account for each person with access to the repository file.

## Rights in Fossil

New repositories give the anonymous user read access. For a private project, remove the rights of `nobody` and `anonymous`:

```bash
fossil user capabilities nobody "" -R /var/fossil/<project>.fossil
fossil user capabilities anonymous "" -R /var/fossil/<project>.fossil
```

Give normal members read, wiki and ticket rights, and keep administrator rights for very few people.

## Editing files in the browser

Fossil's `/fileedit` page lets people who may commit edit a text file in the browser. It is off until the project's `fileedit-glob` setting names the files (the setting stays on the server):

```bash
fossil settings fileedit-glob '*.md,*.wiki,*.txt' -R /var/fossil/<project>.fossil
```

A web edit does not go through the ConfigMagic app, so put the secret check in front of Fossil **before** turning this on. ConfigMagic's front door already has it; in front of your own Fossil server, run:

```bash
configmagic-server guard --upstream http://127.0.0.1:<port> --listen 127.0.0.1:8096
```

and point the web front end at `127.0.0.1:8096` instead of Fossil. If Fossil is run with `--scgi` (nginx `scgi_pass`), add `--scgi` and give `--upstream 127.0.0.1:<port>`. It refuses a save whose text or comment looks like a password or key. For a false positive, write `configmagic:allow` on that line. It guards against mistakes only: wiki pages, tickets and forum posts are not checked, and someone who may commit can still push anything with Fossil.

## Safety checklist

- The project never contains secrets; the app refuses commits that look like secrets.
- Keep backups of the `.fossil` files (copying the file is a complete backup).
- Keep the SSO allow-list and the Fossil users in step when people join or leave.
- Never put server passwords or keys in this documentation: write **where** they are kept.

## Currently hosted

| Project | Address | Sign-in |
|---|---|---|
| TerrAfrik | `https://terrafrik.configmagic.com/` | Single sign-on |
| Sviatlana | `https://sviatlana.configmagic.com/` (being set up) | Single sign-on, user created on first sign-in |

## Scenarios

**Put a new project online.** Create the repository file (`configmagic init` then copy the `.fossil` file, or `fossil new`), give it a host name and a DNS record, point the web front end at it, then apply the skin ([Skins](../admin/skins.md)). The checklist above covers each step; a project that is not set up on the server answers with an error (such as a 502 from the local relay), not with an empty page.

**Give someone access.** Add their e-mail to the allowed list on the [administration site](../admin/site.md). They sign in with their usual account and an account is made for them on first sign-in; you can also create it yourself and set its rights.

**Someone leaves.** Remove the e-mail from the allowed list and delete the account. The history stays: the work they did is still attributed to them.

**Back up, move, or retire a project.** The repository is one file. Copy it for a backup; put it on another server to move; keep it, unserved, to retire. Nothing else needs to travel with it.

**Check what is hosted.** The administration site lists the projects you administer. The audit log records every change to accounts and skins.
