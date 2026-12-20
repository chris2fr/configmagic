# CLI guide

`configmagic` is a single static Go binary (Linux, macOS, Windows; amd64 and arm64) that wraps Fossil. The release downloads include Fossil, so there is nothing else to install; only the Linux arm64 build and builds from source use the `fossil` on your `PATH` (see [What you need](index.md#what-you-need)). Download one from the [releases page](https://github.com/chris2fr/configmagic/releases), or build with `make build`.

## Graphical interface

```bash
configmagic gui
```

Opens a local web interface in your browser: list and create projects, see pending changes and diffs, commit (with the secret check), browse history, go back to an earlier version, and create, switch and merge branches. **Open folder** opens a project's working folder in your file manager; type another program (for example `thunar` or `nautilus --new-window`) in the field beside it to use that instead of the system default. It listens on `127.0.0.1` only, with a one-time token in the URL printed at startup.

## Desktop app

A native window (built with [Wails](https://wails.io)) with the same interface as `configmagic gui`, plus a native folder picker. Download `ConfigMagic-macos-universal.zip`, `ConfigMagic-windows-amd64.zip` or `ConfigMagic-linux-amd64.tar.gz` from the releases page. The builds are not code-signed: on macOS right-click the app and choose Open the first time, and Windows will show a SmartScreen warning.

### Installing on Linux

**The desktop app, with a menu entry and an icon.** The script is `install.sh`, and it is inside the archive `ConfigMagic-linux-amd64.tar.gz` of the [release](https://github.com/chris2fr/configmagic/releases), not a separate download:

```bash
mkdir -p ~/ConfigMagic-install && tar -xzf ConfigMagic-linux-amd64.tar.gz -C ~/ConfigMagic-install
cd ~/ConfigMagic-install && ./install.sh
```

It puts the program (`~/.local/bin/ConfigMagic`, capital letters), the cat icon (SVG and PNG), and the menu entry under `~/.local`, refreshes the icon cache, and opens `configmagic://` links in the app. For every user of the machine: `sudo PREFIX=/usr ./install.sh`. Look for ConfigMagic in your application menu; if an old icon still shows after an upgrade, sign out and in again. On Manjaro/Arch install `webkit2gtk-4.1` first (`sudo pacman -S webkit2gtk-4.1`). **KDE Plasma or GNOME on Wayland showing a generic icon?** The window icon comes from the menu entry that matches the application id the program announces. The script installs two entries (one hidden) so both the old (`ConfigMagic`) and the current (`configmagic`) ids match, and rebuilds KDE's menu cache. If it still shows a generic icon, run the installer again, start ConfigMagic, and open KDE's *KWin Debug Console* (`qdbus6 org.kde.KWin /KWin org.kde.KWin.showDebugConsole`): under *Windows*, click the ConfigMagic window and tell us the `Desktop file name` it shows. To remove it, run the `rm` command the script prints at the end.

**The command line only.** Download `configmagic-linux-amd64` (or `-arm64`) and put it on your `PATH` under the name `configmagic`:

```bash
install -Dm755 configmagic-linux-amd64 ~/.local/bin/configmagic
configmagic version
```

If `configmagic version` says the command is not found, check that `~/.local/bin` is on your `PATH` and that the file name is spelled exactly `configmagic`. The server program, `configmagic-server-linux-amd64`, is for servers, not for your own computer (see [configmagic-server](admin/server.md)).

**Open existing:** the *Open existing* box in the sidebar adds a folder that is already a Fossil checkout (for example one made with plain `fossil open`) as a project. Nothing is copied or changed.

The Linux app needs WebKitGTK 4.1 (Ubuntu 24.04 or later, Fedora, Arch). To build it yourself, see [Building and releasing](build.md).

## Where things are stored

| What | Where |
|---|---|
| The Fossil repository (history, branches, users) | `~/.configmagic/repos/<project>.fossil` |
| The working folder (the files you edit) | `~/ConfigMagic/<project>/` by default, or the folder you chose when creating or cloning |
| Which project lives in which folder, SSO logins, folder-opener choice | `~/.configmagic/` |

Set `CONFIGMAGIC_HOME` to move `~/.configmagic`. Back up both the `.fossil` file and your working folder: the history is in the former, uncommitted edits in the latter.

## Installing Fossil

**Only if** you use a Linux arm64 build, or build ConfigMagic from source, Fossil must be installed (the program tells you the command for your system if it is missing):

| System | Command |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` or `choco install fossil` |
| Other | [ready-made downloads](https://fossil-scm.org/home/uv/download.html) |

To use your own Fossil instead of the bundled one, set `CONFIGMAGIC_FOSSIL=/path/to/fossil` or choose it in Settings. A server that hosts projects runs Fossil as its web server and needs it installed there; see [Hosting a project](start/hosting.md).

## Quick start

```bash
configmagic init acme              # new project, checkout in ./acme
cd acme
cp /etc/nginx/nginx.conf .
configmagic commit -m "Import nginx config"
configmagic diff                   # after editing
configmagic log                    # history
configmagic rollback <version>     # check out an older version
configmagic update                 # back to the latest
configmagic ui                     # browse history, wiki and tickets
```

## Commands

| Command | Purpose |
|---|---|
| `gui [--no-open] [--port N]` | Open the graphical interface |
| `clone <url> [project] [dir]` | Clone a remote Fossil repository into a new project |
| `login`, `logout`, `sso` | Log in to hosts behind single sign-on, see [Single sign-on](sso.md) |
| `init <project> [dir]` | Create a repository and checkout for a project |
| `list` | List projects on this machine |
| `add`, `status`, `diff` | Track files, see changes |
| `commit -m <msg>` / `snapshot` | Add and remove files, scan for secrets, commit |
| `log` | Timeline of changes |
| `branch` / `branch new <name>` | List branches, or create one and switch to it |
| `switch <branch>` | Check out another branch (clean tree required) |
| `merge [--integrate] <branch>` | Merge a branch into the current one; the result is left uncommitted. `--integrate` closes the merged branch when you commit |
| `undo` | Undo the last merge, update or revert |
| `rollback <version>` / `update` / `revert` | Move through history, discard edits |
| `ui` | Fossil web interface |
| `remote [url]` | Show or set the remote server |
| `sync` | Push and pull with the remote server |
| `settings [name [value]]` | Show or change Fossil settings (the GUI edits `autosync` and the ignore/binary/clean globs) |
| `fossil <args>` | Raw Fossil access |

Set `CONFIGMAGIC_HOME` to change where repositories are stored (default `~/.configmagic`). Set `CONFIGMAGIC_ALLOW_SECRETS=1` to override the secret scan for a single commit.

## Branches and merging

```bash
configmagic branch new tuning      # create and switch
# edit, then
configmagic commit -m "more workers"
configmagic switch trunk
configmagic merge tuning           # staged, not committed
configmagic commit -m "merge tuning"
```

A merge with conflicts leaves conflict markers in the files. `commit` refuses to record them: fix the files and commit, or run `configmagic undo` to abandon the merge. Branch names may contain letters, digits, `.`, `_`, `/` and `-`.

## Tests

```bash
make test    # go test ./... (needs fossil installed)
make dist    # cross-compile all platforms into dist/
```

See [Building and releasing](build.md) for bundling Fossil and publishing a release.
