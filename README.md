# ConfigMagic.com Repostory Root

<p align="center"><img src="branding/logo.svg" alt="A wizard cat chases a mouse, which chases a bug" width="220"></p>

Documentation in [./docs](./docs).

Build command `cd mkdocs; mkdocs build`

Site resulting from build [./site](./site). The website is not in the repositry, .gitignore is configured this way, but a webhook publishes it to [ConfigMagic.com](https://www.configmagic.com)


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

Tasks: `just` lists them (build, test, check, dist, desktop, venv, mkdocs). The `Makefile` does the same for build, test, dist and desktop and is what CI uses.
