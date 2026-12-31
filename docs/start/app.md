# Work with files: the app

Use the app when you want the project's **files** on your computer: configuration, scripts, documents. You edit them with your usual tools, then share your changes.

![The loop: clone, edit, commit (secrets are refused), sync, repeat](../img/diagram-files.svg)

## 1. Install

Download from the [releases page](https://github.com/chris2fr/configmagic/releases).

| System | Download | Then |
|---|---|---|
| Windows | `ConfigMagic-windows-amd64-setup.exe` (installer), or `ConfigMagic-windows-amd64.zip` | Run the installer; or unzip and open `ConfigMagic.exe`. Windows may warn about an unknown publisher: *More info → Run anyway*. |
| Windows on Arm (Snapdragon PCs, Windows on a Mac with Parallels) | `ConfigMagic-windows-amd64-setup.exe` | Same steps. Windows 11 runs it by emulation; there is no native desktop build for Arm. The command line has one (`configmagic-windows-arm64.exe`) |
| macOS | `configmagic-darwin-arm64` (Apple silicon) or `configmagic-darwin-amd64` (Intel) | No Mac window app in the releases for now: run `configmagic gui`, the same interface in your browser ([how](../download.md#macos)). |
| Linux | `ConfigMagic-linux-amd64.tar.gz` | Unpack and run `./install.sh`. Configmagic appears in your menu. On Manjaro/Arch first run `sudo pacman -S webkit2gtk-4.1`. |

The apps are not code-signed yet, which is why the warnings appear. The download includes the Fossil program it needs on Linux, Windows and macOS (the command line too).

## The window

The window has **tabs**: **Welcome** and one for each project you open. A project’s tab keeps the view you were on. **⧉** moves the shown project to a window of its own (**Move Back to Main Window** brings it home), **Ctrl+W** closes a tab, and **View → Reopen Welcome Tab** brings Welcome back.

Under the tabs, the **toolbar** holds what you do here. On Welcome: **New project**, **Open folder**, **Clone**, **Import file**. On a project: **Sync** (when it has a server), **Commit** (when it has a working folder), **Chat**, **Fossil UI** and **Move Tab to New Window**. The menus are the same on Welcome and inside a project: **File**, **Edit**, **View**, **Admin** and **Help**, with related commands in submenus, with **Log in to Hub** (or **My account** and **Log out**) at the right. What does not apply where you are is greyed. **File → New… → From a folder…** makes a project of a folder’s own files. Language and theme are in **Settings**. On macOS the menu is the system’s, at the top of the screen.

**Welcome** lists places on its left side, which the **☰ Places** button folds away: **My projects**, **Local** (this computer), and **Hub**: every project of the Hub you can see, which **Public**, **Protected** and **Private** narrow (the last two once signed in). A box filters the list, and it can be ordered by name, by who may read, or with those on this computer first.

Every project carries a mark that says where it is. Its colour and letter are the project’s own; the sign beside it says who may read it.

| Mark | Where the project is |
|---|---|
| ![a folder](../img/mark-here.svg){ width="40" } | only on this computer |
| ![a cylinder](../img/mark-hub.svg){ width="40" } | only on the Hub |
| ![a folder standing in a cylinder](../img/mark-synchronised.svg){ width="40" } | on both, synchronised |

A project has a start screen too: its views (tickets, wiki, files, history and so on, [below](#what-local-and-remote-show)); the project’s name leads back to it. The **gear** at the top right opens the project’s settings, with the tabs **General**, **Users**, **Access requests**, **Sync** and **Local settings**. At the top, **Remote** is the project on the server and **Local** the copy on this computer. A project that is only on the server has **Clone** on its **Local** tab; one that has no server has **Link with Hub** on its **Remote** tab.

**Names.** A project’s name is its key everywhere: in the list, as the name of its `.fossil` file, on the server and on its access pages. It has only lowercase letters, digits, `_` `-` `.`, and begins with a letter or a digit; the fields let nothing else be typed. Its title, under **Fossil File → Details**, is free text.

## 2. Copy a project to your computer

If the project is behind the team's sign-in, **sign in once first**: the large **Log in to Hub** button on the start screen, and approve in the browser. One sign-in serves all of Configmagic's sites. For another server, open **Another server** there.

Your projects on the server are listed under **Public**, **Protected** and **Private** once you have signed in ([what the three mean](../admin/site.md#private-protected-or-public)). A project that is only on the server offers, on its **Local** tab, **Clone** and **Open existing .fossil file**, for a copy of it you already have; a file that turns out to be another project is added without a server address. To clone by address instead, type the project's name first: the address below is filled in for you (`https://configmagic.com/f/` followed by the name, for instance `https://configmagic.com/f/sviatlana`). Names become plain lower-case file names (letters, digits, `.` `_` `-`). To clone from another server, edit the address, or change the Hub in **Settings → Hub-Wide Settings → Hub domain name**. Then **Clone**; the project appears in the list.

If a project’s folder or repository file disappears from your computer, open the project and go to its **Remote** tab. **Restore from the file** opens the folder again from the repository file when that is still there (with what you had not sent yet); else **Clone from server** fetches the project again.

To start a project that does not exist on the server yet, press **New** on the **Local** tab and tick **Also ask to create on Hub** (or use *Sites → Create a project on the server*). It opens the server's creation page in your browser; once it is created, come back and clone it by name.

**Managing the list.** *Admin → Hub → Manage projects…* shows every project the app knows (the list is kept in `~/.configmagic/groups.json`). You can rename a project, point it at another folder (after moving the folder by hand, for example) or forget it. Forgetting only removes it from the list; the folder and the repository stay on disk. A project whose folder has gone is flagged.

On the **Remote** tab of a project that has no server yet, press **Link with Hub**. It looks on the Hub for the same project (every copy of a repository carries the same signature): if it is there and you may use it, your copy is linked to it; if you may not, access is asked for; if it is not there, the request to create it opens.

**The other way round.** For a project you started on your machine, open it, then under **gear → Sync** press **Create it on the server…**, and once it exists press **Push**: everything is sent. The project must be new on the server: Fossil refuses to send a project to a server project that has a different identity. To work on a project that already exists there, clone it instead.

**Users** and **Access requests** manage the people of a project on a server; administrators also have **Open in configmagic.com/admin** beside the tabs. **General** holds the name, the description, the icon’s colour and logo, and the theme. **Sync** has how the project syncs by itself, its address on the server, and **Push** and **Pull**.

**The server address.** **Sync** asks only for the project’s name on the server: the rest is made from the Hub’s domain name (**Settings → Hub-Wide Settings**, configmagic.com unless you change it). Type a name and press **Set remote**.

If you already have a project on your computer, use the **Open Folder** tab for a folder, or **Import File** for a `.fossil` file.

## 3. Change files

**Local → Files** shows your working folder beside the project’s files:

- **Files** shows it, one folder at a time, saying what is changed, added or not part of the project. **Open folder** opens it in your file manager, to edit as usual.
- **Add** lists the files that are not part of the project yet. A commit leaves them out until you add them.
- **Commit** lists what you changed; **Show diff** shows exactly what.
- **Branches & tags** switches, creates and merges branches, puts a tag on the last commit, and goes to an earlier version.

**Fossil File** is the repository file behind the folder: **Fossil UI**, **Save as** (a copy), **Move**, **Use another file** (another copy of the same project, such as a backup), and its title, description, default user and ignored files.

## 4. Save a version (Commit)

On **Commit**, type a short message saying **why** ("add backup server to inventory") and press **Commit**.

Configmagic checks for passwords and keys first. If it stops you, it names the file: replace the secret with a note of *where it is kept*, then commit again.

## 5. Share (Sync)

On **Remote**, from v0.4.5, what you look at refreshes itself when it changes on the server, and chat messages arrive as they are sent; nothing is redrawn while you write.

Press the **Sync** icon, at the top right, to send your versions to the server and receive other people’s, from any tab; it shows when the project has a server. Rest the pointer on it to read how the project syncs by itself; change that in the gear’s window. Pressing it also asks whether to change the auto-sync settings. Under **gear → Sync**, **Push** only sends and **Pull** only receives. Without a server address, **Local** has **Configure remote**. With **Auto-sync** set to **Sync on each commit**, this happens at every commit; **Sync both ways** also fetches at the interval you choose, while Configmagic is open.

If it says your copy is behind, press **Back to latest**, check the result, commit if needed, and sync again.

**Auto-sync** is set per project, under **gear → Sync** or when cloning; it needs a working copy, its repository file and a server, and the window says which is missing. If it does not work, **Check auto-sync** there tries each thing it needs and says which one fails. If your server asks for a Fossil password of its own, enter it under **gear → Sync**, in **This project needs its own password**.

A new copy synchronizes both ways every 15 minutes by default.

## 6. Look around, undo, go back

- **History**, on **Local** or **Remote**, lists the latest check-ins, tickets, wiki pages and forum posts.
- **Go to version** (under **Local → Files**, in the working folder’s **Branches & tags**) returns to an earlier one; **Back to latest** returns.
- A branch lets you try something separately. **Merge** brings it back; the result is left unsaved so you can check it, and **Undo last merge** abandons it.
- **Fossil UI** (at the top of **Local**) opens the full Fossil web interface for your copy.

## Settings and menus

**Configmagic Settings** (or **Edit → Settings**, Ctrl+,) sets the language, theme, the folder where new projects are copied, your file manager, and which Fossil to use. **Open in browser** shows the same interface in a browser tab. **Ctrl+W** (Cmd+W) closes the window. The app says when a newer release is out; this can be turned off.

## Take a project off this computer

In **General**, under **This computer**: **Remove from the list** forgets it and leaves its files; **Delete the local copy** deletes its files and repository file. It first says what would be lost (work not committed, work never sent to the server) and asks again. Files that are not part of the project stay. Nothing on the server is touched.

The **↻** button beside the project lists reads them again. The bar at the bottom says what the button under the pointer does.

## Language

The interface is in English, French, Russian and, from version 0.3.0 on the desktop, Arabic, laid out right to left (EN | FR | RU | AR on the start screen).

## Scenarios

**First day.** Install, sign in once if the project needs it, **Clone** the project, **Open folder**, look around. You have changed nothing yet and nothing can go wrong.

**Every day.** Edit files with your usual tools, then in the app: **Pending changes** shows what you changed, **Commit** with a message saying *why*, **Sync**. Three clicks, and a colleague has your change.

**I am offline.** Everything except **Sync** works: edit, commit, look at the history. Commits are saved on your computer; the next **Sync** sends them all. With **Auto-sync** on, it happens by itself whenever you are online.

**Commit was refused.** The file looks like it contains a password or key. Replace it with a note of where it is kept, commit again. If the secret was real, treat it as exposed and change it ([why](admin.md#if-a-secret-was-committed-by-mistake)).

**Sync says I am behind.** Someone else saved a change first. **Back to latest**, check the result, commit if needed, and sync again. Nothing of yours is lost.

**I want to try something risky.** Make a **branch** ("try-new-layout"), work there; if it is good, **Merge** it (the result is left unsaved so you can check it), if not, **Undo last merge** or just switch back.

**I need an older version.** **History** shows the latest changes. Under **Local → Files**, in the working folder’s **Branches & tags**, **Go to version** returns to one; **Back to latest** returns.

**The project's look.** The Configmagic skin is applied from two places (preview first, restore any time): **gear → Local settings → Skin** changes the repository file on your computer only, and **gear → General → Skin**, for administrators, changes the project on the server for everyone. See [Skins](../admin/skins.md).

**Managing people.** If your administrator has set it up, **gear → Users** lists who has an account, creates one, changes rights, gives a new password or deletes it, from the app itself. The administration site is `https://configmagic.com/admin`, or `/admin` on the Hub named in **Settings** ([Administration site](../admin/site.md#from-the-desktop-app-and-the-browser-gui)). **gear → Project Admin → Access requests** lists who is waiting to get in, to accept or refuse. **Open in configmagic.com/admin** shows the project on that site.

**"Access denied" when I clone or sync.** The server answered, but not for you. The app shows who it saw (your e-mail and Fossil account, from your sign-in), what was refused (read, copy, send changes) and a ready-made request. **Copy the request** and send it to the person who runs that server; they add you in the [administration site](../admin/site.md). If instead it says the sign-in was not accepted, use **My account** again, and check your Fossil password if you keep one.

## The project’s gear

In an open project, the gear offers its **settings**, **Users** and **Access requests** to those who administer it, and, on the Hub’s own `/p/` page, **Open in the Configmagic app**. The project’s own web pages (skin 30) have the same gear between the language and your account, with **Hub Admin** for Hub Admins.

## Print, share, invite

In an open project, the printer icon (or Ctrl+P, ⌘P on a Mac) opens your system’s print window (which can also save as PDF); what you are reading prints in black on white, without the controls. The share icon sends the server’s address of that view by e-mail, copies it, or hands it to another app: it opens only for those who may read the project.

Those who administer the project also find **Invite…** there. Type names or e-mail addresses; a name alone gets the domain of your own address. Each person gets an account as **Reader** or **Developer** (an account that exists keeps its role), then your mail program opens with the message to send.

## Updates

The app looks for a newer release once a day (this can be switched off in **Settings**) and shows **New version available**. Press it, or **Settings → Check for updates now**: the release is downloaded from GitHub, checked against its list of checksums, and installed. On Windows the installer opens; on Linux the program is replaced and restarts. Where that is not possible (a portable Windows copy, an install for all users on Linux, macOS), you get the download page or the command to run. The Android app does the same, through Android’s installer.

## In the browser

`https://configmagic.com/p/` (from v0.4.6) is the same interface for your projects on the Hub, with nothing to install: the **Remote** side and **Chat**. What needs a copy on your computer is not there.

## What Local and Remote show

Switching between **Local** and **Remote** keeps the view you are on (from v0.4.6); **Chat** is a tab of its own at the far right, there when the project has a server; leaving it brings back the view you were on.

**Local** and **Remote** show the project’s history, files, branches, tags, tickets, wiki, forum and chat in the app itself, and lets you write tickets, wiki pages, forum posts and chat messages. The tab says where:

The wiki lists its pages newest first; choose **By name** to have them in alphabetical order. **Chat** is its own tab, for the server’s chat.

While Configmagic is open, it asks each project’s server once a minute for new chat messages, and says so with a message, a 💬 count beside the project and a mark on **Chat**. It does not notify you once the app is closed.

- **Remote** (the default when the project has a server): the server, with your sign-in and your rights there. The server must run `configmagic-server` v0.3.0 for the chat, v0.2.2 or later for the rest.
- **Local**: the copy on this computer, as of the last sync. It is your file, so everything is allowed; what you write is recorded under the project’s default user and goes to the server with the next sync (at once if auto-sync is on). The server may refuse what your rights there do not allow. There is no chat: Fossil does not synchronise it.

Editing files is done in the working folder, beside **Local → Files**. Attachments and ticket reports are in Fossil’s own pages.
