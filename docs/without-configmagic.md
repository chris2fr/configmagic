# Using Fossil without ConfigMagic

ConfigMagic is a convenience layer. Everything it stores is plain Fossil, an open and documented format, so you are never locked in. If ConfigMagic disappeared tomorrow, your history, wiki and tickets would still be yours, readable with free tools.

## What ConfigMagic actually keeps

| What | Where | Format |
|---|---|---|
| A project's repository: history, branches, wiki, tickets, users | `~/.configmagic/repos/<project>.fossil` | One [SQLite](https://www.sqlite.org/fileformat2.html) file with Fossil's [documented structure](https://fossil-scm.org/home/doc/trunk/www/fileformat.wiki) |
| Your working folder | `~/ConfigMagic/<project>/` (or where you chose) | An ordinary Fossil checkout, marked by a `.fslckout` file |
| Preferences, the list of projects | `~/.configmagic/` | Small text files |

ConfigMagic adds nothing proprietary to the repository. It sets ordinary Fossil settings (for example `autosync`, the project name and description), and its secret check runs before it asks Fossil to commit, so nothing special is written into your history.

## Use the same project with plain Fossil

Install Fossil (a single program, [download](https://fossil-scm.org/home/uv/download.html)), then:

```bash
cd ~/ConfigMagic/<project>        # your working folder
fossil status                     # what changed
fossil diff                       # show the changes
fossil commit -m "why"            # save a version (no secret check here)
fossil sync                       # exchange changes with the server
fossil timeline                   # history
fossil ui                         # the full web interface: timeline, wiki, tickets, files
```

ConfigMagic and Fossil can be used on the same project at the same time; they see the same files and history.

If you only have the `.fossil` file (a backup, a copy from a server):

```bash
mkdir work && cd work
fossil open /path/to/project.fossil     # creates a working folder
fossil ui /path/to/project.fossil       # or just browse it
```

Or from a hosted project: `fossil clone https://host/ project.fossil`, then `fossil open project.fossil`.

## Take your data away

Nothing here needs ConfigMagic, and none of it needs the server's permission beyond the access you already have.

```bash
cp project.fossil backup.fossil                         # a complete backup: one file
fossil tarball trunk project.tar.gz -R project.fossil   # the latest files as an archive
fossil zip trunk project.zip -R project.fossil          # the same, as a zip
fossil sql -R project.fossil "SELECT name FROM config"  # it is a SQLite database
```

To move to Git, Fossil can export the full history (it needs `git` installed):

```bash
fossil git export /path/to/new-git-repo -R project.fossil
```

Wiki pages and tickets can be exported too: `fossil wiki export PAGE file.md` for a wiki page, and the tickets are in the database for any SQLite tool. Fossil's own manual has the details for each command.

## What you give up without ConfigMagic

- **The secret check.** `configmagic commit` refuses text that looks like a password or key (for a false positive, write `configmagic:allow` on that line); plain `fossil commit` does not. Keep the habit of writing where a secret is kept, never the secret itself.
- **Single sign-on.** Hosts behind a sign-in proxy (Keycloak and so on) cannot be reached with plain `fossil sync` over HTTPS; ConfigMagic handles the sign-in. Without it, ask the server's administrator for another way, such as a copy of the `.fossil` file or an SSH account.
- **The friendly interface**, the French and English screens, and the project list. Fossil's own web interface (`fossil ui`) remains fully usable.

## Why this matters

Configuration outlives tools. Keeping it in an open format (a single SQLite file, plain-text artifacts addressed by hash) means a team can leave ConfigMagic, or adopt another tool, without losing a single version. See also [Why Fossil](fossil.md).
