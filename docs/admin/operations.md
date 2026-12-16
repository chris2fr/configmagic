# Operations

**English** · [Français](../fr/admin/operations.md)

## Backups

Back up the `.fossil` files, the `emails` folder, `admins.txt` and the audit log. A Fossil repository is one SQLite file: stop writers or use `fossil backup` (or `sqlite3 .backup`) for a consistent copy.

## Routine tasks

| Task | Where |
|---|---|
| Let a new person in | Add the e-mail on the administration site; create the account there or let it be created at first sign-in |
| Someone leaves | Remove the e-mail, then delete or demote the account |
| Lost password | "New password"; give it to the person by a different channel than the chat that asked |
| Hand a project to a team | Make one of them an `a` administrator, then check the last-administrator rule |
| Make a project private | `fossil user capabilities nobody "" -R <file>` and the same for `anonymous` |

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| 401 on every page | The proxy sets no e-mail header, or `--user-header` names another one |
| 403 for a project administrator | Their Fossil login is not exactly their lowercase e-mail, or they lack `a`/`s` |
| Project missing from the list | No `<project>.fossil` in `--repos`, name has odd characters, or the person does not administer it |
| "fossil: ..." errors | Fossil is not found or the service user cannot write the file or its folder |
| Cannot demote someone | The last administrator rule; make another one first |
| Changes not visible at once | Reads are cached for a few seconds |

## Known limits

- Passwords go to Fossil on its command line, briefly visible to other users of the same machine. Keep the server single-purpose.
- Accounts created here have a random password the person never learned: they sign in through single sign-on, or ask for a new password.
- No history of past states beyond the audit log.
