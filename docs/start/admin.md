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

## Running a server?

User and e-mail administration, deployment and backups are in [Technical administration](../admin/index.md).
