# CLI guide

`configmagic` is a single static Go binary (Linux, macOS, Windows; amd64 and arm64) that wraps Fossil. It needs the `fossil` binary on your `PATH`. Download one from the [releases page](https://github.com/chris2fr/configmagic/releases), or build with `make build`.

## Graphical interface

```bash
configmagic gui
```

Opens a local web interface in your browser: list and create groups, see pending changes and diffs, commit (with the secret check), browse history, go back to an earlier version, and create, switch and merge branches. It listens on `127.0.0.1` only, with a one-time token in the URL printed at startup.

## Desktop app

A native window (built with [Wails](https://wails.io)) with the same interface as `configmagic gui`, plus a native folder picker. Download `ConfigMagic-macos-universal.zip`, `ConfigMagic-windows-amd64.zip` or `ConfigMagic-linux-amd64.tar.gz` from the releases page. It also needs `fossil` on your `PATH`. The builds are not code-signed yet, so macOS and Windows will warn the first time you open it.

macOS and Linux apps link against the system webview, so each OS is built on its own CI runner (`.github/workflows/desktop.yml`) rather than cross-compiled. To build locally, install the [Wails prerequisites](https://wails.io/docs/gettingstarted/installation) and run `make desktop`.

## Quick start

```bash
configmagic init acme              # new grouping, checkout in ./acme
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
| `clone <url> [group] [dir]` | Clone a remote Fossil repository into a new group |
| `login`, `logout`, `sso` | Log in to hosts behind single sign-on, see [Single sign-on](sso.md) |
| `init <group> [dir]` | Create a repository and checkout for a grouping |
| `list` | List groupings on this machine |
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

## Tests

```bash
make test    # go test ./... (needs fossil installed)
make dist    # cross-compile all platforms into dist/
```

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

## Bundling Fossil into the binary

Release builds can carry their own Fossil, so nothing needs installing. Put the official
Fossil executable for each target in `fossil-bin/` (not committed), named
`fossil-<os>-<arch>` (`.exe` on Windows), optionally with a `SHA256SUMS` file, then run
`just dist-bundled`. At first use the binary unpacks Fossil to `~/.configmagic/bin/`.
`CONFIGMAGIC_FOSSIL=/path/to/fossil` overrides it; platforms without a blob use the
`fossil` on your PATH. For the desktop app, copy the blob to
`internal/fossilbin/blobs/` and add `-tags bundled` to the Wails build.
Fossil is 2-clause BSD licensed; ship its licence text alongside.
