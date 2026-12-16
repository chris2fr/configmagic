# ConfigMagic.com

[ConfigMagic.com](https://www.configmagic.com/) is a website for configuration management of all kinds!

Now where did I put that? What was that password again? Did I do that? ConfigMagic tries to answer these questions we ask ourselves, our providers, our coworkers and more. Ambitions of this website are to :

1. Document the architecture of deployed computer software and systems
2. Document where the passwords are and how to get to them (without storing the passwords or credentials themselves)
3. Isolate configuation information stores specific to each confguration grouping

I personally am not exactly sure how to o this, but my feeling is that as long as we put everything in one place, with one general approach shared by at least three people, we have something really powerful. 

## Current Approach

ConfigMagic manages configuration with [Fossil SCM](https://fossil-scm.org). Each configuration grouping gets its own self-contained Fossil repository, and the `configmagic` command line tool (in [`bin/`](https://github.com/chris2fr/configmagic/tree/master/bin)) wraps the everyday workflow. See [Why Fossil](fossil.md) and the [CLI guide](cli.md).

The ConfigMagic repository (site, docs and tool) is here:  
[https://github.com/chris2fr/configmagic/](https://github.com/chris2fr/configmagic/)

The site is built with MkDocs and deployed to an roses.gv.je server.

## What you need

ConfigMagic needs [Fossil](https://fossil-scm.org) installed separately; it is not bundled in the programs. If it is missing, the program tells you the command for your system:

| System | Command |
|---|---|
| Debian, Ubuntu | `sudo apt install fossil` |
| Fedora, RHEL | `sudo dnf install fossil` |
| Arch | `sudo pacman -S fossil` |
| macOS | `brew install fossil` |
| Windows | `scoop install fossil` or `choco install fossil` |
| Other | [ready-made downloads](https://fossil-scm.org/home/uv/download.html) |

## Hosted Configurations

These are configurations managed in some way.

### TerrAfrik

https://terrafrik.configmagic.com