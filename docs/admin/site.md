# Administration site

**English** · [Français](../fr/admin/site.md)

`configmagic serve-admin` is a small web server, a mode of the same program as the app. It lists and edits the Fossil users and the allowed e-mails of every project on a server. The page is in English and French.

```bash
configmagic serve-admin --repos /var/fossil \
    --emails-dir /etc/configmagic/emails \
    --admins /etc/configmagic/admins.txt \
    --audit /var/log/configmagic-admin.log \
    --listen 127.0.0.1:8099
```

| Flag | Meaning | Default |
|---|---|---|
| `--repos` | Folder holding `<project>.fossil` (required) | |
| `--emails-dir` | Folder holding `<project>.txt`: allowed e-mails, one per line, `#` for comments | none (list disabled) |
| `--admins` | File of global administrators, one e-mail per line | none |
| `--audit` | File where every change is appended | none |
| `--listen` | Address. **Keep it on 127.0.0.1.** | `127.0.0.1:8099` |
| `--user-header` | Header carrying the signed-in e-mail | `X-Forwarded-Email` |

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
