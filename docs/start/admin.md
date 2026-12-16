# Command line and sign-in

**English** · [Français](../fr/start/admin.md)

For technical team members and administrators. Everything the app does is also available as `configmagic` commands. See the [CLI guide](../cli.md) for the full list.

## Cheat sheet

```bash
configmagic clone https://sviatlana.configmagic.com/ sviatlana   # copy a project here
cd sviatlana
configmagic status                  # what changed
configmagic diff                    # show the changes
configmagic commit -m "why"         # save a version (scans for secrets)
configmagic sync                    # exchange changes with the server
configmagic log                     # history
configmagic gui                     # the browser interface
configmagic ui                      # Fossil's own web interface
```

## Sign in for hosts behind single sign-on

Some hosts (for example TerrAfrik) sit behind the team's sign-in. Plain Fossil cannot pass it; ConfigMagic can. Sign in once per host:

```bash
configmagic login --issuer https://<keycloak>/realms/<realm> --client-id <client> \
                  --fossil-user <your-name> https://<host>/
```

It prints a code and a web address and opens it. Approve the sign-in in the browser. Afterwards `clone` and `sync` work as usual, and the app uses the same sign-in. Details, requirements and risks: [Single sign-on](../sso.md).

Ask the person who runs the server for the issuer address and the client name. **Note:** this sign-in path has been tested against test servers only; report any problem with a real server.

## Branches, merges, mistakes

| I want to… | Do |
|---|---|
| Try something separately | `configmagic branch new <name>` |
| Go back to the main line | `configmagic switch trunk` |
| Bring a branch in | `configmagic merge <name>`, check, then `configmagic commit -m "..."` |
| Abandon a merge | `configmagic undo` |
| Look at an older version | `configmagic rollback <version>`, then `configmagic update` to return |
| Throw away my edits to a file | `configmagic revert <file>` |
| Commit was refused (secret) | Replace the secret with a note of where it is kept, commit again. Only if you are sure: `CONFIGMAGIC_ALLOW_SECRETS=1` for that one commit |
| Sync says I am behind | `configmagic update`, check, commit if needed, `configmagic sync` |

## If a secret was committed by mistake

Treat the secret as exposed: **change it first**. Then ask the person who runs the server how to remove the version (history is kept on purpose, so this is a deliberate administrator action).

## Where things are

Repository: `~/.configmagic/repos/<project>.fossil`. Working folder: `~/ConfigMagic/<project>/` by default. Settings: `~/.configmagic/`. Back up both the `.fossil` file and your working folder.

## Server administration site

`configmagic serve-admin --repos /var/fossil --emails-dir /etc/configmagic/emails --admins /etc/configmagic/admins.txt`
serves one site for all projects on a server, on 127.0.0.1 only, behind the same single sign-on
(the proxy must set `X-Forwarded-Email` and overwrite any value sent by clients).

- **Global administrators** are listed in the `--admins` file (one e-mail per line) and see every project.
- **Project administrators** are Fossil users whose login is their e-mail and who hold the admin (`a`) or setup (`s`) right in that project. They see only that project.
- Administrators can create accounts (a random password is shown once), change rights, reset passwords, delete accounts, and add or remove allowed e-mails. `--audit FILE` logs every change (never passwords).
- Safety rules: the last administrator of a project cannot be demoted or deleted; only global administrators may grant or touch the setup (`s`) right; changes need the `X-Requested-With: configmagic` header.
