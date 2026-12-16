# Why Fossil

**English** · [Français](fr/fossil.md)

ConfigMagic uses [Fossil SCM](https://fossil-scm.org) to manage configuration. Fossil suits configuration management well:

| Need | What Fossil gives you |
|---|---|
| One place for everything | Version control, wiki, tickets, forum and web UI in a single binary and a single file. |
| Easy to host and back up | A repository is one SQLite file. Copy it and you have a full backup. |
| Trustworthy history | Commits are immutable and hash-addressed. History is never silently rewritten, which is what you want for audits. |
| Works offline, syncs later | Fully distributed: commit locally, `sync` to a server when you can. |
| Documentation next to config | Built-in wiki and tickets record *why* a change was made and *where* credentials live. |

## One repository per grouping

Each configuration grouping (a project, a server, a client) has its own repository, kept in `~/.configmagic/repos/<group>.fossil`. A grouping can be shared, backed up or retired without touching the others.

## Secrets policy

ConfigMagic documents **where** passwords and credentials are and **how to get to them**, never the secrets themselves. Write `db_password = see vault: kv/prod/db`, not the password. The `configmagic commit` command scans for credentials and refuses to commit anything that looks like one.
