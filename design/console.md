# console: working copies on the server (design, draft)

`console.configmagic.com`: ConfigMagic in a browser, on copies kept on the server. Sign in, open a project, edit, add, rename and delete files, commit. Nothing to install. No code is written yet; this is what we intend to build and what it must not do.

## First version

In: the list of projects you may write to; your own copy of each; browse, edit text, add, upload, download, rename, delete; see what changed; commit; update to the latest; discard.

Out, for now: branches and merging, rollback, settings, remotes, clone from elsewhere, import from a folder, skins, "open folder" or "open with", Fossil's own web interface on the copy.

## How it works

- **A program of its own** (`configmagic serve-console`), not `configmagic gui` put online: the interface server trusts whoever holds its address and can act on the whole computer. The console shares `internal/core` (so the same secret check on commit) and `internal/auth` (the same sign-in as the admin site), with its own, short list of actions.
- **One copy per person and per project**, opened from the project's repository on the same machine. Nobody sees or commits another's unfinished work.
- **Rights are the project's.** The signed-in address must have a Fossil account in that repository with the right to check in (`i`); reading needs `o`. The console checks them itself on every request, because opening a repository file passes by Fossil's own checks. Commits carry that person's login.
- **A commit reaches the project at once** (the copy's repository is the project's). "Update" brings in what others committed. When an update leaves a conflict, the console shows it and refuses to commit until the markers are gone.

## What must hold

Project files and settings are written by people with write access, so the console treats them as untrusted.

1. No path leaves the copy: names are checked, and no link is followed (`allow-symlinks` off, and links refused on read and write).
2. Nothing from a project runs: no TH1 or Tcl hooks, no commands taken from settings (editor, diff, ssh), versioned `.fossil-settings` included.
3. The service runs as its own user, sandboxed, seeing only the repositories and its copies, with no network beyond its proxy.
4. Downloads are sent as attachments, never rendered.
5. Limits on the size of a file, of a copy and of everything; idle clean copies are removed, a copy with uncommitted work never without warning.

## To settle

- Sharing one repository file between the console, Fossil's web server and the admin site: locking, file ownership.
- Whether a commit made here should pass the project's ticket or moderation hooks, if it has any.
- Deployment: name, sign-in client, disk, backups (operations side).
