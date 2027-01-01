# CLI guide

`configmagic` is a single static Go binary (Linux, macOS, Windows; amd64 and arm64) that wraps Fossil. The release downloads include Fossil, so there is nothing else to install; only the Linux arm64 build and builds from source use the `fossil` on your `PATH` (see [Installing Fossil](fossil.md#installing-fossil)). To download and install it, see [Download and installation](download.md); or build with `make build`.

## One program

| Command | What it does |
|---|---|
| `configmagic` | opens the desktop app where it is installed and there is a screen |
| `configmagic cli …` or `cmcli …` | the command line, never opens a window |
| `configmagic webapp` | the graphical interface in your browser (`gui` is the same) |
| `configmagic deskapp` | the desktop app |
| `configmagic hub` | the [server](admin/server.md) |
| `man configmagic` | the manual page (installed on Linux) |

## Graphical interface

Running `configmagic` with no arguments depends on how it was started. Double-clicked (on Windows, or from a Linux desktop), it opens this interface and stops once you close the page. Typed in a terminal, it prints the help; so does `configmagic help`. On macOS a double-click opens a Terminal, so it shows the help there: type `configmagic gui`, or use the Configmagic application.

```bash
configmagic gui
```

Opens a local web interface in your browser: list and create projects, see pending changes and diffs, commit (with the secret check), browse history, go back to an earlier version, and create, switch and merge branches. **Open folder** opens a project's working folder in your file manager; type another program (for example `thunar` or `nautilus --new-window`) in the field beside it to use that instead of the system default. It listens on `127.0.0.1` only, with a one-time token in the URL printed at startup.

## Desktop app

A native window (built with [Wails](https://wails.io)) with the same interface as `configmagic gui`, plus a native folder picker. Download and install it from [Download and installation](download.md) (Linux, Windows; macOS on request).

**Open Existing:** the app's opening screen (**Open Existing**) adds a folder that is already a Fossil checkout (for example one made with plain `fossil open`) as a project. Nothing is copied or changed.

## Where things are stored

| What | Where |
|---|---|
| The Fossil repository (history, branches, users) | `~/.configmagic/repos/<project>.fossil` |
| The working folder (the files you edit) | `~/ConfigMagic/<project>/` by default, or the folder you chose when creating or cloning |
| Which project lives in which folder, SSO logins, folder-opener choice | `~/.configmagic/` |

Set `CONFIGMAGIC_HOME` to move `~/.configmagic`. Back up both the `.fossil` file and your working folder: the history is in the former, uncommitted edits in the latter.

## Quick start

```bash
configmagic init acme              # new project, checkout in ./acme
configmagic init acme --template servers --lang en   # with pages and files to fill in (v0.2.7)
cd acme
cp /etc/nginx/nginx.conf .
configmagic commit -m "Import nginx config"
configmagic diff                   # after editing
configmagic log                    # history
configmagic rollback <version>     # check out an older version
configmagic update                 # back to the latest
configmagic ui                     # browse history, wiki and tickets
```

A new project’s name has only lowercase letters, digits, `.`, `_` and `-`, and begins with a letter or a digit: it names the project, its repository file and its address on the server. Projects made earlier keep their names.

## Commands

| Command | Purpose |
|---|---|
| `gui [--no-open] [--port N]` | Open the graphical interface |
| `autosync on\|off\|check` | Turn auto-sync on or off; `check` tries each step it needs and says which one fails |
| `clone <url> [project] [dir]` | Clone a remote Fossil repository into a new project |
| `login`, `logout`, `sso` | Log in to hosts behind single sign-on, see [Single sign-on](sso.md) |
| `init <project> [dir]` | Create a repository and checkout for a project. `--template servers`, `estate`, `operations`, `client` or `office` starts it with pages, files and ticket types, in the language of `--lang` (`en`, `fr`, `ru`) |
| `example [project] [dir]` | A project filled with an invented example of configuration management (`--lang en\|fr`) |
| `inventory [--csv]` | List what was added to this project (computers, equipment, subscriptions, password managers, servers, services), what is due first. `--csv` for a spreadsheet. |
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

Set `CONFIGMAGIC_HOME` to change where repositories are stored (default `~/.configmagic`). Set `CONFIGMAGIC_ALLOW_SECRETS=1` to override the secret scan for a single commit, and `CONFIGMAGIC_ALLOW_LARGE=1` to commit a file above the size refused in Settings (10 MB unless changed).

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
