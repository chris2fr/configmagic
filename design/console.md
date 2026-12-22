# console: working copies on the server (design, draft)

`console.configmagic.com`: ConfigMagic in a browser, on copies kept on the server. Sign in, open a project, edit, add, rename and delete files, commit. Nothing to install. This is what it does and what it must not do.

## First version

In: the list of projects you may write to; one working copy of each, shared by the people who may write to it; browse, edit text, add, upload, download, rename, delete; see what changed; commit; update to the latest; discard.

Out, for now: branches and merging, rollback, settings, remotes, clone from elsewhere, import from a folder, skins, "open folder" or "open with", Fossil's own web interface on the copy.

## How it works

- **A program of its own** (`configmagic serve-console`), not `configmagic gui` put online: the interface server trusts whoever holds its address and can act on the whole computer. The console shares `internal/core` (so the same secret check on commit) and `internal/auth` (the same sign-in as the admin site), with its own, short list of actions.
- **One copy per project, shared** by those who may write to it, opened from the project's repository on the same machine. Everyone sees the others' unfinished changes, and a commit takes them all: the screen says so. Saving a file that changed meanwhile is refused. A copy per person exists in the code but is switched off.
- **Rights are the project's.** The signed-in address must have a Fossil account in that repository with the right to check in (`i`); reading needs `o`. The console checks them itself on every request, because opening a repository file passes by Fossil's own checks. Commits carry that person's login.
- **A commit reaches the project at once** (the copy's repository is the project's). "Update" brings in what others committed. When an update leaves a conflict, the console shows it and refuses to commit until the markers are gone.

- **Other views of the same project** (v0.2.7): Fossil, the ConfigMagic app, Access, and Admin for its administrators. `--project-url`, `--access-url` and `--admin-url` say where, as `PATTERN=URL` (in the module: `adressesFossil`, `adressesAcces`, `adressesAdmin`). `/<project>` opens the console on that project, and the administration site links there with `--console-url` (`adressesConsole` in the admin module).

## What must hold

Project files and settings are written by people with write access, so the console treats them as untrusted.

1. No path leaves the copy: names are checked, and no link is followed (`allow-symlinks` off, and links refused on read and write).
2. Nothing from a project runs: no TH1 or Tcl hooks, no commands taken from settings (editor, diff, ssh), versioned `.fossil-settings` included.
3. The service runs as its own user, sandboxed, seeing only the repositories and its copies, with no network at all: its sign-in proxy reaches it through a Unix socket with restricted rights, so no other local process can forge the identity header. Memory, processor and process limits are set.
4. Downloads are sent as attachments, never rendered.
5. Limits on the size of a file, a copy, a person and the total, and free space kept in reserve: a full disk hurts the whole server. Idle clean copies are removed, a copy with uncommitted work never without warning.
6. The system lets the service write **every** repository, private ones included, so its own rights check is the only barrier: refusals are tested one by one. Rights are checked on every request; a copy becomes unreachable when the right to write is withdrawn.
7. Every action is protected against forged requests (origin and token).
8. Autosync and every command that uses the network are off in a copy.
9. The secret check covers file names and commit messages as well as contents.
10. An audit log says who did what, without contents.
11. Where a project's moderation or locks apply, the console refuses rather than goes around them.

## Deployment

- A module `nix/console.nix` (`services.configmagic.console`), off by default, with no server value in it. Written on 2026-12-22; evaluated with nixpkgs, and its nginx tried in front of the console with separate users.
- Its own sign-in client, behind a proxy that overwrites the identity header.
- Copies live in the service's state folder (an option). Uncommitted work exists only there: back it up, or say so on screen.
- Several processes on one repository on a local disk is fine: wait and retry on "database is locked", keep commits short, never copy a live repository file without SQLite's backup.
- A copy records which repository it came from, to cope with a project renamed or deleted.

## To settle

- How much disk the copies may use.
- Whether uncommitted work is backed up.
