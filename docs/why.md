# Why ConfigMagic, built on Fossil

ConfigMagic is a shareable notebook for your projects: what is deployed, how it is set up, who does what, and where each secret is kept, never the secret itself. Everything is ultimately in one file you own and master. It is built on [Fossil-SCM](https://fossil-scm.org), the free and open-source version control and project system made by the authors of SQLite. This page says why that is a foundation to rely on.

## A notebook you keep for the people you work for

*"Why would I need to use it?"* The truth is, nobody needs to. But when someone else does the documenting for you (a provider, a consultant, the person who looks after your computers), having it costs you nothing. It is there if you want it, and if you don't, it is as if it did not exist.

**What they find in it:**

- how their systems, computers, services and servers are set up;
- what accounts they have, and where to find how to reach them, change them and get their credentials (**the credentials themselves are never written there**);
- how to use things;
- the scripts that build and deploy (continuous integration and deployment), with their versions, in the same project.

**How they get it, without it being imposed on them:**

- **Nothing to adopt.** They can read it on the Hub, in a browser, when they need it.
- **Their own copy.** They can also have the whole project on their computer, kept up to date by synchronization, automatically if they wish.
- **Theirs to keep.** If you stop working together, their copy still opens with Fossil alone, with its history. It also means that what you share cannot be taken back: write in it what they may keep.

## Fossil alone is enough

**A ConfigMagic project is an ordinary Fossil repository, 100% compatible.** There is no ConfigMagic format and no conversion. ConfigMagic might one day disappear; you would keep access to everything with two things:

- **one program**, `fossil`, a single executable file from [fossil-scm.org](https://fossil-scm.org);
- **one file**, your project's `.fossil`.

```bash
fossil ui /path/to/my_project.fossil
```

That opens your files and their history, your wiki, tickets and forum in your browser, on your own computer, with no server and no account with anyone ([Fossil without ConfigMagic](without-configmagic.md)).

**Keep them for decades.** Put a copy of the Fossil program beside your project files in your archives. Fossil is free software, so no company can withdraw it or start charging for the copy you hold, and SQLite, which stores the data, is planned to be supported until at least 2050.

## What you get

- **Industrial.** Fossil is what [SQLite](https://sqlite.org) is developed with, and it keeps everything in SQLite, a database that runs in phones, browsers and aircraft.
- **Practical.** Files with their versions, tags and branches, and also tickets, wiki, forum, chat and downloads. Git copies only the source; Fossil keeps the tickets, wiki and forum with it, and synchronizes them together.
- **Everywhere.** A project is one `.fossil` file. It lives on a server, to reach it from anywhere in a browser, **and** on your own computer, to have and to keep. The two stay in step with Fossil's own synchronization.
- **Free.** Free and open-source software, with no paid version.

## Distributed and ubiquitous

There is no single place your project must be. Every copy is a whole project, with its history, not a window onto a server.

| Where | What it holds | Without a network |
|---|---|---|
| The server (a Hub, or plain Fossil) | the whole project, the meeting point and the sign-in | |
| Your computers | the whole project and a working folder | read, edit, commit, look back |
| Your phone or any browser | nothing to install or keep: it reads and writes on the server | needs the network |

- **Work anywhere, send later.** Offline, you save your changes on your computer; the next synchronization sends them and brings in the others'. It can be by hand, at each commit, or at an interval.
- **No change is silently lost.** If two people changed the same thing apart, both versions are kept, to be merged.
- **The server is not the only copy.** Each computer that holds a clone is also a backup of what it has synchronized, and can feed a new server if one is lost.
- **Your choice of place.** Our Hub, your own, or no server at all: the same file works in each case.

Some things do not travel with the history: **chat** stays on the server, **downloads** (Fossil's unversioned files) are copied only when asked for and keep no history, and accounts and server settings belong to each server. So a clone does not replace a backup of the server.

## Why you can be reassured

**It rests on open formats and standards.**

| For | What is used |
|---|---|
| Storage | SQLite, in the public domain, with a documented file format that the US Library of Congress recommends for keeping data |
| History | Fossil's [documented file format](https://fossil-scm.org/home/doc/trunk/www/fileformat.wiki): each change is a record identified by a cryptographic hash |
| Pages | Plain text and Markdown |
| Access | HTTP and HTTPS in any browser |
| Sign-in | OpenID Connect, to use the single sign-on you already have |

**It is simple by decision.** One program, one file per project, one database underneath. No separate database server, wiki engine or ticket system to install, connect and keep compatible. Each of those choices removes something that could break.

**The base is solid.**

- *Technology:* SQLite's transactions protect the file against a crash or a power cut, and Fossil checks what it stores.
- *Organization:* Fossil is maintained together with SQLite, by a team whose own daily work depends on it.
- *Function:* the history is kept, so you can see who changed what, and go back.

The choice has limits too: see [Why Fossil](fossil.md#honest-trade-offs).

## What it is for

*Now where did I put that? What was that password again? Did I do that?* ConfigMagic tries to answer these questions we ask ourselves, our providers, our coworkers and more. It aims to:

1. document the architecture of deployed computer software and systems;
2. document where the passwords are and how to get to them, **without storing the passwords or credentials themselves**;
3. keep the configuration information of each project apart.

Put everything in one place, with one general approach shared by at least three people, and you have something really powerful. [An example](start/example.md).

## How it is put together

At the most basic level, Fossil alone gives you everything. ConfigMagic adds convenience around the same file:

1. **`configmagic`**, a command line that wraps Fossil ([guide](cli.md)).
2. **The ConfigMagic app**, for Linux and Windows; on macOS the same interface opens in your browser ([work with files](start/app.md)).
3. **ConfigMagic Hub** (`configmagic-hub`), a server for a folder of projects, with single sign-on, the list of your projects, administration, access requests and a console to edit files ([the sites](sites.md)).
4. **The Android app**, to read and write on the server from a phone ([on your phone](start/phone.md)).
5. **Extensions** for [VS Code](start/vscode.md), and for [Chrome and Firefox](start/browser.md) (first versions).

The app and the Hub each work without the other. Together, each keeps a full copy of the project.

![The user works on a change, kept in a Fossil project that others can read](img/diagram-overview.svg)

We run a Hub at [hub.configmagic.com](https://hub.configmagic.com/hub/), which the programs use unless you choose another. It is open-source software: [you can run your own](start/hosting.md).
