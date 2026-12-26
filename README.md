# ConfigMagic.com Repostory Root

[ConfigMagic](https://www.configmagic.com) is a shareable, ubiquitous notebook for versioned project management, based on the industrial-strength, free and open-source [Fossil-SCM](https://fossil-scm.org). The goal is robust simplicity, where everything is ultimately in one file you own and master. Everything but the secrets: note where they are kept, never the secrets themselves.

<p align="center"><img src="branding/logo.svg" alt="A dog resting a paw on a computer mouse" width="220"></p>

Documentation: English in [./docs](./docs), French in [./docs-fr](./docs-fr).

Two websites, English in [./docs](./docs) and French in [./docs-fr](./docs-fr), plus a landing page that picks the language: build all of it with `scripts/build-site.sh` (needs `pip install mkdocs babel pymdown-extensions`); the result is in `site/` (`en/`, `fr/`, `index.html`).

Site resulting from build [./site](./site). The website is not in the repositry, .gitignore is configured this way, but a webhook publishes it to [ConfigMagic.com](https://www.configmagic.com)


## Windows 11 and Smart App Control

The Windows programs are not signed yet, and Smart App Control refuses unsigned programs: see [the download page](docs/download.md#smart-app-control) for what to do meanwhile, and [RELEASE.md](RELEASE.md) for setting up signing.

## Requirements

ConfigMagic needs [Fossil](https://fossil-scm.org) installed separately; it is bundled only in release builds that say so. If it is missing, the program tells you the command for your system:

| System | Command |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` or `choco install fossil` |
| Other | [ready-made downloads](https://fossil-scm.org/home/uv/download.html) |

## Tool

`configmagic` is a Go binary wrapping [Fossil SCM](https://fossil-scm.org), with a command line and a local web GUI (`configmagic gui`). See [docs/cli.md](docs/cli.md). Build: `make build`; test: `make test`; all platforms: `make dist`.

`configmagic-server` is the server side in one program (administration site, accounts from the allowed lists, request page, host list, sign-in with `header`, `bearer` or `oidc`): `make build` builds it next to `configmagic`, and the releases carry `configmagic-server-<os>-<arch>` files. See [docs/admin/server.md](docs/admin/server.md) and the design in [design/configmagic-server.md](design/configmagic-server.md).

Tasks: `just` lists them (build, test, check, dist, desktop, venv, mkdocs). The `Makefile` does the same for build, test, dist and desktop and is what CI uses.
