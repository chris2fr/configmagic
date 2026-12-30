# Why Fossil

Configmagic keeps each notebook in [Fossil SCM](https://fossil-scm.org), which is what makes it robust and simple: one program, and one file you own. Fossil suits this well:

| Need | What Fossil gives you |
|---|---|
| One place for everything | Version control, wiki, tickets, forum and web UI in a single binary and a single file. |
| Easy to host and back up | A repository is one SQLite file. Copy it and you have a full backup. |
| Trustworthy history | Commits are immutable and hash-addressed. History is never silently rewritten, which is what you want for audits. |
| Works offline, syncs later | Fully distributed: commit locally, `sync` to a server when you can. |
| Documentation next to config | Built-in wiki and tickets record *why* a change was made and *where* credentials live. |

## An information base you can master

Configuration knowledge only helps if people actually keep it up to date. That depends on how quickly someone new can become comfortable with the tool. Fossil is unusually small to learn, and this is the main reason Configmagic is built on it.

- **One program, one file.** Fossil is a single executable and each project is a single file. There is no database server, no plug-ins, no hosting service to configure. What you learn on your laptop is what runs on the server.
- **A handful of words.** Clone, edit, commit, sync, update. The [words table](start/index.md#words-you-will-meet) is short, and the app turns them into buttons.
- **Everything in one place.** History, wiki, tickets, forum and a timeline are the same tool, with the same sign-in and the same search. You never have to learn which of four systems holds the answer.
- **Learn by looking.** Fossil has a built-in web interface (`configmagic ui`) that shows every version, who made it and why. A beginner can read a project's story before writing anything.
- **Hard to break.** History is immutable and addressed by hash, so a mistake is a new version, not a loss. Branches let you try things apart, and `undo` takes back a merge.
- **Works offline.** Your copy is complete. Commit on a train; sync when you are back.
- **Easy to run.** A project is a file: copy it to back it up, move it to another server, or keep it unserved to retire it. A backup needs no special tool, and a reader needs no Configmagic ([Using Fossil without Configmagic](without-configmagic.md)).
- **A stable, documented format.** The file is SQLite, one of the most widely understood and long-lived formats there is, so the knowledge stays readable for decades.
- **Not only for developers.** A colleague who never installs anything can still read and improve the wiki in a browser ([I just joined](start/joined.md)).

![Mistakes are cheap: a mistaken change is followed by a new version, never a loss](img/diagram-recover.svg)

### A learning path

| When | What you do | You need to know |
|---|---|---|
| Day 1 | Read and edit the wiki in a browser | Nothing to install |
| Day 2 | Use the app to clone, change and sync files | Commit and Sync |
| Week 1 | Use the command line, branches and `undo` | Six commands ([cheat sheet](start/admin.md#cheat-sheet)) |
| Later | Skins, accounts and hosting | Only if you run the server |

### Honest trade-offs

Fossil is less widespread than Git, so fewer people already know it and fewer tools speak it, and it has no pull-request workflow like the big hosting services. For a team's *map of its systems*, where the main need is that everyone can read, update and trust it, those losses matter little, and the simplicity matters a lot. If a project ever needs Git, Fossil can export its history.

## One repository per project

Each project (a system, a server, a client) has its own repository, kept in `~/.configmagic/repos/<project>.fossil`. A project can be shared, backed up or retired without touching the others.

## Installing Fossil

**You usually do not need to.** The downloads for Linux (amd64), macOS and Windows include [Fossil](https://fossil-scm.org) 2.28 and unpack it the first time you run them. **Only if** you use a Linux arm64 build, or build Configmagic from source, Fossil must be installed (the program tells you the command for your system if it is missing):

| System | Command |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` or `choco install fossil` |
| Other | [ready-made downloads](https://fossil-scm.org/home/uv/download.html) |

The released programs carry Fossil 2.28 and run that one only. A build without it (the Nix package, Linux on ARM, `go build` without `-tags bundled`) runs `CONFIGMAGIC_FOSSIL=/path/to/fossil`, the one chosen in Settings, or the one on the PATH. A server that hosts projects runs Fossil as its web server and needs it installed there; see [Hosting a project](start/hosting.md).

## Secrets policy

Configmagic documents **where** passwords and credentials are and **how to get to them**, never the secrets themselves. Write `db_password = see vault: kv/prod/db`, not the password. The `configmagic commit` command scans for credentials and refuses to commit anything that looks like one: a private key; a password name followed by a value, in English, French or Russian (`password`, `secret`, `token`, `api_key`, `passphrase`, `mot de passe`, `mdp`, `jeton`, `пароль`…); a password inside an address (`postgres://user:…@host`); an authorization header; and the usual keys of AWS, GitHub, GitLab, Slack, Google and others. The administration site, the Android app's server and the VS Code extension use the same check. It cannot recognise every secret: a password alone on a line, for example, passes. A value that **points** to the secret is accepted: a path (`/run/credentials/db`, `~/.config/app/token`), a variable (`$DB_PASSWORD`, `${TOKEN}`, `VAULT_TOKEN`), a reference (`vault:…`, `file:…`, `op://…`), a call (`os.Getenv("X")`), a mask (`********`), a word such as `none` or `required`, or a value starting with `example`, `your` or `<`. If a real line is flagged by mistake, write it as one of these, or tell us the line so the check can learn it.

## An open format

The repository is a plain Fossil file, so you can always use it without Configmagic: see [Using Fossil without Configmagic](without-configmagic.md).
