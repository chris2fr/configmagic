# What to write

**English** · [Français](../fr/start/writing.md)

A project answers one question for the next person: **"what is this, where is it, and who do I ask?"**

## The one rule

Write **where** a secret is kept and **how to get it**, never the secret.

| Do | Don't |
|---|---|
| `Database password: team vault, folder Production, item "db-main". Ask Alex for access.` | `Database password: s3cret!` |
| `SSH to the server: key held in the vault, item "ops-key".` | A pasted private key |
| `API token: created in the provider dashboard under Settings → API; owner Sam.` | The token |

ConfigMagic scans for credentials and refuses to save text that looks like one. If it complains about something harmless, rephrase it; override only when you are certain.

## A suggested layout

You can change this, but a shared habit makes projects easy to read for everyone.

| Page or file | What it holds |
|---|---|
| **Home** (wiki) | One paragraph: what the project is, who owns it, how to reach them. |
| **Architecture** | What runs where, how the parts connect (a simple list or diagram). |
| **Access** | For each system: how to get in, **where the credentials are kept**, who can grant access. |
| **Contacts** | Owners, providers, support numbers, escalation. |
| **Procedures** | How to do the regular jobs: renew a certificate, restore a backup, add a user. |
| **Decisions** | Why things are as they are, with dates. |
| `config/` (files) | The real configuration files, version by version. |
| **Tickets** | Things to fix or decide. |

## Good habits

- Write for a colleague who has never seen it. Spell out abbreviations once.
- Date things that go out of date ("checked 2026-12").
- Commit often with a message that says **why**.
- If you change a system, change its page the same day.
- When someone leaves, check the *Access* page for what they could reach.

## Starting a new project

1. In the app: **New project**, give it a short name (letters, digits, `.`, `_`, `-`).
2. Fill in **Details** (display name and description) so people recognise it.
3. Write the Home page and the suggested pages above.
4. Ask the person who runs the server to host it ([Hosting a project](hosting.md)).
