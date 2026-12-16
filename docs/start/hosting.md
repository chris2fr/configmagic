# Hosting a project

**English** · [Français](../fr/start/hosting.md)

For the person who runs the server. A hosted project is one Fossil repository file served at its own address, for example `https://sviatlana.configmagic.com/`. People open it in a browser and sync with the ConfigMagic app.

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
