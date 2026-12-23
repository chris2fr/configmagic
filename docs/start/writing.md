# What to write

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

Ready to copy: [pages to fill in](templates.md) for the home page, a server, access, a procedure, an incident, a supplier, someone arriving or leaving.

## Good habits

- Write for a colleague who has never seen it. Spell out abbreviations once.
- Date things that go out of date ("checked 2026-12").
- Commit often with a message that says **why**.
- If you change a system, change its page the same day.
- When someone leaves, check the *Access* page for what they could reach.

## Starting a new project

1. In the app: **New project**, give it a short name (lowercase letters, digits, `.`, `_`, `-`). From v0.2.7, **Start with** can fill it: servers and services, a client, or an association or small office. You get a home page, pages to complete where you see `…`, example files, and ticket types that fit. Everything is yours to change or delete.

From v0.2.7, **Add…** on the project's **CMDB** screen (**Base → Local → CMDB**, from v0.3.1) writes a new server, service or access from a short form. A server or a service becomes a file, to commit with the rest; an access becomes a line of the Access page.

2. Fill in **Details** (display name and description) so people recognise it.
3. Write the Home page and the suggested pages above.
4. Ask the person who runs the server to host it ([Hosting a project](hosting.md)).

## Scenarios

**I found a password in a file.** Do not leave it there and do not commit it. Change the password first (treat it as exposed), then replace it in the file with where the new one is kept: "vault: kv/prod/db, ask the platform team for access". ConfigMagic refuses commits that look like secrets, so you will be stopped before it is saved.

**Where does a runbook go?** In the wiki, one page per task ("renew the TLS certificate"), with the *why* before the *how*. Link it from the server's page so a person who lands on the server finds the runbook.

**Who owns this?** Every page that describes a system says who to ask and how to reach them. A page with no owner is the first thing to fix.

**I am starting a new project.** Make a page for what it is, where it runs, who owns it, and where its secrets are kept, before anything else. Everything after is easier to add to a project that is already described.

## Computers, subscriptions and the rest

For your own computers, a family's, or a small organisation's: start the project with **Computers and subscriptions**, or use any project.

1. **Base → Local → CMDB**, **Add…**: a computer, a piece of equipment, a subscription, a password manager or vault, a server, a service or an access. Each answer is one line of a small text file you can edit later.
2. The same **CMDB** screen lists them all, with the nearest renewal or end of warranty first. Dates that have passed are in red. Write dates as `2027-03-31`.
3. For a spreadsheet, in the project's folder: `configmagic inventory --csv > inventory.csv`.

**Passwords stay in your password manager.** Write only where each one is kept: the tool, the vault or folder, who has access, and what to do if access is lost. ConfigMagic refuses what it recognises as a password or key, not everything.

Nothing sends you a reminder: open the CMDB screen, or the list, once a month.

## Running IT: changes, incidents, releases

Start a project with **IT operations**. Its wiki says how each thing is handled, and **Add…** writes a record for each: a change, an incident, a problem, a release, a test campaign, an environment, a server or service, a part of the architecture. The **CMDB** screen lists them; choose one kind under **Show**.

- A record's **Planned for** date appears in the list until its **Status** begins with Done, Closed, Cancelled or Rejected.
- Use tickets for the day's work and the conversation; use a record for what you will want to read again.
- These are pages and files to fill in. ConfigMagic does not enforce approvals, send alerts or measure delays.

## Orders

A client approves a bundle, often with a price: that is an **order**. **Add…**, an order: the client, what is in it, the changes it includes (by their names), the amount, and when it was offered. When the client says yes, open **CMDB**, press the order's name, set **Status** to Approved and fill in **Approved by**, **Approved on** and **Proof of approval** (where the signed offer or e-mail is kept). Commit: the history then shows who noted it and when.

This records an approval, it does not collect one: the client signs or answers as they do today. There are no invoices, payments or totals; `configmagic inventory --csv` gives the amounts to a spreadsheet.

The full guide: [Configuration management (CMDB)](../cmdb/index.md).
