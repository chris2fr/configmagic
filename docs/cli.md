# CLI guide

`bin/configmagic` is a small Bash wrapper around Fossil. It needs `fossil` on your `PATH`.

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
| `init <group> [dir]` | Create a repository and checkout for a grouping |
| `list` | List groupings on this machine |
| `add`, `status`, `diff` | Track files, see changes |
| `commit -m <msg>` / `snapshot` | Add and remove files, scan for secrets, commit |
| `log` | Timeline of changes |
| `rollback <version>` / `update` / `revert` | Move through history, discard edits |
| `ui` | Fossil web interface |
| `sync [url]` | Share with a remote Fossil server |
| `fossil <args>` | Raw Fossil access |

Set `CONFIGMAGIC_HOME` to change where repositories are stored (default `~/.configmagic`). Set `CONFIGMAGIC_ALLOW_SECRETS=1` to override the secret scan for a single commit.

## Tests

```bash
bash tests/test.sh
```
