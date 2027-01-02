# What each part can do

Configmagic has four main ways to reach a project, and a [VS Code extension](start/vscode.md) for people who work in that editor. They share the same projects and the same history, but each is good at different things.

![Four ways in: native Fossil, the desktop app, the administration site and the phone app all reach the same project](img/diagram-ways.svg)

| Part | What it is | Where it runs |
|---|---|---|
| **Native Fossil** | Fossil's own web pages (and the `fossil` program) on the server, or on your computer through `configmagic ui` | In a browser |
| **Desktop** | The Configmagic desktop app, and `configmagic gui`, which is the same window in your browser | On your computer |
| **Admin** | The administration site (`configmagic serve-admin`, or `configmagic-server`: see [the server program](admin/server.md)) | In a browser, built for phones too |
| **Mobile app** | The Android app, with its own screens. The iPhone app is not ready | On your phone |

In the table, **Yes** means it does it, **Partly** is explained in the note, and **No** means use another part. The [command line](cli.md) can do everything the Desktop column does, and more.

## New in v0.6.16

- Links to tickets, forum posts and wiki pages open inside the app.
- A chat opens on its newest message.
- Access keys are also taken as a bearer token.

## New in v0.6.15

- Password vaults (KeePass) read and written in Configmagic, on the desktop and Android.
- “me” can be encrypted on disk, on Linux, macOS and Windows.
- The Hub can listen on a Unix socket.
- “Code” and “Downloads”, limits on large files, and each project’s size.

## New in v0.6.14

- A server’s address is enough to sign in: it says its login service and client name.
- Lists can be ordered, and tickets filtered.
- **File → Export…**: a project as a .fossil file, or to a server.
- The sync message shows how the sync goes and closes itself.

## New in v0.6.13

- Unversioned files one by one: each file is compared with the server’s and sent or got on its own; nothing is exchanged by itself.
- Requests waiting for an answer show on the Hub’s front page and the app’s start screen.
- On the Hub’s front page, projects come first and a project’s whole card opens it; **Open in the app** replaces Local.
- Fossil UI opens already signed in, from the desktop app.
- The Hub’s own project, `hub`, is public.
- `configmagic deskapp` opens the desktop app.
- The app’s Places begin with **Home** and **Recent**.

## New in v0.6.12

- A warning on a project whose server runs another Fossil version; both versions are named in its Sync settings.
- A toolbar that follows the tab, new menus (File, Edit, View, Admin, Help), a project made from a folder’s own files, and new project marks: folder, cylinder, or a folder standing in a cylinder.
- Tabs in the desktop app and the webapp: Welcome and one per project, movable to a window of its own. Welcome lists places: My projects, Local, Hub (all its projects, filtered and ordered; public, protected, private).
- One program: `configmagic webapp`, `configmagic hub`, `configmagic deskapp`, `cmcli` for the command line; with no command it opens the desktop app where it is installed. A manual page (`man configmagic`).
- The Hub’s page starts with a dashboard: figures and the recent activity of your projects.
- An access key that may write can use the project’s chat.
- A **copy** button on every code listing of the Hub’s website.

## New in v0.6.11

- **My account** has a **Time zone** (Europe/Paris by default): the web, desktop and Android apps show times in it, and the Hub keeps it for your other devices. Fossil’s own pages still show UTC.
- The released programs run the Fossil 2.28 they carry and no other.
- A commit goes through when Fossil’s own auto-sync is refused but you are signed in.

## New in v0.6.10

- The web administration is also in Arabic.
- In the app, a **Sign in** button replaces the error on the Users and Access requests tabs; a project with no server has no such tabs.
- In the Android app, each project has its own icon colour, with its letter or logo.
- In the Android app, the sign of who may read each project stands at the right edge.

## New in v0.6.9

- A ticket’s details fold, and from three remarks on, **Fold all** and **Unfold all** sit above them; a folded remark shows its first line. In the apps, forum posts fold the same way.
- A Markdown export gives the link to its original ([Exports](exports.md)).
- Each project has its own icon colour, and may have a logo: the project’s **gear → General** in the app, for a file on this computer as for a Hub project, or **Project Admin → General** on the Hub. They are kept in the project (the wiki page `configmagic.json` and an unversioned file).
- An AI assistant can read a project through [MCP](mcp.md).
- On the Hub’s front page, the **Local** tab gives the app for your system.

## Working with files and versions

| Feature | Native Fossil | Desktop | Admin | Mobile app |
|---|---|---|---|---|
| Browse the files, history, branches and tags | Yes | Yes: **Local** (your copy) and **Remote** (the server) | No | Yes; files can be opened or saved, not changed |
| See the working folder file by file, with what is changed or not yet added | No | Yes | No | No |
| Copy a project to your computer (clone), or open one you already have | No | Yes; the server's projects you do not have yet are listed | No | No |
| Bring back a project whose folder or file has gone | No | Yes | No | No |
| Edit the working files with your own tools | No | Yes (open the working folder) | No | No |
| Add new files to the project | With the `fossil` program | Yes, apart from commit | No | No |
| See pending changes and the exact differences | Yes, on the server | Yes, on your computer | No | No |
| Commit, with the check that refuses passwords and keys | Partly: the `fossil` program commits, but without Configmagic's check | Yes | No | No |
| Create a branch, switch, merge, undo the last merge; tag a version | Partly: with the `fossil` program | Yes | No | No |
| Go back to an earlier version, or return to the latest | Yes | Yes | No | No |
| Sync with the server (including servers behind single sign-on) | Partly: `fossil sync` works, but not behind the sign-in gate | Yes | No | No |
| Save a copy of the repository file, move it, or use another copy | With the `fossil` program | Yes | No | No |
| Start a new project | No | Yes | No | No |
| Start it with pages, files and ticket types (from v0.2.7) | No | Yes | No | No |
| "Add…" a server, a service or an access from a short form (from v0.2.7) | No | Yes | No | No |

## Wiki, tickets and discussion

| Feature | Native Fossil | Desktop | Admin | Mobile app |
|---|---|---|---|---|
| Read and edit the wiki, newest or by name | Partly: by name | Yes (v0.3.0), with the check that refuses passwords | No | Yes, with the same check |
| Rename or delete a wiki page | No | Yes (v0.3.0) | No | Yes (v0.2.6) |
| Create and follow tickets | Yes | Yes (v0.3.0), with the same check | No | Yes, with the same check |
| Forum: read, post, reply, edit, delete, approve | Yes | Yes (v0.3.0), as your rights allow | No | Yes (v0.2.9), as your rights allow |
| Chat | Yes | Yes (v0.3.0), on the server | No | Yes (v0.3.0) |
| Search | Yes | No: use **Open Local Fossil UI** | No | No |

## Appearance (skins)

| Feature | Native Fossil | Desktop | Admin | Mobile app |
|---|---|---|---|---|
| Choose among Fossil's own built-in skins | Yes | No | No | No |
| Apply the Configmagic skin (French, English, Arabic; accessible; phone layout) | Partly: a Fossil administrator can paste skin files by hand | Yes | Yes | No |
| See which skin and version a project has, and whether it is up to date | No | Yes | Yes | No |
| Update every outdated skin at once (from v0.2.6) | No | No | Yes | No |
| Preview the changes without writing anything | No | Yes | Yes | No |
| Restore the previous skin | No | Yes | Yes | No |
| Choose what `/` shows (home page) | Partly: a Fossil setting | Yes | Yes | No |
| Create the starter wiki pages | No | Yes | Yes | No |

## People and access

| Feature | Native Fossil | Desktop | Admin | Mobile app |
|---|---|---|---|---|
| List the accounts of a project | Yes (Fossil's *Admin → Users*, for its administrators) | Partly: needs the administration site's address and a login (see below) | Yes | Yes, through the administration site |
| Create an account, with a generated password shown once | Yes, with a password you choose | Partly (see below) | Yes | Yes |
| Change an account's rights | Yes | Partly (see below) | Yes | Yes |
| Give a new password | Yes | Partly (see below) | Yes | Yes |
| Delete an account | Yes | Partly (see below) | Yes | Yes |
| Keep the list of e-mail addresses allowed to sign in | No | No | Yes | Yes |
| Safety rules (the last administrator cannot be removed; only global administrators touch setup accounts) | No | Applied by the administration site | Yes | Applied by the administration site |
| Audit log of every change | No | The administration site logs it | Yes | The administration site logs it |

**Desktop and accounts:** **gear → Hub Admin → Accounts** and **→ Access requests** work through the administration site, because the accounts live on the server. It is `https://configmagic.com/admin` unless **Settings** names another; sign in once with the **My account** button (or `configmagic login`). It only works when the site’s sign-in gate accepts that login’s token; otherwise the app says so.

## Using it

| Feature | Native Fossil | Desktop | Admin | Mobile app |
|---|---|---|---|---|
| Needs an installation | No | Yes | No | Yes |
| Works with no network | No (only `configmagic ui` on your local copy) | Yes, apart from sync and accounts | No | No |
| Update itself | No | Says when a new version is out | No | Android: downloads and installs it (v0.3.0) |
| English, French and Russian; Arabic on the desktop (v0.3.0) | Partly: the Configmagic skin adds French and Arabic | Yes | Yes, without Arabic | Yes, without Arabic |
| Light and dark | Yes, with the Configmagic skin | Yes, follows the system or your choice | Yes | Yes, follows the system |
| Keyboard use and screen readers | Yes, with the Configmagic skin (checked with automated tools) | Yes (checked with automated tools and the window's accessibility tree) | Not checked yet | Not checked yet |
| Sign in with your team's single sign-on | Yes, in the browser | Yes, with the **My account** button (or the command line) | Yes, in the browser | Yes |

## What has not been proven

- The iPhone app has not been tried by anyone.
- The desktop app's project screens are tested in a browser, not yet in the desktop window on each system.
- The desktop app's **Accounts**, **Access requests** and remote **Skin** screens work against a stand-in gate in tests; they need the real gate to accept logins from the app or the command line.
- The programs for Windows on Arm have not run on real Arm hardware, and the macOS and Windows builds have not been tested by the author on those systems.
- Nobody has used a screen reader on any of them.

## Help

Each view has an animal, and each animal a short page: the ladybug on getting started, the cat on a project, the mouse on asking, the dog on administration. Press **F1**, use **?** in the top bar, or touch the animal. In English, French and Spanish; on the computer the page opens in a window of its own (from v0.6.5).

## Which one should I use?

- Read or write the wiki, tickets or forum: **Native Fossil** in a browser, the **Desktop** app's **Local** or **Remote** tab, or the **Mobile app**.
- Work on files: **Desktop** (or the command line).
- Give someone access, reset a password, change the look of a project: **Admin** (or the project's **Remote** tab in **Desktop**).
- On your phone: **Mobile app** or the browser; use a computer for files.
