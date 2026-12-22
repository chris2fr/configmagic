# On your phone

## The ConfigMagic app for Android and iOS

There is a small ConfigMagic app for phones. It does not run Fossil on the phone, which phones do not allow; it is a shell around the pages your server serves. You add the address your administrator gave you (`https://…`, plain web addresses only), sign in as usual, and use the wiki, tickets and administration site below. The app remembers your servers and your sign-in, and opens the last server you used. Menu: **Servers** (**Home** on Android, from v0.2.1) goes back to the list, **Reload**, or pulling the page down from the top, refreshes it. Downloads open in the phone's browser, and only `https` pages are ever loaded.

**The Android app’s home screen** (from v0.2.1) does more. Sign in once and it lists **your projects** on the server, each with its wiki, tickets, forum, timeline, files, branches and search, its latest **history**, and **People and access** for its administrators. You can also ask for access or for a new project, choose EN, FR or RU, set the server, and be told of new versions. A `configmagic://` link shows the project it names. The menu has **Home**, **Reload**, **Open in browser**, **Share the address** and **Sign out**. Working folders, commits and sync stay on a computer.

- **Android:** download `ConfigMagic-android.apk` from the [releases page](https://github.com/chris2fr/configmagic/releases) and open it (Android asks you to allow installing from that source). It is signed with a debug key, not a Play Store key.
- **iOS:** `ConfigMagic-ios-unsigned.ipa` is built only on request and is unsigned, so it cannot be installed as it is: re-sign it with your own Apple ID (for example with AltStore or Sideloadly) or build it from `mobile/ios` in Xcode. See `mobile/README.md` in the source.

This is new and the author has checked the Android build but has not yet run either app on a real phone. Without the app, what works on a phone is the web:

## Read and edit wiki and tickets

Open your project's address (for example `https://sviatlana.configmagic.com/`) in the phone's browser and sign in. Fossil's own pages work on a small screen: timeline, wiki, tickets, files. Add the page to your home screen from the browser menu for one-tap access.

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
