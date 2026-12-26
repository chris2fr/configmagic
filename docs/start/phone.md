# On your phone

## The ConfigMagic app for Android and iOS

There is a small ConfigMagic app for phones. It does not run Fossil on the phone, which phones do not allow; it is a shell around the pages your server serves. You add the address your administrator gave you (`https://…`, plain web addresses only), sign in as usual, and use the wiki, tickets and administration site below. The app remembers your servers and your sign-in, and opens the last server you used. Menu: **Servers** (**Home** on Android, from v0.2.1) goes back to the list, **Reload**, or pulling the page down from the top, refreshes it. Downloads open in the phone's browser, and only `https` pages are ever loaded.

**The Android app** (from v0.2.2) reads your projects on the server: nothing is copied to the phone, and only the sign-in is a web page. Sign in, choose a project, and everything in it is shown on Android screens: history, files, branches, tags, tickets, wiki and forum, as far as your account on that project may read them. Pull down to ask the server again. In a project, the ☰ menu can open Fossil’s own interface in the phone’s browser; it also has **ConfigMagic admin** (for its administrators) and **access to protected projects**, and the arrow in a circle at its top closes the project. On the opening screen, the menu has the language switch (EN, FR, RU), your projects, new project (in the phone’s browser), settings, sign in or out, and the ConfigMagic sites. The server must run `configmagic-server` v0.2.2 or later. You can also write tickets: create one, comment, and change its title, status or type, as far as your Fossil rights on the project allow (text that looks like a password is refused). From v0.2.4 you can also create and edit wiki pages, in Markdown, and open a project’s file with the phone’s own viewer or save a copy of it (up to 50 MB). If someone else changed a page while you were editing it, yours is not saved over theirs. From v0.2.6 the end of a wiki page has **Rename or move** and **Delete the page**. A folder is the beginning of a name (`Servers/web1`), so moving is renaming; the links in the project's other wiki pages are corrected after you have seen which (links in tickets, the forum and files are not). A deleted page leaves the wiki and its history stays in the project: its text can be taken back from Fossil's own pages. Renaming needs the right to create wiki pages. The page a project opens on cannot be renamed or deleted, and a page with attached files cannot be renamed. From v0.3.4, **Downloads** lists the project’s downloads (Fossil’s unversioned files, such as installers): open one or save a copy, and, with the right to, add a file (20 MB at most) or delete one. Editing files, commits and sync stay on a computer.

The opening screen follows the desktop’s: **Log in to Hub** until you have, the Hub in use (tap to change it), and the projects in **Public**, **Protected** and **Private** cards, with recent ones above. The person and the gear at the top right are your account and the settings. In an open project, the gear holds its administration and, from v0.4.4, **Fossil UI** opens Fossil’s own pages in the phone’s browser.

- **Android:** download `ConfigMagic-android.apk` from the [releases page](https://github.com/chris2fr/configmagic/releases) and open it (Android asks you to allow installing from that source). It is not from the Play Store. From version 0.3.0 the app **updates itself**: when a new version is out, its home screen offers **Install it**, and **Settings → Check for updates** asks at any time. The app downloads it from GitHub, checks it against the release’s checksums, and Android asks you before installing. **Coming from 0.2.10 or earlier:** uninstall the old app once, then install the new one, and sign in again.
- **iOS:** `ConfigMagic-ios-unsigned.ipa` is built only on request and is unsigned, so it cannot be installed as it is: re-sign it with your own Apple ID (for example with AltStore or Sideloadly) or build it from `mobile/ios` in Xcode. See `mobile/README.md` in the source.

The Android app has been installed and used on real phones ([how to install it](../download.md#android)); the iOS app has not been run on a real phone. Without the app, what works on a phone is the web:

## Read and edit wiki and tickets

Open your project's address (for example `https://hub.configmagic.com/f/sviatlana`) in the phone's browser and sign in. Fossil's own pages work on a small screen: timeline, wiki, tickets, files. Add the page to your home screen from the browser menu for one-tap access.

## Administering a server

The administration site (see [Technical administration](../admin/index.md)) is built for phones: large buttons, one column, English and French, and light or dark following the phone. Open its address, sign in, pick a project, then add people or reset a password.

To install it like an app: in Chrome (Android) choose *Add to Home screen* or *Install app*; in Safari (iOS) choose *Share → Add to Home Screen*. It still needs the network and your sign-in.

## What does not work on a phone

- Working folders and syncing files: use a computer for that.
- Passwords shown once (new accounts, resets) are displayed on the page only; copy or pass them on straight away.

The phone apps work with hosted sites only (view and edit wiki and tickets, administer), not with local folders.

## Scenarios

**On the train, someone asks "what is the address of the backup server?"** Open the app (or the project's address in the browser), search the wiki, read. Nothing to download.

**A new colleague needs access, and you are away from your desk.** Open the administration site, pick the project, add their e-mail; reset a password if they are locked out. The password is shown once on the page: pass it on straight away.

**You spot a mistake in a page.** Edit it from the phone like on a computer: short text, a comment saying why, Save.

**You need the files.** The phone is for reading, writing wiki pages and tickets, and administration. Files and syncing are done on a computer.

## The wiki on Android

Wiki pages are listed newest first, with the date of the last change; **Sort by name** puts them in alphabetical order. The server must be version 0.3.0 or later, else they are listed by name.

## The forum on Android

In the Android app, open a project, then **Forum**: read the threads, start one with **New thread**, or answer under a thread. The post is made under your name through your server, and Fossil's own rights and moderation apply.

You see the buttons only with the forum rights: `2` (read), `3` (post), `4` (post without moderation). Developers get them from the project’s `developer` account (see [the administration site](../admin/site.md)). Without `4`, a post waits for a moderator. Under a post you may then **Edit** or **Delete** your own (an administrator, any), and a **Moderator** gets **Approve** and **Reject** on what waits.

## Chat on Android

With version 0.3.0 on the phone and the server, a project’s menu has **Chat** for those whose account has Fossil’s chat right (`C`; administrators have it). The messages are refreshed every few seconds while the screen is open. There are no notifications, and attachments show only their name.
