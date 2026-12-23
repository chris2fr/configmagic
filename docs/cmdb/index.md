# Configuration management (CMDB)

**Alpha.** A special feature, still being shaped: what it keeps and how may change.

A CMDB answers four questions: **what do we have, who looks after it, how do things connect, and what is coming?** ConfigMagic answers them for individuals, professionals and small organisations, with plain text files kept in a project, with their history.

You need version 0.2.8 or later.

## How it fits together

| What | Where it is kept |
|---|---|
| Each computer, server, subscription, change, incident… | one file each, in a folder for its kind |
| How and why: procedures, contacts, decisions, accesses | the wiki |
| The day’s work and the conversation | tickets |
| Discussion | the forum |

The **Inventory** is a list read from the files. There is no separate database: what the file says is the truth, and the history says who changed it and when.

## What it is not

- It does not discover machines: you, or your scripts, write the records.
- It sends no reminders: look at the Inventory.
- It does not enforce approvals or measure delays.
- It never holds passwords: only **where** they are kept.

## Where to go next

- [Set up a project](setup.md)
- [Inventory: add, list, change](inventory.md)
- [Changes, incidents, releases](operations.md)
- [Orders](orders.md)
- [Who can do what](people.md)
- [Every kind of record](records.md)
