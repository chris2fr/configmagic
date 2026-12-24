# Download and installation

<p class="cm-get-note">Linux, in one line: <code>wget -qO- https://www.configmagic.com/install.sh | sh</code> <button type="button" class="cm-copy"></button> (<a href="#linux">details</a>).</p>

<div class="cm-get" markdown="0">
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-windows-amd64-setup.exe"><strong>⬇ Windows installer</strong><span>ConfigMagic-windows-amd64-setup.exe (from v0.2.0)</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-linux-amd64.tar.gz"><strong>⬇ Linux installer</strong><span>ConfigMagic-linux-amd64.tar.gz: unpack, then run ./install.sh</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-android.apk"><strong>⬇ Android app</strong><span>ConfigMagic-android.apk: wiki, tickets, forum, chat, files to read and administration; it updates itself</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix"><strong>⬇ VS Code extension</strong><span>ConfigMagic-vscode.vsix: your project’s changes, commit and sync inside VS Code</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-chrome.zip"><strong>⬇ Chrome extension</strong><span>ConfigMagic-chrome.zip (from v0.3.3): from a project page to its tickets, wiki, files, or into the app</span></a>
<a class="cm-dl" href="https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-firefox.zip"><strong>⬇ Firefox extension</strong><span>ConfigMagic-firefox.zip (from v0.3.3): the same, for Firefox</span></a>
</div>
<p class="cm-get-note">Chrome and Firefox: <a href="../start/browser/">how to install the extension</a>.</p>
<p class="cm-get-note">VS Code: <a href="../start/vscode/">how to install the extension</a>.</p>
<p class="cm-get-note">Android: installed by hand, from outside the Play Store (<a href="../start/phone/">how to install it</a>).</p>
<p class="cm-get-note">Already installed? <a href="configmagic://hub.configmagic.com">Connect the app to hub.configmagic.com</a>.</p>

Everything is on the [releases page](https://github.com/chris2fr/configmagic/releases): pick the newest release and download the file for your system. **There is nothing else to install**: the downloads include [Fossil](https://fossil-scm.org) (see [Why Fossil](fossil.md#installing-fossil) for the few cases where you install it yourself).

| You want | Download |
|---|---|
| The desktop app on Linux | `ConfigMagic-linux-amd64.tar.gz` (contains the app, the `configmagic` command and an installer) |
| The desktop app on Windows | `ConfigMagic-windows-amd64-setup.exe` (installer), or `ConfigMagic-windows-amd64.zip` (or `-arm64` for both) |
| The app on macOS | Use the command line program below, then run `configmagic gui` (it has the same interface); an app zip is published when the macOS build is made |
| The command line, anywhere | `configmagic-<system>-<amd64 or arm64>` (`.exe` on Windows), saved as `configmagic` on your `PATH` |
| The app on your phone | `ConfigMagic-android.apk` (Android, installed by hand; see [On your phone](start/phone.md)) |
| ConfigMagic in Visual Studio Code | [`ConfigMagic-vscode.vsix`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-vscode.vsix) (in VS Code: Extensions, **⋯**, **Install from VSIX…**; needs the `configmagic` command line) |
| ConfigMagic in your browser | [`ConfigMagic-chrome.zip`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-chrome.zip) or [`ConfigMagic-firefox.zip`](https://github.com/chris2fr/configmagic/releases/latest/download/ConfigMagic-firefox.zip) (from v0.3.3; see [In your browser](start/browser.md)) |
| A server | `configmagic-server-<system>-<arch>` (see [configmagic-server](admin/server.md)) |
| To check a download | `SHA256SUMS.txt` |

The builds are not code-signed ([what that means for each download](#signatures)): macOS refuses them the first time; Windows shows a SmartScreen warning, and [Smart App Control](#smart-app-control) blocks them.

## Installing the unsigned apps { #signatures }

A digital signature tells your computer who made a program. ConfigMagic’s downloads are not all signed yet, so your system warns you or refuses. **Download only from the [releases page](https://github.com/chris2fr/configmagic/releases)**, [check the file](#check-your-download), then:

### Windows installer or zip

1. If the browser holds the download back, open its downloads list, then **…** → **Keep** (in Edge, then **Show more** → **Keep anyway**).
2. Run `ConfigMagic-windows-amd64-setup.exe`.
3. On **Windows protected your PC**, choose **More info**, then **Run anyway**.
4. For the zip: before unzipping, right-click it → **Properties** → tick **Unblock** → **OK**.

No **Run anyway** button means [Smart App Control](#smart-app-control) is on.

### macOS

1. Open the program once; macOS refuses.
2. Open **System Settings → Privacy & Security**, scroll down, and choose **Open Anyway** (macOS 14 and earlier: right-click the program → **Open**).

For the command line, this does the same: `xattr -d com.apple.quarantine ~/.local/bin/configmagic`.

### Android

1. Open `ConfigMagic-android.apk` on the phone.
2. Allow your browser or file manager to **install unknown apps** when Android asks, then go back and install.
3. If Play Protect warns, choose **More details** → **Install anyway**.

The app is signed with ConfigMagic’s own key, not the Play Store’s ([On your phone](start/phone.md)).

### Linux

Nothing to allow: use the line at the top of this page, which checks the download for you.

### Browser and VS Code extensions

- **Chrome, Edge, Chromium:** unzip, then `chrome://extensions` → **Developer mode** → **Load unpacked**.
- **Firefox:** `about:debugging#/runtime/this-firefox` → **Load Temporary Add-on…**; it is removed when Firefox closes, unless the release has a Mozilla-signed `.xpi`.
- **VS Code:** Extensions → **⋯** → **Install from VSIX…**.

Details: [In your browser](start/browser.md), [VS Code](start/vscode.md).

`SHA256SUMS.txt` shows that a file arrived as it was published. It does not say who made it, which is what a signature adds.

## Linux

**In one line.** With `wget` (there on Ubuntu and Debian), or with `curl`:

```bash
wget -qO- https://www.configmagic.com/install.sh | sh
```

```bash
curl -fsSL https://www.configmagic.com/install.sh | sh
```

It downloads the latest release, checks it against `SHA256SUMS.txt`, then asks whether to install **just for you** (under `~/.local`, no password) or **for all users** of the computer (under `/usr/local`, with your administrator password). On arm64 it installs the command line program only. To answer beforehand, end the line with `| sh -s -- --me` or `| sh -s -- --all-users` instead of `| sh`. To read it before running it:

```bash
wget https://www.configmagic.com/install.sh
less install.sh
sh install.sh
```

**The desktop app, with a menu entry and an icon.** The script is `install.sh`, and it is inside the archive `ConfigMagic-linux-amd64.tar.gz` of the [release](https://github.com/chris2fr/configmagic/releases), not a separate download:

```bash
mkdir -p ~/ConfigMagic-install && tar -xzf ConfigMagic-linux-amd64.tar.gz -C ~/ConfigMagic-install
cd ~/ConfigMagic-install && ./install.sh
```

It puts the program (`~/.local/bin/ConfigMagic`, capital letters, which is the name Wayland knows the window by), the `configmagic` command (`~/.local/bin/configmagic`, lower case), the cat icon (SVG and PNG), and the menu entry under `~/.local`, refreshes the icon cache, and opens `configmagic://` links in the app. The script asks whether to install just for you or for all users (`./install.sh --me` or `./install.sh --all-users` to say it beforehand; for all users the files go under `/usr/local`). Look for ConfigMagic in your application menu; if an old icon still shows after an upgrade, sign out and in again. On Manjaro/Arch install `webkit2gtk-4.1` first (`sudo pacman -S webkit2gtk-4.1`). **KDE Plasma or GNOME on Wayland showing a generic icon?** The window icon comes from the menu entry that matches the application id the program announces. The script installs the entry as `ConfigMagic.desktop`, named after that id, removes the older lowercase one, and rebuilds KDE's menu cache. If it still shows a generic icon, run the installer again, start ConfigMagic, and open KDE's *KWin Debug Console* (`qdbus6 org.kde.KWin /KWin org.kde.KWin.showDebugConsole`): under *Windows*, click the ConfigMagic window and tell us the `Desktop file name` it shows. To remove it, run the `rm` command the script prints at the end.

**The command line only.** Download `configmagic-linux-amd64` (or `-arm64`) and put it on your `PATH` under the name `configmagic`:

```bash
install -Dm755 configmagic-linux-amd64 ~/.local/bin/configmagic
configmagic version
```

If `configmagic version` says the command is not found, check that `~/.local/bin` is on your `PATH` and that the file name is spelled exactly `configmagic`. The server program, `configmagic-server-linux-amd64`, is for servers, not for your own computer (see [configmagic-server](admin/server.md)).

The Linux app needs WebKitGTK 4.1 (Ubuntu 24.04 or later, Fedora, Arch). To build it yourself, see [Building and releasing](build.md).

## Windows

**Installer** (from v0.2.0): run `ConfigMagic-windows-amd64-setup.exe`. It installs for your account only (no administrator rights), adds ConfigMagic to the Start menu (and the desktop if you keep that box ticked), opens `configmagic://` links in the app, and can be removed from *Settings → Apps*; your projects and settings stay. It also installs the command line program and, if you keep that box ticked, adds it to your `PATH`: open a new terminal and type `configmagic`.

**Without installing:** unzip `ConfigMagic-windows-amd64.zip` and run `ConfigMagic.exe`.

**The Windows warning.** The builds are not code-signed, so SmartScreen may say *Windows protected your PC* the first time. Choose **More info**, then **Run anyway**, after checking the download against `SHA256SUMS.txt`. **arm64:** the Windows arm64 builds are made automatically but have never been run on an arm64 machine; please tell us how they go.

### Smart App Control

If Windows 11 says **Smart App Control blocked an app that may be unsafe**, there is no *Run anyway*: it refuses every unsigned program. Signing is being set up. Meanwhile the zip, `winget` (ConfigMagic is not published there) and building from the sources do **not** help, since the program is just as unsigned. What you can do:

- **Use ConfigMagic in Linux on the same computer** ([WSL](https://learn.microsoft.com/windows/wsl/install)): in the Linux terminal, install with the line under [Linux](#linux), then run `configmagic gui` and open the address it prints in your Windows browser. We have not tried this on a computer with Smart App Control on.
- **Use your phone** ([Android app](start/phone.md)) or the project's pages on the server, in any browser.
- **Turn Smart App Control off** (*Windows Security → App & browser control → Smart App Control*). This lowers your computer's protection for every program, and on some versions of Windows it cannot be turned back on without reinstalling: we do not recommend it.

For the command line alone, download `configmagic-windows-amd64.exe`, rename it `configmagic.exe` and put it in a folder on your `PATH`.

## macOS

Download `configmagic-darwin-arm64` (Apple silicon) or `configmagic-darwin-amd64` (Intel), then:

```bash
chmod +x configmagic-darwin-arm64
mkdir -p ~/.local/bin && mv configmagic-darwin-arm64 ~/.local/bin/configmagic
configmagic gui
```

The first time, macOS may refuse an unsigned program: allow it as described [above](#signatures), or run `xattr -d com.apple.quarantine ~/.local/bin/configmagic`.

## Check your download

Download `SHA256SUMS.txt` next to the file and run, in the same folder:

```bash
sha256sum -c --ignore-missing SHA256SUMS.txt
```

(on macOS: `shasum -a 256 -c SHA256SUMS.txt`, ignoring the lines for files you did not download).

## Updating

Download the newer release and install it the same way; your projects stay where they are (see [Where things are stored](cli.md#where-things-are-stored)). `configmagic version` tells you what you run.

**Being told.** The app says when a newer release is out (it asks GitHub at most once a day and sends nothing about you; turn it off in *Settings*).

## What next

[Start here](start/index.md) has a short guide for each kind of user, and the [CLI guide](cli.md) lists every command.
