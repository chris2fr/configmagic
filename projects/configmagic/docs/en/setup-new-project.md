# Set up a new project, step by step

For the administrator who creates a hosted project such as `sviatlana.configmagic.com`. Replace `<name>` with the project's short lowercase name (letters, digits, `-`). Pointers, never secrets: where a step needs a secret, it says where to find it.

Items marked **(to confirm)** are not checked yet; fix them here when you do.

## 0. Before you start

- You can sign in to the administration site and are listed in `/etc/configmagic/admins.txt` (global administrator).
- You can edit and apply the hosting configuration (the `flakeops` repository: `just test`, `just nonreg`, `just switch`) and you have rights in Keycloak and at the DNS provider.
- You know the first project administrator's e-mail address (the same address they will sign in with).

## 1. Decide

| Decision | Value |
|---|---|
| Name | `<name>` (the host is `<name>.configmagic.com`, the file `<name>.fossil`) |
| Default language | `fr`, `en` or `ar` |
| First project administrator | one e-mail address, lowercase |
| Who may sign in | the e-mails that will go in `/etc/configmagic/emails/<name>.txt` |

## 2. Prepare the repository

New project, on your computer:

```bash
configmagic init <name>
configmagic skin apply <name> --lang fr --wiki          # look and starter wiki pages
```

Or an existing `.fossil` file (for example `sviatlana.fossil`): keep it as it is; the skin can be applied later from the administration site (step 8).

Give it a display name and description (the **Details** section in the app) so it does not show "Unnamed Fossil Project".

## 3. Put the file on the server

Repositories live in `/var/fossil/`. Folder mode `2770`, group `fossil`; file `<name>.fossil` mode `0660`, group `fossil`.

```bash
scp ~/.configmagic/repos/<name>.fossil <server>:/tmp/<name>.fossil
# on the server, as root (adapt the user and group to the machine):
install -o fossil -g fossil -m 0660 /tmp/<name>.fossil /var/fossil/<name>.fossil
rm /tmp/<name>.fossil
```

The administration site lists every `*.fossil` it finds in `/var/fossil`, so the project appears there at once.

## 4. DNS

DNS is at **ClouDNS**. Add a record for `<name>.configmagic.com` pointing at the server that hosts the projects (the address you already redirected for the other hosts; copy that record). Wait until it resolves: `dig +short <name>.configmagic.com`.

## 5. Single sign-on in Keycloak

Keycloak is at **key.resdigita.org**. Three clients already exist and are reused; create a new client only if one cannot do the job:

| Client | Used for | For a new project |
|---|---|---|
| `configmagic` | Browser sign-in to the hosted project sites (through oauth2-proxy) | Add `https://<name>.configmagic.com/oauth2/callback` to its valid redirect addresses |
| `configmagic-cli` | The app and command line (public client, device grant on) | Add an *Audience* mapper for the project if the proxy checks audiences |
| `configmagic-admin` | The administration site | Nothing, it serves all projects |

Check that `email` is a default scope, so the e-mail is in the token. Client secrets stay in the secrets store, never in this project; record only where they are kept: `<path in the secrets store>`.

If a project needs its own client (for example a narrower allowed list), create it as `<name>`, a confidential client with the redirect address above, and say so here.

## 6. Server configuration (flakeops)

In the hosting repository, add the project to the Fossil module beside `sviatlana`:

- the host name and a port taken from `vars.nix` (all ports are registered there);
- the allowed-email file `/etc/configmagic/emails/<name>.txt`;
- the first-administrators file (each address in it gets a Fossil account with the setup right `s` at the next run of the account service). Currently `/etc/fossil-sviatlana/administrateurs.txt` for sviatlana. **(to confirm the new path)**;
- the oauth2-proxy unit, which reads the e-mail list through a copy made at start: a restart is needed after the list changes (a path unit does it).

Then, from the flakeops checkout: `just test`, `just nonreg`, and when both are green `just switch`.

## Where the configuration files are

On the server, ConfigMagic keeps its files under `/etc/configmagic/`: the global administrators in `admins.txt`, and the allowed e-mails per project in `emails/<name>.txt` (confirmed: this is the one place; the administration site's `--emails-dir` points there and oauth2-proxy restarts when a list changes). For the ConfigMagic project itself `/etc/configmagic/configmagic/` also exists; **(to confirm what it holds)**.

Sign-out link: when applying the skin, use `--sso-logout /logout` (the project host's `/logout`, which signs out of the proxy and of Keycloak). The proxy's `/oauth2/sign_out` alone leaves the Keycloak session open.

## 7. First administrator and the team list

1. Make sure the first administrator's e-mail is in the first-administrators file; after the switch their Fossil account exists with the setup right.
2. Add yourself to the project's administrators on the administration site if you are not a global administrator (global administrators already see every project).
3. Put the team's e-mails in `/etc/configmagic/emails/<name>.txt`, from the administration site (**Allowed e-mails**) rather than by hand.

## 8. The administration site

Open `https://hub.configmagic.com/admin/`, pick `<name>`:

- **Users**: check that the first administrator is there with the right `s`; create other accounts if you want them before first sign-in. A generated password is shown once.
- **Appearance**: choose the default language and **Apply the multilingual skin** if you have not done it in step 2.

New accounts get the rights `ghijkmnoprwc`: clone, read and write files and wiki, tickets, check in, change own password; no administration.

## 9. Check it

| Check | Expected |
|---|---|
| Open `https://<name>.configmagic.com/` in a browser | Sign-in page, then the project in the chosen language |
| Sign in with an e-mail that is **not** allowed | Refused |
| `configmagic login ... https://<name>.configmagic.com/` | Device code appears, sign-in works |
| `configmagic clone https://<name>.configmagic.com/ <name>`, edit, commit, `sync` | Works without a Fossil password |
| The administration site | The project is listed, users and e-mails show |

If push is refused, the account probably lacks `i` (check in): fix it under **Users → Rights**.

## 10. Invite the team

Send them the **I just joined** page of the website and the project address. Tell them to sign in with the e-mail you put in the list.

## If something is wrong

| Problem | Do |
|---|---|
| Nobody can sign in | Check the Keycloak client's redirect address and that `email` is in the token |
| Signed in but "nobody" in Fossil | The proxy must pass the e-mail as the user; check the account service ran and the project has `remote_user_ok` set |
| Project missing from the admin site | The file is not in `/var/fossil` or is not named `<name>.fossil` |
| Wrong skin or language | Apply the skin again from the administration site (it replaces the skin only) |
| Remove a project | Take the host out of the hosting configuration and switch; keep the `.fossil` file as the backup |

## Not yet proven on a real run

The first full run of this procedure with a new project (steps 5 to 9 end to end). Note what differed here after you do it.
